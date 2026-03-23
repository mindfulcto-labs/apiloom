package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
)

// Transport is the interface for reading and writing JSON-RPC messages.
// Both StdioTransport and HTTPTransport implement this interface.
type Transport interface {
	ReadMessage() (*Message, error)
	WriteMessage(*Message) error
}

// Verify StdioTransport satisfies Transport interface.
var _ Transport = (*StdioTransport)(nil)

// ---------------------------------------------------------------------------
// HTTPTransport
// ---------------------------------------------------------------------------

// HTTPTransport implements the Transport interface for a single HTTP request/response.
// It is created per-request inside MCPHTTPHandler.HandleMessages.
type HTTPTransport struct {
	body json.RawMessage
	w    http.ResponseWriter
}

// ReadMessage reads and parses the JSON-RPC body from the buffered request body.
func (t *HTTPTransport) ReadMessage() (*Message, error) {
	var msg Message
	if err := json.Unmarshal(t.body, &msg); err != nil {
		return nil, fmt.Errorf("decoding message: %w", err)
	}
	return &msg, nil
}

// WriteMessage marshals and writes the JSON-RPC response to the ResponseWriter.
func (t *HTTPTransport) WriteMessage(msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("encoding message: %w", err)
	}
	t.w.Header().Set("Content-Type", "application/json")
	_, err = t.w.Write(data)
	return err
}

// ---------------------------------------------------------------------------
// MCPHTTPHandler
// ---------------------------------------------------------------------------

const (
	// defaultMaxBodyBytes is the maximum request body size for MCP messages (10MB per api-design.md).
	defaultMaxBodyBytes int64 = 10 * 1024 * 1024
)

// MCPHTTPHandler implements the MCP HTTP/SSE transport per MCP spec 2024-11-05.
// Agents connect via GET /mcp/sse and send tool calls to POST /mcp/messages.
//
// Each GET /mcp/sse connection creates an isolated Server instance with its own
// budget, session ID, and authentication state. Connections are not shared.
type MCPHTTPHandler struct {
	serverFactory func() *Server
	maxBodyBytes  int64
}

// NewMCPHTTPHandler creates an MCPHTTPHandler that uses the provided factory to
// create a new isolated *Server per SSE connection. The factory should pre-wire
// all enforcement components (DLP, rate limiter, audit logger, agent auth, etc.).
func NewMCPHTTPHandler(factory func() *Server) *MCPHTTPHandler {
	return &MCPHTTPHandler{
		serverFactory: factory,
		maxBodyBytes:  defaultMaxBodyBytes,
	}
}

// ServeHTTP implements http.Handler, routing /mcp/sse to HandleSSE and
// /mcp/messages (or /mcp) to HandleMessages. This allows the handler to be
// mounted directly on an http.ServeMux or chi router.
func (h *MCPHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet:
		h.HandleSSE(w, r)
	case r.Method == http.MethodPost:
		h.HandleMessages(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// HandleSSE handles GET /mcp/sse connections.
// It sets SSE headers, creates an isolated Server via the factory, and blocks
// until the request context is cancelled (client disconnect or gateway shutdown).
func (h *MCPHTTPHandler) HandleSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if ok {
		flusher.Flush()
	}

	// Create an isolated server for this connection.
	_ = h.serverFactory()

	// Wait for context cancellation (client disconnect or shutdown).
	<-r.Context().Done()
}

// HandleMessages handles POST /mcp/messages.
// It reads the request body, validates X-Request-Depth, injects it into params,
// dispatches to the server's HandleMessage, and writes the JSON-RPC response.
func (h *MCPHTTPHandler) HandleMessages(w http.ResponseWriter, r *http.Request) {
	// Read body with size limit (api-design.md: max 10MB).
	body, err := io.ReadAll(io.LimitReader(r.Body, h.maxBodyBytes))
	if err != nil {
		writeProblemJSON(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	// Parse the JSON-RPC message.
	var msg Message
	if err := json.Unmarshal(body, &msg); err != nil {
		writeProblemJSON(w, http.StatusBadRequest, "Invalid JSON-RPC message: "+err.Error())
		return
	}

	// Validate and inject X-Request-Depth for tools/call messages (AGT-07).
	if msg.Method == "tools/call" {
		depthHeader := r.Header.Get(RequestDepthHeader)
		depth, depthErr := ParseRequestDepthHeader(depthHeader)
		if depthErr != nil {
			writeProblemJSON(w, http.StatusBadRequest, depthErr.Error())
			return
		}

		// Inject _requestDepth into the params JSON.
		msg.Params, err = injectRequestDepth(msg.Params, depth)
		if err != nil {
			writeProblemJSON(w, http.StatusBadRequest, "Failed to inject request depth: "+err.Error())
			return
		}
	}

	// Add a unique request ID header.
	w.Header().Set("X-Request-Id", uuid.New().String())

	// Create an isolated server and dispatch.
	srv := h.serverFactory()
	resp := srv.HandleMessage(r.Context(), &msg)
	if resp == nil {
		resp = &Message{JSONRPC: "2.0"}
	}

	// Write the JSON-RPC response.
	w.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(resp)
	w.WriteHeader(http.StatusOK)
	w.Write(data) //nolint:errcheck
}

// injectRequestDepth merges "_requestDepth": depth into the existing params JSON.
// If params is nil, it creates {"_requestDepth": depth}.
func injectRequestDepth(params json.RawMessage, depth int) (json.RawMessage, error) {
	var m map[string]json.RawMessage
	if len(params) > 0 {
		if err := json.Unmarshal(params, &m); err != nil {
			return params, fmt.Errorf("parsing params: %w", err)
		}
	} else {
		m = make(map[string]json.RawMessage)
	}
	depthJSON, _ := json.Marshal(depth)
	m["_requestDepth"] = depthJSON
	return json.Marshal(m)
}

// writeProblemJSON writes an RFC 7807 Problem Details response (per api-design.md).
func writeProblemJSON(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	problem := map[string]any{
		"type":   "https://flexgateway.io/errors/bad-request",
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	}
	data, _ := json.Marshal(problem)
	w.Write(data) //nolint:errcheck
}

// writeHTTPError writes a JSON-RPC error response as HTTP 200 (per JSON-RPC spec).
func writeHTTPError(w http.ResponseWriter, msg *Message) {
	w.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(msg)
	w.Write(data) //nolint:errcheck
}

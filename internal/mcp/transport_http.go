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
// It is created per-request inside NewMCPHTTPHandler.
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
// NewMCPHTTPHandler
// ---------------------------------------------------------------------------

// NewMCPHTTPHandler creates an http.Handler that accepts MCP JSON-RPC requests
// via POST /mcp and returns SSE 501 on GET /mcp/stream.
func NewMCPHTTPHandler(opts ServerOptions) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /mcp", func(w http.ResponseWriter, r *http.Request) {
		// Enforce Content-Type: application/json.
		ct := r.Header.Get("Content-Type")
		if ct != "application/json" {
			http.Error(w, `{"error":"Content-Type must be application/json"}`, http.StatusBadRequest)
			return
		}

		// Add a unique request ID header.
		reqID := uuid.New().String()
		w.Header().Set("X-Request-Id", reqID)

		// Read body with 1MB limit.
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeHTTPError(w, &Message{
				JSONRPC: "2.0",
				Error: &RPCError{
					Code:    codeParseError,
					Message: "Failed to read request body",
				},
			})
			return
		}

		// Create per-request transport and server.
		transport := &HTTPTransport{body: body, w: w}
		srv := NewServer(ServerOptions{
			APIBaseURL: opts.APIBaseURL,
			OrgID:      opts.OrgID,
			APIKey:     opts.APIKey,
			MaxBudget:  opts.MaxBudget,
			HTTPClient: opts.HTTPClient,
		})

		// Register tools from the caller's options (if provided via registry).
		// For standalone handler, no tools are registered — caller uses RegisterXTools on srv.Registry().
		_ = srv

		// Create a minimal server that just handles the message dispatch.
		// We reuse the existing message dispatching logic.
		msg, err := transport.ReadMessage()
		if err != nil {
			resp := &Message{
				JSONRPC: "2.0",
				Error: &RPCError{
					Code:    codeParseError,
					Message: "Parse error",
				},
			}
			writeHTTPError(w, resp)
			return
		}

		resp := srv.HandleMessage(r.Context(), msg)
		if resp == nil {
			resp = &Message{JSONRPC: "2.0"}
		}
		if err := transport.WriteMessage(resp); err != nil {
			// Response already partially written; nothing we can do.
			_ = err
		}
	})

	mux.HandleFunc("GET /mcp/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		resp := map[string]string{
			"error": "SSE streaming not yet implemented for this server version",
		}
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	})

	return mux
}

// writeHTTPError writes a JSON-RPC error response as HTTP 200 (per JSON-RPC spec).
func writeHTTPError(w http.ResponseWriter, msg *Message) {
	w.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(msg)
	w.Write(data) //nolint:errcheck
}

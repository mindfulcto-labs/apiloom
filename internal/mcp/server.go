package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
)

const (
	// JSON-RPC error codes.
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603

	// Default operation budget per session.
	defaultMaxBudget = 100

	// Server metadata.
	serverName    = "flexgateway-mcp"
	serverVersion = "0.2.0"
)

// ServerOptions configures an MCP server instance.
type ServerOptions struct {
	Transport    *StdioTransport
	APIBaseURL   string
	OrgID        string
	APIKey       string
	MaxBudget    int
	HTTPClient   *http.Client
	AgentAuth    *AgentAuthenticator // optional: enables agent-aware authentication
	ScopeChecker *ToolScopeChecker   // optional: enforces tool-level access control
}

// Server implements the MCP JSON-RPC protocol over stdio.
type Server struct {
	transport    *StdioTransport
	registry     *Registry
	auth         *Authenticator
	agentAuth    *AgentAuthenticator
	agentSession *AgentSession      // set after agent-aware auth succeeds
	scopeChecker *ToolScopeChecker  // nil = no tool scoping
	apiBaseURL   string
	orgID        string
	httpClient   *http.Client
	budget       atomic.Int64
	maxBudget    int64
	authed       bool
}

// NewServer creates an MCP server with the given options and registers tools.
func NewServer(opts ServerOptions) *Server {
	maxBudget := int64(opts.MaxBudget)
	if maxBudget <= 0 {
		maxBudget = defaultMaxBudget
	}

	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{}
	}

	s := &Server{
		transport:    opts.Transport,
		registry:     NewRegistry(),
		auth:         NewAuthenticator(opts.APIKey),
		agentAuth:    opts.AgentAuth,
		scopeChecker: opts.ScopeChecker,
		apiBaseURL:   opts.APIBaseURL,
		orgID:        opts.OrgID,
		httpClient:   client,
		maxBudget:    maxBudget,
	}

	return s
}

// Registry returns the server's tool registry for external tool registration.
func (s *Server) Registry() *Registry {
	return s.registry
}

// AgentSession returns the authenticated agent session, or nil for non-agent sessions.
func (s *Server) AgentSession() *AgentSession {
	return s.agentSession
}

// Serve runs the MCP server message loop until context cancellation or EOF.
func (s *Server) Serve(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		msg, err := s.transport.ReadMessage()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			// Parse error -- send error response with null id.
			resp := &Message{
				JSONRPC: "2.0",
				Error: &RPCError{
					Code:    codeParseError,
					Message: "Parse error",
				},
			}
			if wErr := s.transport.WriteMessage(resp); wErr != nil {
				return fmt.Errorf("writing parse error: %w", wErr)
			}
			continue
		}

		resp := s.handleMessage(ctx, msg)
		if resp != nil {
			if err := s.transport.WriteMessage(resp); err != nil {
				return fmt.Errorf("writing response: %w", err)
			}
		}
	}
}

// handleMessage routes a JSON-RPC message to the appropriate handler.
func (s *Server) handleMessage(_ context.Context, msg *Message) *Message {
	switch msg.Method {
	case "initialize":
		return s.handleInitialize(msg)
	case "notifications/initialized":
		return nil // notification, no response
	case "tools/list":
		return s.handleToolsList(msg)
	case "tools/call":
		return s.handleToolsCall(msg)
	default:
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Error: &RPCError{
				Code:    codeMethodNotFound,
				Message: fmt.Sprintf("Method not found: %s", msg.Method),
			},
		}
	}
}

// initializeParams holds the initialize request parameters.
type initializeParams struct {
	ProtocolVersion string `json:"protocolVersion"`
	ClientInfo      struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"clientInfo"`
	APIKey    string `json:"apiKey,omitempty"`
	MaxBudget int    `json:"maxBudget,omitempty"`
}

func (s *Server) handleInitialize(msg *Message) *Message {
	var params initializeParams
	if msg.Params != nil {
		if err := json.Unmarshal(msg.Params, &params); err != nil {
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Error: &RPCError{
					Code:    codeInvalidParams,
					Message: "Invalid initialize params",
				},
			}
		}
	}

	// Try agent-aware authentication first if configured.
	if s.agentAuth != nil && params.APIKey != "" {
		agent, agentErr := s.agentAuth.Authenticate(context.Background(), params.APIKey)
		if agentErr == nil {
			s.agentSession = NewAgentSession(agent)
			s.authed = true
		} else if errors.Is(agentErr, ErrAgentSuspended) || errors.Is(agentErr, ErrAgentRevoked) {
			// Suspended/revoked agents get a clear rejection.
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Error: &RPCError{
					Code:    codeInternalError,
					Message: agentErr.Error(),
				},
			}
		} else {
			// Agent auth failed (invalid key) -- fall through to simple auth.
		}
	}

	// Fallback to simple API key auth for non-agent consumers.
	if !s.authed {
		if err := s.auth.Validate(params.APIKey); err != nil {
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Error: &RPCError{
					Code:    codeInternalError,
					Message: err.Error(),
				},
			}
		}
		s.authed = true
	}

	// Override budget if client requested.
	if params.MaxBudget > 0 {
		s.maxBudget = int64(params.MaxBudget)
	}

	result, _ := json.Marshal(map[string]any{
		"protocolVersion": "2024-11-05",
		"serverInfo": map[string]string{
			"name":    serverName,
			"version": serverVersion,
		},
		"capabilities": map[string]any{
			"tools": map[string]bool{
				"listChanged": false,
			},
		},
	})

	return &Message{
		JSONRPC: "2.0",
		ID:      msg.ID,
		Result:  result,
	}
}

func (s *Server) handleToolsList(msg *Message) *Message {
	tools := s.registry.List()

	type toolInfo struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		InputSchema json.RawMessage `json:"inputSchema"`
	}

	infos := make([]toolInfo, 0, len(tools))
	for _, t := range tools {
		infos = append(infos, toolInfo{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		})
	}

	result, _ := json.Marshal(map[string]any{
		"tools": infos,
	})

	return &Message{
		JSONRPC: "2.0",
		ID:      msg.ID,
		Result:  result,
	}
}

// toolsCallParams holds the tools/call request parameters.
type toolsCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolsCall(msg *Message) *Message {
	if !s.authed {
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Error: &RPCError{
				Code:    codeInternalError,
				Message: "not authenticated: call initialize first",
			},
		}
	}

	var params toolsCallParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Error: &RPCError{
				Code:    codeInvalidParams,
				Message: "Invalid tools/call params",
			},
		}
	}

	// Budget check.
	used := s.budget.Add(1)
	if used > s.maxBudget {
		s.budget.Add(-1) // rollback
		result, _ := json.Marshal(map[string]any{
			"content": []map[string]string{
				{"type": "text", "text": fmt.Sprintf("Operation budget exceeded (%d/%d). Session limit reached.", used-1, s.maxBudget)},
			},
			"isError": true,
		})
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Result:  result,
		}
	}

	// Tool access scoping: check if the agent is authorized to call this tool.
	if s.scopeChecker != nil && s.agentSession != nil {
		allowed, reason := s.scopeChecker.CheckToolAccess(context.Background(), s.agentSession.Agent, params.Name)
		if !allowed {
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{
					{"type": "text", "text": fmt.Sprintf("Tool access denied: %s", reason)},
				},
				"isError": true,
			})
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Result:  result,
			}
		}
	}

	ctx := context.Background()
	data, err := s.registry.Call(ctx, params.Name, params.Arguments)
	if err != nil {
		if errors.Is(err, ErrToolNotFound) {
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Error: &RPCError{
					Code:    codeMethodNotFound,
					Message: err.Error(),
				},
			}
		}
		// Tool execution error: return as tool result with isError.
		result, _ := json.Marshal(map[string]any{
			"content": []map[string]string{
				{"type": "text", "text": err.Error()},
			},
			"isError": true,
		})
		return &Message{
			JSONRPC: "2.0",
			ID:      msg.ID,
			Result:  result,
		}
	}

	// Format successful tool result.
	result, _ := json.Marshal(map[string]any{
		"content": []map[string]string{
			{"type": "text", "text": string(data)},
		},
	})

	return &Message{
		JSONRPC: "2.0",
		ID:      msg.ID,
		Result:  result,
	}
}

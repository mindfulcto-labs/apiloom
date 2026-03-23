package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/audit"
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
	serverVersion = "0.3.0"
)

// ToolCallAuditLogger is the interface server.go uses to record decision chains.
// The concrete implementation is *audit.AgentAuditLogger.
// Defined in the consumer (mcp) package per project convention.
type ToolCallAuditLogger interface {
	RecordToolCall(ctx context.Context, agentID, orgID uuid.UUID, chain audit.DecisionChain) error
}

// ServerOptions configures an MCP server instance.
type ServerOptions struct {
	Transport    *StdioTransport
	APIBaseURL   string
	OrgID        string
	APIKey       string
	MaxBudget    int
	HTTPClient   *http.Client
	AgentAuth         *AgentAuthenticator // optional: enables agent-aware authentication
	BudgetManager     *BudgetManager      // optional: per-agent behavioral budgets
	ScopeChecker      *ToolScopeChecker   // optional: enforces tool-level access control
	RecursionDetector *RecursionDetector  // optional: detects recursive call chains
	// AGT-05/06/09: Enforcement pipeline components.
	DLPScanner  DLPScanner          // nil = DLP gate disabled
	RateLimiter MCPRateLimiter      // nil = rate limiting disabled
	AuditLogger ToolCallAuditLogger // nil = no decision chain logging
}

// MCPRateLimiter is the interface for per-agent-per-tool rate limiting.
// The concrete implementation is *RateLimiter. Defined here (consumer package) per project convention.
type MCPRateLimiter interface {
	Check(ctx context.Context, agentID uuid.UUID, toolName string) error
}

// Server implements the MCP JSON-RPC protocol over stdio.
type Server struct {
	transport         *StdioTransport
	registry          *Registry
	auth              *Authenticator
	agentAuth         *AgentAuthenticator
	agentSession      *AgentSession         // set after agent-aware auth succeeds
	budgetManager     *BudgetManager        // nil = use simple counter
	scopeChecker      *ToolScopeChecker     // nil = no tool scoping
	recursionDetector *RecursionDetector    // nil = no recursion detection
	dlpScanner        DLPScanner            // nil = DLP gate disabled (AGT-05)
	rateLimiter       MCPRateLimiter        // nil = rate limiting disabled (AGT-06)
	auditLogger       ToolCallAuditLogger   // nil = no decision chain logging (AGT-09)
	apiBaseURL        string
	orgID             string
	httpClient        *http.Client
	budget            atomic.Int64
	maxBudget         int64
	authed            bool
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
		transport:         opts.Transport,
		registry:          NewRegistry(),
		auth:              NewAuthenticator(opts.APIKey),
		agentAuth:         opts.AgentAuth,
		budgetManager:     opts.BudgetManager,
		scopeChecker:      opts.ScopeChecker,
		recursionDetector: opts.RecursionDetector,
		dlpScanner:        opts.DLPScanner,
		rateLimiter:       opts.RateLimiter,
		auditLogger:       opts.AuditLogger,
		apiBaseURL:        opts.APIBaseURL,
		orgID:             opts.OrgID,
		httpClient:        client,
		maxBudget:         maxBudget,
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

		resp := s.HandleMessage(ctx, msg)
		if resp != nil {
			if err := s.transport.WriteMessage(resp); err != nil {
				return fmt.Errorf("writing response: %w", err)
			}
		}
	}
}

// HandleMessage routes a JSON-RPC message to the appropriate handler.
func (s *Server) HandleMessage(_ context.Context, msg *Message) *Message {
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
	Name         string          `json:"name"`
	Arguments    json.RawMessage `json:"arguments"`
	CallChain    string          `json:"_callChain,omitempty"`    // X-FlexGW-Call-Chain propagated via params
	RequestDepth int             `json:"_requestDepth,omitempty"` // X-Request-Depth propagated via HTTP transport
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

	// Start timer for latency tracking.
	startTime := time.Now()

	// Build decision chain for audit trail (AGT-09).
	chain := audit.DecisionChain{
		SessionID: s.sessionID(),
		ToolName:  params.Name,
		Timestamp: startTime,
		// Gates default to passed=true; override below when gate fails.
		AuthCheck:      audit.GateResult{Passed: s.authed},
		ScopeCheck:     audit.GateResult{Passed: true},
		BudgetCheck:    audit.GateResult{Passed: true},
		DLPCheck:       audit.GateResult{Passed: true},
		RateLimitCheck: audit.GateResult{Passed: true},
		DepthCheck:     audit.GateResult{Passed: true},
	}

	ctx := context.Background()

	// Helper to record audit trail after every exit point.
	recordAudit := func() {
		chain.LatencyMs = time.Since(startTime).Milliseconds()
		chain.ComputeOutcome()
		s.recordAudit(ctx, chain)
	}

	// Gate 1: Auth (already checked by s.authed above — chain.AuthCheck set).

	// Gate 2: Budget check.
	if s.budgetManager != nil && s.agentSession != nil {
		if budgetErr := s.budgetManager.Consume(ctx, s.agentSession.Agent.ID, BudgetOperations, 1); budgetErr != nil {
			chain.BudgetCheck = audit.GateResult{Passed: false, Reason: budgetErr.Error()}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": budgetErr.Error()}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	} else {
		// Fallback: simple atomic counter for non-agent sessions.
		used := s.budget.Add(1)
		if used > s.maxBudget {
			s.budget.Add(-1)
			errText := fmt.Sprintf("Operation budget exceeded (%d/%d). Session limit reached.", used-1, s.maxBudget)
			chain.BudgetCheck = audit.GateResult{Passed: false, Reason: errText}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": errText}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Gate 3: Recursive call chain detection.
	if s.recursionDetector != nil && s.agentSession != nil {
		callChain := ParseCallChainHeader(params.CallChain)
		recursive, path := s.recursionDetector.CheckRecursion(s.agentSession.SessionID, callChain)
		if recursive {
			var errText string
			if len(path) == 1 && path[0] == "max depth exceeded" {
				errText = fmt.Sprintf("Call chain depth exceeded (max %d). Terminating to prevent runaway costs.", s.recursionDetector.maxDepth)
			} else {
				errText = fmt.Sprintf("Recursive call chain detected: %s. Terminating to prevent runaway costs.", formatChain(path))
			}
			chain.DepthCheck = audit.GateResult{Passed: false, Reason: errText}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": errText}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Gate 4: X-Request-Depth check (AGT-07).
	if s.recursionDetector != nil && s.agentSession != nil {
		maxDepth := s.agentSession.Agent.MaxCallDepth
		if maxDepth <= 0 {
			maxDepth = 10
		}
		if s.recursionDetector.CheckDepth(params.RequestDepth, maxDepth) {
			errText := fmt.Sprintf("Request depth %d exceeded maximum call depth %d.", params.RequestDepth, maxDepth)
			chain.DepthCheck = audit.GateResult{Passed: false, Reason: errText}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": errText}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Gate 5: Tool scope check (AGT-03).
	if s.scopeChecker != nil && s.agentSession != nil {
		allowed, reason := s.scopeChecker.CheckToolAccess(ctx, s.agentSession.Agent, params.Name)
		if !allowed {
			chain.ScopeCheck = audit.GateResult{Passed: false, Reason: reason}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": fmt.Sprintf("Tool access denied: %s", reason)}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Gate 6: DLP scan request (AGT-05).
	if s.dlpScanner != nil && msg.Params != nil {
		findings, dlpErr := s.dlpScanner.Scan(ctx, string(msg.Params))
		if dlpErr != nil {
			// DLP error = fail closed.
			chain.DLPCheck = audit.GateResult{Passed: false, Reason: "DLP scan failed: " + dlpErr.Error()}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": "DLP scan error: request blocked"}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
		if len(findings) > 0 {
			chain.DLPCheck = audit.GateResult{Passed: false, Reason: fmt.Sprintf("DLP violation: %d PII entity(ies) found", len(findings))}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": "DLP violation: request contains PII and cannot be processed"}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Gate 7: Rate limit check (AGT-06).
	if s.rateLimiter != nil && s.agentSession != nil {
		if rlErr := s.rateLimiter.Check(ctx, s.agentSession.Agent.ID, params.Name); rlErr != nil {
			chain.RateLimitCheck = audit.GateResult{Passed: false, Reason: rlErr.Error()}
			recordAudit()
			result, _ := json.Marshal(map[string]any{
				"content": []map[string]string{{"type": "text", "text": "rate limit exceeded for this tool"}},
				"isError": true,
			})
			return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
		}
	}

	// Execute the tool.
	data, err := s.registry.Call(ctx, params.Name, params.Arguments)
	if err != nil {
		recordAudit()
		if errors.Is(err, ErrToolNotFound) {
			return &Message{
				JSONRPC: "2.0",
				ID:      msg.ID,
				Error:   &RPCError{Code: codeMethodNotFound, Message: err.Error()},
			}
		}
		result, _ := json.Marshal(map[string]any{
			"content": []map[string]string{{"type": "text", "text": err.Error()}},
			"isError": true,
		})
		return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
	}

	// Gate 8: DLP scan response (AGT-08).
	responseText := string(data)
	if s.dlpScanner != nil {
		respFindings, dlpErr := s.dlpScanner.Scan(ctx, responseText)
		if dlpErr == nil && len(respFindings) > 0 {
			masked, maskErr := s.dlpScanner.Mask(ctx, responseText, respFindings)
			if maskErr == nil {
				responseText = masked
			}
		}
	}

	recordAudit()

	// Format successful tool result.
	result, _ := json.Marshal(map[string]any{
		"content": []map[string]string{{"type": "text", "text": responseText}},
	})
	return &Message{JSONRPC: "2.0", ID: msg.ID, Result: result}
}

// sessionID returns the session ID for audit logging.
func (s *Server) sessionID() string {
	if s.agentSession != nil {
		return s.agentSession.SessionID
	}
	return ""
}

// recordAudit writes the decision chain to the audit logger (fire-and-forget).
// Audit failures are logged but do not fail the request.
func (s *Server) recordAudit(ctx context.Context, chain audit.DecisionChain) {
	if s.auditLogger == nil || s.agentSession == nil {
		return
	}
	// Best-effort: log error but don't propagate.
	_ = s.auditLogger.RecordToolCall(ctx, s.agentSession.Agent.ID, s.agentSession.Agent.OrgID, chain)
}

// formatChain formats a call chain path for error messages (e.g., "A -> B -> A").
func formatChain(chain []string) string {
	return strings.Join(chain, " -> ")
}

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// helper: send JSON-RPC messages via buffer, run server, collect responses.
func runServer(t *testing.T, input string, opts ...func(*ServerOptions)) []*Message {
	t.Helper()
	reader := strings.NewReader(input)
	var output bytes.Buffer

	transport := NewStdioTransport(reader, &output)
	sopts := ServerOptions{
		Transport:  transport,
		APIBaseURL: "http://localhost:8080",
		OrgID:      "test-org",
	}
	for _, o := range opts {
		o(&sopts)
	}

	srv := NewServer(sopts)

	// Register a test tool.
	srv.Registry().Register(&Tool{
		Name:        "echo",
		Description: "Echo back the input",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"msg":{"type":"string"}}}`),
		Handler: func(_ context.Context, args json.RawMessage) (json.RawMessage, error) {
			return args, nil
		},
	})

	ctx := context.Background()
	err := srv.Serve(ctx)
	require.NoError(t, err)

	// Parse output lines into messages.
	var msgs []*Message
	for _, line := range strings.Split(strings.TrimSpace(output.String()), "\n") {
		if line == "" {
			continue
		}
		var m Message
		require.NoError(t, json.Unmarshal([]byte(line), &m), "bad output line: %s", line)
		msgs = append(msgs, &m)
	}
	return msgs
}

func jsonRPC(id int, method string, params any) string {
	p, _ := json.Marshal(params)
	msg := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  json.RawMessage(p),
	}
	b, _ := json.Marshal(msg)
	return string(b)
}

func TestMCP_InitializeAndToolsList(t *testing.T) {
	input := jsonRPC(1, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"clientInfo":      map[string]string{"name": "test", "version": "1.0"},
	}) + "\n" + jsonRPC(2, "tools/list", nil) + "\n"

	msgs := runServer(t, input)
	require.Len(t, msgs, 2)

	// Initialize response.
	assert.Nil(t, msgs[0].Error)
	var initResult map[string]any
	require.NoError(t, json.Unmarshal(msgs[0].Result, &initResult))
	serverInfo := initResult["serverInfo"].(map[string]any)
	assert.Equal(t, "flexgateway-mcp", serverInfo["name"])

	// Tools list response.
	assert.Nil(t, msgs[1].Error)
	var listResult map[string]any
	require.NoError(t, json.Unmarshal(msgs[1].Result, &listResult))
	tools := listResult["tools"].([]any)
	assert.Len(t, tools, 1)
	tool := tools[0].(map[string]any)
	assert.Equal(t, "echo", tool["name"])
}

func TestMCP_ToolsCall(t *testing.T) {
	input := jsonRPC(1, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
	}) + "\n" + jsonRPC(2, "tools/call", map[string]any{
		"name":      "echo",
		"arguments": map[string]string{"msg": "hello"},
	}) + "\n"

	msgs := runServer(t, input)
	require.Len(t, msgs, 2)

	// Tool call response.
	assert.Nil(t, msgs[1].Error)
	var result map[string]any
	require.NoError(t, json.Unmarshal(msgs[1].Result, &result))
	content := result["content"].([]any)
	assert.Len(t, content, 1)
}

func TestMCP_UnknownMethod(t *testing.T) {
	input := jsonRPC(1, "initialize", map[string]any{}) + "\n" +
		jsonRPC(2, "bogus/method", nil) + "\n"

	msgs := runServer(t, input)
	require.Len(t, msgs, 2)

	assert.NotNil(t, msgs[1].Error)
	assert.Equal(t, codeMethodNotFound, msgs[1].Error.Code)
}

func TestMCP_InvalidJSON(t *testing.T) {
	input := "this is not json\n"

	msgs := runServer(t, input)
	require.Len(t, msgs, 1)
	assert.NotNil(t, msgs[0].Error)
	assert.Equal(t, codeParseError, msgs[0].Error.Code)
}

func TestMCP_BudgetExceeded(t *testing.T) {
	initMsg := jsonRPC(1, "initialize", map[string]any{}) + "\n"
	call1 := jsonRPC(2, "tools/call", map[string]any{"name": "echo", "arguments": map[string]string{"msg": "1"}}) + "\n"
	call2 := jsonRPC(3, "tools/call", map[string]any{"name": "echo", "arguments": map[string]string{"msg": "2"}}) + "\n"
	call3 := jsonRPC(4, "tools/call", map[string]any{"name": "echo", "arguments": map[string]string{"msg": "3"}}) + "\n"

	input := initMsg + call1 + call2 + call3

	msgs := runServer(t, input, func(opts *ServerOptions) {
		opts.MaxBudget = 2
	})

	require.Len(t, msgs, 4) // init + 3 calls

	// First two calls succeed.
	assert.Nil(t, msgs[1].Error)
	assert.Nil(t, msgs[2].Error)

	// Third call: budget exceeded (returned as tool result with isError).
	assert.Nil(t, msgs[3].Error) // not a JSON-RPC error
	var result map[string]any
	require.NoError(t, json.Unmarshal(msgs[3].Result, &result))
	assert.Equal(t, true, result["isError"])
}

func TestMCP_AuthRequired(t *testing.T) {
	input := jsonRPC(1, "initialize", map[string]any{
		"apiKey": "wrong-key",
	}) + "\n"

	msgs := runServer(t, input, func(opts *ServerOptions) {
		opts.APIKey = "correct-key"
	})

	require.Len(t, msgs, 1)
	assert.NotNil(t, msgs[0].Error)
	assert.Contains(t, msgs[0].Error.Message, "unauthorized")
}

func TestMCP_ToolsCallBeforeAuth(t *testing.T) {
	// Try calling a tool without initializing first.
	input := jsonRPC(1, "tools/call", map[string]any{
		"name":      "echo",
		"arguments": map[string]string{"msg": "hello"},
	}) + "\n"

	msgs := runServer(t, input)
	require.Len(t, msgs, 1)
	assert.NotNil(t, msgs[0].Error)
	assert.Contains(t, msgs[0].Error.Message, "not authenticated")
}

func TestTransport_ReadWrite(t *testing.T) {
	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "test",
	}

	var buf bytes.Buffer
	transport := NewStdioTransport(strings.NewReader(""), &buf)

	err := transport.WriteMessage(msg)
	require.NoError(t, err)

	// Read back.
	reader := NewStdioTransport(strings.NewReader(buf.String()), &bytes.Buffer{})
	got, err := reader.ReadMessage()
	require.NoError(t, err)
	assert.Equal(t, "2.0", got.JSONRPC)
	assert.Equal(t, "test", got.Method)
}

func TestRegistry_CallUnknownTool(t *testing.T) {
	reg := NewRegistry()
	_, err := reg.Call(context.Background(), "nonexistent", nil)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrToolNotFound)
}

// --- AGT-05/06/07/08/09: Full pipeline tests ---

// mockDLPScanner implements DLPScanner for testing.
type mockDLPScanner struct {
	scanFindings []Finding
	scanErr      error
	maskResult   string
	maskErr      error
}

func (m *mockDLPScanner) Scan(_ context.Context, _ string) ([]Finding, error) {
	return m.scanFindings, m.scanErr
}

func (m *mockDLPScanner) Mask(_ context.Context, text string, _ []Finding) (string, error) {
	if m.maskErr != nil {
		return "", m.maskErr
	}
	if m.maskResult != "" {
		return m.maskResult, nil
	}
	return text, nil
}

// mockRateLimiter implements MCPRateLimiter for testing.
type mockRateLimiter struct {
	checkErr error
}

func (m *mockRateLimiter) Check(_ context.Context, _ uuid.UUID, _ string) error {
	return m.checkErr
}

// mockAuditDecisionLogger captures RecordToolCall calls for assertions.
type mockAuditDecisionLogger struct {
	calls []audit.DecisionChain
}

func (m *mockAuditDecisionLogger) RecordToolCall(_ context.Context, _, _ uuid.UUID, chain audit.DecisionChain) error {
	m.calls = append(m.calls, chain)
	return nil
}

// makeAuthedServer creates a server that has already been initialized (authenticated).
func makeAuthedServerWithPipeline(sopts ServerOptions) *Server {
	srv := NewServer(sopts)
	srv.Registry().Register(&Tool{
		Name:        "echo",
		Description: "Echo test",
		InputSchema: json.RawMessage(`{}`),
		Handler: func(_ context.Context, args json.RawMessage) (json.RawMessage, error) {
			return args, nil
		},
	})
	srv.authed = true
	return srv
}

func TestMCP_DLPGate_PII_Rejected(t *testing.T) {
	t.Parallel()

	dlp := &mockDLPScanner{
		scanFindings: []Finding{{EntityType: "EMAIL_ADDRESS", Score: 0.9}},
	}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{"msg":"test"}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL: "http://localhost",
		DLPScanner: dlp,
	})

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	assert.Equal(t, true, result["isError"])
	content := result["content"].([]any)
	assert.Contains(t, content[0].(map[string]any)["text"], "DLP")
}

func TestMCP_DLPGate_Clean_Passes(t *testing.T) {
	t.Parallel()

	dlp := &mockDLPScanner{
		scanFindings: []Finding{}, // no PII
	}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{"msg":"clean"}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL: "http://localhost",
		DLPScanner: dlp,
	})

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	assert.Nil(t, result["isError"])
}

func TestMCP_RateLimitGate_Exceeded_Rejected(t *testing.T) {
	t.Parallel()

	rl := &mockRateLimiter{checkErr: ErrRateLimitExceeded}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		RateLimiter: rl,
	})
	// Rate limiting requires an agent session to identify the agent.
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     testAgent(),
	}

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	assert.Equal(t, true, result["isError"])
	content := result["content"].([]any)
	assert.Contains(t, content[0].(map[string]any)["text"], "rate limit")
}

func TestMCP_RateLimitGate_OK_Passes(t *testing.T) {
	t.Parallel()

	rl := &mockRateLimiter{checkErr: nil}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		RateLimiter: rl,
	})

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	_, hasError := result["isError"]
	assert.False(t, hasError, "should not have isError when rate limit passes")
}

func TestMCP_NilDLPScanner_Skips_Gate(t *testing.T) {
	t.Parallel()

	// No DLP scanner — gate should be skipped (backward compatible).
	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL: "http://localhost",
		DLPScanner: nil, // nil = disabled
	})

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	// Should succeed since DLP is disabled.
	assert.Nil(t, resp.Error)
}

func TestMCP_NilRateLimiter_Skips_Gate(t *testing.T) {
	t.Parallel()

	// No rate limiter — gate should be skipped (backward compatible).
	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		RateLimiter: nil, // nil = disabled
	})

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	assert.Nil(t, resp.Error)
}

func TestMCP_AuditLogger_Called_On_Allow(t *testing.T) {
	t.Parallel()

	auditLog := &mockAuditDecisionLogger{}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		AuditLogger: auditLog,
	})
	// Need an agentSession for audit to fire.
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     testAgent(),
	}

	srv.HandleMessage(context.Background(), msg)
	assert.Len(t, auditLog.calls, 1, "audit should be called for allowed call")
	assert.Equal(t, "allowed", auditLog.calls[0].Outcome)
}

func TestMCP_AuditLogger_Called_On_Deny(t *testing.T) {
	t.Parallel()

	auditLog := &mockAuditDecisionLogger{}
	rl := &mockRateLimiter{checkErr: ErrRateLimitExceeded}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		RateLimiter: rl,
		AuditLogger: auditLog,
	})
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     testAgent(),
	}

	srv.HandleMessage(context.Background(), msg)
	assert.Len(t, auditLog.calls, 1, "audit should be called for denied call")
	assert.Equal(t, "denied", auditLog.calls[0].Outcome)
	assert.False(t, auditLog.calls[0].RateLimitCheck.Passed)
}

func TestMCP_DecisionChain_DLP_Denied(t *testing.T) {
	t.Parallel()

	auditLog := &mockAuditDecisionLogger{}
	dlp := &mockDLPScanner{
		scanFindings: []Finding{{EntityType: "US_SSN", Score: 0.95}},
	}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		DLPScanner:  dlp,
		AuditLogger: auditLog,
	})
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     testAgent(),
	}

	srv.HandleMessage(context.Background(), msg)
	require.Len(t, auditLog.calls, 1)
	assert.False(t, auditLog.calls[0].DLPCheck.Passed, "DLPCheck should be failed")
}

func TestMCP_LatencyMs_Recorded(t *testing.T) {
	t.Parallel()

	auditLog := &mockAuditDecisionLogger{}

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"echo","arguments":{}}`),
	}

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:  "http://localhost",
		AuditLogger: auditLog,
	})
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     testAgent(),
	}

	srv.HandleMessage(context.Background(), msg)
	require.Len(t, auditLog.calls, 1)
	assert.GreaterOrEqual(t, auditLog.calls[0].LatencyMs, int64(0))
}

func TestMCP_DepthCheck_Exceeded(t *testing.T) {
	t.Parallel()

	msg := &Message{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "tools/call",
		// _requestDepth >= MaxCallDepth (10) should trigger rejection.
		Params: json.RawMessage(`{"name":"echo","arguments":{},"_requestDepth":10}`),
	}

	agent := testAgent()
	agent.MaxCallDepth = 10

	srv := makeAuthedServerWithPipeline(ServerOptions{
		APIBaseURL:        "http://localhost",
		RecursionDetector: NewRecursionDetector(10),
	})
	srv.agentSession = &AgentSession{
		SessionID: "test-session",
		Agent:     agent, // *domain.Agent
	}

	resp := srv.HandleMessage(context.Background(), msg)
	require.NotNil(t, resp)
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	assert.Equal(t, true, result["isError"])
	content := result["content"].([]any)
	assert.Contains(t, content[0].(map[string]any)["text"], "depth")
}

// testAgent returns a domain.Agent for testing.
func testAgent() *domain.Agent {
	return &domain.Agent{
		ID:            uuid.New(),
		OrgID:         uuid.New(),
		Name:          "test-agent",
		Capabilities:  []string{},
		TrustLevel:    domain.TrustBasic,
		Status:        domain.AgentActive,
		AutonomyLevel: domain.AutonomyLow,
		MaxCallDepth:  10,
	}
}

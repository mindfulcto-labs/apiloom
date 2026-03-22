package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

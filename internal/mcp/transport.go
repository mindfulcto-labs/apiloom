package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// Message represents a JSON-RPC 2.0 message (request or response).
type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// StdioTransport reads and writes newline-delimited JSON-RPC messages.
type StdioTransport struct {
	scanner *bufio.Scanner
	writer  io.Writer
}

// NewStdioTransport creates a transport reading from r and writing to w.
func NewStdioTransport(r io.Reader, w io.Writer) *StdioTransport {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 0, 1<<20), 1<<20) // 1MB max message
	return &StdioTransport{scanner: s, writer: w}
}

// ReadMessage reads one newline-delimited JSON-RPC message.
func (t *StdioTransport) ReadMessage() (*Message, error) {
	if !t.scanner.Scan() {
		if err := t.scanner.Err(); err != nil {
			return nil, fmt.Errorf("reading message: %w", err)
		}
		return nil, io.EOF
	}

	var msg Message
	if err := json.Unmarshal(t.scanner.Bytes(), &msg); err != nil {
		return nil, fmt.Errorf("decoding message: %w", err)
	}
	return &msg, nil
}

// WriteMessage writes a JSON-RPC message followed by a newline.
func (t *StdioTransport) WriteMessage(msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("encoding message: %w", err)
	}
	data = append(data, '\n')
	if _, err := t.writer.Write(data); err != nil {
		return fmt.Errorf("writing message: %w", err)
	}
	return nil
}

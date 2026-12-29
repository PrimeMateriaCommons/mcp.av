package phasemirror

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const DefaultBinary = "phase-mirror-mcp"

// Client invokes a phase-mirror-mcp stdio JSON-RPC server.
type Client struct {
	Binary string
}

// NewClient creates a Phase Mirror client using binary, falling back to
// PHASE_MIRROR_BINARY or DefaultBinary.
func NewClient(binary string) *Client {
	bin := strings.TrimSpace(binary)
	if bin == "" {
		bin = strings.TrimSpace(os.Getenv("PHASE_MIRROR_BINARY"))
	}
	if bin == "" {
		bin = DefaultBinary
	}
	return &Client{Binary: bin}
}

// Response is the decoded JSON-RPC result from phase-mirror-mcp.
type Response struct {
	Result map[string]any `json:"result"`
}

// ListTools sends a JSON-RPC tools/list request to phase-mirror-mcp.
func (c *Client) ListTools(ctx context.Context) (*Response, error) {
	return c.rpc(ctx, "tools/list", map[string]any{})
}

// CallTool sends a JSON-RPC tools/call request to phase-mirror-mcp.
func (c *Client) CallTool(ctx context.Context, name string, arguments map[string]any) (*Response, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("tool name must not be empty")
	}
	if arguments == nil {
		arguments = map[string]any{}
	}
	return c.rpc(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": arguments,
	})
}

func (c *Client) rpc(ctx context.Context, method string, params any) (*Response, error) {
	initReq := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "av-mcp", "version": "1.0.0"},
		},
	}
	callReq := map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  method,
		"params":  params,
	}

	var stdinBuf bytes.Buffer
	enc := json.NewEncoder(&stdinBuf)
	if err := enc.Encode(initReq); err != nil {
		return nil, fmt.Errorf("encode initialize: %w", err)
	}
	if err := enc.Encode(callReq); err != nil {
		return nil, fmt.Errorf("encode %s: %w", method, err)
	}

	cmd := exec.CommandContext(ctx, c.Binary)
	cmd.Stdin = &stdinBuf
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil && stdout.Len() == 0 {
		return nil, fmt.Errorf("phase-mirror-mcp %s failed: %w (%s)", method, err, strings.TrimSpace(stderr.String()))
	}

	scanner := bufio.NewScanner(&stdout)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg struct {
			ID     any            `json:"id"`
			Result map[string]any `json:"result"`
			Error  *struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(line, &msg); err != nil {
			continue
		}
		if fmt.Sprintf("%v", msg.ID) != "2" {
			continue
		}
		if msg.Error != nil {
			return nil, fmt.Errorf("phase-mirror-mcp %s error %d: %s", method, msg.Error.Code, msg.Error.Message)
		}
		return &Response{Result: msg.Result}, nil
	}

	return nil, fmt.Errorf("phase-mirror-mcp %s returned no matching response", method)
}

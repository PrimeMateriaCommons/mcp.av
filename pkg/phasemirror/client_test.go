package phasemirror

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCallToolAndListToolsWithMockBinary(t *testing.T) {
	dir := t.TempDir()
	mockBin := filepath.Join(dir, "mock-pm.sh")
	script := `#!/bin/sh
echo '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05"}}'
echo '{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"verify_ledger"}]}}'
`
	if err := os.WriteFile(mockBin, []byte(script), 0o755); err != nil {
		t.Fatalf("write mock binary: %v", err)
	}

	c := NewClient(mockBin)
	res, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if res.Result["tools"] == nil {
		t.Fatalf("expected tools in result, got: %v", res.Result)
	}
}

func TestCallToolRejectsEmptyName(t *testing.T) {
	c := NewClient("")
	if _, err := c.CallTool(context.Background(), "", nil); err == nil {
		t.Fatal("expected error for empty tool name")
	}
}

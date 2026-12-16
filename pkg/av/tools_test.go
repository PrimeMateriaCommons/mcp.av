package av

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestListLibrary(t *testing.T) {
	avDir := filepath.Join("..", "..", "..", ".av")
	m, err := ListLibrary(avDir)
	if err != nil {
		t.Fatalf("ListLibrary failed: %v", err)
	}
	if len(m.Components) < 19 {
		t.Fatalf("expected at least 19 components, got %d", len(m.Components))
	}
}

func TestExecuteChannelBoundary(t *testing.T) {
	avDir := filepath.Join("..", "..", "..", ".av")
	res, err := ExecuteChannel(avDir, "av-mcp", "library/av-mcp.av")
	if err != nil {
		t.Fatalf("ExecuteChannel failed: %v", err)
	}
	if res.HostRuntime != "go" || res.BotBudget != 25 {
		t.Fatalf("unexpected adapter metadata: %+v", res)
	}

	if _, err := ExecuteChannel(avDir, "av-mcp", "../../etc/passwd"); err == nil || !strings.Contains(err.Error(), "PATH_TRAVERSAL_REJECTED") {
		t.Fatalf("expected PATH_TRAVERSAL_REJECTED, got %v", err)
	}
}

func TestRunAudit(t *testing.T) {
	avDir := filepath.Join("..", "..", "..", ".av")
	res, err := RunAudit(avDir)
	if err != nil {
		t.Fatalf("RunAudit failed: %v", err)
	}
	if !res.Passed {
		t.Fatalf("expected audit to pass, output:\n%s", res.Output)
	}
}

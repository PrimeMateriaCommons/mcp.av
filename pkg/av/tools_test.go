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
	if _, err := ExecuteChannel(avDir, "av-mcp", "library/av-mcp.av", ""); err == nil || !strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
		t.Fatalf("expected TRANSMISSION_NOT_AUTHORIZED without declassify reason, got %v", err)
	}

	res, err := ExecuteChannel(avDir, "av-mcp", "library/av-mcp.av", "audit-approved-mcp-test")
	if err != nil {
		t.Fatalf("ExecuteChannel failed: %v", err)
	}
	if res.HostRuntime != "go" || res.BotBudget != 25 || !res.Declassified || res.TransmissionLabel != "local" {
		t.Fatalf("unexpected adapter metadata: %+v", res)
	}

	if _, err := ExecuteChannel(avDir, "av-mcp", "../../etc/passwd", "audit-approved-mcp-test"); err == nil || !strings.Contains(err.Error(), "PATH_TRAVERSAL_REJECTED") {
		t.Fatalf("expected PATH_TRAVERSAL_REJECTED, got %v", err)
	}
}

func TestTransmissionAuthorized(t *testing.T) {
	if err := TransmissionAuthorized("transmission", ""); err != nil {
		t.Fatalf("expected transmission to pass: %v", err)
	}
	for _, label := range []string{"", "local", "processing"} {
		if err := TransmissionAuthorized(label, ""); err == nil || !strings.Contains(err.Error(), "TRANSMISSION_NOT_AUTHORIZED") {
			t.Fatalf("expected TRANSMISSION_NOT_AUTHORIZED for %q, got %v", label, err)
		}
		if err := TransmissionAuthorized(label, "operator-approved"); err != nil {
			t.Fatalf("expected declassified %q to pass: %v", label, err)
		}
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

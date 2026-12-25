package av

import (
	"strings"
	"testing"
)

func TestReaRunRequiresCommand(t *testing.T) {
	if _, err := ReaRun("", "   ", nil); err == nil {
		t.Fatal("expected error for empty command")
	}
}

func TestReaRunVersion(t *testing.T) {
	res, err := ReaRun("", "--version", nil)
	if err != nil {
		t.Fatalf("ReaRun(--version) failed: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d (output: %s)", res.ExitCode, res.Output)
	}
	if strings.TrimSpace(res.Output) == "" {
		t.Fatal("expected non-empty version output")
	}
}

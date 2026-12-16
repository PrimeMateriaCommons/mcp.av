package av

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type LibraryComponent struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
}

type LibraryManifest struct {
	Schema     string             `json:"schema"`
	Verdict    string             `json:"verdict"`
	Components []LibraryComponent `json:"components"`
}

// ListLibrary reads library/manifest.json under avDir and returns the declared components.
func ListLibrary(avDir string) (*LibraryManifest, error) {
	manifestPath := filepath.Join(avDir, "library", "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: read library manifest: %w", err)
	}
	var m LibraryManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: parse library manifest: %w", err)
	}
	return &m, nil
}

type AuditResult struct {
	Passed bool   `json:"passed"`
	Output string `json:"output"`
}

// RunAudit executes scripts/audit.sh under avDir and returns the audit result.
func RunAudit(avDir string) (*AuditResult, error) {
	scriptPath := filepath.Join(avDir, "scripts", "audit.sh")
	cmd := exec.Command(scriptPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &AuditResult{Passed: false, Output: string(out)}, nil
		}
		return nil, fmt.Errorf("TOOL_ERROR: run audit.sh: %w", err)
	}
	return &AuditResult{Passed: true, Output: string(out)}, nil
}

type ChannelExecResult struct {
	Component   string `json:"component"`
	HostRuntime string `json:"host_runtime"`
	BotBudget   int    `json:"bot_budget"`
	TargetPath  string `json:"target_path"`
	Status      string `json:"status"`
}

// ExecuteChannel validates the component's adapter declaration and path boundary (fail-closed).
func ExecuteChannel(avDir, component, targetRelPath string) (*ChannelExecResult, error) {
	absRoot, err := filepath.Abs(avDir)
	if err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: resolve avDir: %w", err)
	}
	absTarget, err := filepath.Abs(filepath.Join(absRoot, targetRelPath))
	if err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: resolve target: %w", err)
	}
	if absTarget != absRoot && !strings.HasPrefix(absTarget, absRoot+string(filepath.Separator)) {
		return nil, errors.New("TOOL_ERROR: PATH_TRAVERSAL_REJECTED")
	}

	compPath := filepath.Join(absRoot, "library", component+".av")
	raw, err := os.ReadFile(compPath)
	if err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: missing component %s: %w", component, err)
	}
	var comp struct {
		Name    string `json:"name"`
		Adapter *struct {
			HostRuntime string `json:"host_runtime"`
			BotBudget   int    `json:"bot_budget"`
		} `json:"adapter"`
	}
	if err := json.Unmarshal(raw, &comp); err != nil {
		return nil, fmt.Errorf("TOOL_ERROR: parse component %s: %w", component, err)
	}
	if comp.Adapter == nil || comp.Adapter.HostRuntime == "" {
		return nil, fmt.Errorf("TOOL_ERROR: component %s missing adapter declaration", component)
	}
	return &ChannelExecResult{
		Component:   comp.Name,
		HostRuntime: comp.Adapter.HostRuntime,
		BotBudget:   comp.Adapter.BotBudget,
		TargetPath:  absTarget,
		Status:      "ready",
	}, nil
}

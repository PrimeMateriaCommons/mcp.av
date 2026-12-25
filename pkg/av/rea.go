package av

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ReaResult holds the outcome of invoking the rea CLI.
type ReaResult struct {
	Command  string   `json:"command"`
	Args     []string `json:"args,omitempty"`
	ExitCode int      `json:"exit_code"`
	Output   string   `json:"output"`
}

func resolveReaBinary(reaBinary string) string {
	if strings.TrimSpace(reaBinary) != "" {
		return reaBinary
	}
	if path, err := exec.LookPath("rea"); err == nil {
		return path
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidate := filepath.Join(home, ".local", "bin", "rea")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "rea"
}

// ReaRun executes a rea CLI subcommand with optional arguments and returns its output.
func ReaRun(reaBinary, command string, args []string) (*ReaResult, error) {
	if strings.TrimSpace(command) == "" {
		return nil, fmt.Errorf("TOOL_ERROR: command is required")
	}
	bin := resolveReaBinary(reaBinary)
	cmdArgs := make([]string, 0, 1+len(args))
	cmdArgs = append(cmdArgs, command)
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.Command(bin, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &ReaResult{
				Command:  command,
				Args:     args,
				ExitCode: exitErr.ExitCode(),
				Output:   string(out),
			}, nil
		}
		return nil, fmt.Errorf("TOOL_ERROR: run rea %s: %w", command, err)
	}
	return &ReaResult{
		Command:  command,
		Args:     args,
		ExitCode: 0,
		Output:   string(out),
	}, nil
}

package lexlean

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestIntegration_ActualBinary tests the client against the real lexlean binary
func TestIntegration_ActualBinary(t *testing.T) {
	// Skip if no real binary available
	binaryPath := "/home/multiplic/.cargo/bin/lexlean"
	if _, err := os.Stat(binaryPath); err != nil {
		t.Skipf("lexlean binary not found at %s", binaryPath)
	}

	config := ClientConfig{
		BinaryPath:   binaryPath,
		AutoDownload: false,
		Timeout:      2 * time.Minute,
		DefaultLang:  "1.2",
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// Test Version
	t.Run("Version", func(t *testing.T) {
		version, err := client.Version(ctx)
		if err != nil {
			t.Fatalf("Version failed: %v", err)
		}
		t.Logf("Version: %+v", version)
		if version.Version == "" {
			t.Error("Version should not be empty")
		}
		if version.Language != "1.2" {
			t.Errorf("Expected language 1.2, got %s", version.Language)
		}
	})

	// Test Check with a simple project
	t.Run("Check", func(t *testing.T) {
		// Create a temporary test project
		tmpDir := t.TempDir()
		projectDir := filepath.Join(tmpDir, "test-project")
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			t.Fatalf("Failed to create project dir: %v", err)
		}

		// Create a minimal lexlean.toml
		lexleanToml := `spec = "lexlean/project/2"
name = "test-project"
language = "1.2"
module_prefix = "Test"
source_roots = ["src"]
entrypoints = ["src/Main.lex.tex"]
build_root = ".lexlean"
lockfile = "lexlean.lock"
lean_workspace = "."
lean_toolchain = "leanprover/lean4:v4.32.2"

[[lexicon_source]]
package = "lexlean.std.nat"
kind = "builtin"
`
		if err := os.WriteFile(filepath.Join(projectDir, "lexlean.toml"), []byte(lexleanToml), 0644); err != nil {
			t.Fatalf("Failed to write lexlean.toml: %v", err)
		}

		// Create src directory and Main.lex.tex
		srcDir := filepath.Join(projectDir, "src")
		if err := os.MkdirAll(srcDir, 0755); err != nil {
			t.Fatalf("Failed to create src dir: %v", err)
		}

		mainLex := `\\begin{lexlean}{Main}
\\useglossary{lexlean.std.nat@1.2.0}
\\title{addition}
\\begin{semanticmodule}

theorem{
  name: add_zero,
  parameters: [n : Nat],
  statement: ((n + 0) = n),
  proof: reflexivity{},
  axioms: []
}

theorem{
  name: add_one,
  parameters: [n : Nat],
  statement: ((n + 1) = (n + 1)),
  proof: reflexivity{},
  axioms: []
}

\\end{semanticmodule}
\\end{lexlean}
`
		if err := os.WriteFile(filepath.Join(srcDir, "Main.lex.tex"), []byte(mainLex), 0644); err != nil {
			t.Fatalf("Failed to write Main.lex.tex: %v", err)
		}

		// Run check
		resp, err := client.Check(ctx, CheckRequest{
			ProjectPath: projectDir,
			Language:    "1.2",
			JSON:        true,
		})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		t.Logf("Check response: %+v", resp)
		if !resp.Success {
			t.Errorf("Check should succeed, got error: %s", resp.Error)
		}
		if resp.ModulesChecked == 0 {
			t.Error("Should have checked at least one module")
		}
	})

	// Test Lock
	t.Run("Lock", func(t *testing.T) {
		tmpDir := t.TempDir()
		projectDir := filepath.Join(tmpDir, "test-project")
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			t.Fatalf("Failed to create project dir: %v", err)
		}

		// Create minimal project
		createMinimalProject(t, projectDir)

		resp, err := client.Lock(ctx, LockRequest{
			ProjectPath: projectDir,
			JSON:        true,
		})
		if err != nil {
			t.Fatalf("Lock failed: %v", err)
		}
		t.Logf("Lock response: %+v", resp)
		if !resp.Success {
			t.Errorf("Lock should succeed: %s", resp.Error)
		}
	})
}

// TestIntegration_Diagnostic tests diagnostic explanation
func TestIntegration_Diagnostic(t *testing.T) {
	binaryPath := "/home/multiplic/.cargo/bin/lexlean"
	if _, err := os.Stat(binaryPath); err != nil {
		t.Skipf("lexlean binary not found at %s", binaryPath)
	}

	config := ClientConfig{
		BinaryPath:   binaryPath,
		AutoDownload: false,
		Timeout:      30 * time.Second,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	explanation, err := client.Diagnostic(ctx, "LLC0102")
	if err != nil {
		t.Fatalf("Diagnostic failed: %v", err)
	}
	t.Logf("Diagnostic explanation: %+v", explanation)
	if explanation.Code != "LLC0102" {
		t.Errorf("Expected code LLC0102, got %s", explanation.Code)
	}
}

// createMinimalProject creates a minimal LexLean project for testing
func createMinimalProject(t *testing.T, projectDir string) {
	t.Helper()

	lexleanToml := `spec = "lexlean/project/2"
name = "test-project"
language = "1.2"
module_prefix = "Test"
source_roots = ["src"]
entrypoints = ["src/Main.lex.tex"]
build_root = ".lexlean"
lockfile = "lexlean.lock"
lean_workspace = "."
lean_toolchain = "leanprover/lean4:v4.32.2"

[[lexicon_source]]
package = "lexlean.std.nat"
kind = "builtin"
`
	if err := os.WriteFile(filepath.Join(projectDir, "lexlean.toml"), []byte(lexleanToml), 0644); err != nil {
		t.Fatalf("Failed to write lexlean.toml: %v", err)
	}

	srcDir := filepath.Join(projectDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("Failed to create src dir: %v", err)
	}

	mainLex := `\\begin{lexlean}{Main}
\\useglossary{lexlean.std.nat@1.2.0}
\\title{addition}
\\begin{semanticmodule}

theorem{
  name: add_zero,
  parameters: [n : Nat],
  statement: ((n + 0) = n),
  proof: reflexivity{},
  axioms: []
}

\\end{semanticmodule}
\\end{lexlean}
`
	if err := os.WriteFile(filepath.Join(srcDir, "Main.lex.tex"), []byte(mainLex), 0644); err != nil {
		t.Fatalf("Failed to write Main.lex.tex: %v", err)
	}
}
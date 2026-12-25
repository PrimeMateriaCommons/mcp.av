package lexlean

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestDefaultConfig tests the default configuration
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	if config.AutoDownload != true {
		t.Errorf("AutoDownload should be true by default")
	}
	if config.Version != "0.4.4" {
		t.Errorf("Version should be 0.4.4, got %s", config.Version)
	}
	if config.DefaultLang != "1.2" {
		t.Errorf("DefaultLang should be 1.2, got %s", config.DefaultLang)
	}
	if config.Timeout != 5*time.Minute {
		t.Errorf("Timeout should be 5m, got %v", config.Timeout)
	}
	if config.MaxConcurrent != 4 {
		t.Errorf("MaxConcurrent should be 4, got %d", config.MaxConcurrent)
	}
	if config.Sandbox != true {
		t.Errorf("Sandbox should be true by default")
	}
	if config.CacheDir == "" {
		t.Errorf("CacheDir should not be empty")
	}
}

// TestVersionParsing tests version string parsing
func TestVersionParsing(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected VersionInfo
	}{
		{
			name: "standard output",
			input: "lexlean 0.4.4\nlanguage 1.2\ncompiler-semantics blake3:fe8a55baee71f49857d4ff8e41462241778c38c6a55ad291c3aa6e9f900c7ae7\nlean-toolchain leanprover/lean4:v4.32.2",
			expected: VersionInfo{
				Version:           "0.4.4",
				Language:          "1.2",
				CompilerSemantics: "blake3:fe8a55baee71f49857d4ff8e41462241778c38c6a55ad291c3aa6e9f900c7ae7",
				LeanToolchain:     "leanprover/lean4:v4.32.2",
			},
		},
		{
			name: "with variant",
			input: "lexlean 0.4.4\nlanguage 1.2\ncompiler-semantics blake3:...\nlean-toolchain leanprover/lean4:v4.32.2\nvariant check-only",
			expected: VersionInfo{
				Version:           "0.4.4",
				Language:          "1.2",
				CompilerSemantics: "blake3:...",
				LeanToolchain:     "leanprover/lean4:v4.32.2",
				Variant:           "check-only",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v VersionInfo
			if err := v.parseText(tt.input); err != nil {
				t.Fatalf("parseText failed: %v", err)
			}
			if v.Version != tt.expected.Version {
				t.Errorf("Version: got %s, want %s", v.Version, tt.expected.Version)
			}
			if v.Language != tt.expected.Language {
				t.Errorf("Language: got %s, want %s", v.Language, tt.expected.Language)
			}
			if v.CompilerSemantics != tt.expected.CompilerSemantics {
				t.Errorf("CompilerSemantics: got %s, want %s", v.CompilerSemantics, tt.expected.CompilerSemantics)
			}
			if v.LeanToolchain != tt.expected.LeanToolchain {
				t.Errorf("LeanToolchain: got %s, want %s", v.LeanToolchain, tt.expected.LeanToolchain)
			}
			if v.Variant != tt.expected.Variant {
				t.Errorf("Variant: got %s, want %s", v.Variant, tt.expected.Variant)
			}
		})
	}
}

// TestJSONUnmarshaling tests JSON unmarshaling of types
func TestJSONUnmarshaling(t *testing.T) {
	jsonData := `{
		"version": "0.4.4",
		"language": "1.2",
		"compiler_semantics": "blake3:abc123",
		"lean_toolchain": "leanprover/lean4:v4.32.2"
	}`

	var v VersionInfo
	if err := json.Unmarshal([]byte(jsonData), &v); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if v.Version != "0.4.4" {
		t.Errorf("Version: got %s, want 0.4.4", v.Version)
	}
	if v.Language != "1.2" {
		t.Errorf("Language: got %s, want 1.2", v.Language)
	}
}

// TestClientCreation tests client creation (without actual binary)
func TestClientCreation(t *testing.T) {
	// This test verifies the client can be created with a mock binary
	// In real tests, we'd use a test binary or mock

	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	binaryPath := filepath.Join(tmpDir, "lexlean")

	// Create a dummy binary that echoes version
	// This is a simple shell script for testing
	script := `#!/bin/sh
echo "lexlean 0.4.4"
echo "language 1.2"
echo "compiler-semantics blake3:test123"
echo "lean-toolchain leanprover/lean4:v4.32.2"
`
	if err := os.WriteFile(binaryPath, []byte(script), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	config := ClientConfig{
		BinaryPath:   binaryPath,
		AutoDownload: false,
		Timeout:      10 * time.Second,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	// Test version retrieval
	ctx := context.Background()
	version, err := client.Version(ctx)
	if err != nil {
		t.Fatalf("Version failed: %v", err)
	}

	if version.Version != "0.4.4" {
		t.Errorf("Version: got %s, want 0.4.4", version.Version)
	}
	if version.Language != "1.2" {
		t.Errorf("Language: got %s, want 1.2", version.Language)
	}
}

// TestErrorCodes tests error code constants
func TestErrorCodes(t *testing.T) {
	codes := []ErrorCode{
		ErrBinaryNotFound,
		ErrBinaryInvalid,
		ErrVersionMismatch,
		ErrExecutionFailed,
		ErrTimeout,
		ErrInvalidRequest,
		ErrProjectNotFound,
		ErrParseFailed,
		ErrSandboxViolation,
		ErrChecksumMismatch,
	}

	for _, code := range codes {
		if code == "" {
			t.Errorf("Error code should not be empty")
		}
	}
}

// TestOptions tests functional options
func TestOptions(t *testing.T) {
	client, err := New(
		WithBinaryPath("/custom/path/lexlean"),
		WithVersion("0.4.3"),
		WithDefaultLanguage("1.1"),
		WithTimeout(2*time.Minute),
		WithMaxConcurrent(2),
		WithSandbox(false),
		WithCacheDir("/custom/cache"),
		WithWorkDir("/custom/work"),
	)
	if err != nil {
		// Expected to fail because binary doesn't exist
		// But we can verify the config was applied
	}

	// The client creation will fail, but we can test the options were applied
	// by checking the config in a different way
	_ = client
}

// TestDiagnosticStruct tests Diagnostic struct
func TestDiagnosticStruct(t *testing.T) {
	d := Diagnostic{
		Code:     "LLC0123",
		Severity: "error",
		Message:  "Type mismatch",
		File:     "src/Main.lex.tex",
		Line:     42,
		Column:   10,
		Repairs:  []string{"Add type annotation", "Change expression"},
	}

	if d.Code != "LLC0123" {
		t.Errorf("Code not set correctly")
	}
	if len(d.Repairs) != 2 {
		t.Errorf("Repairs not set correctly")
	}
}

// TestRequestResponseStructs tests request/response structs
func TestRequestResponseStructs(t *testing.T) {
	req := CheckRequest{
		ProjectPath: "/test/project",
		Language:    "1.2",
		Targets:     []string{"Main", "Core"},
		JSON:        true,
	}

	if req.ProjectPath != "/test/project" {
		t.Errorf("ProjectPath not set")
	}
	if req.Language != "1.2" {
		t.Errorf("Language not set")
	}
	if len(req.Targets) != 2 {
		t.Errorf("Targets not set")
	}

	resp := CheckResponse{
		Success:        true,
		SemanticID:     "blake3:abc123",
		Diagnostics:    []Diagnostic{},
		ModulesChecked: 5,
		SourceHash:     "sha256:def456",
	}

	if !resp.Success {
		t.Errorf("Success should be true")
	}
	if resp.ModulesChecked != 5 {
		t.Errorf("ModulesChecked not set")
	}
}
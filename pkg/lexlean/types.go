package lexlean

import (
	"encoding/json"
	"time"
)

// VersionInfo represents the output of `lexlean --version`
type VersionInfo struct {
	Version           string `json:"version"`
	Language          string `json:"language"`
	CompilerSemantics string `json:"compiler_semantics"`
	LeanToolchain     string `json:"lean_toolchain"`
	Variant           string `json:"variant,omitempty"`
}

// Diagnostic represents a single diagnostic from lexlean
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	Message  string   `json:"message"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Column   int      `json:"column,omitempty"`
	Repairs  []string `json:"repairs,omitempty"`
}

// CheckRequest represents a request to check a LexLean project
type CheckRequest struct {
	ProjectPath string   `json:"project_path"`
	Language    string   `json:"language,omitempty"`
	Targets     []string `json:"targets,omitempty"`
	JSON        bool     `json:"json,omitempty"`
}

// CheckResponse represents the response from a check operation
type CheckResponse struct {
	Success        bool         `json:"success"`
	SemanticID     string       `json:"semantic_id,omitempty"`
	Diagnostics    []Diagnostic `json:"diagnostics,omitempty"`
	ModulesChecked int          `json:"modules_checked,omitempty"`
	SourceHash     string       `json:"source_hash,omitempty"`
	Error          string       `json:"error,omitempty"`
}

// BuildRequest represents a request to build a LexLean project
type BuildRequest struct {
	ProjectPath string   `json:"project_path"`
	Language    string   `json:"language,omitempty"`
	Targets     []string `json:"targets,omitempty"`
	OutputDir   string   `json:"output_dir,omitempty"`
	JSON        bool     `json:"json,omitempty"`
}

// Artifact represents a build artifact
type Artifact struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Kind string `json:"kind"` // "holo", "lean", "json", etc.
	Hash string `json:"hash,omitempty"`
}

// BuildResponse represents the response from a build operation
type BuildResponse struct {
	Success      bool       `json:"success"`
	BuildID      string     `json:"build_id,omitempty"`
	Artifacts    []Artifact `json:"artifacts,omitempty"`
	ModulesBuilt int        `json:"modules_built,omitempty"`
	OutputDir    string     `json:"output_dir,omitempty"`
	Error        string     `json:"error,omitempty"`
}

// VerifyRequest represents a request to verify a .holo artifact
type VerifyRequest struct {
	HoloPath    string `json:"holo_path"`
	ProjectPath string `json:"project_path,omitempty"`
	Policy      string `json:"policy,omitempty"` // "P0", "P1", "P2", "pure-only"
	JSON        bool   `json:"json,omitempty"`
}

// Attestation represents an attestation in a .holo file
type Attestation struct {
	Type       string `json:"type"`
	Signer     string `json:"signer,omitempty"`
	Signature  string `json:"signature,omitempty"`
	Verified   bool   `json:"verified"`
	VerifiedAt string `json:"verified_at,omitempty"`
}

// VerifyResponse represents the response from a verify operation
type VerifyResponse struct {
	Verified      bool          `json:"verified"`
	Policy        string        `json:"policy,omitempty"`
	Attestations  []Attestation `json:"attestations,omitempty"`
	ProofStatus   string        `json:"proof_status,omitempty"`
	SemanticID    string        `json:"semantic_id,omitempty"`
	Error         string        `json:"error,omitempty"`
}

// LockRequest represents a request to generate/update lexlean.lock
type LockRequest struct {
	ProjectPath string `json:"project_path"`
	JSON        bool   `json:"json,omitempty"`
}

// LockResponse represents the response from a lock operation
type LockResponse struct {
	Success      bool   `json:"success"`
	LockHash     string `json:"lock_hash,omitempty"`
	Dependencies int    `json:"dependencies,omitempty"`
	Error        string `json:"error,omitempty"`
}

// InitRequest represents a request to initialize a new LexLean project
type InitRequest struct {
	ProjectPath string `json:"project_path"`
	Name        string `json:"name"`
	Language    string `json:"language,omitempty"` // "1.0", "1.1", "1.2"
	JSON        bool   `json:"json,omitempty"`
}

// InitResponse represents the response from an init operation
type InitResponse struct {
	Success         bool     `json:"success"`
	ProjectPath     string   `json:"project_path,omitempty"`
	FilesCreated    []string `json:"files_created,omitempty"`
	DefaultLanguage string   `json:"default_language,omitempty"`
	Error           string   `json:"error,omitempty"`
}

// DiagnosticExplanation represents the explanation for a diagnostic code
type DiagnosticExplanation struct {
	Code        string   `json:"code"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Repairs     []string `json:"repairs,omitempty"`
	Examples    []string `json:"examples,omitempty"`
}

// BinaryInfo represents information about the lexlean binary
type BinaryInfo struct {
	Path         string     `json:"path"`
	Version      string     `json:"version"`
	Language     string     `json:"language"`
	Semantics    string     `json:"semantics"`
	Lean         string     `json:"lean"`
	Variant      string     `json:"variant,omitempty"`
	Checksum     string     `json:"checksum,omitempty"`
	Downloaded   bool       `json:"downloaded"`
	DownloadedAt *time.Time `json:"downloaded_at,omitempty"`
}

// ClientConfig holds configuration for the LexLean client
type ClientConfig struct {
	BinaryPath    string        `json:"binary_path,omitempty"`
	AutoDownload  bool          `json:"auto_download"`
	Version       string        `json:"version,omitempty"`
	DefaultLang   string        `json:"default_language,omitempty"`
	Timeout       time.Duration `json:"timeout,omitempty"`
	MaxConcurrent int           `json:"max_concurrent,omitempty"`
	Sandbox       bool          `json:"sandbox,omitempty"`
	CacheDir      string        `json:"cache_dir,omitempty"`
	WorkDir       string        `json:"work_dir,omitempty"`
}

// ExecutionResult represents the result of a command execution
type ExecutionResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Duration time.Duration
}

// UnmarshalJSON implements custom JSON unmarshaling for VersionInfo
func (v *VersionInfo) UnmarshalJSON(data []byte) error {
	// Handle the text format: "lexlean 0.4.4\nlanguage 1.2\ncompiler-semantics blake3:...\nlean-toolchain leanprover/lean4:v4.32.2"
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		return v.parseText(text)
	}
	// Handle object format
	type alias VersionInfo
	return json.Unmarshal(data, (*alias)(v))
}

func (v *VersionInfo) parseText(text string) error {
	lines := splitLines(text)
	for _, line := range lines {
		parts := splitN(line, ' ', 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		value := parts[1]
		switch key {
		case "lexlean":
			v.Version = value
		case "language":
			v.Language = value
		case "compiler-semantics":
			v.CompilerSemantics = value
		case "lean-toolchain":
			v.LeanToolchain = value
		case "variant":
			v.Variant = value
		}
	}
	return nil
}

func splitLines(s string) []string {
	var lines []string
	var current string
	for _, r := range s {
		if r == '\n' || r == '\r' {
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func splitN(s string, sep rune, n int) []string {
	var parts []string
	var current string
	count := 0
	for _, r := range s {
		if r == sep && count < n-1 {
			parts = append(parts, current)
			current = ""
			count++
		} else {
			current += string(r)
		}
	}
	parts = append(parts, current)
	return parts
}
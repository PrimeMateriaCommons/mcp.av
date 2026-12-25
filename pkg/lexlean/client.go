package lexlean

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// DefaultConfig returns a default client configuration
func DefaultConfig() ClientConfig {
	return ClientConfig{
		AutoDownload:  true,
		Version:       "0.4.4",
		DefaultLang:   "1.2",
		Timeout:       5 * time.Minute,
		MaxConcurrent: 4,
		Sandbox:       true,
		CacheDir:      defaultCacheDir(),
	}
}

func defaultCacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".cache/av-mcp/lexlean"
	}
	return filepath.Join(home, ".cache", "av-mcp", "lexlean")
}

// Client is the main LexLean client
type Client struct {
	config     ClientConfig
	binaryPath string
	binaryInfo *BinaryInfo
	mu         sync.RWMutex
	sem        chan struct{}
	logger     *slog.Logger
}

// NewClient creates a new LexLean client
func NewClient(config ClientConfig, logger *slog.Logger) (*Client, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// Apply defaults
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Minute
	}
	if config.MaxConcurrent == 0 {
		config.MaxConcurrent = 4
	}
	if config.CacheDir == "" {
		config.CacheDir = defaultCacheDir()
	}
	if config.DefaultLang == "" {
		config.DefaultLang = "1.2"
	}

	client := &Client{
		config: config,
		sem:    make(chan struct{}, config.MaxConcurrent),
		logger: logger.With("component", "lexlean-client"),
	}

	// Resolve binary path
	if err := client.resolveBinary(); err != nil {
		if !config.AutoDownload {
			return nil, err
		}
		client.logger.Info("binary not found, attempting download", "error", err)
		if dlErr := client.downloadBinary(); dlErr != nil {
			return nil, fmt.Errorf("failed to download binary: %w", dlErr)
		}
	}

	// Verify binary
	if err := client.verifyBinary(); err != nil {
		return nil, fmt.Errorf("binary verification failed: %w", err)
	}

	client.logger.Info("lexlean client initialized",
		"version", client.binaryInfo.Version,
		"language", client.binaryInfo.Language,
		"semantics", shortHash(client.binaryInfo.Semantics),
		"path", client.binaryPath)

	return client, nil
}

// shortHash returns a shortened version of a hash for logging
func shortHash(hash string) string {
	if len(hash) <= 16 {
		return hash
	}
	return hash[:16] + "..."
}

// resolveBinary finds the lexlean binary
func (c *Client) resolveBinary() error {
	// 1. Check explicit path
	if c.config.BinaryPath != "" {
		if c.isValidBinary(c.config.BinaryPath) {
			c.binaryPath = c.config.BinaryPath
			return nil
		}
		return NewError(ErrBinaryInvalid, "specified binary path is not valid", nil).
			WithContext("path", c.config.BinaryPath)
	}

	// 2. Check PATH
	if path, err := exec.LookPath("lexlean"); err == nil {
		if c.isValidBinary(path) {
			c.binaryPath = path
			return nil
		}
	}

	// 3. Check cache directory
	cachedPath := filepath.Join(c.config.CacheDir, "bin", "lexlean")
	if runtime.GOOS == "windows" {
		cachedPath += ".exe"
	}
	if c.isValidBinary(cachedPath) {
		c.binaryPath = cachedPath
		return nil
	}

	return NewError(ErrBinaryNotFound, "lexlean binary not found", nil).
		WithContext("searched_paths", fmt.Sprintf("%s, PATH, %s", c.config.BinaryPath, cachedPath))
}

// isValidBinary checks if a path is a valid lexlean binary
func (c *Client) isValidBinary(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if info.IsDir() {
		return false
	}
	// Check executable bit on Unix
	if runtime.GOOS != "windows" {
		if info.Mode()&0111 == 0 {
			return false
		}
	}
	return true
}

// verifyBinary runs `lexlean --version` to verify the binary works
func (c *Client) verifyBinary() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.binaryPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return NewError(ErrBinaryInvalid, "binary verification failed", err).
			WithContext("output", string(output))
	}

	var version VersionInfo
	if err := version.UnmarshalJSON(output); err != nil {
		// Try parsing as text
		if parseErr := version.parseText(string(output)); parseErr != nil {
			return NewError(ErrParseFailed, "failed to parse version output", parseErr).
				WithContext("output", string(output))
		}
	}

	c.binaryInfo = &BinaryInfo{
		Path:      c.binaryPath,
		Version:   version.Version,
		Language:  version.Language,
		Semantics: version.CompilerSemantics,
		Lean:      version.LeanToolchain,
		Variant:   version.Variant,
	}

	// Verify version compatibility
	if c.config.Version != "" && version.Version != c.config.Version {
		c.logger.Warn("version mismatch",
			"expected", c.config.Version,
			"actual", version.Version)
	}

	// Calculate checksum
	checksum, err := c.calculateChecksum()
	if err == nil {
		c.binaryInfo.Checksum = checksum
	}

	return nil
}

// calculateChecksum calculates SHA256 of the binary
func (c *Client) calculateChecksum() (string, error) {
	file, err := os.Open(c.binaryPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// downloadBinary downloads the lexlean binary from GitHub Releases
func (c *Client) downloadBinary() error {
	// This is a placeholder - in production, download from GitHub Releases
	// For now, we'll try to build from source if in the archi-vectors repo
	return c.buildFromSource()
}

// buildFromSource attempts to build lexlean from the local source
func (c *Client) buildFromSource() error {
	// Look for lexlean source in known locations
	sourcePaths := []string{
		"/run/media/multiplic/AGI/archi-vectors/assets/lexlean/lexlean-main",
		"/run/media/multiplic/AGI/archi-vectors/assets/prime-project-management/vendor/lexlean",
		"/run/media/multiplic/AGI/archi-vectors/assets/phase-mirror/packages/vendor/lexlean",
	}

	var sourceDir string
	for _, p := range sourcePaths {
		if _, err := os.Stat(filepath.Join(p, "crates", "lexlean", "Cargo.toml")); err == nil {
			sourceDir = p
			break
		}
	}

	if sourceDir == "" {
		return NewError(ErrBinaryNotFound, "lexlean source not found in known locations", nil)
	}

	c.logger.Info("building lexlean from source", "source", sourceDir)

	// Build with cargo
	cmd := exec.Command("cargo", "install", "--path", "crates/lexlean", "--locked", "--force")
	cmd.Dir = sourceDir
	cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(c.config.CacheDir, "build"))

	output, err := cmd.CombinedOutput()
	if err != nil {
		return NewError(ErrExecutionFailed, "failed to build lexlean from source", err).
			WithContext("output", string(output))
	}

	// Find the installed binary
	binPath := filepath.Join(os.Getenv("HOME"), ".cargo", "bin", "lexlean")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	if !c.isValidBinary(binPath) {
		return NewError(ErrBinaryNotFound, "built binary not found at expected location", nil).
			WithContext("expected", binPath)
	}

	c.binaryPath = binPath
	return c.verifyBinary()
}

// execute runs a lexlean command with the given arguments
func (c *Client) execute(ctx context.Context, args ...string) (ExecutionResult, error) {
	c.mu.RLock()
	binary := c.binaryPath
	c.mu.RUnlock()

	if binary == "" {
		return ExecutionResult{}, NewError(ErrBinaryNotFound, "no binary available", nil)
	}

	// Acquire semaphore
	select {
	case c.sem <- struct{}{}:
		defer func() { <-c.sem }()
	case <-ctx.Done():
		return ExecutionResult{}, ctx.Err()
	}

	// Apply timeout
	if c.config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.config.Timeout)
		defer cancel()
	}

	c.logger.Debug("executing lexlean", "args", args)

	start := time.Now()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = c.config.WorkDir

	// Capture stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ExecutionResult{}, NewError(ErrExecutionFailed, "failed to create stdout pipe", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return ExecutionResult{}, NewError(ErrExecutionFailed, "failed to create stderr pipe", err)
	}

	if err := cmd.Start(); err != nil {
		return ExecutionResult{}, NewError(ErrExecutionFailed, "failed to start command", err).
			WithContext("args", strings.Join(args, " "))
	}

	stdoutBytes, _ := io.ReadAll(stdout)
	stderrBytes, _ := io.ReadAll(stderr)

	if err := cmd.Wait(); err != nil {
		duration := time.Since(start)
		return ExecutionResult{
			ExitCode: cmd.ProcessState.ExitCode(),
			Stdout:   string(stdoutBytes),
			Stderr:   string(stderrBytes),
			Duration: duration,
		}, FromExecError(err, strings.Join(append([]string{binary}, args...), " "))
	}

	duration := time.Since(start)
	return ExecutionResult{
		ExitCode: 0,
		Stdout:   string(stdoutBytes),
		Stderr:   string(stderrBytes),
		Duration: duration,
	}, nil
}

// executeJSON runs a command expecting JSON output
func (c *Client) executeJSON(ctx context.Context, result interface{}, args ...string) error {
	res, err := c.execute(ctx, args...)
	if err != nil {
		return err
	}

	// Try to parse JSON from stdout
	if err := json.Unmarshal([]byte(res.Stdout), result); err != nil {
		// If stdout is empty, check stderr
		if res.Stdout == "" && res.Stderr != "" {
			return NewError(ErrParseFailed, "command produced no stdout output", err).
				WithContext("stderr", res.Stderr)
		}
		return NewError(ErrParseFailed, "failed to parse JSON output", err).
			WithContext("stdout", res.Stdout).
			WithContext("stderr", res.Stderr)
	}
	return nil
}

// Version returns the version information
func (c *Client) Version(ctx context.Context) (*VersionInfo, error) {
	c.mu.RLock()
	info := c.binaryInfo
	c.mu.RUnlock()

	if info != nil {
		return &VersionInfo{
			Version:           info.Version,
			Language:          info.Language,
			CompilerSemantics: info.Semantics,
			LeanToolchain:     info.Lean,
			Variant:           info.Variant,
		}, nil
	}

	// Fallback to executing --version
	res, err := c.execute(ctx, "--version")
	if err != nil {
		return nil, err
	}

	var version VersionInfo
	if err := version.parseText(res.Stdout); err != nil {
		return nil, NewError(ErrParseFailed, "failed to parse version output", err).
			WithContext("output", res.Stdout)
	}
	return &version, nil
}

// Check type-checks a LexLean project
func (c *Client) Check(ctx context.Context, req CheckRequest) (*CheckResponse, error) {
	if req.ProjectPath == "" {
		return nil, NewError(ErrInvalidRequest, "project_path is required", nil)
	}

	args := []string{"check", "--project", req.ProjectPath}
	if req.JSON {
		args = append(args, "--diagnostic-format", "json")
	}
	// Add targets as positional arguments
	for _, target := range req.Targets {
		args = append(args, target)
	}

	var resp CheckResponse
	if err := c.executeJSON(ctx, &resp, args...); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Build builds a LexLean project
func (c *Client) Build(ctx context.Context, req BuildRequest) (*BuildResponse, error) {
	if req.ProjectPath == "" {
		return nil, NewError(ErrInvalidRequest, "project_path is required", nil)
	}

	args := []string{"build", "--project", req.ProjectPath}
	if req.JSON {
		args = append(args, "--diagnostic-format", "json")
	}
	for _, target := range req.Targets {
		args = append(args, target)
	}

	var resp BuildResponse
	if err := c.executeJSON(ctx, &resp, args...); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Verify verifies a LexLean project
func (c *Client) Verify(ctx context.Context, req VerifyRequest) (*VerifyResponse, error) {
	if req.ProjectPath == "" && req.HoloPath == "" {
		return nil, NewError(ErrInvalidRequest, "project_path or holo_path is required", nil)
	}

	args := []string{"verify"}
	if req.ProjectPath != "" {
		args = append(args, "--project", req.ProjectPath)
	}
	if req.JSON {
		args = append(args, "--diagnostic-format", "json")
	}

	var resp VerifyResponse
	if err := c.executeJSON(ctx, &resp, args...); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Lock generates or updates lexlean.lock
func (c *Client) Lock(ctx context.Context, req LockRequest) (*LockResponse, error) {
	if req.ProjectPath == "" {
		return nil, NewError(ErrInvalidRequest, "project_path is required", nil)
	}

	args := []string{"lock", "--project", req.ProjectPath}
	if req.JSON {
		args = append(args, "--diagnostic-format", "json")
	}

	var resp LockResponse
	if err := c.executeJSON(ctx, &resp, args...); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Init initializes a new LexLean project
func (c *Client) Init(ctx context.Context, req InitRequest) (*InitResponse, error) {
	if req.ProjectPath == "" {
		return nil, NewError(ErrInvalidRequest, "project_path is required", nil)
	}
	if req.Name == "" {
		return nil, NewError(ErrInvalidRequest, "name is required", nil)
	}

	modulePrefix := req.Name
	if req.Language != "" {
		// For 1.1 and 1.2, we need a module prefix
		modulePrefix = req.Name
	}

	args := []string{"init", "--project", req.ProjectPath, "--name", req.Name, "--module-prefix", modulePrefix}
	if req.Language != "" {
		args = append(args, "--language", req.Language)
	} else if c.config.DefaultLang != "" {
		args = append(args, "--language", c.config.DefaultLang)
	}
	if req.JSON {
		args = append(args, "--diagnostic-format", "json")
	}

	var resp InitResponse
	if err := c.executeJSON(ctx, &resp, args...); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Diagnostic explains a diagnostic code
func (c *Client) Diagnostic(ctx context.Context, code string) (*DiagnosticExplanation, error) {
	if code == "" {
		return nil, NewError(ErrInvalidRequest, "code is required", nil)
	}

	args := []string{"explain", code}
	args = append(args, "--diagnostic-format", "json")

	res, err := c.execute(ctx, args...)
	if err != nil {
		return nil, err
	}

	var explanation DiagnosticExplanation
	if err := json.Unmarshal([]byte(res.Stdout), &explanation); err != nil {
		// If JSON parsing fails, create a basic explanation from text output
		explanation = DiagnosticExplanation{
			Code:        code,
			Title:       "Diagnostic " + code,
			Description: res.Stdout,
		}
	}
	return &explanation, nil
}

// BinaryInfo returns information about the binary
func (c *Client) BinaryInfo() *BinaryInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.binaryInfo == nil {
		return nil
	}
	// Return a copy
	info := *c.binaryInfo
	return &info
}

// SetWorkDir sets the working directory for commands
func (c *Client) SetWorkDir(dir string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.config.WorkDir = dir
}

// Close cleans up resources
func (c *Client) Close() error {
	// Nothing to clean up for now
	return nil
}
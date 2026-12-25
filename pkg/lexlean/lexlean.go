package lexlean

import (
	"log/slog"
	"time"
)

// Option is a functional option for configuring the client
type Option func(*ClientConfig)

// WithBinaryPath sets the explicit path to the lexlean binary
func WithBinaryPath(path string) Option {
	return func(c *ClientConfig) {
		c.BinaryPath = path
	}
}

// WithAutoDownload enables/disables automatic binary download
func WithAutoDownload(enabled bool) Option {
	return func(c *ClientConfig) {
		c.AutoDownload = enabled
	}
}

// WithVersion sets the expected lexlean version
func WithVersion(version string) Option {
	return func(c *ClientConfig) {
		c.Version = version
	}
}

// WithDefaultLanguage sets the default language version
func WithDefaultLanguage(lang string) Option {
	return func(c *ClientConfig) {
		c.DefaultLang = lang
	}
}

// WithTimeout sets the command timeout
func WithTimeout(timeout time.Duration) Option {
	return func(c *ClientConfig) {
		c.Timeout = timeout
	}
}

// WithMaxConcurrent sets the maximum concurrent operations
func WithMaxConcurrent(n int) Option {
	return func(c *ClientConfig) {
		c.MaxConcurrent = n
	}
}

// WithSandbox enables/disables sandboxing
func WithSandbox(enabled bool) Option {
	return func(c *ClientConfig) {
		c.Sandbox = enabled
	}
}

// WithCacheDir sets the cache directory
func WithCacheDir(dir string) Option {
	return func(c *ClientConfig) {
		c.CacheDir = dir
	}
}

// WithWorkDir sets the working directory
func WithWorkDir(dir string) Option {
	return func(c *ClientConfig) {
		c.WorkDir = dir
	}
}

// WithLogger sets the logger
func WithLogger(logger *slog.Logger) Option {
	return func(c *ClientConfig) {
		// Logger is handled separately in NewClient
		_ = logger
	}
}

// New creates a new LexLean client with the given options
func New(opts ...Option) (*Client, error) {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(&config)
	}
	return NewClient(config, nil)
}

// NewWithLogger creates a new LexLean client with a custom logger
func NewWithLogger(logger *slog.Logger, opts ...Option) (*Client, error) {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(&config)
	}
	return NewClient(config, logger)
}
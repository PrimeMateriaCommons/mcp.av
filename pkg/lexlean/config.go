package lexlean

import (
	"encoding/json"
	"log/slog"
	"os"
	"time"
)

// ConfigManager manages client configuration with validation
type ConfigManager struct {
	config ClientConfig
	logger *slog.Logger
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(config ClientConfig, logger *slog.Logger) *ConfigManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &ConfigManager{
		config: config,
		logger: logger.With("component", "lexlean-config"),
	}
}

// GetConfig returns the current configuration
func (cm *ConfigManager) GetConfig() ClientConfig {
	return cm.config
}

// Validate validates the configuration
func (cm *ConfigManager) Validate() error {
	if cm.config.Timeout <= 0 {
		return NewError(ErrInvalidRequest, "timeout must be positive", nil)
	}
	if cm.config.MaxConcurrent <= 0 {
		return NewError(ErrInvalidRequest, "max_concurrent must be positive", nil)
	}
	if cm.config.DefaultLang != "" {
		valid := false
		for _, lang := range []string{"1.0", "1.1", "1.2"} {
			if cm.config.DefaultLang == lang {
				valid = true
				break
			}
		}
		if !valid {
			return NewError(ErrInvalidRequest, "invalid default language", nil).
				WithContext("language", cm.config.DefaultLang).
				WithContext("valid", "1.0, 1.1, 1.2")
		}
	}
	return nil
}

// UpdateConfig updates the configuration with validation
func (cm *ConfigManager) UpdateConfig(updates ClientConfig) error {
	// Merge updates
	if updates.BinaryPath != "" {
		cm.config.BinaryPath = updates.BinaryPath
	}
	if updates.Version != "" {
		cm.config.Version = updates.Version
	}
	if updates.DefaultLang != "" {
		cm.config.DefaultLang = updates.DefaultLang
	}
	if updates.Timeout > 0 {
		cm.config.Timeout = updates.Timeout
	}
	if updates.MaxConcurrent > 0 {
		cm.config.MaxConcurrent = updates.MaxConcurrent
	}
	cm.config.Sandbox = updates.Sandbox
	if updates.CacheDir != "" {
		cm.config.CacheDir = updates.CacheDir
	}
	if updates.WorkDir != "" {
		cm.config.WorkDir = updates.WorkDir
	}

	return cm.Validate()
}

// LoadFromEnv loads configuration from environment variables
func (cm *ConfigManager) LoadFromEnv() {
	if path := os.Getenv("LEXLEAN_BINARY_PATH"); path != "" {
		cm.config.BinaryPath = path
	}
	if ver := os.Getenv("LEXLEAN_VERSION"); ver != "" {
		cm.config.Version = ver
	}
	if lang := os.Getenv("LEXLEAN_DEFAULT_LANGUAGE"); lang != "" {
		cm.config.DefaultLang = lang
	}
	if timeout := os.Getenv("LEXLEAN_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cm.config.Timeout = d
		}
	}
	if sandbox := os.Getenv("LEXLEAN_SANDBOX"); sandbox != "" {
		cm.config.Sandbox = sandbox == "true" || sandbox == "1"
	}
	if cacheDir := os.Getenv("LEXLEAN_CACHE_DIR"); cacheDir != "" {
		cm.config.CacheDir = cacheDir
	}
}

// LoadFromFile loads configuration from a JSON file
func (cm *ConfigManager) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return NewError(ErrInvalidRequest, "failed to read config file", err).
			WithContext("path", path)
	}

	var updates ClientConfig
	if err := json.Unmarshal(data, &updates); err != nil {
		return NewError(ErrParseFailed, "failed to parse config file", err).
			WithContext("path", path)
	}

	return cm.UpdateConfig(updates)
}

// SaveToFile saves configuration to a JSON file
func (cm *ConfigManager) SaveToFile(path string) error {
	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return NewError(ErrParseFailed, "failed to marshal config", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return NewError(ErrInvalidRequest, "failed to write config file", err).
			WithContext("path", path)
	}
	return nil
}
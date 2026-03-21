package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	// DefaultConfigPath is the default path for the configuration file.
	DefaultConfigPath = ".gobots/config.yaml"

	// DefaultProviderName is the name of the default provider if none specified.
	DefaultProviderName = "desktop"
)

var globalConfig *Config

// Load reads and parses the configuration from the config file.
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)

	// Set up YAML as the config format
	viper.SetConfigType("yaml")

	// Try to read the config file
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	globalConfig = &cfg
	return &cfg, nil
}

// LoadDefault attempts to load configuration from the default path.
func LoadDefault() (*Config, error) {
	absPath := DefaultConfigPath

	// If relative path, try to resolve it relative to current directory or home
	if !filepath.IsAbs(absPath) {
		// Try in current directory first
		currentDir, err := os.Getwd()
		if err == nil {
			candidate := filepath.Join(currentDir, absPath)
			if _, err := os.Stat(candidate); err == nil {
				absPath = candidate
			} else {
				// Try home directory/.gobots/
				home, _ := os.UserHomeDir()
				if home != "" {
					candidate = filepath.Join(home, ".gobots", "config.yaml")
					if _, err := os.Stat(candidate); err == nil {
						absPath = candidate
					}
				}
			}
		}
	}

	return Load(absPath)
}

// MustLoad loads the configuration or panics on failure.
func MustLoad(configPath string) *Config {
	cfg, err := Load(configPath)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}

// GetGlobal returns the globally loaded configuration.
func GetGlobal() *Config {
	return globalConfig
}

// Reload reloads the configuration from file.
func Reload(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	globalConfig = &cfg
	return &cfg, nil
}

// GetProvider returns a provider configuration by name.
func (c *Config) GetProvider(name string) *ProviderConfig {
	if c == nil || c.Providers == nil {
		return nil
	}
	return c.Providers.GetProvider(name)
}

// ListProviders returns all available provider names.
func (c *Config) ListProviders() []string {
	if c == nil || c.Providers == nil {
		return nil
	}
	return c.Providers.GetProviderNames()
}

// GetModel returns a model configuration within a provider.
func (c *Config) GetModel(providerName, modelID string) *ModelConfig {
	provider := c.GetProvider(providerName)
	if provider == nil {
		return nil
	}
	return provider.GetModel(modelID)
}

// ListModels returns all available model IDs within a provider.
func (c *Config) ListModels(providerName string) []string {
	provider := c.GetProvider(providerName)
	if provider == nil {
		return nil
	}
	return provider.GetModelIDs()
}

// DefaultProviderName returns the name of the default provider to use.
func (c *Config) DefaultProviderName() string {
	if len(c.Providers) > 0 {
		for name := range c.Providers {
			return name
		}
	}
	return DefaultProviderName
}

// HasProvider checks if a provider exists in the configuration.
func (c *Config) HasProvider(name string) bool {
	if c == nil || c.Providers == nil {
		return false
	}
	return c.Providers.ProviderExists(name)
}

// HasModelInProvider checks if a model exists within a specific provider.
func (c *Config) HasModelInProvider(providerName, modelID string) bool {
	provider := c.GetProvider(providerName)
	if provider == nil {
		return false
	}
	return provider.ModelExists(modelID)
}

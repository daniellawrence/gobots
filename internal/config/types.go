// Package config provides configuration management for gobots using viper.
package config

// Config represents the root configuration structure.
type Config struct {
	Providers Providers `mapstructure:"providers"`
}

// Providers is a map of provider names to their configurations.
type Providers map[string]ProviderConfig

// ProviderConfig represents a single provider's configuration.
type ProviderConfig struct {
	API        string        `mapstructure:"api"`
	BaseURL    string        `mapstructure:"baseUrl"`
	APIKey     string        `mapstructure:"apiKey"`
	AuthHeader bool          `mapstructure:"authHeader"`
	Reasoning  bool          `mapstructure:"reasoning"`
	Models     []ModelConfig `mapstructure:"models"`
}

// ModelConfig represents a model configuration.
type ModelConfig struct {
	ID string `mapstructure:"id"`
}

// GetProvider returns the configuration for a named provider, or nil if not found.
func (p Providers) GetProvider(name string) *ProviderConfig {
	if name == "" {
		// Return first available provider as default
		for _, cfg := range p {
			return &cfg
		}
		return nil
	}
	cfg, ok := p[name]
	if !ok {
		return nil
	}
	return &cfg
}

// GetProviderNames returns a list of all available provider names.
func (p Providers) GetProviderNames() []string {
	names := make([]string, 0, len(p))
	for name := range p {
		names = append(names, name)
	}
	return names
}

// GetModel returns the configuration for a named model within a provider.
func (p *ProviderConfig) GetModel(modelID string) *ModelConfig {
	if modelID == "" && len(p.Models) > 0 {
		return &p.Models[0]
	}
	for i := range p.Models {
		if p.Models[i].ID == modelID {
			return &p.Models[i]
		}
	}
	return nil
}

// GetModelIDs returns a list of all available model IDs within a provider.
func (p *ProviderConfig) GetModelIDs() []string {
	models := make([]string, 0, len(p.Models))
	for _, m := range p.Models {
		models = append(models, m.ID)
	}
	return models
}

// ProviderExists checks if a provider with the given name exists.
func (p Providers) ProviderExists(name string) bool {
	_, ok := p[name]
	return ok
}

// ModelExistsWithinProvider checks if a model exists within a specific provider.
func (p *ProviderConfig) ModelExists(modelID string) bool {
	for _, m := range p.Models {
		if m.ID == modelID {
			return true
		}
	}
	return false
}

package anthropic

import (
	"gobots/internal/providers/provider"
)

// AnthropicFactory creates Anthropic provider instances.
type AnthropicFactory struct{}

// Create creates a new Anthropic client from configuration.
func (f *AnthropicFactory) Create(cfg provider.ProviderConfig) (provider.Provider, error) {
	if cfg.BaseURL == "" {
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "base URL is required"}
	}

	client := New(
		cfg.BaseURL,
		cfg.APIKey,
		cfg.ModelID,
	)

	// Validate configuration
	if err := client.Validate(); err != nil {
		return nil, err
	}

	return client, nil
}

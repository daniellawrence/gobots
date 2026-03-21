package openai

import (
	"gobots/internal/providers/provider"
)

// OpenAIFactory creates OpenAI-compatible provider instances.
type OpenAIFactory struct{}

// Create creates a new OpenAI-compatible client from configuration.
func (f *OpenAIFactory) Create(cfg provider.ProviderConfig) (provider.Provider, error) {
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

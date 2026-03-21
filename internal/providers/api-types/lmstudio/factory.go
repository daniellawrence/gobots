package lmstudio

import (
	"gobots/internal/providers/provider"
)

// LMStudioFactory creates LMStudio provider instances.
type LMStudioFactory struct{}

// Create creates a new LMStudio client from configuration.
func (f *LMStudioFactory) Create(cfg provider.ProviderConfig) (provider.Provider, error) {
	if cfg.BaseURL == "" {
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "base URL is required"}
	}

	client := NewWithAuth(
		cfg.BaseURL,
		cfg.APIKey,
		cfg.ModelID,
		cfg.AuthHeader,
	)

	// Validate configuration
	if err := client.Validate(); err != nil {
		return nil, err
	}

	return client, nil
}

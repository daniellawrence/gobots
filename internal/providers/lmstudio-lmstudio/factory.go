// Package lmstudio_lmstudio implements an LMStudio provider using LMStudio's native API.
package lmstudio_lmstudio

import (
	"gobots/internal/providers/provider"
)

// Factory creates LMStudio provider instances with native API support.
type Factory struct{}

// Create creates a new LMStudio provider instance from configuration.
func (f *Factory) Create(cfg provider.ProviderConfig) (provider.Provider, error) {
	return New(
		cfg.BaseURL,
		cfg.APIKey,
		cfg.ModelID,
	)
}

// Package lmstudio_openai implements an LMStudio provider using OpenAI-compatible API.
package lmstudio_openai

import (
	"gobots/internal/providers/provider"
)

// Factory creates LMStudio provider instances with OpenAI-compatible API support.
type Factory struct{}

// Create creates a new LMStudio provider instance from configuration.
func (f *Factory) Create(cfg provider.ProviderConfig) (provider.Provider, error) {
	return New(
		cfg.BaseURL,
		cfg.APIKey,
		cfg.ModelID,
	)
}

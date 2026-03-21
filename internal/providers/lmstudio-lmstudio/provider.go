// Package lmstudio_lmstudio implements an LMStudio provider using LMStudio's native API.
package lmstudio_lmstudio

import (
	"context"

	"gobots/internal/providers/api-types/lmstudio"
	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// Provider is the LMStudio provider implementation using LMStudio's native API.
type Provider struct {
	client *lmstudio.Client
}

// New creates a new LMStudio provider with native API support.
func New(baseURL, apiKey, modelID string) (*Provider, error) {
	client := lmstudio.NewWithAuth(baseURL, apiKey, modelID, true)
	
	if err := client.Validate(); err != nil {
		return nil, err
	}

	return &Provider{client: client}, nil
}

// Name returns the provider's display name.
func (p *Provider) Name() string {
	return "LMStudio"
}

// Type returns the API type classification.
func (p *Provider) Type() string {
	return "lmstudio"
}

// Chat sends a chat request and returns the response.
func (p *Provider) Chat(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error) {
	return p.client.Chat(ctx, req)
}

// Validate checks if configuration is complete and valid.
func (p *Provider) Validate() error {
	return p.client.Validate()
}

// ModelList lists available models from LMStudio.
func (p *Provider) ModelList(ctx context.Context) ([]provider.ModelInfo, error) {
	// LMStudio doesn't have a model listing API in its native mode
	// Return empty list to indicate no models available
	return []provider.ModelInfo{}, nil
}

// Package lmstudio_openai implements an LMStudio provider using OpenAI-compatible API.
package lmstudio_openai

import (
	"context"

	"gobots/internal/providers/api-types/openai"
	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// Provider is the LMStudio provider implementation using OpenAI-compatible API.
type Provider struct {
	client *openai.Client
}

// New creates a new LMStudio provider with OpenAI-compatible API support.
func New(baseURL, apiKey, modelID string) (*Provider, error) {
	client := openai.New(baseURL, apiKey, modelID)
	
	if err := client.Validate(); err != nil {
		return nil, err
	}

	return &Provider{client: client}, nil
}

// Name returns the provider's display name.
func (p *Provider) Name() string {
	return "LMStudio (OpenAI Compatible)"
}

// Type returns the API type classification.
func (p *Provider) Type() string {
	return "openai"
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
	// LMStudio OpenAI-compatible API doesn't have a standard model listing endpoint
	return []provider.ModelInfo{}, nil
}

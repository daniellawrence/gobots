// Package provider defines the core interfaces for AI providers.
package provider

import (
	"context"

	"gobots/internal/providers/types"
)

// Provider represents an AI service provider interface.
type Provider interface {
	// Name returns the provider's display name
	Name() string
	
	// Type returns the API type classification (e.g., "openai", "anthropic", "lmstudio")
	Type() string
	
	// Chat sends a chat request and returns the response
	Chat(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error)
	
	// ModelList lists all available models from the remote system
	ModelList(ctx context.Context) ([]ModelInfo, error)
	
	// Validate checks if configuration is complete and valid
	Validate() error
}

// ModelInfo contains information about an available model.
type ModelInfo struct {
	ID          string `json:"id"`           // Unique model identifier
	Name        string `json:"name,omitempty"` // Human-readable name
	Object      string `json:"object"`         // Typically "model"
	Created     int64  `json:"created"`        // Unix timestamp of creation
	OwnedBy     string `json:"owned_by,omitempty"`   // Organization or owner
	Description string `json:"description,omitempty"` // Model description
}

// ProviderFactory creates provider instances from configuration.
type ProviderFactory interface {
	// Create creates a new provider instance from config
	Create(cfg ProviderConfig) (Provider, error)
}

// ProviderConfig contains provider-specific configuration.
type ProviderConfig struct {
	Name       string `json:"name"`        // Display name for the provider
	Type       string `json:"type"`        // API type: "openai", "anthropic", "lmstudio"
	BaseURL    string `json:"baseUrl"`     // API endpoint URL
	APIKey     string `json:"apiKey"`      // Authentication key/token
	AuthHeader bool   `json:"authHeader"`  // Use Bearer token in Authorization header
	ModelID    string `json:"modelId"`     // Default model ID to use
	Timeout    int    `json:"timeout"`     // Request timeout in seconds (default: 30)
}

// FactoryRegistry holds registered provider factories.
type FactoryRegistry struct {
	factories map[string]ProviderFactory
}



// Register adds a provider factory to the registry.
func (r *FactoryRegistry) Register(apiType string, factory ProviderFactory) {
	r.factories[apiType] = factory
}

// Create creates a provider instance from configuration.
func (r *FactoryRegistry) Create(cfg ProviderConfig) (Provider, error) {
	factory, ok := r.factories[cfg.Type]
	if !ok {
		return nil, &Error{
			Code:    ErrUnknownAPIType,
			Message: "unknown API type: " + cfg.Type,
		}
	}
	
	return factory.Create(cfg)
}

// Error represents a provider error.
type Error struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Error codes for provider errors.
type ErrorCode int

const (
	ErrUnknownAPIType ErrorCode = iota
	ErrInvalidConfig
	ErrConnectionFailed
	ErrAuthenticationFailed
	ErrRateLimited
)

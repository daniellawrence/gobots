// Package openai implements an HTTP client for OpenAI-compatible APIs.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// Client is an HTTP client for OpenAI-compatible Chat Completions API.
type Client struct {
	BaseURL    string
	APIKey     string
	AuthHeader bool
	Model      string
	HTTPClient *http.Client
}

// New creates a new OpenAI-compatible client with default timeout settings.
func New(baseURL, apiKey, modelID string) *Client {
	return &Client{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		AuthHeader: true,
		Model:      modelID,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name.
func (c *Client) Name() string {
	return "OpenAI Compatible"
}

// Type returns the API type classification.
func (c *Client) Type() string {
	return "openai"
}

// Chat sends a chat request and returns the response.
// Follows LMStudio REST spec: POST /v1/chat/completions
func (c *Client) Chat(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error) {
	if req == nil {
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "chat request cannot be nil"}
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "failed to create HTTP request"}
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.AuthHeader && c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "connection failed"}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var chatResp types.ChatResponse
		if err := json.Unmarshal(respBody, &chatResp); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}

		if len(chatResp.Choices) == 0 {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "API returned empty choices array"}
		}

		return &chatResp, nil

	case http.StatusUnauthorized:
		return nil, &provider.Error{Code: provider.ErrAuthenticationFailed, Message: "authentication failed - invalid API key"}

	case http.StatusTooManyRequests:
		return nil, &provider.Error{Code: provider.ErrRateLimited, Message: "rate limited by API"}

	default:
		var apiErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Error != "" {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API error (%d): %s", resp.StatusCode, apiErr.Error)}
		}
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API returned status %d", resp.StatusCode)}
	}
}

// ModelList lists all available models from the remote system.
func (c *Client) ModelList(ctx context.Context) ([]provider.ModelInfo, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/v1/models", nil)
	if err != nil {
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "failed to create HTTP request"}
	}

	if c.AuthHeader && c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "failed to list models"}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Error != "" {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API error (%d): %s", resp.StatusCode, apiErr.Error)}
		}
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "failed to list models"}
	}

	var modelsResp struct {
		Object string           `json:"object"`
		Data   []ModelListItem  `json:"data"`
	}

	if err := json.Unmarshal(respBody, &modelsResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal models response: %w", err)
	}

	models := make([]provider.ModelInfo, len(modelsResp.Data))
	for i, item := range modelsResp.Data {
		models[i] = provider.ModelInfo{
			ID:      item.ID,
			Name:    item.Name,
			Object:  item.Object,
			Created: item.Created,
			OwnedBy: item.OwnedBy,
		}
	}

	return models, nil
}

// Validate checks if configuration is complete and valid.
func (c *Client) Validate() error {
	if c.BaseURL == "" {
		return &provider.Error{Code: provider.ErrInvalidConfig, Message: "base URL is required"}
	}
	if c.HTTPClient == nil {
		return &provider.Error{Code: provider.ErrInvalidConfig, Message: "HTTP client is required"}
	}
	return nil
}

// ModelListItem represents a single model in the list response.
type ModelListItem struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

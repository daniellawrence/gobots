// Package lmstudio implements an HTTP client for LMStudio's native API.
package lmstudio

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

const (
	// DefaultEndpoint is the default LMStudio Chat Completions API endpoint.
	DefaultEndpoint = "http://localhost:1234/v1/chat/completions"
)

// Client is an HTTP client for LMStudio's native Chat Completions API.
type Client struct {
	BaseURL    string
	APIKey     string
	AuthHeader bool
	Model      string
	Reasoning  bool // Enable reasoning mode if supported
	HTTPClient *http.Client
}

// New creates a new LMStudio client with default timeout settings.
func New(baseURL, apiKey, modelID string) *Client {
	return &Client{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		AuthHeader: true,
		Model:      modelID,
		Reasoning:  false,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewWithAuth creates a new LMStudio client with custom authentication header setting.
func NewWithAuth(baseURL, apiKey, modelID string, useAuthHeader bool) *Client {
	return &Client{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		AuthHeader: useAuthHeader,
		Model:      modelID,
		Reasoning:  false,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name.
func (c *Client) Name() string {
	return "LMStudio"
}

// Type returns the API type classification.
func (c *Client) Type() string {
	return "lmstudio"
}

// Chat sends a chat request and returns the response.
func (c *Client) Chat(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error) {
	if req == nil {
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "chat request cannot be nil"}
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Construct endpoint URL - avoid double appending /v1 or /chat/completions if already present.
	endpointURL := c.BaseURL + "/v1/chat/completions"
	if hasPathSuffix(c.BaseURL, "/v1") || hasPathSuffix(c.BaseURL, "/chat/completions") {
		endpointURL = c.BaseURL
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(body))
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
		return nil, &provider.Error{Code: provider.ErrAuthenticationFailed, Message: "authentication failed - invalid API key or missing Bearer token"}

	case http.StatusTooManyRequests:
		return nil, &provider.Error{Code: provider.ErrRateLimited, Message: "rate limited by LMStudio"}

	default:
		var apiErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Error != "" {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("LMStudio API error (%d): %s", resp.StatusCode, apiErr.Error)}
		}
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API returned status %d", resp.StatusCode)}
	}
}

// Validate checks if configuration is complete and valid.
func (c *Client) Validate() error {
	if c.BaseURL == "" {
		return &provider.Error{Code: provider.ErrInvalidConfig, Message: "base URL is required"}
	}
	if !c.AuthHeader && c.APIKey != "" {
		// Warning but not an error - LMStudio requires Bearer token by default
	}
	if c.HTTPClient == nil {
		return &provider.Error{Code: provider.ErrInvalidConfig, Message: "HTTP client is required"}
	}
	return nil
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
		Object string          `json:"object"`
		Data   []ModelListItem `json:"data"`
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

// ModelListItem represents a single model in the list response.
type ModelListItem struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// hasPathSuffix checks if a URL already ends with the given suffix.
func hasPathSuffix(url, suffix string) bool {
	return len(url) >= len(suffix) && url[len(url)-len(suffix):] == suffix
}

package lmstudio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"gobots/internal/config"
)

// Client is an HTTP client for the LMStudio/OpenAI-compatible Chat Completions API.
type Client struct {
	BaseURL    string
	APIKey     string
	AuthHeader bool
	Model      string
	Reasoning  bool
	HTTPClient *http.Client
}

// New creates a new LMStudio client with default timeout settings.
func New(baseURL, apiKey string) *Client {
	return NewWithAuth(baseURL, apiKey, true)
}

// NewWithAuth creates a new LMStudio client with custom authentication header setting.
func NewWithAuth(baseURL, apiKey string, useAuthHeader bool) *Client {
	return &Client{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		AuthHeader: useAuthHeader,
		Model:      "default",
		Reasoning:  false,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewFromProvider creates a client from provider configuration.
func NewFromProvider(providerCfg *config.ProviderConfig) (*Client, error) {
	if providerCfg == nil || providerCfg.BaseURL == "" {
		return nil, errors.New("invalid provider configuration: missing base URL")
	}

	client := &Client{
		BaseURL:    providerCfg.BaseURL,
		APIKey:     providerCfg.APIKey,
		AuthHeader: providerCfg.AuthHeader,
		Model:      getFirstModel(providerCfg.Models),
		Reasoning:  providerCfg.Reasoning,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	return client, nil
}

// NewFromConfig creates a client from the global configuration for a specific provider.
func NewFromConfig(cfg *config.Config, providerName, modelID string) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("no configuration provided")
	}

	provider := cfg.GetProvider(providerName)
	if provider == nil {
		return nil, fmt.Errorf("unknown provider: %s", providerName)
	}

	return NewFromProvider(provider)
}

// SetModel updates the model to use for requests.
func (c *Client) SetModel(modelID string) {
	c.Model = modelID
}

// Chat sends a chat request and returns the response.
func (c *Client) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	if req == nil {
		return nil, errors.New("chat request cannot be nil")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("messages array cannot be empty")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.AuthHeader && c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		var netErr *url.Error
		if errors.As(err, &netErr) {
			return nil, fmt.Errorf("connection failed: %w", err)
		}
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error string `json:"error"`
		}
		if jsonErr := json.Unmarshal(respBody, &apiErr); jsonErr == nil && apiErr.Error != "" {
			return nil, fmt.Errorf("LMStudio API error (%d): %s", resp.StatusCode, apiErr.Error)
		}
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, errors.New("API returned empty choices array")
	}

	return &chatResp, nil
}

// getFirstModel returns the first model ID from a list, or "default" if empty.
func getFirstModel(models []config.ModelConfig) string {
	if len(models) > 0 {
		return models[0].ID
	}
	return "default"
}

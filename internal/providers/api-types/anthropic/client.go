// Package anthropic implements an HTTP client for Anthropic's Messages API.
package anthropic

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

// Client is an HTTP client for Anthropic's Messages API.
type Client struct {
	BaseURL    string
	APIKey     string
	AuthHeader bool
	Model      string
	HTTPClient *http.Client
}

// New creates a new Anthropic client with default timeout settings.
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
	return "Anthropic"
}

// Type returns the API type classification.
func (c *Client) Type() string {
	return "anthropic"
}

// Chat sends a chat request and returns the response.
func (c *Client) Chat(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error) {
	if req == nil {
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "chat request cannot be nil"}
	}

	messages := make([]anthropicMessage, 0, len(req.Messages))
	for _, msg := range req.Messages {
		messages = append(messages, anthropicMessage{
			Role:    convertRole(msg.Role),
			Content: []contentBlock{{Type: "text", Text: msg.Content}},
		})
	}

	requestBody := &anthropicRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, &provider.Error{Code: provider.ErrConnectionFailed, Message: "failed to create HTTP request"}
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	if c.AuthHeader && c.APIKey != "" {
		httpReq.Header.Set("x-api-key", c.APIKey)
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
		var anthropicResp anthropicResponse
		if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
			return nil, fmt.Errorf("failed to unmarshal response: %w", err)
		}

		if len(anthropicResp.Content) == 0 {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "API returned empty content"}
		}

		response := anthropicResp.toProviderResponse()

		if len(response.Choices) == 0 {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: "no choices in response"}
		}

		return &response, nil

	case http.StatusUnauthorized:
		return nil, &provider.Error{Code: provider.ErrAuthenticationFailed, Message: "authentication failed - invalid API key"}

	case http.StatusTooManyRequests:
		return nil, &provider.Error{Code: provider.ErrRateLimited, Message: "rate limited by API"}

	default:
		var apiErr struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		}
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Message != "" {
			return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API error (%d): %s", resp.StatusCode, apiErr.Message)}
		}
		return nil, &provider.Error{Code: provider.ErrInvalidConfig, Message: fmt.Sprintf("API returned status %d", resp.StatusCode)}
	}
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

// Helper types for Anthropic API
type anthropicMessage struct {
	Role    string          `json:"role"`
	Content []contentBlock  `json:"content"`
}

type contentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL *string `json:"image_url,omitempty"`
}

type anthropicRequest struct {
	Model       string           `json:"model"`
	Messages    []anthropicMessage `json:"messages"`
	Temperature float64          `json:"temperature,omitempty"`
	MaxTokens   int              `json:"max_tokens"`
}

type anthropicResponse struct {
	ID            string           `json:"id"`
	Type          string           `json:"type"`
	Model         string           `json:"model"`
	Content       []contentBlock   `json:"content"`
	Role          string           `json:"role,omitempty"`
	StopReason    string           `json:"stop_reason,omitempty"`
	StopSequence  *string          `json:"stop_sequence,omitempty"`
	Usage         anthropicUsage   `json:"usage"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

func (r *anthropicResponse) toProviderResponse() types.ChatResponse {
	content := ""
	for _, block := range r.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	return types.ChatResponse{
		ID:      r.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   r.Model,
		Choices: []types.Choice{{
			Index:        0,
			Message:      types.Message{Role: "assistant", Content: content},
			FinishReason: r.StopReason,
		}},
		Usage: types.Usage{
			PromptTokens:     r.Usage.InputTokens,
			CompletionTokens: r.Usage.OutputTokens,
			TotalTokens:      r.Usage.InputTokens + r.Usage.OutputTokens,
		},
	}
}

func convertRole(role string) string {
	switch role {
	case "user":
		return "user"
	case "assistant", "system":
		return "assistant"
	default:
		return "user"
	}
}

// ModelList lists available models from Anthropic.
func (c *Client) ModelList(ctx context.Context) ([]provider.ModelInfo, error) {
	// Anthropic doesn't expose a model listing API
	return []provider.ModelInfo{}, nil
}

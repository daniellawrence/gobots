package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// API message types matching the endpoint format
type APIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type APIRequest struct {
	MaxTokens int          `json:"max_tokens"`
	Messages  []APIMessage `json:"messages"`
	Model     string       `json:"model,omitempty"`
}

// ResponseContent represents a content block in the response
type ResponseContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// APIResponse is the structure returned by the endpoint
type APIResponse struct {
	ID         string          `json:"id"`
	Content    []ResponseContent `json:"content"`
	Model      string          `json:"model"`
	Role       string          `json:"role"`
	StopReason string          `json:"stop_reason"`
	Usage      json.RawMessage `json:"usage"`
}

// ResponseMsg is sent when we get a response from the API
type ResponseMsg struct {
	response *APIResponse
	err      error
}

// StartProcessingMsg triggers an API call with conversation history
type StartProcessingMsg struct {
	content  string
	history  []Message
}

// messagesToAPI converts internal Message slice to API message format
func messagesToAPI(messages []Message) []APIMessage {
	result := make([]APIMessage, len(messages))
	for i, msg := range messages {
		result[i] = APIMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}
	return result
}

var (
	apiConfig struct {
		host  string
		model string
		key   string
		loaded bool
	}
)

// loadAPIConfig reads configuration from environment variables.
// This should be called after godotenv.Load() has been executed.
func loadAPIConfig() {
	if apiConfig.loaded {
		return
	}
	
	apiConfig.host = os.Getenv("API_HOST")
	if apiConfig.host == "" {
		apiConfig.host = "http://10.1.1.40:1234"
	}
	
	apiConfig.model = os.Getenv("API_MODEL")
	if apiConfig.model == "" {
		apiConfig.model = "qwen/qwen3.5-35b-a3b"
	}
	
	apiConfig.key = os.Getenv("API_KEY")
	apiConfig.loaded = true
}

// getEndpoint returns the full API endpoint URL
func getEndpoint() string {
	loadAPIConfig()
	return fmt.Sprintf("%s/v1/messages", apiConfig.host)
}

// getApiKey returns the API key for authentication
func getApiKey() string {
	loadAPIConfig()
	return apiConfig.key
}

// sendToAPI makes the HTTP POST request with full conversation history
func sendToAPI(content string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		reqBody := APIRequest{
			MaxTokens: 4096,
			Messages: []APIMessage{{Role: "user", Content: content}},
			Model:    apiConfig.model,
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to marshal request: %w", err)}
		}

		req, err := http.NewRequestWithContext(ctx, "POST", getEndpoint(), bytes.NewBuffer(jsonData))
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to create request: %w", err)}
		}

		req.Header.Set("Content-Type", "application/json")
		apiKey := getApiKey()
		if apiKey != "" {
			req.Header.Set("x-api-key", apiKey)
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("request failed: %w", err)}
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return ResponseMsg{err: fmt.Errorf("server error %d: %s", resp.StatusCode, string(body))}
		}

		var apiResp APIResponse
		err = json.NewDecoder(resp.Body).Decode(&apiResp)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to parse response: %w", err)}
		}

		return ResponseMsg{response: &apiResp}
	}
}

// startProcessing is a command that triggers an API call with history
func startProcessing(content string) tea.Cmd {
	return func() tea.Msg {
		return StartProcessingMsg{content: content, history: nil}
	}
}

// sendToAPIWithHistory makes the HTTP POST request with full conversation context
func sendToAPIWithHistory(content string, history []Message) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		reqBody := APIRequest{
			MaxTokens: 4096,
			Messages: messagesToAPI(history),
			Model:    apiConfig.model,
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to marshal request with history: %w", err)}
		}

		req, err := http.NewRequestWithContext(ctx, "POST", getEndpoint(), bytes.NewBuffer(jsonData))
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to create request with history: %w", err)}
		}

		req.Header.Set("Content-Type", "application/json")
		apiKey := getApiKey()
		if apiKey != "" {
			req.Header.Set("x-api-key", apiKey)
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("request with history failed: %w", err)}
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return ResponseMsg{err: fmt.Errorf("server error %d: %s", resp.StatusCode, string(body))}
		}

		var apiResp APIResponse
		err = json.NewDecoder(resp.Body).Decode(&apiResp)
		if err != nil {
			return ResponseMsg{err: fmt.Errorf("failed to parse response with history: %w", err)}
		}

		return ResponseMsg{response: &apiResp}
	}
}

// TestSendToAPI is exported for testing - makes an HTTP POST request to the API
func TestSendToAPI(content string) (*APIResponse, error) {
	ctx := context.Background()

	reqBody := APIRequest{
		MaxTokens: 4096,
		Messages: []APIMessage{
			{Role: "user", Content: content},
		},
		Model: apiConfig.model,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", getEndpoint(), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	apiKey := getApiKey()
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server error %d: %s", resp.StatusCode, string(body))
	}

	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &apiResp, nil
}

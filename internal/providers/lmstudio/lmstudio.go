// Package lmstudio provides types and helpers for communicating with LMStudio's Chat Completions API.
package lmstudio

// Message represents a chat message in the conversation history.
type Message struct {
	Role    string `json:"role"`    // "system", "user", or "assistant"
	Content string `json:"content"` // The message content
}

// ChatRequest represents a request to the LMStudio Chat Completions endpoint.
type ChatRequest struct {
	Model       string    `json:"model"`                 // Model name (optional, uses default if not specified)
	Messages    []Message `json:"messages"`              // Conversation history
	Temperature float64   `json:"temperature,omitempty"` // Sampling temperature (0-2)
	MaxTokens   int       `json:"max_tokens,omitempty"`  // Maximum tokens to generate
}

// Choice represents one possible completion from the model.
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	Logprobs     *string `json:"logprobs,omitempty"`
	FinishReason string  `json:"finish_reason,omitempty"`
}

// Usage represents token usage statistics.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatResponse represents the response from LMStudio's Chat Completions endpoint.
type ChatResponse struct {
	ID                string   `json:"id"`
	Object            string   `json:"object"`
	Created           int64    `json:"created"`
	Model             string   `json:"model"`
	Choices           []Choice `json:"choices"`
	Usage             Usage    `json:"usage,omitempty"`
	SystemFingerprint *string  `json:"system_fingerprint,omitempty"`
}

// DefaultEndpoint is the default LMStudio Chat Completions API endpoint.
const DefaultEndpoint = "http://localhost:1234/v1/chat/completions"

// BuildRequest constructs a ChatRequest with common defaults for coding assistant use cases.
func BuildRequest(messages []Message, model string) *ChatRequest {
	return &ChatRequest{
		Model:       model,
		Messages:    messages,
		Temperature: 0.7,
	}
}

// Package types defines common types for provider messages and responses.
package types

import "encoding/json"

// ToolFunctionDef contains the function name and arguments.
type ToolFunctionDef struct {
	Name      string            `json:"name"`
	Arguments string            `json:"arguments"` // JSON string of arguments
}

// ToolCall represents a tool/function call request.
type ToolCall struct {
	ID       string        `json:"id"`
	Type     string        `json:"type"` // Always "function" for function calling
	Function ToolFunctionDef `json:"function"`
}

// Message represents a chat message in the conversation history.
type Message struct {
	Role    string   `json:"role"`         // "system", "user", or "assistant"
	Content any      `json:"content"`      // The message content (string or object)
	Reasoning string `json:"reasoning,omitempty"`  // Optional reasoning/thought process
	ToolCalls []ToolCall `json:"tool_calls,omitempty"` // LMStudio includes tool calls in message
}

// UnmarshalJSON provides custom unmarshaling to handle LMStudio's format.
func (m *Message) UnmarshalJSON(data []byte) error {
	type local struct {
		Role             string       `json:"role"`
		Content          any          `json:"content"`
		ReasoningContent string       `json:"reasoning_content,omitempty"`
		ToolCalls        []ToolCall   `json:"tool_calls,omitempty"`
	}
	var aux local
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	m.Role = aux.Role
	m.Content = aux.Content
	m.Reasoning = aux.ReasoningContent
	m.ToolCalls = aux.ToolCalls
	return nil
}

// ChatRequest represents a request to an AI provider's chat endpoint.
type ChatRequest struct {
	Model        string   `json:"model"`         // Model name/ID
	Messages     []Message `json:"messages"`      // Conversation history
	Temperature  float64  `json:"temperature,omitempty"` // Sampling temperature (0-2)
	MaxTokens    int      `json:"max_tokens,omitempty"`  // Maximum tokens to generate
	Tools        []any    `json:"tools,omitempty"`       // Available tools for function calling
	ToolChoice   string   `json:"tool_choice,omitempty"` // Force tool usage: "auto", "required", or "none"
}

// Choice represents one possible completion from the model.
type Choice struct {
	Index        int       `json:"index"`
	Message      Message   `json:"message"`
	Logprobs     *string   `json:"logprobs,omitempty"`
	FinishReason string    `json:"finish_reason,omitempty"`
	ToolCalls    []any     `json:"tool_calls,omitempty"` // OpenAI format tool calls
}

// Usage represents token usage statistics.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatResponse represents a chat completion response from an AI provider.
type ChatResponse struct {
	ID                string   `json:"id"`
	Object            string   `json:"object"`
	Created           int64    `json:"created"`
	Model             string   `json:"model"`
	Choices           []Choice `json:"choices"`
	Usage             Usage    `json:"usage,omitempty"`
	SystemFingerprint *string  `json:"system_fingerprint,omitempty"`
}

// ToolCallResult represents a tool/function call result.
type ToolCallResult struct {
	CallID   string `json:"call_id"`
	Type     string `json:"type"` // Always "function" for function calling
	Function FunctionResult `json:"function"`
}

// FunctionResult contains the name and arguments of a function call.
type FunctionResult struct {
	Name      string            `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

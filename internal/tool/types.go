// Package tool provides simple function calling support.
package tool

import "encoding/json"

// ToolDefinition describes an available tool (OpenAI format).
type ToolDefinition struct {
	Type        string                 `json:"type"`         // Always "function" for function calling
	Function    *ToolFunctionDef       `json:"function"`     // Function details
}

// ToolFunctionDef contains the function name, description and parameters.
type ToolFunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall represents a request to use a tool.
type ToolCall struct {
	ID      string `json:"id"`
	Function ToolFunction `json:"function"`
}

// ToolFunction contains the function name and arguments.
type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string of arguments
}

// ToolResult represents the output of a tool execution.
type ToolResult struct {
	CallID   string `json:"call_id"`
	Content  string `json:"content"`
	Error    bool   `json:"error,omitempty"`
}

// ParseArguments unmarshals the Arguments JSON into obj.
func (tc *ToolCall) ParseArguments(obj interface{}) error {
	return json.Unmarshal([]byte(tc.Function.Arguments), obj)
}

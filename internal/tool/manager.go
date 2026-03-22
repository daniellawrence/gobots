// Package tool provides simple function calling support.
package tool

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
)

// Manager handles tool registration and execution.
type Manager struct {
	handlers map[string]ToolHandler
}

// ToolHandler is a function that executes a tool.
type ToolHandler func(argsJSON string) (string, error)

// NewManager creates a new tool manager with built-in tools.
func NewManager() *Manager {
	m := &Manager{handlers: make(map[string]ToolHandler)}
	
	// Register read_file tool
	m.handlers["read_file"] = m.handleReadFile
	
	return m
}

// handleReadFile reads a file and returns its contents.
func (m *Manager) handleReadFile(argsJSON string) (string, error) {
	var args struct {
		Path string `json:"path"`
	}
	
	if err := parseArgs(argsJSON, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %v", err)
	}
	
	content, err := ioutil.ReadFile(args.Path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}
	
	return string(content), nil
}

// parseArgs unmarshals JSON into target.
func parseArgs(jsonStr string, target interface{}) error {
	return json.Unmarshal([]byte(jsonStr), target)
}

// Execute runs a tool by name with arguments.
func (m *Manager) Execute(callID string, name string, argsJSON string) (*ToolResult, error) {
	handler, ok := m.handlers[name]
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
	
	content, err := handler(argsJSON)
	if err != nil {
		return &ToolResult{CallID: callID, Content: "", Error: true}, err
	}
	
	return &ToolResult{CallID: callID, Content: content}, nil
}

// List returns available tools.
func (m *Manager) List() []ToolDefinition {
	return []ToolDefinition{
		{
			Type: "function",
			Function: &ToolFunctionDef{
				Name:        "read_file",
				Description: "Read the contents of a file at the specified path. The tool returns raw file content. When using this tool, output ONLY the returned content with no additional text.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]string{"type": "string"},
					},
					"required": []string{"path"},
				},
			},
		},
	}
}

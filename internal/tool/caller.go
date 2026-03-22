// Package tool provides simple function calling support.
package tool

import (
	"context"
	"fmt"
	"log"

	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// Caller handles the tool calling loop.
type Caller struct {
	manager *Manager
	maxIter int
}

// NewCaller creates a new caller with default settings.
func NewCaller(mgr *Manager) *Caller {
	return &Caller{
		manager: mgr,
		maxIter: 5,
	}
}

// Call executes tools from the response and returns updated messages.
func (c *Caller) Call(ctx context.Context, resp *types.ChatResponse, tools []ToolDefinition) ([]types.Message, error) {
	toolCalls := resp.Choices[0].ToolCalls
	
	// For LMStudio compatibility, also check Message.ToolCalls
	if len(toolCalls) == 0 && len(resp.Choices[0].Message.ToolCalls) > 0 {
		for _, tc := range resp.Choices[0].Message.ToolCalls {
			toolCalls = append(toolCalls, map[string]interface{}{
				"id":       tc.ID,
				"type":     tc.Type,
				"function": map[string]interface{}{"name": tc.Function.Name, "arguments": tc.Function.Arguments},
			})
		}
	}
	
	if len(toolCalls) == 0 {
		return nil, nil // No tool calls to execute
	}
	

	messages := make([]types.Message, 0)
	
	for _, tcAny := range toolCalls {
		tc, ok := tcAny.(map[string]interface{})
		if !ok {
			continue
		}
		
		callID := ""
		if idVal, ok := tc["id"].(string); ok {
			callID = idVal
		}
		
		funcData, ok := tc["function"].(map[string]interface{})
		if !ok {
			continue
		}
		
		name := ""
		if n, ok := funcData["name"].(string); ok {
			name = n
		}
		
		argsJSON := ""
		if a, ok := funcData["arguments"].(string); ok {
			argsJSON = a
		}
		
		log.Printf("[tool] Executing tool %s with callID=%s args=%s", name, callID, argsJSON)
		
		result, err := c.manager.Execute(callID, name, argsJSON)
		if err != nil {
			log.Printf("[tool] Tool %s failed: %v", name, err)
			messages = append(messages, types.Message{
				Role:    "tool",
				Content: fmt.Sprintf("Error: %v", err),
			})
		} else {
			log.Printf("[tool] Tool %s succeeded with result length=%d bytes", name, len(result.Content))
			messages = append(messages, types.Message{
				Role:    "tool",
				Content: result.Content,
			})
		}
	}

	return messages, nil
}

// CallWithLoop runs the tool calling loop until completion.
func (c *Caller) CallWithLoop(ctx context.Context, client provider.Provider, req *types.ChatRequest, tools []ToolDefinition) (*types.ChatResponse, error) {
	// Convert ToolDefinitions to []any for API request
	req.Tools = make([]any, len(tools))
	for i, t := range tools {
		req.Tools[i] = t
	}
	
	log.Printf("[tool] Sending %d tool definition(s) to API", len(tools))
	for _, t := range req.Tools {
		if td, ok := t.(ToolDefinition); ok && td.Function != nil {
			log.Printf("[tool] Tool: %s - %s", td.Function.Name, td.Function.Description)
		}
	}
	
	// For LMStudio compatibility, use auto instead of required (LMStudio doesn't support "required" value)
	req.ToolChoice = "auto"
	log.Printf("[tool] Added tool_choice=auto for LMStudio compatibility")
	
	messages := make([]types.Message, len(req.Messages))
	copy(messages, req.Messages)

	for i := 0; i < c.maxIter; i++ {
		req.Messages = messages
		
		resp, err := client.Chat(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("API call failed: %w", err)
		}
		
		if len(resp.Choices) == 0 {
			return nil, fmt.Errorf("no response from API")
		}
		
		// Check for tool calls in Choice.ToolCalls (OpenAI format) or Message.ToolCalls (LMStudio format)
		hasToolCalls := len(resp.Choices[0].ToolCalls) > 0 || len(resp.Choices[0].Message.ToolCalls) > 0
		if !hasToolCalls {
			return resp, nil // No more tool calls
		}
		
		toolMessages, err := c.Call(ctx, resp, tools)
		if err != nil {
			return nil, fmt.Errorf("failed to execute tools: %w", err)
		}
		
		messages = append(messages, types.Message{
			Role:    "assistant",
			Content: "",
		})
		for _, tm := range toolMessages {
			messages = append(messages, tm)
		}
		
	}

	return nil, fmt.Errorf("max iterations (%d) reached without completion", c.maxIter)
}

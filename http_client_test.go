package main

import (
	"strings"
	"testing"
)

// TestSendHello validates a POST of "hello" to the v1/messages API
func TestSendHello(t *testing.T) {
	resp, err := TestSendToAPI("hello")
	
	// Check if this is an authentication error
	if err != nil && strings.Contains(err.Error(), "401") {
		t.Skipf("Skipping test - authentication required: %v", err)
	}
	
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	if resp == nil {
		t.Fatal("Response is nil")
	}

	if len(resp.Content) == 0 {
		t.Error("Expected response content, got empty array")
		return
	}

	var content string
	for _, block := range resp.Content {
		content += block.Text
	}

	if content == "" {
		t.Error("Response text is empty")
	}

	t.Logf("API Response: Model=%s, Content=%q", resp.Model, content)
}

// TestSendWithContext validates that the API maintains context in responses
func TestSendWithContext(t *testing.T) {
	resp, err := TestSendToAPI("My name is Alex. What am I called?")
	
	// Check if this is an authentication error
	if err != nil && strings.Contains(err.Error(), "401") {
		t.Skipf("Skipping test - authentication required: %v", err)
	}
	
	if err != nil {
		t.Fatalf("Failed to send message with context: %v", err)
	}

	if resp == nil {
		t.Fatal("Response is nil")
	}

	var content string
	for _, block := range resp.Content {
		content += block.Text
	}

	if !strings.Contains(strings.ToLower(content), "alex") {
		t.Errorf("Expected response to mention 'Alex' (context not maintained). Got: %q", content)
	}

	t.Logf("Context test passed - API remembered context. Response: %q", content)
}

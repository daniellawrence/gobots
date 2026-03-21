package tui

import (
	"strings"
)

// Message represents a chat message in the conversation.
type Message struct {
	Role    string // "user" or "assistant"
	Content string
}

// OutputModel displays chat history and handles streaming responses.
type OutputModel struct {
	messages     []Message
	streaming    bool
	currentText  string
	maxHeight    int
	scrolledDown bool
}

// NewOutputModel creates a new output model for displaying chat history.
func NewOutputModel() OutputModel {
	return OutputModel{
		messages:     make([]Message, 0),
		streaming:    false,
		currentText:  "",
		maxHeight:    20, // Initial viewport height
		scrolledDown: true,
	}
}

// AppendUser adds a user message to the history.
func (m *OutputModel) AppendUser(content string) {
	m.messages = append(m.messages, Message{Role: "user", Content: content})
	if len(m.messages) > m.maxHeight {
		m.messages = m.messages[len(m.messages)-m.maxHeight:]
	}
}

// AppendAssistant adds an assistant message to the history.
func (m *OutputModel) AppendAssistant(content string) {
	m.messages = append(m.messages, Message{Role: "assistant", Content: content})
	if len(m.messages) > m.maxHeight {
		m.messages = m.messages[len(m.messages)-m.maxHeight:]
	}
}

// StartStreaming begins a streaming response.
func (m *OutputModel) StartStreaming() {
	m.streaming = true
	m.currentText = ""
}

// UpdateStreaming appends text to the current streaming response.
func (m *OutputModel) UpdateStreaming(text string) {
	if !m.streaming {
		return
	}
	m.currentText += text
}

// EndStreaming finalizes a streaming response as an assistant message.
func (m *OutputModel) EndStreaming() {
	if m.streaming && strings.TrimSpace(m.currentText) != "" {
		m.AppendAssistant(m.currentText)
	}
	m.streaming = false
	m.currentText = ""
}

// SetHeight sets the maximum number of messages to display.
func (m *OutputModel) SetHeight(height int) {
	if height > 0 {
		m.maxHeight = height
	}
}

// View renders the chat history.
func (m OutputModel) View() string {
	var sb strings.Builder

	for _, msg := range m.messages {
		prefix := ">> "
		if msg.Role == "assistant" {
			prefix = "<< "
		}
		sb.WriteString(prefix + msg.Content + "\n")
	}

	if m.streaming && m.currentText != "" {
		sb.WriteString("<< " + m.currentText)
	}

	return sb.String()
}

// Messages returns a copy of the message history.
func (m OutputModel) Messages() []Message {
	result := make([]Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// IsStreaming returns whether currently receiving a streaming response.
func (m OutputModel) IsStreaming() bool {
	return m.streaming
}

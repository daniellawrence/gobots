package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Chat styling variables for user and assistant messages.
var (
	userStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFD700")). // Gold/yellow for user
		Background(lipgloss.Color("#3d2b1f"))  // Dark brown background

	assistantStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#87CEEB")).   // Light blue for assistant
				Background(lipgloss.Color("#1a2634"))    // Dark blue-gray background

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF6B6B")).  // Red warning color
			Background(lipgloss.Color("#3d0c0c"))   // Dark red background

	queueIndicatorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF6B6B")).     // Red warning color
			Background(lipgloss.Color("#3d0c0c"))      // Dark red background

	spinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ECDC4")).     // Teal for spinner
			Background(lipgloss.Color("#1a2634"))      // Dark blue-gray background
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
	scrolledDown bool // Whether user is at bottom (auto-scroll enabled)
	queued       bool // Whether there are queued messages waiting to be processed
}

// NewOutputModel creates a new output model for displaying chat history.
func NewOutputModel() OutputModel {
	return OutputModel{
		messages:     make([]Message, 0),
		streaming:    false,
		currentText:  "",
		maxHeight:    20,   // Initial viewport height
		scrolledDown: true, // Start auto-scrolling by default (like Claude Code)
		queued:       false,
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

// AppendSystem adds a system message (like errors or status updates).
func (m *OutputModel) AppendSystem(content string) {
	m.messages = append(m.messages, Message{Role: "system", Content: content})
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
		lines := strings.Split(msg.Content, "\n")
		
		if msg.Role == "assistant" {
			prefix := "<< "
			sb.WriteString(prefix)
			
			for i, line := range lines {
				if i > 0 {
					sb.WriteString("\n")
					sb.WriteString("    ") // Indent continuation lines
				}
				sb.WriteString(assistantStyle.Render(line))
			}
			sb.WriteString("\n")
		} else if msg.Role == "system" {
			// System messages (errors, status) - styled differently
			sb.WriteString(errorStyle.Render("⚠️ "))
			
			for i, line := range lines {
				if i > 0 {
					sb.WriteString("\n")
					sb.WriteString("    ") // Indent continuation lines
				}
				sb.WriteString(assistantStyle.Render(line))
			}
			sb.WriteString("\n")
		} else {
			prefix := ">> "
			sb.WriteString(prefix)
			
			for i, line := range lines {
				if i > 0 {
					sb.WriteString("\n")
					sb.WriteString("    ") // Indent continuation lines
				}
				sb.WriteString(userStyle.Render(line))
			}
			sb.WriteString("\n")
		}
	}

	if m.streaming && m.currentText != "" {
		prefix := "<< "
		lines := strings.Split(m.currentText, "\n")
		for i, line := range lines {
			if i > 0 {
				sb.WriteString("\n")
				sb.WriteString("    ") // Indent continuation lines
			}
			sb.WriteString(prefix)
			sb.WriteString(assistantStyle.Render(line))
		}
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

// SetQueued indicates if there are queued messages waiting to be processed.
func (m *OutputModel) SetQueued(queued bool) {
	m.queued = queued
}

// HasQueued returns whether there are queued messages.
func (m OutputModel) HasQueued() bool {
	return m.queued
}

// SetScrolledDown sets the scroll position state.
func (m *OutputModel) SetScrolledDown(scrolled bool) {
	m.scrolledDown = scrolled
}

// IsScrolledDown returns whether user is at bottom.
func (m OutputModel) IsScrolledDown() bool {
	return m.scrolledDown
}

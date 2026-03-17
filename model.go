package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model holds the application state
type Model struct {
	messages     []Message
	input        string
	scrollOffset int
	isProcessing bool
	err          error
	styleInput   lipgloss.Style
	styleOutput  lipgloss.Style
	stylePrompt  lipgloss.Style
	spinnerViews []string
	spinnerIndex int
}

// Message represents a conversation turn
type Message struct {
	Role    string
	Content string
}

// initialModel returns the initial application state
func initialModel() Model {
	m := Model{
		messages: []Message{},
		styleInput: lipgloss.NewStyle().Bold(true),
		styleOutput: lipgloss.NewStyle(),
		stylePrompt: lipgloss.NewStyle(),
		spinnerViews: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	}

	return m
}

// Init implements tea.Model interface
func (m Model) Init() tea.Cmd {
	return spinnerTick
}

// spinnerTick is a command that cycles through spinner views
func spinnerTick() tea.Msg {
	return tickMsg{}
}

type tickMsg struct{}

// View renders the UI
func (m Model) View() string {
	var content string

	// Render messages
	for i, msg := range m.messages {
		if msg.Role == "user" {
			content += m.stylePrompt.Render("You: ") + msg.Content + "\n\n"
		} else if msg.Role == "assistant" {
			content += m.stylePrompt.Render("Model: ") + msg.Content + "\n\n"
		}

		// Scroll content as we add messages
		if i > len(m.messages)-1-m.scrollOffset && m.scrollOffset > 0 {
			content = "\x1b[1A" // Move cursor up one line
		}
	}

	// Status line with spinner when processing
	var status string
	if m.isProcessing {
		spinnerChar := m.spinnerViews[m.spinnerIndex%len(m.spinnerViews)]
		status = spinnerChar + " Processing..."
	} else if m.err != nil {
		status = "Error: " + m.err.Error()
	} else {
		status = "Ready (Ctrl+C to quit)"
	}

	// Input line
	inputLine := m.styleInput.Render("> ") + m.input

	return content + "\n" + status + "\n" + inputLine
}

// Update implements tea.Model interface
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := modelUpdate(m, msg)
	return model, cmd
}

// modelUpdate is the actual update logic (separated for testing if needed)
func modelUpdate(m Model, msg tea.Msg) (Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return handleKey(m, msg)
	case tea.WindowSizeMsg:
		return m, nil
	case tickMsg:
		if m.isProcessing {
			m.spinnerIndex++
			return m, func() tea.Msg { return tickMsg{} }
		}
		return m, nil
	case ResponseMsg:
		m.isProcessing = false
		if msg.(ResponseMsg).err != nil {
			m.err = msg.(ResponseMsg).err
			return m, nil
		}

		content := ""
		for _, block := range msg.(ResponseMsg).response.Content {
			content += block.Text
		}

		m.messages = append(m.messages, Message{
			Role:    "assistant",
			Content: content,
		})

		return m, nil
	case StartProcessingMsg:
		m.isProcessing = true
		m.err = nil
		
		startMsg := msg.(StartProcessingMsg)
		
		// Build full conversation history including the new message
		fullHistory := make([]Message, len(m.messages)+1)
		copy(fullHistory, m.messages)
		fullHistory[len(m.messages)] = Message{
			Role:    "user",
			Content: startMsg.content,
		}
		
		cmd := sendToAPIWithHistory(startMsg.content, fullHistory)
		return m, cmd
	default:
		return m, nil
	}
}

// handleKey processes keyboard input
func handleKey(m Model, msg tea.Msg) (Model, tea.Cmd) {
	keyMsg := msg.(tea.KeyMsg)
	switch keyMsg.String() {
	case "enter":
		if m.isProcessing || m.input == "" {
			return m, nil
		}

		m.messages = append(m.messages, Message{
			Role:    "user",
			Content: m.input,
		})

		content := m.input
		m.input = ""
		m.scrollOffset = 0

		return m, startProcessing(content)

	case "ctrl+c":
		if m.isProcessing {
			m.isProcessing = false
			m.err = nil
		}
		return m, tea.Quit

	case "up":
		if len(m.messages) > 0 && m.scrollOffset < len(m.messages)-1 {
			m.scrollOffset++
		}
		return m, nil

	case "down":
		if m.scrollOffset > 0 {
			m.scrollOffset--
		}
		return m, nil

	default:
		switch keyMsg.Type {
		case tea.KeyRunes:
			m.input += string(keyMsg.Runes)
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		default:
			// Handle any other key types (including space) by converting runes
			if len(keyMsg.Runes) > 0 {
				m.input += string(keyMsg.Runes)
			}
		}
		return m, nil
	}
}

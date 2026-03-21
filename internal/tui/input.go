package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// InputModel handles user message input.
type InputModel struct {
	textInput textinput.Model
	submitted bool
}

// NewInputModel creates a new input model with default settings.
func NewInputModel() InputModel {
	ti := textinput.New()
	ti.Placeholder = "Type your message... (Tab to send, Ctrl+C to quit)"
	ti.Focus()
	ti.CharLimit = 150
	ti.Width = 40

	return InputModel{
		textInput: ti,
	}
}

// Init initializes the input model.
func (m InputModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles update messages for the input model.
func (m InputModel) Update(msg tea.Msg) (InputModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "tab", "enter":
			m.submitted = true
			return m, nil
		}

		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View renders the input model.
func (m InputModel) View() string {
	if m.submitted {
		return "Sending: " + m.textInput.Value() + "\n"
	}
	return m.textInput.View()
}

// Value returns the current text input value.
func (m InputModel) Value() string {
	return m.textInput.Value()
}

// Reset clears the input buffer and resets state.
func (m *InputModel) Reset() {
	m.textInput.Reset()
	m.submitted = false
	m.textInput.Focus()
}

// IsSubmitted returns whether a message was submitted.
func (m InputModel) IsSubmitted() bool {
	return m.submitted
}

// Package tui provides the Bubble Tea-based terminal user interface.
package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"gobots/internal/logger"
	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// ChatResponseMsg is a message for handling chat responses.
type ChatResponseMsg struct {
	response *types.ChatResponse
	err      error
}

// Model represents the main TUI application state.
type Model struct {
	input     InputModel
	output    OutputModel
	client    provider.Provider
	logger    *logger.SessionLogger
	width     int
	height    int
	quitting  bool
}

// New creates a new TUI model with initialized components (no client, no logger).
func New() Model {
	return Model{
		input:  NewInputModel(),
		output: NewOutputModel(),
		client: nil,
		logger: nil,
		width:  80,
		height: 24,
	}
}

// NewWithClient creates a new TUI model with a provider client.
func NewWithClient(client provider.Provider) Model {
	return Model{
		input:  NewInputModel(),
		output: NewOutputModel(),
		client: client,
		logger: nil,
		width:  80,
		height: 24,
	}
}

// NewWithClientAndLogger creates a new TUI model with provider client and logger.
func NewWithClientAndLogger(client provider.Provider, logDir string) (Model, error) {
	var err error
	model := Model{
		input:  NewInputModel(),
		output: NewOutputModel(),
		client: client,
		width:  80,
		height: 24,
	}
	if logDir != "" {
		model.logger, err = logger.New(logDir)
		if err != nil {
			return model, fmt.Errorf("failed to create logger: %w", err)
		}
	}
	return model, nil
}

// Logger returns the session logger if available.
func (m Model) Logger() *logger.SessionLogger {
	return m.logger
}

// Init initializes the TUI model.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles update messages for the TUI.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.quitting {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.output.SetHeight(msg.Height - 5) // Leave room for input
		return m, nil

	case ChatResponseMsg:
		if msg.err != nil {
			errMsg := "Error: " + msg.err.Error()
			m.output.AppendAssistant(errMsg)
			if m.logger != nil {
				m.logger.LogError("API call failed", msg.err)
			}
		} else if len(msg.response.Choices) > 0 {
			content := msg.response.Choices[0].Message.Content
			m.output.StartStreaming()
			m.output.UpdateStreaming(fmt.Sprintf("%v", content))
			m.output.EndStreaming()
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.IsSubmitted() {
		text := m.input.Value()
		m.input.Reset()
		m.output.AppendUser(text)

		// Call LMStudio client if available using a batch command for async handling
		if m.client != nil {
			return m, tea.Batch(
				func() tea.Msg {
					ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
					defer cancel()

					// Convert tui.Message to types.Message
					tmMessages := make([]types.Message, len(m.output.Messages()))
					for i, msg := range m.output.Messages() {
						tmMessages[i] = types.Message{Role: msg.Role, Content: fmt.Sprintf("%v", msg.Content)}
					}

					req := &types.ChatRequest{
						Model:       "default",
						Messages:    append(tmMessages, types.Message{Role: "user", Content: text}),
						Temperature: 0.7,
						MaxTokens:   1024,
					}

					// Log the request payload (includes all messages in conversation)
					if m.logger != nil {
						m.logger.LogRequest(&logger.RequestPayload{
							Model:       req.Model,
							Messages:    convertMessagesToLogger(tmMessages),
							Temperature: req.Temperature,
							MaxTokens:   req.MaxTokens,
						})
					}

					resp, err := m.client.Chat(ctx, req)
					if err != nil {
						return ChatResponseMsg{err: err}
					}

					// Log the response payload (includes full API response)
					if m.logger != nil {
						m.logger.LogResponse(convertChatResponseToLogger(resp))
					}

					return ChatResponseMsg{response: resp}
				},
			)
		}
		return m, nil
	}

	return m, cmd
}

// View renders the TUI.
func (m Model) View() string {
	if m.quitting {
		var sb strings.Builder
		sb.WriteString("Goodbye!\n")
		if m.logger != nil {
			m.logger.Close()
		}
		return sb.String()
	}

	var sb strings.Builder
	sb.WriteString("Chat (Width: ")
	sb.WriteString(strconv.Itoa(m.width))
	sb.WriteString(", Height: ")
	sb.WriteString(strconv.Itoa(m.height))
	sb.WriteString(")\n")
	sb.WriteString(m.output.View())
	sb.WriteString("\n")
	sb.WriteString(m.input.View())

	return sb.String()
}

// OnFinish is called when the TUI finishes.
func (m Model) OnFinish() tea.Cmd {
	if m.logger != nil {
		m.logger.Close()
	}
	return nil
}

// convertMessagesToLogger converts types.Message to logger.Message.
func convertMessagesToLogger(messages []types.Message) []logger.Message {
	result := make([]logger.Message, len(messages))
	for i, msg := range messages {
		result[i] = logger.Message{Role: msg.Role, Content: fmt.Sprintf("%v", msg.Content)}
	}
	return result
}

// convertChatResponseToLogger converts types.ChatResponse to logger.ResponsePayload.
func convertChatResponseToLogger(resp *types.ChatResponse) *logger.ResponsePayload {
	if resp == nil {
		return nil
	}

	choices := make([]logger.Choice, len(resp.Choices))
	for i, choice := range resp.Choices {
		choices[i] = logger.Choice{
			Index:        choice.Index,
			Message:      logger.Message{Role: choice.Message.Role, Content: fmt.Sprintf("%v", choice.Message.Content)},
			Logprobs:     choice.Logprobs,
			FinishReason: choice.FinishReason,
		}
	}

	return &logger.ResponsePayload{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Choices: choices,
		Usage: logger.Usage{
			PromptTokens:     int(resp.Usage.PromptTokens),
			CompletionTokens: int(resp.Usage.CompletionTokens),
			TotalTokens:      int(resp.Usage.TotalTokens),
		},
		SystemFingerprint: resp.SystemFingerprint,
	}
}

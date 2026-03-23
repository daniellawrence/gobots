// Package tui provides the Bubble Tea-based terminal user interface.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gobots/internal/logger"
	"gobots/internal/providers/provider"
	"gobots/internal/providers/types"
)

// ChatResponseMsg is a message for handling chat responses.
type ChatResponseMsg struct {
	response *types.ChatResponse
	err      error
}

// Spinner states for model processing feedback.
const (
	StateWaiting  = iota // Initial wait state after submission
	StateThinking        // Model is actively thinking/generating
)

// Spinner represents a simple terminal spinner animation.
type Spinner struct {
	state   int
	drawing []string
	index   int
	tick    time.Time
	cmd     tea.Cmd
	running bool
}

func NewSpinner() Spinner {
	return Spinner{
		state:   StateWaiting,
		drawing: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		index:   0,
		tick:    time.Now(),
		cmd:     nil,
		running: false,
	}
}

// Start begins the spinner animation.
func (s *Spinner) Start() {
	s.running = true
	s.tick = time.Now()
}

// TickCommand returns a command that sends a tick message after 100ms.
func (s *Spinner) TickCommand() tea.Cmd {
	if !s.running {
		return nil
	}
	return func() tea.Msg {
		time.Sleep(100 * time.Millisecond)
		return SpinnerTickMsg{}
	}
}

// Stop stops the spinner animation.
func (s *Spinner) Stop() {
	s.running = false
}

// Update updates the spinner state on tick messages.
func (s *Spinner) Update(msg tea.Msg) *Spinner {
	switch msg.(type) {
	case SpinnerTickMsg:
		if !s.running {
			return s
		}
		s.index = (s.index + 1) % len(s.drawing)
		return s
	default:
		return s
	}
}

// View renders the spinner.
func (s Spinner) View() string {
	if !s.running || len(s.drawing) == 0 {
		return ""
	}
	dot := s.drawing[s.index]
	statusText := "Waiting for response..."
	if s.state == StateThinking {
		statusText = "Model is thinking..."
	}

	// Combine spinner dot with status text using styling
	space := lipgloss.NewStyle().MarginRight(1)
	return space.Render(dot + " ") + statusText
}

// SpinnerTickMsg is sent when the spinner should update its animation.
type SpinnerTickMsg struct{}

// ProcessQueueMsg is sent to trigger processing of queued messages.
type ProcessQueueMsg struct{}

// Model represents the main TUI application state.
type Model struct {
	input    InputModel
	output   OutputModel
	client   provider.Provider
	logger   *logger.SessionLogger
	width    int
	height   int
	quitting bool
	spinner  Spinner
	queue    []string             // Queued user messages waiting to be processed
	busy     bool                 // Whether currently processing a request
	respChan chan ChatResponseMsg // Channel for receiving responses from goroutines
}

// New creates a new TUI model with initialized components (no client, no logger).
func New() Model {
	return Model{
		input:    NewInputModel(),
		output:   NewOutputModel(),
		client:   nil,
		logger:   nil,
		width:    80,
		height:   24,
		spinner:  NewSpinner(),
		queue:    make([]string, 0),
		busy:     false,
		respChan: make(chan ChatResponseMsg, 10), // Buffered channel for responses
	}
}

// NewWithClient creates a new TUI model with a provider client.
func NewWithClient(client provider.Provider) Model {
	return Model{
		input:    NewInputModel(),
		output:   NewOutputModel(),
		client:   client,
		logger:   nil,
		width:    80,
		height:   24,
		spinner:  NewSpinner(),
		queue:    make([]string, 0),
		busy:     false,
		respChan: make(chan ChatResponseMsg, 10),
	}
}

// NewWithClientAndLogger creates a new TUI model with provider client and logger.
func NewWithClientAndLogger(client provider.Provider, logDir string) (Model, error) {
	var err error
	model := Model{
		input:    NewInputModel(),
		output:   NewOutputModel(),
		client:   client,
		width:    80,
		height:   24,
		spinner:  NewSpinner(),
		queue:    make([]string, 0),
		busy:     false,
		respChan: make(chan ChatResponseMsg, 10),
	}
	if logDir != "" {
		model.logger, err = logger.New(logDir)
		if err != nil {
			return model, fmt.Errorf("failed to create logger: %w", err)
		}
	}
	return model, nil
}

// IsBusy returns whether the TUI is currently processing a request.
func (m Model) IsBusy() bool {
	return m.busy
}

// GetQueueLength returns the number of queued messages.
func (m Model) GetQueueLength() int {
	return len(m.queue)
}

// QueueMessage adds a message to the queue for later processing.
func (m *Model) QueueMessage(text string) {
	m.queue = append(m.queue, text)
	m.output.SetQueued(true)
}

// ProcessQueue attempts to process queued messages if not busy.
func (m *Model) ProcessQueue() {
	if m.busy || len(m.queue) == 0 || m.client == nil {
		return
	}

	text := m.queue[0]
	m.queue = m.queue[1:]

	if len(m.queue) > 0 {
		m.output.SetQueued(true)
	} else {
		m.output.SetQueued(false)
	}

	// Send the message immediately and mark as busy
	m.busy = true

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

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
			m.respChan <- ChatResponseMsg{err: err}
			return
		}

		if m.logger != nil {
			m.logger.LogResponse(convertChatResponseToLogger(resp))
		}

		m.respChan <- ChatResponseMsg{response: resp}
	}()
}

// Logger returns the session logger if available.
func (m Model) Logger() *logger.SessionLogger {
	return m.logger
}

// Init initializes the TUI model.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// SetThinking updates spinner state to thinking mode and starts animation.
func (m *Model) SetThinking() {
	m.spinner.state = StateThinking
	m.spinner.Start()
}

// StopSpinner stops the spinner animation.
func (m *Model) StopSpinner() {
	m.spinner.Stop()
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
		m.output.SetHeight(msg.Height - 5) // Leave room for input and queue indicator
		return m, nil

	// Handle responses from goroutines via channel
	case ChatResponseMsg:
		if msg.err != nil {
			errMsg := "Error: " + msg.err.Error()
			m.output.AppendSystem(errMsg)
			if m.logger != nil {
				m.logger.LogError("API call failed", msg.err)
			}
		} else if len(msg.response.Choices) > 0 {
			content := msg.response.Choices[0].Message.Content
			m.output.StartStreaming()
			m.output.UpdateStreaming(fmt.Sprintf("%v", content))
			m.output.EndStreaming()
		}

		// Mark as not busy and try to process queue
		m.busy = false
		return m, func() tea.Msg {
			time.Sleep(500 * time.Millisecond)
			return ProcessQueueMsg{}
		}

	case SpinnerTickMsg:
		if !m.spinner.running {
			return m, nil
		}
		return m, m.spinner.TickCommand()

	case ProcessQueueMsg:
		m.ProcessQueue()
		return m, nil

	// Check for responses from goroutines (non-blocking read)
	default:
		select {
		case resp := <-m.respChan:
			if resp.err != nil {
				errMsg := "Error: " + resp.err.Error()
				m.output.AppendSystem(errMsg)
				if m.logger != nil {
					m.logger.LogError("API call failed", resp.err)
				}
			} else if len(resp.response.Choices) > 0 {
				content := resp.response.Choices[0].Message.Content
				m.output.StartStreaming()
				m.output.UpdateStreaming(fmt.Sprintf("%v", content))
				m.output.EndStreaming()
			}

			// Mark as not busy and try to process queue
			m.busy = false
			return m, nil

		default:
			// No response available, continue with normal update
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.IsSubmitted() {
		text := m.input.Value()

		// Check if we're busy processing another request
		if m.busy && m.client != nil {
			// Queue the message instead of sending immediately
			m.QueueMessage(text)
			m.output.AppendUser(text + " (queued)")
			m.input.Reset()
			return m, cmd
		} else {
			// Send immediately and mark as busy
			m.output.AppendUser(text)

			if m.client != nil {
				m.busy = true

				go func(msgText string) {
					ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
					defer cancel()

					tmMessages := make([]types.Message, len(m.output.Messages()))
					for i, msg := range m.output.Messages() {
						tmMessages[i] = types.Message{Role: msg.Role, Content: fmt.Sprintf("%v", msg.Content)}
					}

					req := &types.ChatRequest{
						Model:       "default",
						Messages:    append(tmMessages, types.Message{Role: "user", Content: msgText}),
						Temperature: 0.7,
						MaxTokens:   1024,
					}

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
						m.respChan <- ChatResponseMsg{err: err}
						return
					}

					if m.logger != nil {
						m.logger.LogResponse(convertChatResponseToLogger(resp))
					}

					m.respChan <- ChatResponseMsg{response: resp}
				}(text)

				// Start spinner animation to show processing state
				if !m.spinner.running {
					m.spinner.state = StateThinking
					m.spinner.Start()
					return m, tea.Batch(cmd, m.spinner.TickCommand())
				}
			} else {
				m.input.Reset()
				return m, cmd
			}

			return m, cmd
		}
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

	// Header (always at top)
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("Chat"))

	// Show spinner if busy (processing indicator) - styled with background
	if m.busy && m.spinner.running {
		spinnerLine := m.spinner.View()
		sb.WriteString(spinnerStyle.Render(spinnerLine))
	}

	// Show queue indicator if there are queued messages - styled with warning colors
	queueCount := len(m.queue)
	if queueCount > 0 {
		queueText := fmt.Sprintf("[! %d message(s) queued]\n", queueCount)
		sb.WriteString(queueIndicatorStyle.Render(queueText))
	}

	// Chat history (scrollable area above input and spinner)
	sb.WriteString(m.output.View())

	// Separator line before input - styled for visual separation
	sb.WriteString("\n")
	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#6c757d")).Render("───────────────────────────────"))
	sb.WriteString("\n")

	// Input box (always at bottom)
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

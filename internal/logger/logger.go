// Package logger provides session logging functionality for gobots.
package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry represents a single logged message in the session.
type Entry struct {
	Timestamp       time.Time        `json:"timestamp"`
	SessionID       string           `json:"session_id"`
	Type            string           `json:"type"` // "user", "assistant", "error", "request", "response"
	Message         string           `json:"message,omitempty"`
	Role            string           `json:"role,omitempty"` // For assistant responses
	RequestPayload  *RequestPayload  `json:"request_payload,omitempty"`
	ResponsePayload *ResponsePayload `json:"response_payload,omitempty"`
}

// RequestPayload contains the full API request payload.
type RequestPayload struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// Message represents a message in the request/response.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ResponsePayload contains the full API response payload.
type ResponsePayload struct {
	ID                string   `json:"id"`
	Object            string   `json:"object"`
	Created           int64    `json:"created"`
	Model             string   `json:"model"`
	Choices           []Choice `json:"choices"`
	Usage             Usage    `json:"usage,omitempty"`
	SystemFingerprint *string  `json:"system_fingerprint,omitempty"`
}

// Choice represents a choice in the response.
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	Logprobs     *string `json:"logprobs,omitempty"`
	FinishReason string  `json:"finish_reason,omitempty"`
}

// Usage represents token usage statistics.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// SessionLogger handles writing session logs to JSONL files.
type SessionLogger struct {
	file      *os.File
	mu        sync.Mutex
	sessionID string
	logDir    string
}

// New creates a new session logger with a unique filename based on timestamp and ppid.
func New(logDir string) (*SessionLogger, error) {
	// Ensure the log directory exists and is a directory (not a subdirectory path)
	if err := EnsureDir(logDir); err != nil {
		return nil, fmt.Errorf("failed to ensure log directory: %w", err)
	}

	// Generate unique filename using timestamp and process ID
	timestamp := time.Now().Format("20060102_150405")
	ppid := os.Getppid()
	sessionID := fmt.Sprintf("%s_%d", timestamp, ppid)

	filename := filepath.Join(logDir, fmt.Sprintf("session_%s.jsonl", sessionID))

	file, err := os.Create(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	return &SessionLogger{
		file:      file,
		sessionID: sessionID,
		logDir:    logDir,
	}, nil
}

// Close closes the log file.
func (l *SessionLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.file.Close()
}

// LogError records an error event.
func (l *SessionLogger) LogError(message string, err error) error {
	entry := Entry{
		Timestamp: time.Now(),
		SessionID: l.sessionID,
		Type:      "error",
		Message:   message,
	}
	if err != nil {
		entry.Message = fmt.Sprintf("%s: %v", message, err)
	}
	return l.logEntry(entry)
}

// LogRequest records the full API request payload.
func (l *SessionLogger) LogRequest(requestPayload *RequestPayload) error {
	entry := Entry{
		Timestamp:      time.Now(),
		SessionID:      l.sessionID,
		Type:           "request",
		RequestPayload: requestPayload,
	}
	return l.logEntry(entry)
}

// LogResponse records the full API response payload.
func (l *SessionLogger) LogResponse(responsePayload *ResponsePayload) error {
	entry := Entry{
		Timestamp:       time.Now(),
		SessionID:       l.sessionID,
		Type:            "response",
		ResponsePayload: responsePayload,
	}
	return l.logEntry(entry)
}

// SessionID returns the unique session identifier.
func (l *SessionLogger) SessionID() string {
	return l.sessionID
}

// logEntry writes a single entry to the JSONL file.
func (l *SessionLogger) logEntry(entry Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	_, err = l.file.Write(append(data, '\n'))
	if err != nil {
		return fmt.Errorf("failed to write log entry: %w", err)
	}

	return nil
}

// GetPPID returns the parent process ID.
func GetPPID() int {
	return os.Getppid()
}

// FormatSessionID creates a session ID from timestamp and ppid.
func FormatSessionID(timestamp time.Time, ppid int) string {
	ts := timestamp.Format("20060102_150405")
	return fmt.Sprintf("%s_%d", ts, ppid)
}

// DefaultLogDir returns the default logs directory path.
func DefaultLogDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "./logs"
	}
	return filepath.Join(dir, "logs")
}

// EnsureDir creates a directory if it doesn't exist and ensures it's not a subdirectory.
func EnsureDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(path, 0755)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("path exists but is not a directory: %s", path)
	}
	return nil
}

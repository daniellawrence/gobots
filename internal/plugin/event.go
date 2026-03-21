package plugin

import (
	"time"

	"gobots/internal/providers/types"
)

// EventType represents the type of event that can be emitted.
type EventType string

const (
	// Chat lifecycle events
	EventChatStart      EventType = "chat_start"       // Before request is sent to provider
	EventRequestSent    EventType = "request_sent"     // Request completed, waiting for response
	EventResponseChunk  EventType = "response_chunk"   // Streaming chunk received
	EventResponseComplete EventType = "response_complete" // Full response ready
	EventChatEnd        EventType = "chat_end"         // After complete chat session

	// UI and system events
	EventUIUpdate       EventType = "ui_update"          // UI should update based on plugin data
	EventSecurityWarning EventType = "security_warning"   // Security issue detected
)

// EventPayload contains the data for an emitted event.
type EventPayload struct {
	Type      EventType             `json:"type"`           // Event type
	Provider  string                `json:"provider"`       // Provider name that triggered event
	SessionID string                `json:"session_id"`     // Unique session identifier
	Timestamp time.Time             `json:"timestamp"`      // When event occurred

	// Data contains event-specific information (type-safe via assertion)
	Data map[string]interface{} `json:"data,omitempty"`

	// Context allows plugins to share data across hooks
	Context map[string]string `json:"context,omitempty"`

	// StreamID correlates streaming events
	StreamID string `json:"stream_id,omitempty"`

	// Result can be set by a hook to modify subsequent behavior or return error
	Result error `json:"-"`
}

// ChatStartPayload contains data for chat_start events.
type ChatStartPayload struct {
	Request *types.ChatRequest `json:"request,omitempty"`
	BotName string             `json:"bot_name,omitempty"` // Active bot persona name
	Level   string             `json:"level,omitempty"`    // Bot level (jr/sr)
}

// RequestSentPayload contains data for request_sent events.
type RequestSentPayload struct {
	RequestID    string           `json:"request_id"`          // Unique request identifier
	MessageCount int              `json:"message_count"`       // Number of messages in request
	Provider     string           `json:"provider"`            // Provider name
}

// ResponseChunkPayload contains data for response_chunk events.
type ResponseChunkPayload struct {
	Response    *types.ChatResponse `json:"response,omitempty"`
	TokensSoFar int64               `json:"tokens_so_far"`       // Cumulative tokens processed
	StreamPos   int                 `json:"stream_position"`     // Position in stream
}

// ResponseCompletePayload contains data for response_complete events.
type ResponseCompletePayload struct {
	Response        *types.ChatResponse `json:"response,omitempty"`
	Duration        time.Duration       `json:"duration"`            // Time from chat_start to complete
	TotalTokens     int64               `json:"total_tokens"`        // Total tokens used in session
	ProviderLatency float64             `json:"provider_latency_ms"` // Provider response time
}

// ChatEndPayload contains data for chat_end events.
type ChatEndPayload struct {
	SessionID       string              `json:"session_id"`          // Session identifier
	Duration        time.Duration       `json:"duration"`            // Total session duration
	TotalTokens     int64               `json:"total_tokens"`        // Tokens used in this chat
	MessageCount    int                 `json:"message_count"`       // Number of messages exchanged
	ProviderName    string              `json:"provider_name"`       // Provider used
	Success         bool                `json:"success"`             // Whether chat completed successfully
	Error           error               `json:"error,omitempty"`     // Error if any occurred
}

// HookCallback is the signature for plugin hook functions.
type HookCallback func(payload *EventPayload) error

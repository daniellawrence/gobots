package plugin

import (
	"context"
	"fmt"
	"net/rpc"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
)

// PluginProtocol defines the interface that external plugins must implement.
type PluginProtocol interface {
	Handshake(info *plugin.HandshakeConfig) error
	GetMetadata() map[string]interface{}
	RegisterHook(ctx context.Context, req *RegisterHookRequest) (*RegisterHookResponse, error)
	EmitEvent(eventType string, payload *EventPayload) error
	HealthCheck() (*HealthStatus, error)
}

// RegisterHookRequest is a request to register a hook callback.
type RegisterHookRequest struct {
	EventType string `json:"event_type"` // The event type to listen to
	HookID    string `json:"hook_id"`    // Unique identifier for this hook registration
}

// RegisterHookResponse contains the result of a hook registration attempt.
type RegisterHookResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// HealthStatus represents the health status of a plugin.
type HealthStatus struct {
	Healthy   bool   `json:"healthy"`
	Message   string `json:"message,omitempty"`
	UptimeMs  int64  `json:"uptime_ms"`
	Timestamp int64  `json:"timestamp"`
}

// PluginServer implements the plugin server logic for external plugins.
type PluginServer struct {
	Name        string
	Version     string
	Description string
	Hooks       map[string][]HookCallback
	startTime   time.Time
	mu          sync.RWMutex
}

// NewPluginServer creates a new plugin server instance.
func NewPluginServer(name, version, description string) *PluginServer {
	return &PluginServer{
		Name:        name,
		Version:     version,
		Description: description,
		Hooks:       make(map[string][]HookCallback),
		startTime:   time.Now(),
	}
}

// RegisterHookCallback registers a callback for an event type.
func (s *PluginServer) RegisterHookCallback(eventType EventType, cb HookCallback) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.Hooks[string(eventType)] == nil {
		s.Hooks[string(eventType)] = make([]HookCallback, 0)
	}
	s.Hooks[string(eventType)] = append(s.Hooks[string(eventType)], cb)
}

// GRPCPluginWrapper implements go-plugin.Plugin for external plugins.
type GRPCPluginWrapper struct {
	server *PluginServer // Use lowercase to avoid conflict with Server() method
}

// NewGRPCPluginWrapper creates a new plugin wrapper.
func NewGRPCPluginWrapper(server *PluginServer) *GRPCPluginWrapper {
	return &GRPCPluginWrapper{server: server}
}

// Server returns the RPC server compatible struct.
func (w *GRPCPluginWrapper) Server(broker *plugin.MuxBroker) (interface{}, error) {
	return w, nil
}

// Client returns an interface implementation for the plugin.
func (w *GRPCPluginWrapper) Client(broker *plugin.MuxBroker, rpcClient *rpc.Client) (interface{}, error) {
	return w, nil
}

// Handshake verifies plugin compatibility with host application.
func (w *GRPCPluginWrapper) Handshake(info *plugin.HandshakeConfig) error {
	if info.MagicCookieValue != PluginMagicCookie {
		return fmt.Errorf("invalid magic cookie")
	}
	return nil
}

// GetMetadata returns basic information about this plugin.
func (w *GRPCPluginWrapper) GetMetadata() map[string]interface{} {
	var hooks []string
	for eventType := range w.server.Hooks {
		hooks = append(hooks, eventType)
	}
	
	return map[string]interface{}{
		"name":        w.server.Name,
		"version":     w.server.Version,
		"description": w.server.Description,
		"hooks":       hooks,
	}
}

// RegisterHook registers a hook callback.
func (w *GRPCPluginWrapper) RegisterHook(ctx context.Context, req *RegisterHookRequest) (*RegisterHookResponse, error) {
	if req.EventType == "" {
		return &RegisterHookResponse{Success: false, Message: "event type cannot be empty"}, nil
	}
	
	w.server.RegisterHookCallback(EventType(req.EventType), func(payload *EventPayload) error {
		return nil
	})
	
	return &RegisterHookResponse{Success: true}, nil
}

// EmitEvent executes registered callbacks for an event.
func (w *GRPCPluginWrapper) EmitEvent(eventType string, payload *EventPayload) error {
	hooks := w.server.Hooks[eventType]
	
	for _, cb := range hooks {
		if err := cb(payload); err != nil {
			return fmt.Errorf("hook failed: %v", err)
		}
	}
	
	return nil
}

// HealthCheck returns plugin health status.
func (w *GRPCPluginWrapper) HealthCheck() (*HealthStatus, error) {
	return &HealthStatus{
		Healthy:   true,
		Message:   "plugin is healthy",
		UptimeMs:  time.Since(w.server.startTime).Milliseconds(),
		Timestamp: time.Now().UnixMilli(),
	}, nil
}

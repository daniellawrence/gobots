// Package main implements a sample external plugin using go-plugin.
// This demonstrates how to create an executable Go plugin that runs as a separate process.
package main

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	gobotsplugin "gobots/internal/plugin"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	// Create the plugin server with metadata
	server := NewPluginServer(
		"example-logger",           // Plugin name
		"1.0.0",                    // Version
		"A simple example logger plugin for gobots that logs chat events", // Description
	)

	// Register a hook callback for chat_end events - plays when chat completes
	server.RegisterHookCallback(gobotsplugin.EventChatEnd, func(payload *gobotsplugin.EventPayload) error {
		log.Printf("[example-logger] Chat ended: %s", payload.SessionID)
		
		// Access event data if available
		if payload.Data != nil {
			if success, ok := payload.Data["success"].(bool); ok {
				if success {
					log.Println("Chat completed successfully!")
				} else {
					log.Println("Chat failed")
				}
			}
		}
		
		return nil
	})

	// Register a hook for response_complete events - logs token usage
	server.RegisterHookCallback(gobotsplugin.EventResponseComplete, func(payload *gobotsplugin.EventPayload) error {
		log.Printf("[example-logger] Response completed in %v", payload.Timestamp)
		
		if payload.Data != nil {
			if tokens, ok := payload.Data["total_tokens"].(float64); ok {
				log.Printf("  Tokens used: %.0f", tokens)
			}
		}
		
		return nil
	})

	// Register a hook for chat_start events - logs session start
	server.RegisterHookCallback(gobotsplugin.EventChatStart, func(payload *gobotsplugin.EventPayload) error {
		log.Printf("[example-logger] New chat started: %s", payload.SessionID)
		return nil
	})

	log.Printf("[example-logger] Plugin %s v%s starting...", server.Name, server.Version)
	
	// In a real plugin, you would use go-plugin.Serve here to expose the RPC interface.
	// This example just logs that it's ready and waits for shutdown signal.
	sigChan := make(chan os.Signal, 1)
	go func() {
		for range sigChan {
			log.Printf("[example-logger] Shutting down...")
			os.Exit(0)
		}
	}()

	log.Printf("[example-logger] Plugin running (pid: %d)", os.Getpid())
	
	// Keep the plugin running until terminated
	select {}
}

// PluginServer implements the plugin server logic.
type PluginServer struct {
	Name        string
	Version     string
	Description string
	Hooks       map[string][]gobotsplugin.HookCallback
	startTime   time.Time
	mu          sync.RWMutex
}

// NewPluginServer creates a new plugin server instance.
func NewPluginServer(name, version, description string) *PluginServer {
	return &PluginServer{
		Name:        name,
		Version:     version,
		Description: description,
		Hooks:       make(map[string][]gobotsplugin.HookCallback),
		startTime:   time.Now(),
	}
}

// RegisterHookCallback registers a callback for an event type.
func (s *PluginServer) RegisterHookCallback(eventType gobotsplugin.EventType, cb gobotsplugin.HookCallback) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.Hooks[string(eventType)] == nil {
		s.Hooks[string(eventType)] = make([]gobotsplugin.HookCallback, 0)
	}
	s.Hooks[string(eventType)] = append(s.Hooks[string(eventType)], cb)
}

// EmitEvent executes registered callbacks for an event.
func (s *PluginServer) EmitEvent(eventType string, payload *gobotsplugin.EventPayload) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	hooks := s.Hooks[eventType]
	for _, cb := range hooks {
		if err := cb(payload); err != nil {
			return err
		}
	}
	
	return nil
}

// HealthCheck returns plugin health status.
func (s *PluginServer) HealthCheck() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var hooks []string
	for eventType := range s.Hooks {
		hooks = append(hooks, eventType)
	}
	
	return map[string]interface{}{
		"healthy":   true,
		"name":      s.Name,
		"version":   s.Version,
		"description": s.Description,
		"uptime_ms": time.Since(s.startTime).Milliseconds(),
		"hooks":     hooks,
	}
}

// Handshake verifies plugin compatibility with host application.
func (s *PluginServer) Handshake(ctx context.Context, info interface{}) error {
	return nil // Accept any handshake for demo purposes
}

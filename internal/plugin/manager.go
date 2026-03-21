package plugin

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// Plugin represents a registered plugin with its hooks.
type Plugin struct {
	Name        string            // Unique plugin identifier
	Version     string            // Semantic version
	Description string            // Brief description of what the plugin does
	Author      string            // Author name or organization
	Type        string            // "internal" | "external"
	Hooks       map[EventType][]HookCallback // Registered event callbacks

	mu sync.RWMutex
}

// PluginInfo contains metadata about a plugin for discovery.
type PluginInfo struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description,omitempty"`
	Author      string   `json:"author,omitempty"`
	Type        string   `json:"type"`          // "internal" | "external"
	Enabled     bool     `json:"enabled"`
	Hooks       []string `json:"hooks"` // List of event types this plugin handles
}

// PluginManager manages plugin registration and event emission.
type PluginManager struct {
	internalPlugins  map[string]*Plugin        // name -> internal plugin
	hookMap          map[EventType][]string    // eventType -> list of plugin names
	eventQueue       chan *EventPayload      // Buffered channel for events
	externalLoader   *ExternalPluginLoader
	mu               sync.RWMutex
}

// NewPluginManager creates a new plugin manager with external plugin support.
func NewPluginManager() *PluginManager {
	pm := &PluginManager{
		internalPlugins: make(map[string]*Plugin),
		hookMap:         make(map[EventType][]string),
		eventQueue:      make(chan *EventPayload, 100),
		externalLoader:  NewExternalPluginLoader(),
	}

	go pm.processEvents() // Start background event processor

	return pm
}

// Register adds an internal plugin to the manager.
func (pm *PluginManager) Register(p *Plugin) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.internalPlugins[p.Name]; exists {
		return fmt.Errorf("plugin %s already registered", p.Name)
	}

	pm.internalPlugins[p.Name] = p

	// Register hooks for this plugin
	for eventType := range p.Hooks {
		pm.hookMap[eventType] = append(pm.hookMap[eventType], p.Name)
		log.Printf("[plugin] Registered internal plugin %s with hooks: %v", p.Name, getEventNames(p.Hooks))
	}

	return nil
}

// Unregister removes an internal plugin from the manager.
func (pm *PluginManager) Unregister(name string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.internalPlugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	delete(pm.internalPlugins, name)

	// Remove hooks for this plugin from all event types
	for eventType, plugins := range pm.hookMap {
		for i, pName := range plugins {
			if pName == name {
				pm.hookMap[eventType] = append(plugins[:i], plugins[i+1:]...)
				break
			}
		}
	}

	log.Printf("[plugin] Unregistered internal plugin %s", name)
	return nil
}

// RegisterExternalPlugin registers an external plugin that has already been loaded.
func (pm *PluginManager) RegisterExternalPlugin(instance *ExternalPluginInstance, hooks map[EventType][]HookCallback) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.internalPlugins[instance.Name]; exists {
		return fmt.Errorf("plugin %s already registered", instance.Name)
	}

	p := &Plugin{
		Name:        instance.Name,
		Version:     instance.Version,
		Description: instance.Description,
		Author:      instance.Author,
		Type:        "external",
		Hooks:       hooks,
	}

	pm.internalPlugins[instance.Name] = p

	// Register hooks for this plugin
	for eventType := range hooks {
		pm.hookMap[eventType] = append(pm.hookMap[eventType], instance.Name)
		log.Printf("[plugin] Registered external plugin %s with hooks: %v", instance.Name, getEventNames(hooks))
	}

	return nil
}

// UnloadExternalPlugin unloads an external plugin from both the manager and the loader.
func (pm *PluginManager) UnloadExternalPlugin(name string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.internalPlugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	delete(pm.internalPlugins, name)

	// Remove hooks for this plugin from all event types
	for eventType, plugins := range pm.hookMap {
		for i, pName := range plugins {
			if pName == name {
				pm.hookMap[eventType] = append(plugins[:i], plugins[i+1:]...)
				break
			}
		}
	}

	// Also unload from the external loader
	if err := pm.externalLoader.UnloadPlugin(name); err != nil {
		log.Printf("[plugin] Warning: Failed to unload external plugin %s: %v", name, err)
	}

	log.Printf("[plugin] Unloaded external plugin %s", name)
	return nil
}

// Emit sends an event to all registered plugins.
func (pm *PluginManager) Emit(eventType EventType, payload *EventPayload) error {
	pm.mu.RLock()
	pluginNames := pm.hookMap[eventType]
	pm.mu.RUnlock()

	if len(pluginNames) == 0 {
		return nil // No plugins listening to this event
	}

	// Set default timestamp if not provided
	payload.Timestamp = time.Now()
	if payload.Context == nil {
		payload.Context = make(map[string]string)
	}

	// Queue event for processing (non-blocking)
	select {
	case pm.eventQueue <- payload:
		return nil
	default:
		log.Printf("[plugin] Warning: Event queue full, dropping event %s", eventType)
		return fmt.Errorf("event queue full")
	}
}

// processEvents processes events from the queue.
func (pm *PluginManager) processEvents() {
	for payload := range pm.eventQueue {
		pm.executeHooks(payload.Type, payload)
	}
}

// executeHooks runs all hooks for an event type sequentially with timeout.
func (pm *PluginManager) executeHooks(eventType EventType, payload *EventPayload) error {
	pm.mu.RLock()
	pluginNames := pm.hookMap[eventType]
	pm.mu.RUnlock()

	for _, name := range pluginNames {
		if err := pm.executeHook(name, eventType, payload); err != nil {
			log.Printf("[plugin] Warning: Plugin %s hook failed for event %s: %v", name, eventType, err)
		}
	}

	return nil
}

// executeHook executes a single plugin's hook with timeout.
func (pm *PluginManager) executeHook(name string, eventType EventType, payload *EventPayload) error {
	pm.mu.RLock()
	p, exists := pm.internalPlugins[name]
	pm.mu.RUnlock()

	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	cbs, ok := p.Hooks[eventType]
	if !ok || len(cbs) == 0 {
		return nil // No callback registered for this event type
	}

	// Execute with timeout
	ctx, cancel := context.WithTimeout(context.Background(), DefaultHookTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		for _, cb := range cbs {
			select {
			case <-ctx.Done():
				done <- fmt.Errorf("hook execution timed out for plugin %s", name)
				return
			default:
				if err := cb(payload); err != nil {
					done <- fmt.Errorf("hook failed in plugin %s: %w", name, err)
					return
				}
			}
		}
		done <- nil
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("plugin %s hook execution timed out", name)
	}
}

// GetPlugins returns a list of registered plugin info.
func (pm *PluginManager) GetPlugins() []PluginInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	result := make([]PluginInfo, 0, len(pm.internalPlugins))
	for _, p := range pm.internalPlugins {
		info := PluginInfo{
			Name:        p.Name,
			Version:     p.Version,
			Description: p.Description,
			Author:      p.Author,
			Type:        p.Type,
			Enabled:     true, // All registered plugins are enabled by default
			Hooks:       getEventNames(p.Hooks),
		}
		result = append(result, info)
	}

	return result
}

// IsPluginRegistered checks if a plugin is currently registered.
func (pm *PluginManager) IsPluginRegistered(name string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	_, exists := pm.internalPlugins[name]
	return exists
}

// GetExternalLoader returns the external plugin loader for direct access.
func (pm *PluginManager) GetExternalLoader() *ExternalPluginLoader {
	return pm.externalLoader
}

// ListExternalPlugins returns all loaded external plugins.
func (pm *PluginManager) ListExternalPlugins() []*ExternalPluginInstance {
	return pm.externalLoader.ListPlugins()
}

// HealthCheck verifies all plugins are healthy.
func (pm *PluginManager) HealthCheck() map[string]error {
	errors := make(map[string]error)
	
	// Check internal plugins (they're always running, so just mark them as healthy)
	for name := range pm.internalPlugins {
		errors[name] = nil // Healthy by definition for internal plugins
	}
	
	// Check external plugins
	extErrors := pm.externalLoader.HealthCheck()
	for name, err := range extErrors {
		errors[name] = err
	}

	return errors
}

// getEventNames converts EventType map keys to a list of strings.
func getEventNames(hooks map[EventType][]HookCallback) []string {
	result := make([]string, 0, len(hooks))
	for eventType := range hooks {
		result = append(result, string(eventType))
	}
	return result
}

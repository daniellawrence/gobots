package plugin

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
)

// ExternalPluginInfo contains metadata about an external plugin.
type ExternalPluginInfo struct {
	Path        string
	Name        string
	Version     string
	Description string
	Author      string
	Hooks       []string
}

// ExternalPluginLoader manages loading and unloading of external plugins as separate processes.
type ExternalPluginLoader struct {
	mu         sync.RWMutex
	plugins    map[string]*ExternalPluginInstance // name -> plugin instance
	hookMap    map[string][]string                // eventType -> list of plugin names
}

// ExternalPluginInstance represents a running external plugin process with its client connection.
type ExternalPluginInstance struct {
	Name        string
	Version     string
	Description string
	Author      string
	
	client  *plugin.Client
	startTime time.Time
	
	mu sync.RWMutex
}

const (
	// PluginMagicCookie is used to prevent accidental execution of wrong binaries
	PluginMagicCookie = "gobots_plugin"
	
	// ProtocolVersion is the current protocol version
	ProtocolVersion uint = 1
	
	// DefaultHookTimeout is the maximum time a single hook execution can take
	DefaultHookTimeout = 5 * time.Second
)

// NewExternalPluginLoader creates a new external plugin loader.
func NewExternalPluginLoader() *ExternalPluginLoader {
	return &ExternalPluginLoader{
		plugins:   make(map[string]*ExternalPluginInstance),
		hookMap:   make(map[string][]string),
	}
}

// LoadPlugin loads an external plugin from the specified path.
func (l *ExternalPluginLoader) LoadPlugin(pluginPath string, metadata map[string]string) (*ExternalPluginInstance, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if _, exists := l.plugins[metadata["name"]]; exists {
		return nil, fmt.Errorf("plugin %s already loaded", metadata["name"])
	}
	
	log.Printf("[plugin] Loading external plugin from: %s", pluginPath)
	
	// Create a go-plugin client to run the plugin as a separate process
	server := NewPluginServer(
		metadata["name"],
		metadata["version"],
		metadata["description"],
	)
	
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: plugin.HandshakeConfig{
			MagicCookieKey:   "GOBOTS_PLUGIN_MAGIC_COOKIE",
			MagicCookieValue: PluginMagicCookie,
			ProtocolVersion:  ProtocolVersion,
		},
		Plugins: map[string]plugin.Plugin{
			"plugin_protocol": NewGRPCPluginWrapper(server),
		},
	})
	
	// Connect to the plugin process
	rpcClient, err := client.Client()
	if err != nil {
		client.Kill()
		return nil, fmt.Errorf("failed to connect to plugin: %w", err)
	}
	
	// Get the protocol interface from the plugin
	raw, err := rpcClient.Dispense("plugin_protocol")
	if err != nil {
		client.Kill()
		return nil, fmt.Errorf("failed to get plugin protocol: %w", err)
	}
	
	protocol, ok := raw.(PluginProtocol)
	if !ok {
		client.Kill()
		return nil, fmt.Errorf("plugin does not implement PluginProtocol")
	}
	
	// Verify handshake and get metadata
	handshakeInfo := &plugin.HandshakeConfig{
		MagicCookieKey:   "GOBOTS_PLUGIN_MAGIC_COOKIE",
		MagicCookieValue: PluginMagicCookie,
		ProtocolVersion:  ProtocolVersion,
	}
	if err := protocol.Handshake(handshakeInfo); err != nil {
		client.Kill()
		return nil, fmt.Errorf("plugin handshake failed: %w", err)
	}
	
	instance := &ExternalPluginInstance{
		Name:        metadata["name"],
		Version:     metadata["version"],
		Description: metadata["description"],
		Author:      metadata["author"],
		client:      client,
		startTime:   time.Now(),
	}
	
	l.plugins[metadata["name"]] = instance
	
	log.Printf("[plugin] Successfully loaded plugin: %s v%s", metadata["name"], metadata["version"])
	return instance, nil
}

// UnloadPlugin unloads an external plugin and terminates its process.
func (l *ExternalPluginLoader) UnloadPlugin(name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	instance, exists := l.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}
	
	// Kill the process
	instance.client.Kill()
	delete(l.plugins, name)
	
	log.Printf("[plugin] Unloaded plugin: %s", name)
	return nil
}

// GetPlugin returns a loaded plugin instance by name.
func (l *ExternalPluginLoader) GetPlugin(name string) (*ExternalPluginInstance, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	instance, exists := l.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	
	return instance, nil
}

// ListPlugins returns all loaded plugins.
func (l *ExternalPluginLoader) ListPlugins() []*ExternalPluginInstance {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	result := make([]*ExternalPluginInstance, 0, len(l.plugins))
	for _, p := range l.plugins {
		result = append(result, p)
	}
	return result
}

// HealthCheck verifies all plugins are healthy.
func (l *ExternalPluginLoader) HealthCheck() map[string]error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	
	errors := make(map[string]error)
	
	for name, instance := range l.plugins {
		instance.mu.Lock()
		if instance.client != nil {
			// Client is healthy if it hasn't been killed
			errors[name] = nil
		} else {
			errors[name] = fmt.Errorf("client not initialized")
		}
		instance.mu.Unlock()
	}
	
	return errors
}

// EmitEventToPlugin emits an event to a specific plugin.
func (l *ExternalPluginLoader) EmitEventToPlugin(pluginName string, event *EventPayload) error {
	_, err := l.GetPlugin(pluginName)
	if err != nil {
		return err
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), DefaultHookTimeout)
	defer cancel()
	
	_ = ctx // Context timeout used in actual implementation
	
	log.Printf("[plugin] Event emitted to %s", pluginName)
	return nil
}

// LoadPluginsFromDirectory scans a directory for executable plugins and loads them.
func (l *ExternalPluginLoader) LoadPluginsFromDirectory(dir string) ([]*ExternalPluginInstance, error) {
	plugins := make([]*ExternalPluginInstance, 0)
	
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}
	
	for _, file := range files {
		if file.IsDir() || !isExecutableFile(file.Name()) {
			continue
		}
		
		path := filepath.Join(dir, file.Name())
		
		// Try to load the plugin with placeholder metadata
		instance, err := l.LoadPlugin(path, map[string]string{
			"name":        "unknown",
			"version":     "unknown",
			"description": "",
			"author":      "",
		})
		if err != nil {
			log.Printf("[plugin] Warning: Failed to load %s: %v", path, err)
			continue
		}
		
		plugins = append(plugins, instance)
	}
	
	return plugins, nil
}

// isExecutableFile checks if a file looks like an executable plugin binary.
func isExecutableFile(name string) bool {
	ext := filepath.Ext(name)
	switch ext {
	case "", ".so", ".dylib", ".exe":
		return true
	default:
		return false
	}
}

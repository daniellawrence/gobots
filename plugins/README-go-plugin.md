# Go Plugin System with hashicorp/go-plugin

This document describes the plugin system implementation using [hashicorp/go-plugin](https://github.com/hashicorp/go-plugin).

## Overview

The plugin system has been refactored to use go-plugin, which provides:
- **Process isolation**: External plugins run as separate processes for better crash isolation and security
- **Language agnostic**: Plugins can theoretically be written in any language that supports gRPC
- **Version negotiation**: Automatic protocol version compatibility checking
- **Secure communication**: RPC-based communication with proper typing

## Architecture

### Internal Plugins (In-Process)
Internal plugins like `sound_effect` run within the main gobots process. They are simple and fast but share the same memory space as the host application.

**Location**: `plugins/sound_effect/`

These plugins use a simpler registration mechanism:
```go
import sound_effect "gobots/plugins/sound_effect"

pluginManager := plugin.NewPluginManager()
soundPlugin := sound_effect.NewSoundEffectPlugin()
pluginManager.Register(soundPlugin)
```

### External Plugins (Out-of-Process)
External plugins run as separate processes and communicate via gRPC. They are discovered automatically from `~/.gobots/plugins/`.

**Location**: Examples in `examples/plugin-example/`

## Creating External Plugins

To create a new external plugin:

1. **Create your plugin source file**:
```go
package main

import (
    "context"
    "log"
    
    gobotsplugin "gobots/internal/plugin"
)

func main() {
    server := gobotsplugin.NewPluginServer(
        "my-plugin",           // Plugin name
        "1.0.0",               // Version
        "My awesome plugin",   // Description
    )
    
    // Register hook callbacks for events you want to handle
    server.RegisterHookCallback(gobotsplugin.EventChatEnd, func(payload *gobotsplugin.EventPayload) error {
        log.Printf("Chat ended: %s", payload.SessionID)
        return nil
    })
    
    // Use go-plugin.Serve to expose the RPC interface
    plugin.Serve(&plugin.ServeConfig{...})
}
```

2. **Build as executable**:
```bash
go build -o my-plugin .
```

3. **Place in plugins directory**:
```bash
cp my-plugin ~/.gobots/plugins/
```

## Available Event Types

Plugins can subscribe to these events:

- `chat_start` - Before a chat request is sent
- `request_sent` - After request is sent, waiting for response  
- `response_chunk` - When streaming chunks are received
- `response_complete` - When full response is ready
- `chat_end` - After complete chat session (most common)
- `ui_update` - UI update notifications
- `security_warning` - Security-related events

## Event Payload Structure

```go
type EventPayload struct {
    Type      EventType             // The event type
    Timestamp time.Time             // When the event occurred
    Provider  string                // Provider name that triggered event
    SessionID string                // Unique session identifier
    Data      map[string]interface{} // Event-specific data
    Context   map[string]string     // Shared context across hooks
}
```

## Security Considerations

- External plugins run as separate processes for crash isolation
- Use the permission system to restrict plugin capabilities (audio, filesystem, network)
- Review all third-party plugins before enabling them in production
- Keep your custom plugins up to date with security patches

## Plugin Manifest Format (Optional)

For better discoverability and metadata:

```json
{
    "name": "my-plugin",
    "version": "1.0.0",
    "description": "My awesome plugin",
    "author": "Your Name",
    "format": "go_plugin",
    "file": "my-plugin",
    "hooks": ["chat_end", "response_complete"],
    "permissions": [],
    "security_level": "low"
}
```

## Example Plugin

See `examples/plugin-example/` for a complete working example of an external plugin.

## Migration Notes

- The old internal plugin loader has been removed
- External plugins now use the go-plugin framework
- Built-in plugins (like sound_effect) are registered explicitly in main.go
- All providers implement the required Provider interface including ModelList method

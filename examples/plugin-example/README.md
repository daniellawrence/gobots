# Go Plugin Example for Gobots

This directory contains an example of how to create an external plugin using go-plugin.

## Building the Plugin

```bash
cd examples/plugin-example
go build -o ../..//plugins/example-logger .
```

The resulting binary can be placed in `~/.gobots/plugins/` and will be automatically discovered by gobots.

## Creating Your Own Plugin

To create a new plugin, follow these steps:

1. **Create your plugin source file** - This should implement the plugin interface using go-plugin
2. **Build it as an executable** - The plugin runs as a separate process for isolation
3. **Register event hooks** - Subscribe to events you want to handle
4. **Place in plugins directory** - gobots will discover and load it automatically

### Example Plugin Structure

```go
package main

import (
    "context"
    "log"
    
    "gobots/internal/plugin"
    "github.com/hashicorp/go-plugin"
)

func main() {
    // Create plugin server with metadata
    server := plugin.NewPluginServer(
        "my-plugin",           // Plugin name
        "1.0.0",               // Version
        "My awesome plugin",   // Description
    )
    
    // Register hook callbacks for events you want to handle
    server.RegisterHookCallback(plugin.EventChatEnd, func(payload *plugin.EventPayload) error {
        log.Printf("Chat ended: %s", payload.SessionID)
        return nil
    })
    
    // Start the go-plugin server
    plugin.Serve(&plugin.ServeConfig{
        HandshakeConfig: plugin.HandshakeConfig{
            MagicCookieKey:   "GOBOTS_PLUGIN_MAGIC_COOKIE",
            MagicCookieValue: plugin.PluginMagicCookie,
            Version:          plugin.ProtocolVersion,
        },
        Plugins: map[string]plugin.Plugin{
            "plugin_protocol": &plugin.GRPCPlugin{
                GRPCServer: func(s *grpc.Server) {
                    // Register your server with gRPC
                },
                GRPCClient: func(conn *grpc.ClientConn) (interface{}, error) {
                    return plugin.NewPluginProtocolClient(conn), nil
                },
            },
        },
    })
}
```

## Available Event Types

- `chat_start` - Before a chat request is sent
- `request_sent` - After request is sent, waiting for response
- `response_chunk` - When streaming chunks are received
- `response_complete` - When full response is ready
- `chat_end` - After complete chat session
- `ui_update` - UI update notifications
- `security_warning` - Security-related events

## Plugin Manifest (Optional)

For better discoverability, you can create a `manifest.json` file:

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

## Security Considerations

- Plugins run as separate processes for isolation
- Use the permission system to restrict plugin capabilities
- Review all plugins before enabling them in production
- Keep your plugins up to date with security patches

# Gobots Plugin System

Gobots supports an extensible plugin system that allows third-party developers to add custom functionality through event hooks.

## Overview

Plugins can subscribe to chat lifecycle events and modify behavior, enhance UI, track usage, or provide other features without modifying the core application.

## Plugin Architecture

### Event Types

Plugins can hook into these events:

| Event | When It Fires |
|-------|---------------|
| `chat_start` | Before a request is sent to the AI provider |
| `request_sent` | After request completes, waiting for response |
| `response_chunk` | For each streaming chunk received (when enabled) |
| `response_complete` | When full response is ready |
| `chat_end` | After complete chat session ends |

### Plugin Manifest Format

Each plugin must include a `manifest.json`:

```json
{
  "name": "sound-effect",
  "version": "1.0.0",
  "description": "Plays sound effects on chat events",
  "author": "Your Name",
  "license": "MIT",
  "format": "go_plugin",
  "file": "plugin.so",
  "hooks": ["chat_end"],
  "permissions": ["audio"],
  "security_level": "low"
}
```

### Security Levels

| Level | Description | User Action Required |
|-------|-------------|---------------------|
| `low` | Read-only access (logs, metrics) | None |
| `medium` | Can modify chat content | Confirmation on first use |
| `high` | Full system access | Explicit enable required |

## Plugin Formats

### Go Plugins (.so/.dylib) - Recommended

Native performance with full type safety. Requires compilation.

**Example Structure:**
```bash
~/.gobots/plugins/
├── sound_effect/
│   ├── manifest.json
│   └── plugin.so          # Compiled shared library
```

### WASM Plugins (Coming Soon)

Platform-independent, sandboxed execution.

### Python Scripts (Coming Soon)

Easy to write and modify without compilation.

## Plugin Lifecycle

1. **Discovery**: On startup, gobots scans `~/.gobots/plugins/` for manifest files
2. **Validation**: Checks format, permissions, and security requirements
3. **Loading**: Loads plugin binary/script into memory
4. **Registration**: Registers event hooks with the plugin manager
5. **Execution**: When events fire, registered plugins receive callbacks

## Writing a Plugin (Go)

```go
package main

import (
	"gobots/internal/plugin"
)

func init() {
	plugin.Register(&plugin.PluginInstance{
		Name:      "my-plugin",
		Version:   "1.0.0",
		Description: "My custom plugin",
		Hooks: map[plugin.EventType][]plugin.HookCallback{
			plugin.EventChatEnd: {onChatEnd},
		},
	})
}

func onChatEnd(payload *plugin.EventPayload) error {
	endData := payload.Data.(*plugin.ChatEndPayload)
	log.Printf("Session complete: %d tokens, %.2fs duration", 
		endData.TotalTokens, endData.Duration.Seconds())
	return nil
}
```

## Event Payloads

Each event type carries specific data:

### ChatStartPayload
```go
type ChatStartPayload struct {
	Request *types.ChatRequest
	BotName string  // Active bot persona name
	Level   string  // Bot level (jr/sr)
}
```

### ResponseChunkPayload
```go
type ResponseChunkPayload struct {
	Response    *types.ChatResponse
	TokensSoFar int64
	StreamPos   int
}
```

### ChatEndPayload
```go
type ChatEndPayload struct {
	SessionID     string
	Duration      time.Duration
	TotalTokens   int64
	MessageCount  int
	ProviderName  string
	Success       bool
	Error         error
}
```

## Best Practices

1. **Keep hooks fast**: Each hook has a 5-second timeout
2. **Don't panic**: Return errors instead of panicking
3. **Use context**: Share data via `payload.Context` map
4. **Respect permissions**: Don't access resources outside your declared permissions
5. **Log appropriately**: Use the plugin manager's logging for consistency

## Troubleshooting

### Plugin not loading?

Check logs for:
- Missing manifest.json
- Unsupported format
- Invalid permissions
- File not found

### Hook not firing?

Verify:
- Event type is correct
- Plugin is enabled (check plugins.json registry)
- No errors occurred during registration

## Future Enhancements

- WASM plugin support with sandboxed execution
- Python/Lua script plugins
- Hot-reload for development
- Plugin marketplace integration
- Signed plugins for enhanced security

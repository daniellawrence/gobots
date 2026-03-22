# Agent Guidelines for Gobots

This document provides guidelines for AI agents working on the **Gobots** repository - a Go framework for building interactive terminal-based bots using Bubble Tea and Charm Terminal libraries.

## Project Overview

**Gobots** enables creating rich, interactive terminal applications with:
- Real-time UI updates via Bubble Tea (TUI)
- AI provider integrations (LM Studio, OpenAI, Anthropic)
- Plugin system for extensibility
- Tool calling capabilities
- Configuration management via Viper

## Technology Stack

- **Language**: Go 1.26+
- **Core Framework**: Bubble Tea (`github.com/charmbracelet/bubbletea`)
- **UI Components**: Bubbles, Lipgloss
- **Configuration**: Viper with YAML support
- **Plugin System**: Go plugins (runtime loading)

## Repository Structure

```
├── cmd/                  # CLI entry points and main executables
├── bots/                 # Bot implementations and configurations
│   ├── bot/             # Core bot types
│   ├── config/          # Bot configuration schemas
│   ├── logger/          # Logging utilities
│   ├── plugin/          # Plugin management
│   ├── providers/       # AI provider integrations
│   │   └── api-types/   # API client implementations
│   ├── tool/            # Tool calling system
│   ├── tui/             # Terminal UI components
│   └── ui/              # Layout and styling utilities
├── examples/             # Example bot implementations
├── internal/             # Private framework packages (same as bots/)
├── plugins/              # Built-in plugins
│   ├── README.md        # Plugin system documentation
│   └── sound_effect/    # Audio feedback plugin example
├── scripts/              # Utility and build scripts
├── .gobots/              # Default configuration files
├── artifacts/            # Generated outputs
└── logs/                 # Runtime log files
```

## Key Components

### 1. Bot Core (`bots/bot/`)
- `Bot` struct: Main bot controller
- Handles lifecycle (init, run, shutdown)
- Manages plugin and tool loading

### 2. AI Providers (`bots/providers/`)
Supports multiple LLM backends:
- **LM Studio** - Local model hosting
- **OpenAI API** - Cloud-based models
- **Anthropic API** - Claude models

Provider pattern allows easy addition of new providers via `internal/providers/provider/interface.go`.

### 3. Plugin System (`bots/plugin/`)
Plugin architecture for extensibility:
- Runtime loading of Go plugins
- Event-driven plugin protocol
- See `plugins/README.md` for details

Example plugins:
- `sound_effect/` - Audio feedback on events

### 4. Tools (`bots/tool/`)
Tool calling framework for function execution:
- Tool manager with registration/deregistration
- Safe tool invocation via caller

### 5. TUI (`bots/tui/`)
Terminal UI components built with Bubble Tea:
- `input.go` - Input handling (key bindings, text entry)
- `output.go` - Rich output rendering
- `tui.go` - Main application loop

### 6. Configuration (`bots/config/`)
Configuration management using Viper:
- YAML configuration loading
- Environment variable overrides
- See `.gobots/config.yaml.example` for structure

## Development Guidelines

### Adding a New AI Provider

1. Define API types in `internal/providers/api-types/<provider>/`
2. Implement client in `internal/providers/<provider>/`
3. Create provider wrapper in `bots/providers/<provider>/`
4. Register factory in the appropriate location
5. Update configuration schema to include provider settings

### Creating a Plugin

1. Follow the plugin protocol defined in `internal/plugin/protocol.go`
2. Implement required interfaces (EventEmitter, etc.)
3. Place in `plugins/<plugin-name>/` directory
4. Document in `plugins/README.md`
5. Test with `go build -buildmode=plugin`

### Building TUI Components

1. Use Bubble Tea's Model-View-Update pattern
2. Leverage Bubbles components for common elements (lists, text input)
3. Style with Lipgloss for consistent theming
4. Handle keyboard events via key bindings in `tui/input.go`

### Configuration Best Practices

1. Define schemas in `bots/config/`
2. Use environment variables for secrets
3. Load from `.env`, then `.gobots/config.yaml`
4. Validate configuration on startup

## Testing

Run tests with:
```bash
go test ./... -v
```

For specific packages:
```bash
# Test bot core
go test ./bots/bot/ -v

# Test providers
go test ./bots/providers/... -v

# Test plugins
go test ./internal/plugin/ -v
```

## Common Tasks

### Adding a New Tool

1. Define tool signature in `internal/tool/types.go`
2. Implement tool logic in a separate file
3. Register with `ToolManager` using `manager.Register()`
4. Document available tools for users

### Modifying UI Layout

1. Update layout definitions in `bots/ui/layout.go`
2. Adjust styling in `bots/ui/terminal.go`
3. Test across different terminal sizes
4. Consider accessibility (color contrast, key navigation)

### Debugging Runtime Issues

Check logs in the `logs/` directory:
```bash
# View recent logs
tail -f logs/*.log

# Search for errors
grep "error" logs/*.log
```

Enable verbose logging via configuration:
```yaml
logger:
  level: debug
```

## Dependencies to Know

- **Bubble Tea**: Core TUI framework (model-view-update pattern)
- **Bubbles**: Pre-built components (text input, list, table)
- **Lipgloss**: Terminal styling and colors
- **Viper**: Configuration loading with multiple sources
- **Go Plugin Runtime**: Dynamic plugin loading

## Code Style

- Follow standard Go formatting (`go fmt`, `go vet`)
- Use meaningful variable names (English)
- Document public APIs with godoc comments
- Keep functions focused and small (< 50 lines where possible)

## Contributing

When making changes:
1. Update documentation in this file if needed
2. Add/update tests for new functionality
3. Ensure backward compatibility when possible
4. Update example bots to demonstrate new features

## Related Documentation

- [README.md](./README.md) - Project overview and getting started
- [plugins/README.md](./plugins/README.md) - Plugin system details
- [examples/](./examples/) - Example implementations
- `.gobots/config.yaml.example` - Configuration template

Archived - I am no longer working on this project.

# Gobots

A Go framework for building interactive bots using Bubble Tea and Charm Terminal libraries.

## Overview

Gobots provides a simple way to create terminal-based bots with features like:
- Interactive text processing
- Real-time updates
- User input handling
- Rich terminal output

## Project Structure

```
├── cmd/          # CLI entry points
├── internal/     # Internal packages
├── bots/         # Bot implementations
├── examples/     # Example bot code
├── scripts/      # Utility scripts
├── artifacts/    # Generated outputs
└── logs/         # Log files
```

## Dependencies

The project uses Go 1.26+ and includes the following main dependencies:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI library
- [Bubbles](https://github.com/charmbracelet/bubbles) - Bubble Tea components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Viper](https://github.com/spf13/viper) - Configuration management

## Getting Started

```bash
# Clone the repository
git clone https://github.com/daniellawrence/gobots.git

# Install dependencies
go mod download

# Run examples
go run cmd/example/main.go
```

## Examples

See the `examples/` directory for working bot implementations.

## License

MIT License - 2026 (Daniel Lawrence)

# Configuration System

This package provides a flexible configuration management system using [spf13/viper](https://github.com/spf13/viper).

## Configuration File Format

Configuration is stored in `.gobots/config.yaml` with the following structure:

```yaml
providers:
  desktop:
    api: "openai-completions"
    baseUrl: "http://10.1.1.2:1234/v1"
    apiKey: "sk-lm-npUUcbEH:FjcM8fJ6ujom4LJJCnbl"
    authHeader: true
    reasoning: false
    models:
      - id: "qwen/qwen3.5-9b"

  mac:
    api: "openai-completions"
    baseUrl: "http://10.1.1.40:1234/v1"
    apiKey: "sk-lm-qiM2luue:73ua0kb9E9NXfNfwMi70"
    authHeader: true
    reasoning: false
    models:
      - id: "qwen/qwen3.5-35b-a3b"
```

## Supported Fields

### Provider Configuration

| Field | Type | Description |
|-------|------|-------------|
| `api` | string | API type identifier (e.g., "openai-completions") |
| `baseUrl` | string | Base URL for the LLM API endpoint |
| `apiKey` | string | API key for authentication |
| `authHeader` | bool | Whether to include Authorization header |
| `reasoning` | bool | Enable reasoning mode (if supported) |
| `models` | array[] | List of available models |

### Model Configuration

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique model identifier |

## Usage Examples

### Loading Configuration

```go
package main

import (
    "fmt"
    
    "gobots/internal/config"
)

func main() {
    // Load from default path (.gobots/config.yaml or ~/.gobots/config.yaml)
    cfg, err := config.LoadDefault()
    if err != nil {
        panic(err)
    }
    
    // List available providers
    providers := cfg.ListProviders()
    fmt.Println("Available providers:", providers)
    
    // Get specific provider configuration
    desktopProvider := cfg.GetProvider("desktop")
    if desktopProvider != nil {
        fmt.Printf("Desktop API: %s\n", desktopProvider.API)
        fmt.Printf("Desktop URL: %s\n", desktopProvider.BaseURL)
    }
    
    // List available models for a provider
    models := cfg.ListModels("desktop")
    fmt.Println("Available models:", models)
    
    // Check if provider exists
    if cfg.HasProvider("mac") {
        fmt.Println("Mac provider is configured")
    }
}
```

### Creating a Client from Configuration

```go
package main

import (
    "gobots/internal/config"
    "gobots/internal/providers/lmstudio"
)

func main() {
    cfg, _ := config.LoadDefault()
    
    // Create client using provider configuration
    client, err := lmstudio.NewFromConfig(cfg, "desktop", "")
    if err != nil {
        panic(err)
    }
    
    // Or specify a particular model
    client, err = lmstudio.NewFromConfig(cfg, "mac", "qwen/qwen3.5-35b-a3b")
}
```

### Programmatic Configuration

```go
package main

import (
    "gobots/internal/config"
)

func main() {
    // Create configuration programmatically
    cfg := &config.Config{
        Providers: config.Providers{
            "custom": config.ProviderConfig{
                API:      "openai-completions",
                BaseURL:  "http://localhost:1234/v1",
                APIKey:   "my-api-key",
                AuthHeader: true,
                Reasoning: false,
                Models: []config.ModelConfig{
                    {ID: "custom-model-1"},
                    {ID: "custom-model-2"},
                },
            },
        },
    }
}
```

## Configuration File Locations

The configuration loader searches for `.gobots/config.yaml` in the following locations (in order):

1. Current working directory
2. User home directory (`~/.gobots/config.yaml`)

You can also specify a custom path using `config.Load(path)`.

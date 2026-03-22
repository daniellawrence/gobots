// Package main provides the entry point for the gobots TUI application.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/spf13/viper"

	"gobots/internal/bot"
	"gobots/internal/config"
	"gobots/internal/logger"
	"gobots/internal/plugin"
	"gobots/internal/providers/provider"
	"gobots/internal/providers/api-types/lmstudio"
	"gobots/internal/providers/types"
	"gobots/internal/tool"
	"gobots/internal/tui"
	sound_effect "gobots/plugins/sound_effect"
)

func main() {
	// Parse command-line flags (long: --flag, short: -l, -k, etc.)
	var (
		lmstudioURL string
		apiKey      string
		authHeader  bool = true
		prompt      string
		logDir      string
		configFile  string = ".gobots/config.yaml"
		botPath     string
		level       string
		enableTools bool = false
	)

	flag.StringVar(&lmstudioURL, "lm", "", "LMStudio Chat API URL")
	flag.StringVar(&apiKey, "key", "", "LMStudio API key for authentication")
	flag.BoolVar(&authHeader, "auth-header", true, "Use Bearer token in Authorization header (required by some LMStudio versions)")
	flag.StringVar(&prompt, "prompt", "", "Send a prompt and return response without TUI")
	flag.StringVar(&logDir, "log-dir", logger.DefaultLogDir(), "Directory to store session logs")
	flag.StringVar(&configFile, "config", ".gobots/config.yaml", "Path to configuration file")
	flag.StringVar(&botPath, "bot", "", "Bot persona file (YAML frontmatter + markdown)")
	flag.StringVar(&level, "level", "", "Override bot level: jr (fast models) or sr (slow thinking). Overrides bot config.")
	flag.BoolVar(&enableTools, "tools", false, "Enable tool calling support")

	// Short flags (-l/-L, -k, -p, -c, -b, -v)
	flag.StringVar(&lmstudioURL, "l", lmstudioURL, "LMStudio Chat API URL")
	flag.StringVar(&apiKey, "k", apiKey, "LMStudio API key for authentication")
	flag.BoolVar(&authHeader, "a", authHeader, "Use Bearer token in Authorization header (required by some LMStudio versions)")
	flag.StringVar(&prompt, "p", prompt, "Send a prompt and return response without TUI")
	flag.StringVar(&logDir, "d", logDir, "Directory to store session logs")
	flag.StringVar(&configFile, "c", configFile, "Path to configuration file")
	flag.StringVar(&botPath, "b", botPath, "Bot persona file (YAML frontmatter + markdown)")
	flag.StringVar(&level, "v", level, "Override bot level: jr (fast models) or sr (slow thinking). Overrides bot config.")
	flag.BoolVar(&enableTools, "t", enableTools, "Enable tool calling support")

	// Parse flags
	flag.Parse()

	// If --prompt is provided, run in non-interactive mode
	if prompt != "" {
		runPromptMode(lmstudioURL, apiKey, authHeader, prompt, logDir, configFile, botPath, level, enableTools)
		return
	}

	// Load config for TUI mode (same logic as runPromptMode)
	var url, key string
	cfg, err := loadConfig(configFile)
	if err != nil {
		log.Printf("Warning: Failed to load config from %s: %v", configFile, err)
	} else if cfg != nil && len(cfg.Providers) > 0 {
		// Get first available provider (default is "desktop")
		provider := cfg.GetProvider("desktop")
		if provider == nil {
			// Try "mac" provider as fallback
			provider = cfg.GetProvider("mac")
		}

		if provider != nil && provider.BaseURL != "" {
			baseURL := provider.BaseURL
			// Avoid double appending /v1 or /chat/completions if already present
			if !hasPathSuffix(baseURL, "/v1") && !hasPathSuffix(baseURL, "/chat/completions") {
				url = baseURL + "/v1/chat/completions"
			} else if hasPathSuffix(baseURL, "/v1") {
				url = baseURL + "/chat/completions"
			} else {
				url = baseURL
			}
			key = provider.APIKey
			log.Printf("Loaded configuration from %s", configFile)
		}
	}

	// Initialize provider client with API key and auth header setting
	var client provider.Provider
	if lmstudioURL != "" {
		client = lmstudio.NewWithAuth(lmstudioURL, apiKey, "", authHeader)
	} else if url != "" {
		client = lmstudio.NewWithAuth(url, key, "", true)
		log.Printf("Using config file for provider configuration")
	} else {
		log.Printf("Warning: No LMStudio URL provided")
		os.Exit(1)
	}

	// Create TUI model with client reference (dependency injection) and logger
	model, err := tui.NewWithClientAndLogger(client, logDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize TUI: %v\n", err)
		os.Exit(1)
	}

	// Run the Bubble Tea program
	p := tea.NewProgram(model, tea.WithAltScreen())

	// Handle graceful shutdown on signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Printf("Received signal %v, shutting down...", sig)
		p.Quit()
	}()

	// Run the program and handle any errors
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}

	log.Println("Shut down complete")
}

// runPromptMode sends a single prompt and prints the response without starting TUI.
func runPromptMode(url, apiKey string, useAuthHeader bool, userPrompt, logDir, configFile, botPath, overrideLevel string, enableTools bool) {
	// Initialize plugin manager
	pluginManager := plugin.NewPluginManager()

	// Register built-in plugins
	soundPlugin := sound_effect.NewSoundEffectPlugin()
	if err := pluginManager.Register(soundPlugin); err != nil {
		log.Printf("[plugin] Warning: Failed to register sound-effect plugin: %v", err)
	}

	// Load external plugins from ~/.gobots/plugins
	loadExternalPlugins(pluginManager, logDir)

	// Initialize provider client
	var client provider.Provider
	
	// Use provided logDir or fall back to environment variable/default
	if logDir == "" || logDir == logger.DefaultLogDir() {
		envLogDir := os.Getenv("LMSTUDIO_LOG_DIR")
		if envLogDir != "" {
			logDir = envLogDir
		}
	}

	l, err := logger.New(logDir)
	if err != nil {
		log.Printf("Warning: Failed to create logger: %v", err)
		log.Printf("Logs will not be saved. Use -log-dir to specify a valid directory.")
	} else {
		defer l.Close()
	}

	// Load config and select provider if needed
	var selectedProvider string
	var cfg *config.Config
	if (url == "" || apiKey == "") && configFile != "" {
		cfg, err = loadConfig(configFile)
		if err != nil {
			log.Printf("Warning: Failed to load config from %s: %v", configFile, err)
		} else if cfg != nil {
			// Get first available provider (default is "desktop")
			provider := cfg.Providers.GetProvider("desktop")
			if provider == nil {
				// Try "mac" provider as fallback
				provider = cfg.Providers.GetProvider("mac")
			}

			if provider != nil && provider.BaseURL != "" {
				baseURL := provider.BaseURL
				// Avoid double appending /v1 or /chat/completions if already present
				if !hasPathSuffix(baseURL, "/v1") && !hasPathSuffix(baseURL, "/chat/completions") {
					url = baseURL + "/v1/chat/completions"
				} else if hasPathSuffix(baseURL, "/v1") {
					url = baseURL + "/chat/completions"
				} else {
					url = baseURL
				}
				apiKey = provider.APIKey
				selectedProvider = "desktop"
				log.Printf("Loaded configuration from %s", configFile)
			} else if len(cfg.Providers) > 0 {
				// Use any available provider
				for name, p := range cfg.Providers {
					if p.BaseURL != "" {
						baseURL := p.BaseURL
						// Avoid double appending /v1 or /chat/completions if already present
						if !hasPathSuffix(baseURL, "/v1") && !hasPathSuffix(baseURL, "/chat/completions") {
							url = baseURL + "/v1/chat/completions"
						} else if hasPathSuffix(baseURL, "/v1") {
							url = baseURL + "/chat/completions"
						} else {
							url = baseURL
						}
						apiKey = p.APIKey
						selectedProvider = name
						log.Printf("Loaded configuration from %s (provider: %s)", configFile, name)
						break
					}
				}
			}
		}
	}

	// Use provided URL or load from config
	if url == "" {
		log.Printf("Warning: No LMStudio URL provided")
		os.Exit(1)
	}

	client = lmstudio.NewWithAuth(url, apiKey, "", useAuthHeader)

	// Load bot persona if specified
	var persona string
	var botLevel string
	var botName string
	if botPath != "" {
		b, err := bot.Load(botPath)
		if err != nil {
			log.Printf("Warning: Failed to load bot %s: %v", botPath, err)
		} else {
			persona = b.Persona
			botName = b.Name
			// Use override level if provided, otherwise use config level
			botLevel = b.Level
			if overrideLevel != "" {
				botLevel = overrideLevel
				log.Printf("Using overridden level: %s (from -level flag)", botLevel)
			} else {
				log.Printf("Loaded bot persona: %s (%s)", b.Name, b.Level)
			}

			// Show provider + model info based on level if config was loaded
			if selectedProvider != "" && cfg != nil {
				showProviderInfo(selectedProvider, cfg, botLevel)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req := &types.ChatRequest{
		Model:       "default",
		Messages:    []types.Message{{Role: "user", Content: userPrompt}},
		Temperature: 0.7,
		MaxTokens:   1024,
	}

	startTime := time.Now()
	sessionID := fmt.Sprintf("session_%d", time.Now().UnixNano())

	// Log the request payload (contains full API request)
	if l != nil {
		l.LogRequest(&logger.RequestPayload{
			Model:       req.Model,
			Messages:    convertMessagesToLogger(req.Messages),
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
		})
	}

	// Add persona instructions to prompt if loaded
	if persona != "" {
		req.Messages = append([]types.Message{{Role: "system", Content: persona}}, req.Messages...)
		log.Printf("Using bot persona instructions")

		// Warn about jr level bots (fast models) - check actual level being used
		if botLevel == "jr" {
			log.Printf("Note: Bot is using jr level - using fast model responses")
		} else if botLevel == "sr" {
			log.Printf("Bot is configured for sr level - using deep thinking mode")
		}
	}

	// Emit chat_start event to plugins
	pluginManager.Emit(plugin.EventChatStart, &plugin.EventPayload{
		Type:      plugin.EventChatStart,
		SessionID: sessionID,
		Provider:  selectedProvider,
		Data: map[string]interface{}{
			"request": req,
			"bot_name": botName,
			"level":   botLevel,
		},
	})

	var resp *types.ChatResponse
	if enableTools {
		log.Printf("Tool calling enabled")
		mgr := tool.NewManager()
		caller := tool.NewCaller(mgr)
		tools := mgr.List()
		
		resp, err = caller.CallWithLoop(ctx, client, req, tools)
	} else {
		resp, err = client.Chat(ctx, req)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error calling LMStudio API: %v\n", err)
		os.Exit(1)
	}

	if len(resp.Choices) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No response from LMStudio")
		os.Exit(1)
	}

	choice := resp.Choices[0]
	content := choice.Message.Content
	
	// If content is nil but reasoning exists, try to extract meaningful value from reasoning
	if content == nil || fmt.Sprintf("%v", content) == "<nil>" {
		reasoning := choice.Message.Reasoning
		if reasoning != "" {
			// Try to extract quoted file content - look for reasonable length strings (hostnames, values)
			re := regexp.MustCompile(`["']([a-zA-Z0-9_-]{3,25})["']`)
			matches := re.FindAllStringSubmatch(reasoning, -1)
			for _, m := range matches {
				if len(m[1]) > 3 && len(m[1]) < 25 {
					fmt.Println(m[1])
					goto done
				}
			}
			// Fallback to any quoted value
			re2 := regexp.MustCompile(`["']([^"']+)[\"']`)
			matches = re2.FindAllStringSubmatch(reasoning, -1)
			if len(matches) > 0 && len(matches[0]) > 1 {
				fmt.Println(matches[0][1])
			} else {
				fmt.Println(reasoning)
			}
		} else {
			fmt.Println("<no response>")
		}
	} else {
		fmt.Println(content)
	}

	done:

	duration := time.Since(startTime)

	// Log the response payload (contains full API response)
	if l != nil {
		l.LogResponse(convertChatResponseToLogger(resp))
	} else {
		log.Printf("No logger available for session logging")
	}

	// Emit chat_end event to plugins
	endPayload := map[string]interface{}{
		"session_id":    sessionID,
		"duration":      duration.String(),
		"total_tokens":  int64(resp.Usage.PromptTokens + resp.Usage.CompletionTokens),
		"message_count": len(req.Messages) + 1, // Request messages + response
		"provider_name": selectedProvider,
		"success":       true,
	}

	pluginManager.Emit(plugin.EventChatEnd, &plugin.EventPayload{
		Type:      plugin.EventChatEnd,
		SessionID: sessionID,
		Provider:  selectedProvider,
		Data:      endPayload,
	})

	log.Println("Response received successfully")
}

// convertToTypesRequest converts types.ChatRequest for plugin events.
func convertToTypesRequest(req *types.ChatRequest) *types.ChatRequest {
	// Already in correct format, just return as-is
	return req
}

// getLMStudioURL returns the LMStudio URL from environment variable or flag default.
func getLMStudioURL() string {
	if url := os.Getenv("LMSTUDIO_URL"); url != "" {
		return url
	}
	return "http://localhost:1234/v1/chat/completions"
}

// getAPIKey returns the API key from environment variable.
func getAPIKey() string {
	return os.Getenv("LMSTUDIO_API")
}

// loadConfig reads and parses a YAML configuration file.
func loadConfig(configPath string) (*config.Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// showProviderInfo displays the selected provider and model based on bot level.
func showProviderInfo(providerName string, cfg *config.Config, botLevel string) {
	if cfg == nil || cfg.Providers == nil {
		return
	}

	provider := cfg.Providers.GetProvider(providerName)
	if provider == nil {
		return
	}

	// Select model based on level
	modelID := "default"
	if botLevel == "sr" && len(provider.Models) > 0 {
		// Senior level: use first available model (typically larger/slower)
		modelID = provider.Models[0].ID
		log.Printf("Selected model for sr level: %s", modelID)
	} else if botLevel == "jr" && len(provider.Models) > 0 {
		// Junior level: use last available model (typically smaller/faster) or first
		modelID = provider.Models[len(provider.Models)-1].ID
		log.Printf("Selected model for jr level: %s", modelID)
	}

	if botLevel == "" || botLevel == "jr" {
		log.Printf("Using provider: %s (model: %s)", providerName, modelID)
	} else if botLevel == "sr" {
		log.Printf("Using provider: %s with deep-thinking mode (model: %s)", providerName, modelID)
	}
}

// loadExternalPlugins loads third-party plugins from ~/.gobots/plugins.
func loadExternalPlugins(pluginManager *plugin.PluginManager, logDir string) {
	// Determine plugins directory
	pluginsDir := filepath.Join(logDir, "..", "plugins")
	if absLogDir, err := filepath.Abs(logDir); err == nil {
		pluginsDir = filepath.Join(filepath.Dir(absLogDir), "plugins")
	}

	// Try alternative locations
	if _, err := os.Stat(pluginsDir); os.IsNotExist(err) {
		pluginsDir = "~/.gobots/plugins"
		pluginsDir, _ = expandTilde(pluginsDir)
	}

	if pluginsDir == "" || logDir == logger.DefaultLogDir() {
		// Fallback to default location
		homeDir, _ := os.UserHomeDir()
		pluginsDir = filepath.Join(homeDir, ".gobots", "plugins")
	}

	log.Printf("[plugin] Checking for plugins in: %s", pluginsDir)

	// Load external plugins using the new go-plugin loader
	extLoader := pluginManager.GetExternalLoader()
	if extLoader != nil {
		if _, err := extLoader.LoadPluginsFromDirectory(pluginsDir); err != nil {
			log.Printf("[plugin] Warning: Failed to load external plugins from %s: %v", pluginsDir, err)
		}
	}
}

// expandTilde expands ~ to user home directory.
func expandTilde(path string) (string, error) {
	if len(path) > 0 && path[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return path, err
		}
		if len(path) == 1 {
			return homeDir, nil
		}
		return filepath.Join(homeDir, path[1:]), nil
	}
	return path, nil
}

// hasPathSuffix checks if a URL already ends with the given suffix.
func hasPathSuffix(url, suffix string) bool {
	return len(url) >= len(suffix) && url[len(url)-len(suffix):] == suffix
}

// convertMessagesToLogger converts types.Message to logger.Message.
func convertMessagesToLogger(messages []types.Message) []logger.Message {
	result := make([]logger.Message, len(messages))
	for i, msg := range messages {
		result[i] = logger.Message{Role: msg.Role, Content: fmt.Sprintf("%v", msg.Content)}
	}
	return result
}

// convertChatResponseToLogger converts types.ChatResponse to logger.ResponsePayload.
func convertChatResponseToLogger(resp *types.ChatResponse) *logger.ResponsePayload {
	if resp == nil {
		return nil
	}

	choices := make([]logger.Choice, len(resp.Choices))
	for i, choice := range resp.Choices {
		choices[i] = logger.Choice{
			Index:        choice.Index,
			Message:      logger.Message{Role: choice.Message.Role, Content: fmt.Sprintf("%v", choice.Message.Content)},
			Logprobs:     choice.Logprobs,
			FinishReason: choice.FinishReason,
		}
	}

	return &logger.ResponsePayload{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Choices: choices,
		Usage: logger.Usage{
			PromptTokens:     int(resp.Usage.PromptTokens),
			CompletionTokens: int(resp.Usage.CompletionTokens),
			TotalTokens:      int(resp.Usage.TotalTokens),
		},
		SystemFingerprint: resp.SystemFingerprint,
	}
}

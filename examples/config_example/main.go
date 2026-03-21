// Example demonstrating how to use the configuration system with providers.
package main

import (
	"fmt"
	"log"

	"gobots/internal/config"
	"gobots/internal/providers/lmstudio"
)

func main() {
	// Load configuration from default location
	cfg, err := config.LoadDefault()
	if err != nil {
		log.Printf("Warning: Could not load config: %v", err)
		fmt.Println("Running without configuration...")
		return
	}

	fmt.Println("=== Gobots Configuration Example ===")
	fmt.Println()

	// List available providers
	providers := cfg.ListProviders()
	fmt.Printf("Available providers (%d): %v\n\n", len(providers), providers)

	// Iterate through all providers and display their details
	for _, providerName := range providers {
		provider := cfg.GetProvider(providerName)
		if provider == nil {
			continue
		}

		fmt.Printf("Provider: %s\n", providerName)
		fmt.Printf("  API:      %s\n", provider.API)
		fmt.Printf("  BaseURL:  %s\n", provider.BaseURL)
		fmt.Printf("  Auth:     %v\n", provider.AuthHeader)
		fmt.Printf("  Reasoning:%v\n", provider.Reasoning)

		models := cfg.ListModels(providerName)
		if len(models) > 0 {
			fmt.Printf("  Models:   %v\n", models)
		} else {
			fmt.Println("  Models:   (none configured)")
		}
		fmt.Println()
	}

	// Create a client from the default provider
	defaultProvider := cfg.DefaultProviderName()
	fmt.Printf("Creating client using default provider '%s'...\n", defaultProvider)

	client, err := lmstudio.NewFromConfig(cfg, defaultProvider, "")
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	fmt.Printf("Client configured for model: %s\n\n", client.Model)

	// Make a test request (optional - comment out if you just want to see config)
	/*
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		req := &lmstudio.ChatRequest{
			Model:       "default",
			Messages:    []lmstudio.Message{{Role: "user", Content: "Hello!"}},
			Temperature: 0.7,
			MaxTokens:   1024,
		}

		fmt.Println("Making test request...")
		resp, err := client.Chat(ctx, req)
		if err != nil {
			log.Printf("Request failed: %v", err)
			return
		}

		if len(resp.Choices) > 0 {
			fmt.Printf("Response from %s:\n%s\n", resp.Model, resp.Choices[0].Message.Content)
		}
	*/

	fmt.Println("\n=== Configuration loaded successfully! ===")
}

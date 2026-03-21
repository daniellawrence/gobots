// Package bot provides functionality for loading and managing bot personas.
package bot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Bot represents a loaded bot persona configuration.
type Bot struct {
	Name           string   `yaml:"name"`
	Description    string   `yaml:"description"`
	Version        string   `yaml:"version,omitempty"`
	Author         string   `yaml:"author,omitempty"`
	Tags           []string `yaml:"tags,omitempty"`
	SystemPriority string   `yaml:"system-priority,omitempty"`
	Level          string   `yaml:"level,omitempty"` // jr or sr - affects model selection
	Persona        string   `yaml:"-"`               // Persona instructions (after frontmatter)
	filePath       string   `yaml:"-"`               // Path to bot file
}

// Load reads and parses a bot.md file.
func Load(path string) (*Bot, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read bot file: %w", err)
	}

	bot, err := Parse(string(content), absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse bot file: %w", err)
	}

	return bot, nil
}

// Parse parses bot content from a string.
func Parse(content, filePath string) (*Bot, error) {
	bot := &Bot{filePath: filePath}

	parts := strings.SplitN(content, "---\n", 3)
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid bot file: missing YAML frontmatter")
	}

	frontmatter := parts[1]
	bot.Persona = strings.TrimSpace(parts[2])

	if err := yaml.Unmarshal([]byte(frontmatter), &bot); err != nil {
		return nil, fmt.Errorf("failed to unmarshal frontmatter: %w", err)
	}

	// Validate required fields
	if bot.Name == "" {
		return nil, fmt.Errorf("invalid bot file: 'name' field is required")
	}
	if bot.Description == "" {
		return nil, fmt.Errorf("invalid bot file: 'description' field is required")
	}

	// Validate level if provided
	validLevels := map[string]bool{"jr": true, "sr": true}
	if bot.Level != "" && !validLevels[bot.Level] {
		return nil, fmt.Errorf("invalid level '%s': must be 'jr' or 'sr'", bot.Level)
	}

	return bot, nil
}

// IsJR returns true if the bot is configured for junior-level (fast models).
func (b *Bot) IsJR() bool {
	return b.Level == "jr"
}

// IsSR returns true if the bot is configured for senior-level (slow thinking models).
func (b *Bot) IsSR() bool {
	return b.Level == "sr"
}

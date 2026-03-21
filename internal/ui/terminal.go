// Package ui provides terminal utilities for the TUI.
package ui

import (
	"os"
	"strconv"
	"strings"

	"github.com/mattn/go-isatty"
)

// Color represents a terminal color code.
type Color int

const (
	ColorReset   Color = 0
	ColorBlack   Color = 30
	ColorRed     Color = 31
	ColorGreen   Color = 32
	ColorYellow  Color = 33
	ColorBlue    Color = 34
	ColorMagenta Color = 35
	ColorCyan    Color = 36
	ColorGray    Color = 90
)

// Palette contains color definitions for different UI elements.
type Palette struct {
	UserColor      Color // Color for user messages
	AssistantColor Color // Color for assistant/AI messages
	PromptColor    Color // Color for input prompt
	BorderColor    Color // Color for borders and frames
	ErrorColor     Color // Color for error messages
}

// DefaultPalette returns the default color palette.
func DefaultPalette() Palette {
	return Palette{
		UserColor:      ColorCyan,
		AssistantColor: ColorGreen,
		PromptColor:    ColorYellow,
		BorderColor:    ColorGray,
		ErrorColor:     ColorRed,
	}
}

// Detect detects terminal capabilities and returns the appropriate palette.
func Detect() Palette {
	// Check if stdout/stderr is a TTY
	isTerminal := isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())

	if !isTerminal {
		// Non-interactive terminal: use no colors
		return Palette{
			UserColor:      ColorReset,
			AssistantColor: ColorReset,
			PromptColor:    ColorReset,
			BorderColor:    ColorReset,
			ErrorColor:     ColorReset,
		}
	}

	// Check for 256-color support via TERM environment variable
	term := os.Getenv("TERM")
	if term != "" && strings.Contains(term, "256") {
		return DefaultPalette()
	}

	// Fallback to basic colors (16-color mode)
	return Palette{
		UserColor:      ColorCyan,
		AssistantColor: ColorGreen,
		PromptColor:    ColorYellow,
		BorderColor:    ColorGray,
		ErrorColor:     ColorRed,
	}
}

// Foreground returns the ANSI escape sequence for a foreground color.
func (p Palette) Foreground(c Color) string {
	if c == ColorReset {
		return ""
	}
	return "\x1b[" + strconv.Itoa(int(c)) + "m"
}

// Background returns the ANSI escape sequence for a background color.
func (p Palette) Background(c Color) string {
	if c == ColorReset {
		return ""
	}
	return "\x1b[" + strconv.Itoa(int(40+c-30)) + "m"
}

// Reset returns the ANSI reset sequence.
func Reset() string {
	return "\x1b[0m"
}

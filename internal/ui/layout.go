package ui

import (
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"golang.org/x/term"
)

// Dimensions represents terminal dimensions.
type Dimensions struct {
	Width  int
	Height int
}

// GetDimensions returns the current terminal dimensions.
func GetDimensions() (Dimensions, error) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return Dimensions{}, err
	}
	return Dimensions{Width: width, Height: height}, nil
}

// WatchResize returns a channel that receives terminal resize events.
func WatchResize() <-chan Dimensions {
	ch := make(chan Dimensions)

	go func() {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGWINCH)

		for range signals {
			if dims, err := GetDimensions(); err == nil {
				select {
				case ch <- dims:
				default:
					// Channel full, discard event
				}
			}
		}
	}()

	return ch
}

// BoxDrawing contains box-drawing characters for borders.
type BoxDrawing struct {
	Horizontal  string // Horizontal line (─)
	Vertical    string // Vertical line (│)
	TopLeft     string // Top-left corner (┌)
	TopRight    string // Top-right corner (┐)
	BottomLeft  string // Bottom-left corner (└)
	BottomRight string // Bottom-right corner (┘)
	Cross       string // Cross junction (+) - optional
}

// DefaultBoxDrawing returns standard box-drawing characters.
func DefaultBoxDrawing() BoxDrawing {
	return BoxDrawing{
		Horizontal:  "─",
		Vertical:    "│",
		TopLeft:     "┌",
		TopRight:    "┐",
		BottomLeft:  "└",
		BottomRight: "┘",
	}
}

// DrawBox draws a rectangular border at the specified position with given dimensions.
func DrawBox(x, y, width, height int, drawing BoxDrawing) {
	if width < 2 || height < 2 {
		return
	}

	// Top row
	printAt(x, y, drawing.TopLeft)
	for i := 1; i < width-1; i++ {
		printAt(x+i, y, drawing.Horizontal)
	}
	printAt(x+width-1, y, drawing.TopRight)

	// Middle rows
	for row := 1; row < height-1; row++ {
		printAt(x, y+row, drawing.Vertical)
		printAt(x+width-1, y+row, drawing.Vertical)
	}

	// Bottom row
	printAt(x, y+height-1, drawing.BottomLeft)
	for i := 1; i < width-1; i++ {
		printAt(x+i, y+height-1, drawing.Horizontal)
	}
	printAt(x+width-1, y+height-1, drawing.BottomRight)
}

// printAt prints a character at the given screen position.
func printAt(x, y int, char string) {
	cursorUp(y - 1)
	cursorLeft(x - 1)
	printString(char)
}

// cursorUp moves the cursor up by n lines.
func cursorUp(n int) {
	printString("\x1b[" + strconv.Itoa(n) + "A")
}

// cursorLeft moves the cursor left by n columns.
func cursorLeft(n int) {
	printString("\x1b[" + strconv.Itoa(n) + "D")
}

// printString prints a string to stdout.
func printString(s string) {
	os.Stdout.WriteString(s)
}

package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: Failed to load .env file: %v", err)
	} else {
		log.Println(".env file loaded successfully")
	}
	
	// Load API config after env file is loaded
	loadAPIConfig()
}

var promptFlag = flag.String("prompt", "", "Message to send to the model (instead of interactive mode)")

func main() {
	flag.Parse()

	if *promptFlag != "" {
		fmt.Println("Processing...")
		resp, err := TestSendToAPI(*promptFlag)
		if err != nil {
			log.Fatalf("Error sending message: %v", err)
		}

		var content string
		for _, block := range resp.Content {
			content += block.Text
		}
		fmt.Println(content)
		return
	}

	// Interactive mode
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}

	if err := p.ReleaseTerminal(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to release terminal: %v\n", err)
		os.Exit(1)
	}
}

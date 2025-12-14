package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/atotto/clipboard"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize the MCQ detector
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is required")
	}

	detector := NewMCQDetector(apiKey)
	backlight := NewBacklightController()

	// Test backlight access
	if err := backlight.Test(); err != nil {
		log.Printf("Warning: Backlight control may not work: %v", err)
		log.Println("You may need to run with sudo or configure udev rules")
	}

	fmt.Println("MCQ Backlight Utility Started!")
	fmt.Println("===============================")
	fmt.Println("Select and copy text containing a multiple choice question.")
	fmt.Println("The keyboard backlight will indicate the correct answer:")
	fmt.Println("  - Answer A: All keys bright")
	fmt.Println("  - Answer B: Breathing pattern")
	fmt.Println("  - Answer C: Medium brightness")
	fmt.Println("  - Answer D: Low brightness")
	fmt.Println("Press Ctrl+C to exit.")
	fmt.Println()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Monitor clipboard
	lastClipboard := ""
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down...")
			backlight.Reset()
			return

		case <-ticker.C:
			content, err := clipboard.ReadAll()
			if err != nil {
				continue
			}

			// Check if clipboard content changed and is not empty
			if content != "" && content != lastClipboard {
				lastClipboard = content
				go processClipboard(content, detector, backlight)
			}
		}
	}
}

func processClipboard(text string, detector *MCQDetector, backlight *BacklightController) {
	fmt.Println("\n📋 New clipboard content detected")
	fmt.Printf("Text length: %d characters\n", len(text))

	// Analyze the text
	result, err := detector.AnalyzeText(text)
	if err != nil {
		log.Printf("Error analyzing text: %v", err)
		return
	}

	if !result.IsMCQ {
		fmt.Println("❌ Not a multiple choice question")
		backlight.Reset()
		return
	}

	fmt.Printf("✅ Multiple Choice Question Detected!\n")
	fmt.Printf("   Correct Answer: %s\n", result.Answer)
	if result.Explanation != "" {
		fmt.Printf("   Explanation: %s\n", result.Explanation)
	}

	// Set backlight based on answer
	if err := backlight.SetAnswer(result.Answer); err != nil {
		log.Printf("Error setting backlight: %v", err)
	}
}

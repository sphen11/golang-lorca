package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type BacklightController struct {
	backlightPaths []string
	maxBrightness  int
}

func NewBacklightController() *BacklightController {
	bc := &BacklightController{
		backlightPaths: findBacklightPaths(),
		maxBrightness:  255, // Default, will be updated if we can read it
	}

	// Try to read max brightness
	if len(bc.backlightPaths) > 0 {
		maxPath := filepath.Join(filepath.Dir(bc.backlightPaths[0]), "max_brightness")
		if data, err := os.ReadFile(maxPath); err == nil {
			if max, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				bc.maxBrightness = max
			}
		}
	}

	return bc
}

func findBacklightPaths() []string {
	var paths []string

	// Common keyboard backlight paths
	possiblePaths := []string{
		"/sys/class/leds/*/brightness",
		"/sys/devices/platform/*/leds/*/brightness",
	}

	for _, pattern := range possiblePaths {
		matches, err := filepath.Glob(pattern)
		if err == nil {
			for _, match := range matches {
				// Filter for keyboard-related backlights
				lower := strings.ToLower(match)
				if strings.Contains(lower, "kbd") ||
					strings.Contains(lower, "keyboard") ||
					strings.Contains(lower, "backlight") {
					paths = append(paths, match)
				}
			}
		}
	}

	// If no keyboard-specific backlight found, try screen backlight as fallback
	if len(paths) == 0 {
		screenBacklight := "/sys/class/backlight/intel_backlight/brightness"
		if _, err := os.Stat(screenBacklight); err == nil {
			paths = append(paths, screenBacklight)
		}
	}

	return paths
}

func (bc *BacklightController) Test() error {
	if len(bc.backlightPaths) == 0 {
		return fmt.Errorf("no backlight devices found")
	}

	// Try to read current brightness
	for _, path := range bc.backlightPaths {
		if _, err := os.ReadFile(path); err != nil {
			return fmt.Errorf("cannot read backlight at %s: %w", path, err)
		}
	}

	return nil
}

func (bc *BacklightController) SetAnswer(answer string) error {
	if len(bc.backlightPaths) == 0 {
		return fmt.Errorf("no backlight devices available")
	}

	switch strings.ToUpper(answer) {
	case "A":
		return bc.setPattern("full")
	case "B":
		return bc.setPattern("breathe")
	case "C":
		return bc.setPattern("medium")
	case "D":
		return bc.setPattern("low")
	default:
		return fmt.Errorf("invalid answer: %s", answer)
	}
}

func (bc *BacklightController) Reset() error {
	return bc.setBrightness(bc.maxBrightness / 2)
}

func (bc *BacklightController) setPattern(pattern string) error {
	switch pattern {
	case "full":
		// Answer A: Full brightness
		return bc.setBrightness(bc.maxBrightness)

	case "breathe":
		// Answer B: Breathing pattern (pulse 3 times)
		go func() {
			for i := 0; i < 3; i++ {
				bc.setBrightness(bc.maxBrightness)
				time.Sleep(500 * time.Millisecond)
				bc.setBrightness(bc.maxBrightness / 4)
				time.Sleep(500 * time.Millisecond)
			}
			bc.setBrightness(bc.maxBrightness)
		}()
		return nil

	case "medium":
		// Answer C: Medium brightness
		return bc.setBrightness(bc.maxBrightness * 2 / 3)

	case "low":
		// Answer D: Low brightness
		return bc.setBrightness(bc.maxBrightness / 3)

	default:
		return fmt.Errorf("unknown pattern: %s", pattern)
	}
}

func (bc *BacklightController) setBrightness(value int) error {
	if value < 0 {
		value = 0
	}
	if value > bc.maxBrightness {
		value = bc.maxBrightness
	}

	data := []byte(strconv.Itoa(value))

	var lastErr error
	for _, path := range bc.backlightPaths {
		if err := os.WriteFile(path, data, 0644); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

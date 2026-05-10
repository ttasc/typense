// This file is the entry point for Typo-Defense.
// It parses CLI arguments, initializes the TUI environment,
// and orchestrates the primary real-time Game Loop.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ttasc/ttbox"
)

func main() {
	// 1. CLI Setup
	listThemes := flag.Bool("list", false, "List all available embedded dictionary themes")
	themeName := flag.String("theme", "lang_en", "Name of the embedded theme to use (Default: lang_en)")
	customDict := flag.String("custom", "", "Path to a custom dictionary text file")
	flag.Parse()

	if *listThemes {
		if err := ListEmbeddedThemes(); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// 2. Load Dictionary
	wordMgr, err := LoadWordManager(*themeName, *customDict)
	if err != nil {
		fmt.Printf("Failed to load dictionary: %v\n", err)
		os.Exit(1)
	}

	// 3. Initialize Game State
	state := NewGameState(wordMgr)

	// 4. Initialize Terminal UI (ttbox)
	if err := ttbox.Init(); err != nil {
		fmt.Printf("Error initializing TUI: %v\n", err)
		return
	}
	defer ttbox.Close()

	ttbox.HideCursorFunc() // Hide the blinking cursor for a cleaner UI

	// 5. Real-time Game Loop
	lastTime := time.Now()
	isRunning := true

	for isRunning {
		// Calculate Delta Time (dt) in seconds since the last frame
		now := time.Now()
		dt := now.Sub(lastTime).Seconds()
		lastTime = now

		// Poll for events with a ~33ms timeout (targeting ~30 FPS)
		evt, err := ttbox.PollEventTimeout(33 * time.Millisecond)

		// Sync terminal dimensions with the state to handle dynamic resizing
		termW, termH := ttbox.Size()
		state.TermW = termW
		state.TermH = termH

		// Event Handling
		if err == nil {
			// Auto-pause the game if the terminal window is resized
			// This prevents unfair damage if the window shrinks vertically and enemies suddenly cross the defense line.
			if evt.Type == ttbox.EventResize {
				if state.Status == StatusPlaying {
					state.Status = StatusPaused
				}
			} else if evt.Type == ttbox.EventKey && evt.Key == ttbox.KeyCtrlC {
				isRunning = false
			} else {
				isRunning = handleInput(state, evt)
			}
		}

		// Progress game logic if playing
		if state.Status == StatusPlaying {
			updateLogic(state, dt)
		}

		// Redraw the screen
		render(state)
	}
}

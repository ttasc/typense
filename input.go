// This file handles raw input events and UI navigation logic.
package main

import (
	"unicode"
	"github.com/ttasc/ttbox"
)

// handleInput routes input based on the active Game Status.
// Returns false if the game should completely exit.
func handleInput(gs *GameState, evt ttbox.Event) bool {
	if evt.Type != ttbox.EventKey {
		return true
	}

	switch gs.Status {
	case StatusPlaying:
		return handlePlayingInput(gs, evt)
	case StatusPaused:
		return handlePausedInput(gs, evt)
	case StatusLost:
		return handleGameOverInput(gs, evt)
	}

	return true
}

// handlePlayingInput processes typing combat mechanics.
func handlePlayingInput(gs *GameState, evt ttbox.Event) bool {
	// ESC clears target if locked. If no target, it opens the Pause Menu.
	if evt.Key == ttbox.KeyEscape {
		if gs.Targeted != nil {
			gs.Targeted.TypedChars = 0
			gs.Targeted = nil
		} else {
			gs.Status = StatusPaused
		}
		return true
	}

	if evt.Key == ttbox.KeyBackspace {
		gs.Targeted.TypedChars = 0
		gs.Targeted = nil
		return true
	}

	if evt.Ch == 0 {
		return true
	}

	typedChar := unicode.ToLower(evt.Ch)

	if gs.Targeted != nil {
		target := gs.Targeted
		expectedChar := rune(target.Word[target.TypedChars])
		if typedChar == expectedChar {
			target.TypedChars++
			if target.TypedChars == len(target.Word) {
				destroyEnemy(gs, target)
			}
		} else {
			gs.Combo = 0
		}
		return true
	}

	var bestTarget *Enemy
	var maxD float64 = -1
	for _, enemy := range gs.Enemies {
		if len(enemy.Word) > 0 && rune(enemy.Word[0]) == typedChar {
			if enemy.Y > maxD {
				maxD = enemy.Y
				bestTarget = enemy
			}
		}
	}

	if bestTarget != nil {
		gs.Targeted = bestTarget
		bestTarget.TypedChars = 1
		if bestTarget.TypedChars == len(bestTarget.Word) {
			destroyEnemy(gs, bestTarget)
		}
	} else {
		gs.Combo = 0
	}
	return true
}

// handlePausedInput processes menu navigation when paused.
func handlePausedInput(gs *GameState, evt ttbox.Event) bool {
	if evt.Key == ttbox.KeyEscape {
		gs.Status = StatusPlaying // Resume
		return true
	}

	if evt.Ch != 0 {
		ch := unicode.ToLower(evt.Ch)
		if ch == 'r' {
			gs.Reset() // Restart game
			return true
		}
		if ch == 'q' {
			return false // Quit game
		}
	}
	return true
}

// handleGameOverInput processes the post-game menu.
func handleGameOverInput(gs *GameState, evt ttbox.Event) bool {
	if evt.Key == ttbox.KeyEscape {
		return false // Quit on ESC
	}

	if evt.Ch != 0 {
		ch := unicode.ToLower(evt.Ch)
		if ch == 'r' {
			gs.Reset() // Restart
			return true
		}
		if ch == 'q' {
			return false // Quit
		}
	}
	return true
}

func destroyEnemy(gs *GameState, target *Enemy) {
	basePoints := 10
	gs.Score += basePoints * (gs.Combo + 1)
	gs.Combo++
	for i, enemy := range gs.Enemies {
		if enemy == target {
			gs.Enemies = append(gs.Enemies[:i], gs.Enemies[i+1:]...)
			break
		}
	}
	gs.Targeted = nil
}

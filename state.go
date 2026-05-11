// This file defines the core data structures and state management for Typo-Defense.
// It acts as the single source of truth for the game loop, tracking the player, enemies, and metrics.
package main

// GameStatus represents the current lifecycle state of the game.
type GameStatus int

const (
	StatusPlaying GameStatus = iota
	StatusPaused
	StatusLost
)

// Enemy represents a single zombie/word falling down the screen.
type Enemy struct {
	Word       string
	TypedChars int     // Number of characters the player has successfully typed
	X          float64 // X coordinate on the terminal grid
	Y          float64 // Y coordinate (using float for smooth time-based movement)
	Speed      float64 // Falling speed (cells per second)
}

// GameState holds the entire mutable state of the application.
type GameState struct {
	Status  GameStatus
	WordMgr *WordManager

	Enemies  []*Enemy
	Targeted *Enemy // Pointer to the enemy currently locked on by the player

	Health int
	Score  int
	Combo  int

	Difficulty  float64 // Scales up over time (affects spawn rate and speed)
	SpawnTimer  float64 // Counts down to next spawn
	DamageTimer float64 // Timer for localized UI impact effects when taking damage

	TermW int // Current terminal width
	TermH int // Current terminal height
}

// NewGameState initializes a new session with the provided word manager.
func NewGameState(wm *WordManager) *GameState {
	gs := &GameState{WordMgr: wm}
	gs.Reset()
	return gs
}

// Reset clears the board and restores default stats for a new playthrough.
func (gs *GameState) Reset() {
	gs.Status = StatusPlaying
	gs.Enemies = make([]*Enemy, 0)
	gs.Targeted = nil
	gs.Health = 5
	gs.Score = 0
	gs.Combo = 0
	gs.Difficulty = 1.0
	gs.SpawnTimer = 2.0 // Time until the first enemy spawns
	gs.DamageTimer = 0
}

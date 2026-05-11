// This file implements the core gameplay logic including entity movement,
// spawning mechanics, and collision detection (defending the base).
package main

import (
	"math"
	"math/rand"
)

// updateLogic progresses the game state by one frame.
// It handles enemy spawning, movement based on DeltaTime, and base collisions.
func updateLogic(gs *GameState, dt float64) {
	if gs.DamageTimer > 0 {
		gs.DamageTimer -= dt
	}

	gs.SpawnTimer -= dt
	if gs.SpawnTimer <= 0 {
		spawnEnemy(gs)

		// Balance: Difficulty ramps up slightly after every spawn
		gs.Difficulty += 0.02

		// Balance: The interval between spawns gets shorter, but NEVER drops below 0.45 seconds
		// to ensure the game remains humanly playable.
		nextInterval := 2.5 / gs.Difficulty
		gs.SpawnTimer = math.Max(nextInterval, 0.45)
	}

	for i := len(gs.Enemies) - 1; i >= 0; i-- {
		enemy := gs.Enemies[i]
		enemy.Y += enemy.Speed * dt

		defenseLine := float64(gs.TermH - 3)
		if enemy.Y >= defenseLine {
			gs.Health--
			gs.Combo = 0
			gs.DamageTimer = 0.25

			gs.Enemies = append(gs.Enemies[:i], gs.Enemies[i+1:]...)
			if gs.Targeted == enemy {
				gs.Targeted = nil
			}

			if gs.Health <= 0 {
				gs.Status = StatusLost
			}
		}
	}
}

// spawnEnemy creates a new falling word at a random horizontal position.
func spawnEnemy(gs *GameState) {
	// Require a minimum width to spawn safely
	if gs.TermW < 20 {
		return
	}

	word := gs.WordMgr.GetRandomWord()

	// Balance: Ensure the word fits on screen without wrapping
	maxX := gs.TermW - len(word)
	if maxX <= 0 {
		maxX = 1
	}

	startX := float64(rand.Intn(maxX))
	startY := 0.0

	// Balance: Base speed increases with difficulty, but is hard-capped at 12.0 cells/second
	calculatedSpeed := 1.5 + (gs.Difficulty * 0.8)
	speed := math.Min(calculatedSpeed, 12.0)

	newEnemy := &Enemy{
		Word:       word,
		TypedChars: 0,
		X:          startX,
		Y:          startY,
		Speed:      speed,
	}

	gs.Enemies = append(gs.Enemies, newEnemy)
}

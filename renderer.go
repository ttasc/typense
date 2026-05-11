// This file manages the terminal UI rendering pipeline.
package main

import (
	"fmt"

	"github.com/ttasc/ttbox"
)

const (
	// Terminal constraints
	MinTermW = 40
	MinTermH = 15

	// ANSI Color Palette (Termines Compatible)
	ColorBoardGrid    = 239 // Dark gray for the defensive line
	ColorHoverValid   = 39  // Light blue (Target lock bracket)
	ColorWin          = 114 // Turquoise (Corrected text entered)
	ColorLose         = 196 // Red (Game Over banner)
	ColorText         = 250 // White (Current text pending entry)
	ColorTextDim      = 240 // Faded gray (Untyped text, Instructions)

	// Layout & UI Elements
	BaseLineOffset     = 3
	BaseLineChar       = '━'
	TargetBracketLeft  = '['
	TargetBracketRight = ']'
)

// render executes the complete drawing pipeline for a single frame.
func render(gs *GameState) {
	ttbox.Clear()

	// Handle extremely small terminal windows gracefully
	if gs.TermW < MinTermW || gs.TermH < MinTermH {
		ttbox.SetColor(ttbox.ColorDefault, ttbox.ColorDefault)
		ttbox.ClearRect(0, 0, gs.TermW, gs.TermH)
		ttbox.DrawTextCenter(gs.TermH/2, " TERMINAL TOO SMALL! ", ColorText, ttbox.ColorDefault)
		ttbox.Present()
		return
	}

	bg := ttbox.ColorDefault

	drawHeader(gs, bg)
	drawBaseLine(gs, bg)
	drawEnemies(gs, bg)

	if gs.Status != StatusPlaying {
		drawGameBanner(gs)
	} else {
		drawControlsGuide(gs.TermH)
	}

	ttbox.Present()
}

func drawHeader(gs *GameState, globalBg int) {
	header := fmt.Sprintf(" HEALTH: %d | SCORE: %d | COMBO: %d | DIFF: %.2f ", gs.Health, gs.Score, gs.Combo, gs.Difficulty)
	fg := ColorText
	if gs.DamageTimer > 0 {
		fg = ColorLose
	}
	ttbox.DrawTextCenter(0, header, fg, globalBg)
}

func drawBaseLine(gs *GameState, bg int) {
	y := gs.TermH - BaseLineOffset
	if y < 0 {
		return
	}

	charToDraw := BaseLineChar
	colorToDraw := ColorBoardGrid

	if gs.DamageTimer > 0 {
		charToDraw = 'x'
		colorToDraw = ColorLose
	}

	for x := 0; x < gs.TermW; x++ {
		ttbox.SetCell(x, y, charToDraw, colorToDraw, bg)
	}
}

func drawEnemies(gs *GameState, bg int) {
	for _, enemy := range gs.Enemies {
		renderX := int(enemy.X)
		renderY := int(enemy.Y)

		if renderY > 0 && renderY < gs.TermH-BaseLineOffset {
			isTargeted := (gs.Targeted == enemy)

			if isTargeted {
				ttbox.SetCell(renderX-1, renderY, TargetBracketLeft, ColorHoverValid, bg)
				ttbox.SetCell(renderX+len(enemy.Word), renderY, TargetBracketRight, ColorHoverValid, bg)
			}

			for i, ch := range enemy.Word {
				fg := ColorTextDim

				if i < enemy.TypedChars {
					fg = ColorWin
				} else if isTargeted && i == enemy.TypedChars {
					fg = ColorText
				}

				ttbox.SetCell(renderX+i, renderY, ch, fg, bg)
			}
		}
	}
}

// drawControlsGuide renders static keybinding instructions at the bottom edge.
func drawControlsGuide(termH int) {
	ttbox.DrawTextCenter(termH-2, " T Y P E N S E ", ColorText, ttbox.ColorDefault)

	guideText := " TYPE TO LOCK TARGET | ESC:pause | BACKSPACE:clear target "
	ttbox.DrawTextCenter(termH-1, guideText, ColorTextDim, ttbox.ColorDefault)
}

// drawGameBanner
func drawGameBanner(gs *GameState) {
	msgFg := ColorHoverValid
	msg := " * PAUSED * "
	subMsg := "[R] Restart   [ESC] Resume   [Q] Quit "

	if gs.Status == StatusLost {
		msgFg = ColorLose
		msg = " * GAME OVER * "
		subMsg = fmt.Sprintf(" Final Score: %d | [R] Play Again   [ESC/Q] Exit ", gs.Score)
	}

	// Delete the text area to avoid it being overwritten.
	ttbox.ClearRect(0, gs.TermH-2, gs.TermW, 2)

	// Draw the main result message
	ttbox.SetAttr(true, false, false, false)
	ttbox.DrawTextCenter(gs.TermH-2, msg, msgFg, ttbox.ColorDefault)
	ttbox.ResetAttr()

	// Draw the sub-message for key actions
	ttbox.DrawTextCenter(gs.TermH-1, subMsg, ColorTextDim, ttbox.ColorDefault)
}

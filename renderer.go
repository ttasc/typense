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

	// ANSI Color Palette
	ColorWhite       = 255
	ColorRed         = 196
	ColorFlashBg     = 52
	ColorHeaderBg    = 236
	ColorModalBg     = 235
	ColorDimGray     = 240
	ColorBrightGreen = 46
	ColorGold        = 220

	// Layout & UI Elements
	BaseLineOffset     = 3
	BaseLineChar       = '━'
	TargetBracketLeft  = '['
	TargetBracketRight = ']'

	// Modal Dimensions
	PauseMenuWidth     = 24
	PauseMenuHeight    = 7
	GameOverMenuWidth  = 32
	GameOverMenuHeight = 7
)

// render executes the complete drawing pipeline for a single frame.
func render(gs *GameState) {
	ttbox.Clear()

	// Handle extremely small terminal windows gracefully
	if gs.TermW < MinTermW || gs.TermH < MinTermH {
		ttbox.SetColor(ttbox.ColorDefault, ttbox.ColorDefault)
		ttbox.ClearRect(0, 0, gs.TermW, gs.TermH)
		ttbox.DrawTextCenter(gs.TermH/2, " TERMINAL TOO SMALL! ", ColorWhite, ttbox.ColorDefault)
		ttbox.Present()
		return
	}

	// 1. Calculate global background flash effect
	bg := ttbox.ColorDefault
	if gs.FlashTimer > 0 {
		bg = ColorFlashBg
		ttbox.SetColor(ttbox.ColorDefault, bg)
		ttbox.ClearRect(0, 0, gs.TermW, gs.TermH)
		ttbox.SetColor(ttbox.ColorDefault, ttbox.ColorDefault)
	}

	// 2. Draw game world elements
	drawHeader(gs, bg)
	drawBaseLine(gs, bg)
	drawEnemies(gs, bg)

	// 3. Draw game's name and bottom guide line
	ttbox.DrawTextCenter(gs.TermH -2, " T Y P E N S E ", ColorWhite, ttbox.ColorDefault)
	drawControlsGuide(gs.TermH - 1)

	// 4. Draw Modals on top
	switch gs.Status {
	case StatusPaused:
		drawPauseMenu(gs)
	case StatusLost:
		drawGameOver(gs)
	}

	ttbox.Present()
}

func drawHeader(gs *GameState, globalBg int) {
	bg := ColorHeaderBg
	if globalBg != ttbox.ColorDefault {
		bg = globalBg
	}
	header := fmt.Sprintf(" HEALTH: %d | SCORE: %d | COMBO: %d | DIFF: %.2f ", gs.Health, gs.Score, gs.Combo, gs.Difficulty)
	ttbox.DrawTextCenter(0, header, ColorWhite, bg)
}

func drawBaseLine(gs *GameState, bg int) {
	y := gs.TermH - BaseLineOffset
	if y < 0 {
		return
	}
	for x := 0; x < gs.TermW; x++ {
		ttbox.SetCell(x, y, BaseLineChar, ColorRed, bg)
	}
}

func drawEnemies(gs *GameState, bg int) {
	for _, enemy := range gs.Enemies {
		renderX := int(enemy.X)
		renderY := int(enemy.Y)

		if renderY > 0 && renderY < gs.TermH-BaseLineOffset {
			isTargeted := (gs.Targeted == enemy)

			if isTargeted {
				ttbox.SetCell(renderX-1, renderY, TargetBracketLeft, ColorGold, bg)
				ttbox.SetCell(renderX+len(enemy.Word), renderY, TargetBracketRight, ColorGold, bg)
			}

			for i, ch := range enemy.Word {
				fg := ColorDimGray
				if i < enemy.TypedChars {
					fg = ColorBrightGreen
				} else if isTargeted && i == enemy.TypedChars {
					fg = ColorWhite
				}
				ttbox.SetCell(renderX+i, renderY, ch, fg, bg)
			}
		}
	}
}


// drawControlsGuide renders static keybinding instructions at the bottom edge.
func drawControlsGuide(y int) {
	ttbox.DrawTextLeft(y, " ESC:pause", ColorDimGray, ttbox.ColorDefault)
	ttbox.DrawTextRight(y, " Backspace:clear target", ColorDimGray, ttbox.ColorDefault)
}

func drawPauseMenu(gs *GameState) {
	centerY := gs.TermH / 2

	// Draw modal box using constant dimensions
	ttbox.SetColor(ttbox.ColorDefault, ColorModalBg)
	ttbox.ClearRect(gs.TermW/2-(PauseMenuWidth/2), centerY-(PauseMenuHeight/2), PauseMenuWidth, PauseMenuHeight)

	ttbox.SetAttr(true, false, false, false)
	ttbox.DrawTextCenter(centerY-2, " *** PAUSED *** ", ColorGold, ColorModalBg)
	ttbox.ResetAttr()

	ttbox.DrawTextCenter(centerY, " [ESC] Resume  ", ColorWhite, ColorModalBg)
	ttbox.DrawTextCenter(centerY+1, " [R]   Restart ", ColorWhite, ColorModalBg)
	ttbox.DrawTextCenter(centerY+2, " [Q]   Quit    ", ColorWhite, ColorModalBg)
}

func drawGameOver(gs *GameState) {
	centerY := gs.TermH / 2

	ttbox.SetColor(ttbox.ColorDefault, ColorModalBg)
	ttbox.ClearRect(gs.TermW/2-(GameOverMenuWidth/2), centerY-(GameOverMenuHeight/2), GameOverMenuWidth, GameOverMenuHeight)

	ttbox.SetAttr(true, false, false, false)
	ttbox.DrawTextCenter(centerY-2, " *** GAME OVER *** ", ColorRed, ColorModalBg)
	ttbox.ResetAttr()

	scoreText := fmt.Sprintf(" Final Score: %d ", gs.Score)
	ttbox.DrawTextCenter(centerY, scoreText, ColorWhite, ColorModalBg)

	ttbox.DrawTextCenter(centerY+2, " [R] Restart  [Q/ESC] Quit ", ColorDimGray, ColorModalBg)
}

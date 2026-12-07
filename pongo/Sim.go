package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

func Simulate() {
	cursorx, cursory = ebiten.CursorPosition()
	if state {
		ballx = ballx + int(ballvx)
		bally = bally + int(ballvy)

		if bally > 230 || bally < 10 {
			ballvy = 0 - ballvy
			bally = bally + int(ballvy)
		}

		if ballx > 290 {
			ballvx = 0 - ballvx
			ballx = ballx + int(ballvx)
		}

		if bally-20 < cursory && bally+20 > cursory && ballx < 30 {
			ballvx = (0 - ballvx) + 0.5
			ballx = ballx + int(ballvx)
			score++
		}

		if ballx < 0 {
			state = false
		}
	} else {
		if cursorx > 100 && cursorx < 220 && cursory > 160 && cursory < 240 && ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
			state = true
			ballvx, ballvy = 2, 2
			ballx, bally, score = 160, 120, 0
		}
	}
}

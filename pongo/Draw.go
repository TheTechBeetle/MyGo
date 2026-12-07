package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func Draw(screen *ebiten.Image) {
	if state {
		vector.StrokeLine(screen, 20, float32(cursory)-20, 20, float32(cursory)+20, 5, color.White, false)
		vector.StrokeLine(screen, 300, float32(bally)-20, 300, float32(bally)+20, 5, color.White, false)

		vector.FillCircle(screen, float32(ballx), float32(bally), 5, color.White, false)
		ebitenutil.DebugPrint(screen, fmt.Sprintf("%s %d", "Score:", score))
	} else {
		ebitenutil.DebugPrint(screen, fmt.Sprintf("%s %d", "Score:", score))
		vector.StrokeLine(screen, 100, 200, 220, 200, 40, color.White, false)
		vector.StrokeLine(screen, 105, 200, 215, 200, 30, color.Black, false)
		ebitenutil.DebugPrintAt(screen, "Play", 110, 190)
		ebitenutil.DebugPrintAt(screen, "Pongo", 120, 50)
	}
}

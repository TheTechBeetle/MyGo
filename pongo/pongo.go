package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct{}

var ballx, bally, cursorx, cursory = 160, 120, 0, 0
var ballvx, ballvy float32 = 2, 2
var score int
var state bool

func (g *Game) Draw(screen *ebiten.Image) {
	Draw(screen)
}

func (g *Game) Update() error {
	Simulate()
	return nil
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Pongo")
	ebiten.RunGame(&Game{})
}

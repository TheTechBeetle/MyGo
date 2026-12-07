package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// <Ebiten>

func Line(x1, y1, x2, y2 float32, color color.Color, screen *ebiten.Image, W float32) {
	vector.StrokeLine(screen, x1, y1, x2, y2, W, color, false)
}

func drawParticles(screen *ebiten.Image) {
	for i := 0; i < len(Particles); i++ {
		p := Particles[i]
		if p.Text != "" {
			textOp := &text.DrawOptions{}
			textOp.GeoM.Scale(float64(p.Scale), float64(p.Scale))
			textOp.GeoM.Translate(float64(p.X), float64(p.Y))
			text.Draw(screen, p.Text, face, textOp)
		} else if p.Image != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(float64(p.Scale), float64(p.Scale))
			op.GeoM.Translate(float64(p.X), float64(p.Y))
			screen.DrawImage(p.Image, op)
		}
	}
}

func ButtonOptions() (op options) {
	return options{
		Xsize:       100,
		Ysize:       100,
		TextSize:    1,
		Tint:        false,
		LeftMargin:  10,
		TopMargin:   5,
		BorderWidth: 0,
		SideSize:    2,
	}
}

func DrawComplexButton(op options, screen *ebiten.Image) {
	W := op.BorderWidth
	Button := DisectedButton{
		op.Image.RecyclableSubImage(image.Rect(W, 0, int(op.Image.Bounds().Dx())-W, W)),
		op.Image.RecyclableSubImage(image.Rect(0, 0, W, W)),
		op.Image.RecyclableSubImage(image.Rect(W, W, int(op.Image.Bounds().Dx())-W, int(op.Image.Bounds().Dy())-W)),
	}

	op2 := &ebiten.DrawImageOptions{}
	op2.GeoM.Scale((op.Xsize-float64(op.SideSize*W))/float64(Button.Center.Bounds().Size().X), (op.Ysize-float64(op.SideSize*W*2))/float64(Button.Center.Bounds().Size().Y))
	op2.GeoM.Translate(op.X, op.Y)
	op2.GeoM.Translate(float64(W*op.SideSize), float64(W*op.SideSize))
	screen.DrawImage(Button.Center, op2)

	for i := 0; i < 4; i++ {
		op2 := &ebiten.DrawImageOptions{}
		op2.GeoM.Scale(float64(op.SideSize), float64(op.SideSize))
		op2.GeoM.Rotate(1.57079633 * float64(i))
		op2.GeoM.Translate(op.X, op.Y)
		if i == 1 || i == 2 {
			op2.GeoM.Translate(op.Xsize, 0)
		}
		if i == 2 || i == 3 {
			op2.GeoM.Translate(0, op.Ysize)
		}
		screen.DrawImage(Button.Corner, op2)

		op2 = &ebiten.DrawImageOptions{}
		if i == 1 || i == 3 {
			op2.GeoM.Scale((op.Ysize-float64(op.SideSize*W*2))/float64(Button.Side.Bounds().Size().X), float64(op.SideSize))
		} else {
			op2.GeoM.Scale((op.Xsize-float64(op.SideSize*W*2))/float64(Button.Side.Bounds().Size().X), float64(op.SideSize))
		}
		op2.GeoM.Translate(float64(W*op.SideSize), 0)
		op2.GeoM.Rotate(1.57079633 * float64(i))
		op2.GeoM.Translate(op.X, op.Y)
		if i == 1 || i == 2 {
			op2.GeoM.Translate(op.Xsize, 0)
		}
		if i == 2 || i == 3 {
			op2.GeoM.Translate(0, op.Ysize)
		}
		screen.DrawImage(Button.Side, op2)
	}
}

func DrawButton(op options, screen *ebiten.Image) {
	if op.Image != nil {
		if op.BorderWidth == 0 {
			op2 := &ebiten.DrawImageOptions{}
			op2.GeoM.Scale(op.Xsize/float64(op.Image.Bounds().Size().X), op.Ysize/float64(op.Image.Bounds().Size().Y))
			op2.GeoM.Translate(op.X, op.Y)
			if op.Tint {
				op2.ColorScale.Set(0.5, 0.5, 0.5, 1)
			}
			screen.DrawImage(op.Image, op2)
		} else {
			DrawComplexButton(op, screen)
		}
	}

	op3 := &text.DrawOptions{}
	op3.GeoM.Scale(op.TextSize, op.TextSize)
	op3.GeoM.Translate(op.X, op.Y)
	op3.GeoM.Translate(op.LeftMargin, op.TopMargin)
	text.Draw(screen, op.Text, face, op3)
}

func TestButton(op options) (clicked bool) {
	return (mouse.X > int(op.X) &&
		mouse.X < int(op.X+(op.Xsize)) &&
		mouse.Y > int(op.Y) &&
		mouse.Y < int(op.Y+(op.Ysize)) &&
		(op.Hover || (mouse.JSTIn || mouse.In && (ebiten.IsKeyPressed(ebiten.KeyShift)))))
}

// </Ebiten>

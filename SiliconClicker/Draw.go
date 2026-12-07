package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// <Draw>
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

func DrawMain(screen *ebiten.Image) {
	screen.Fill(color.RGBA{97, 87, 160, 1})
	vector.StrokeLine(screen, 120, 480, 120, 405, 10, color.RGBA{30, 30, 20, 1}, false)
	vector.StrokeLine(screen, 295, 480, 295, 405, 10, color.RGBA{30, 30, 20, 1}, false)
	vector.StrokeLine(screen, 0, 400, 455, 400, 10, color.RGBA{30, 30, 20, 1}, false)
	vector.StrokeLine(screen, 460, 0, 460, 480, 10, color.RGBA{30, 30, 20, 1}, false)

	// Silicon
	op3 := ButtonOptions()
	op3.X = 60
	op3.Y = 160
	op3.Xsize = 100
	op3.Ysize = 100
	op3.Image = SiliconImg
	if SiliconClicked > 0 {
		op3.X = 60 - (float64(SiliconClicked))
		op3.Y = 160 - (float64(SiliconClicked))
		op3.Xsize = 100 + (float64(SiliconClicked) * 2)
		op3.Ysize = 100 + (float64(SiliconClicked) * 2)
	}

	DrawButton(op3, screen)
	drawParticles(screen)

	// Silicon Stats
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(20, 60)
	op2.GeoM.Scale(1, 1)
	text.Draw(screen, (fmt.Sprintf("%s %s", "Silicon: ", large(Silicon))), face, op2)
	op2.GeoM.Translate(0, 60)
	text.Draw(screen, (fmt.Sprintf("%s %s", "Silicon/Sec: ", large(SiliconRate))), face, op2)

	// Quit
	op3 = ButtonOptions()
	op3.X = 15
	op3.Y = 410
	op3.Xsize = 90
	op3.Ysize = 66
	op3.Image = StatBoxImg
	op3.Text = "Quit"
	op3.TextSize = 1
	op3.BorderWidth = 5
	DrawButton(op3, screen)

	// Upgrades

	op3 = ButtonOptions()
	op3.X = 135
	op3.Y = 410
	op3.Xsize = 150
	op3.Ysize = 66
	op3.Image = StatBoxImg
	op3.Text = "Upgrades"
	op3.TextSize = 0.9
	op3.BorderWidth = 5
	DrawButton(op3, screen)

	// Prestige

	op3 = ButtonOptions()
	op3.X = 305
	op3.Y = 410
	op3.Xsize = 145
	op3.Ysize = 66
	op3.Image = StatBoxImg
	op3.Text = "Prestige"
	op3.TextSize = 0.9
	op3.BorderWidth = 5
	DrawButton(op3, screen)

	// Machines
	for i := 0; i < len(Machines); i++ {

		op3 = ButtonOptions()
		op3.X = 490
		op3.Y = float64((i*90)+ScrollState) + 10
		op3.Xsize = 140
		op3.Ysize = 90
		op3.Image = Machines[i].Image
		op3.Tint = Machines[i].Cost > int(Silicon)
		op3.Hover = true
		DrawButton(op3, screen)

		if TestButton(op3) {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(3.5, 4)
			op.GeoM.Translate(296, 80)
			screen.DrawImage(StatBoxImg, op)

			op2 := &text.DrawOptions{}
			op2.GeoM.Scale(0.6, 0.6)
			op2.GeoM.Translate(316, 100)

			if Machines[i].name2 != "" {
				text.Draw(screen, Machines[i].Name, face, op2)
				op2.GeoM.Translate(0, 30)
				text.Draw(screen, Machines[i].name2, face, op2)
			} else {
				text.Draw(screen, Machines[i].Name, face, op2)
			}
			op2.GeoM.Translate(0, 30)
			text.Draw(screen, (fmt.Sprintf("%s %s", "Cost: ", large(float32(Machines[i].Cost)))), face, op2)
			op2.GeoM.Translate(0, 30)
			text.Draw(screen, (fmt.Sprintf("%s %s", "Speed: ", large(Machines[i].Speed))), face, op2)
			op2.GeoM.Translate(0, 30)
			text.Draw(screen, (fmt.Sprintf("%s %d", "Count: ", Machines[i].Count)), face, op2)
		}
	}

	// Van
	if Van.Is {
		op3 = ButtonOptions()
		op3.X = float64(Van.X)
		op3.Y = float64(Van.Y)
		op3.Xsize = 108
		op3.Ysize = 72
		op3.Image = VanImg
		DrawButton(op3, screen)
	}
}

// </Draw>
// <Draw>
func DrawUpgrade(screen *ebiten.Image) {
	screen.Fill(color.RGBA{97, 87, 160, 1})

	// Background
	op3 := ButtonOptions()
	op3.X = 30
	op3.Y = 20
	op3.Xsize = 580
	op3.Ysize = 440
	op3.Image = StatBoxImg
	op3.BorderWidth = 10
	op3.SideSize = 10
	DrawButton(op3, screen)

	// Silicon readouts
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(150, 20)
	op2.GeoM.Scale(1, 1)
	text.Draw(screen, (fmt.Sprintf("%s %s", "Silicon: ", large(Silicon))), face, op2)

	// Exit upgrades
	op3 = ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 60
	op3.Ysize = 60
	op3.Image = XbuttonImg
	DrawButton(op3, screen)

	// Upgrades
	for i := 0; i < len(Upgrades); i++ {
		if (i*60)+ScrollState < 280 && (i*60)+ScrollState > -40 {
			if Upgrades[i].Tier < 5 {
				op3 = ButtonOptions()
				op3.X = 100
				op3.Y = float64((i*60)+ScrollState) + 90
				op3.Xsize = 50
				op3.Ysize = 50
				op3.Tint = Upgrades[i].Cost > int(Silicon)
				op3.Image = Bases[Upgrades[i].Tier]
				DrawButton(op3, screen)
				op3.Image = Upgrades[i].Image
				DrawButton(op3, screen)
			} else {
				vector.StrokeLine(screen, 150,
					float32((i*60)+ScrollState)+110,
					480, float32((i*60)+ScrollState)+110,
					4, color.White, false)
			}

			op2 = &text.DrawOptions{}
			op2.GeoM.Scale(0.8, 0.8)
			op2.GeoM.Translate(160, float64((i*60)+ScrollState)+96)
			text.Draw(screen, fmt.Sprintf("%s %s %d %s %s", Upgrades[i].Name, " ", Upgrades[i].Tier+1, ", Cost: ", large(float32(Upgrades[i].Cost))), face, op2)
		}
	}
}

// <Draw>
func DrawPrestigeMenu(screen *ebiten.Image) {
	screen.Fill(color.RGBA{97, 87, 160, 1})

	// Exit Button
	op3 := ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 90
	op3.Ysize = 90
	op3.Image = XbuttonImg
	DrawButton(op3, screen)

	// Newgame Button
	op3 = ButtonOptions()
	op3.X = 150
	op3.Y = 30
	op3.Xsize = 260
	op3.Ysize = 90
	op3.Image = StatBoxImg
	op3.Text = "NewGame"
	op3.TextSize = 1.3
	op3.LeftMargin = 23
	op3.TopMargin = 15
	op3.BorderWidth = 5
	DrawButton(op3, screen)

	op3.X = 370
	op3.Y = 50
	op3.Xsize = 30
	op3.Ysize = 40
	op3.Image = ShiftImg
	op3.Text = ""
	op3.BorderWidth = 0
	DrawButton(op3, screen)

	// Readouts
	op3 = ButtonOptions()
	op3.X = 30
	op3.Xsize = 350
	op3.Ysize = 60
	op3.Image = StatBoxImg
	op3.TextSize = 1
	op3.LeftMargin = 15
	op3.TopMargin = 5
	op3.BorderWidth = 5
	op3.Text = (fmt.Sprintf("%s %s", "Silicon: ", large(Silicon)))
	op3.Y = 140
	DrawButton(op3, screen)
	op3.Text = (fmt.Sprintf("%s %s", "Tokens: ", large(float32(PrestigeTokens))))
	op3.Y = 210
	DrawButton(op3, screen)
	op3.Text = (fmt.Sprintf("%s %s", "Next Cost: ", large(float32(PrestigeCost))))
	op3.Y = 280
	DrawButton(op3, screen)

	// Buttons
	op3 = ButtonOptions()
	op3.X = 400
	op3.Xsize = 200
	op3.Ysize = 80
	op3.Image = StatBoxImg
	op3.TextSize = 1.2
	op3.LeftMargin = 15
	op3.TopMargin = 5
	op3.BorderWidth = 5
	op3.Text = "Prestige"
	op3.Y = 150
	DrawButton(op3, screen)

	op3.Text = "Research"
	op3.Y = 240
	DrawButton(op3, screen)
	drawParticles(screen)

	op3.Text = fmt.Sprintf("%s %t", "AFK:", AFKswitch)
	op3.Y = 330
	DrawButton(op3, screen)
	drawParticles(screen)
}

func DrawPrestigeTree(screen *ebiten.Image) {
	screen.Fill(color.RGBA{50, 40, 30, 1})

	// Token readouts
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(150, 20)
	op2.GeoM.Scale(1, 1)
	text.Draw(screen, (fmt.Sprintf("%s %s", "Tokens: ", large(float32(PrestigeTokens)))), face, op2)

	// Exit Button
	op3 := ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 90
	op3.Ysize = 90
	op3.Image = XbuttonImg
	DrawButton(op3, screen)

	// Upgrades
	var temp int = -1
	for i := 0; i < len(Prestiges); i++ {
		for i2 := 0; i2 < len(Prestiges); i2++ {
			if (Prestiges[i2].Name == Prestiges[i].Connected && Prestiges[i2].Brought) || Prestiges[i].Connected == "" {
				if Prestiges[i].Connected != "" {
					vector.StrokeLine(screen, Prestiges[i].X+25, Prestiges[i].Y+25, Prestiges[i2].X+25, Prestiges[i2].Y+25, 5, color.RGBA{250, 250, 50, 1}, true)
				}

				op3 := ButtonOptions()
				op3.X = float64(Prestiges[i].X)
				op3.Y = float64(Prestiges[i].Y)
				op3.Xsize = 50
				op3.Ysize = 50
				op3.Hover = true
				op3.Tint = !(Prestiges[i].Cost <= PrestigeTokens)
				if Prestiges[i].Brought {
					op3.Tint = true
					op3.Image = BroughtImg
				} else {
					op3.Image = UnBroughtImg
				}
				DrawButton(op3, screen)
				if Prestiges[i].Base != 0 {
					op3.Image = PBases[Prestiges[i].Base-1]
					DrawButton(op3, screen)
				}
				op3.Image = Prestiges[i].Image
				DrawButton(op3, screen)

				// Stats
				if TestButton(op3) {
					temp = i

				}
			}
		}
	}
	if temp != -1 {
		op3 = ButtonOptions()
		op3.X = 210
		op3.Y = 165
		op3.Xsize = 300
		op3.Ysize = 150
		op3.Image = StatBoxImg
		op3.BorderWidth = 5

		op3.Text = Prestiges[temp].Name
		op3.TopMargin = 6
		DrawButton(op3, screen)

		op3.Image = nil
		op3.TopMargin = 40
		if Prestiges[temp].Brought {
			op3.Text = "Brought"
		} else {
			op3.Text = fmt.Sprintf("%s%d", "Cost: ", Prestiges[temp].Cost)
		}
		DrawButton(op3, screen)

		op3.Text = Prestiges[temp].Description
		op3.TopMargin = 85
		DrawButton(op3, screen)
	}
}

//</Draw>

package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// <Draw>

func DrawMain(screen *ebiten.Image) {
	screen.Fill(color.RGBA{97, 87, 160, 1})
	Line(120, 480, 120, 405, color.RGBA{30, 30, 20, 1}, screen, 10)
	Line(295, 480, 295, 405, color.RGBA{30, 30, 20, 1}, screen, 10)
	Line(460, 0, 460, 480, color.RGBA{30, 30, 20, 1}, screen, 10)
	Line(455, 400, 0, 400, color.RGBA{30, 30, 20, 1}, screen, 10)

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
	op3 = ButtonOptions()
	op3.X = 20
	op3.Y = 60
	op3.Text = fmt.Sprintf("%s %s", "Silicon: ", large(Silicon))
	DrawButton(op3, screen)
	op3.Y = 120
	op3.Text = fmt.Sprintf("%s %s", "Silicon/Sec: ", large(SiliconRate))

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
			op3 = ButtonOptions()
			op3.X = 291
			op3.Y = 80
			op3.Xsize = 200
			op3.Ysize = 200
			op3.TextSize = 0.8
			op3.LeftMargin = 20
			op3.TopMargin = 20
			op3.Text = Machines[i].Name
			op3.Image = StatBoxImg
			DrawButton(op3, screen)

			op3.Text = Machines[i].name2
			op3.Image = nil

			if Machines[i].name2 != "" {
				op3.Y = 110
				DrawButton(op3, screen)
			}
			op3.Y += 30
			op3.Text = fmt.Sprintf("%s %s", "Cost: ", large(float32(Machines[i].Cost)))
			DrawButton(op3, screen)

			op3.Y += 30
			op3.Text = fmt.Sprintf("%s %s", "Speed: ", large(Machines[i].Speed))
			DrawButton(op3, screen)

			op3.Y += 30
			op3.Text = fmt.Sprintf("%s %s", "Cost: ", large(float32(Machines[i].Count)))
			DrawButton(op3, screen)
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
	op3 = ButtonOptions()
	op3.X = 130
	op3.Y = 30
	op3.Text = fmt.Sprintf("%s %s", "Silicon: ", large(Silicon))
	DrawButton(op3, screen)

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
				Line(150,
					float32((i*60)+ScrollState)+110,
					480, float32((i*60)+ScrollState)+110, color.White, screen, 4)
			}

			op3 = ButtonOptions()
			op3.X = 160
			op3.Y = float64((i*60)+ScrollState) + 96
			op3.Text = fmt.Sprintf("%s %s %d %s %s", Upgrades[i].Name, " ", Upgrades[i].Tier+1, ", Cost: ", large(float32(Upgrades[i].Cost)))
			DrawButton(op3, screen)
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
	op3 := ButtonOptions()
	op3.X = 160
	op3.Y = 40
	op3.Text = fmt.Sprintf("%s %s", "Tokens: ", large(float32(PrestigeTokens)))
	DrawButton(op3, screen)

	// Exit Button
	op3 = ButtonOptions()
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
					Line(Prestiges[i].X+25, Prestiges[i].Y+25, Prestiges[i2].X+25, Prestiges[i2].Y+25, color.RGBA{250, 250, 50, 1}, screen, 5)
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

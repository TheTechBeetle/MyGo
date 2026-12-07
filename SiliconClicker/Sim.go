package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// <Simulate>
func SimulateMain(g *Game) error {

	// Auto buy
	if BoostCase("Auto Buy") && AFKswitch {
		var i = 0
		for i = len(Machines) - 1; i > 0 && Machines[i].Count == 0; i -= 1 {
		}
		if Silicon >= float32(Machines[i].Cost) {
			Silicon -= float32(Machines[i].Cost)
			Machines[i].Count++
			Machines[i].Cost = int(float32(Machines[i].Cost) * 1.2)
		}
	}

	// Scroll Limiter
	if ScrollState < -1000 {
		ScrollState = -1000
	}

	// Silicon animation progresser
	SiliconClicked = SiliconClicked - 1

	// Spawn Van
	if int(rand.Float64()*600) == 1 {
		if int(rand.Float32()*3) == 1 {
			Van = VanType{0, int(rand.Float32() * 300), true}
		}
	}

	// Simulate Van
	if Van.Is {
		Van.X++
		if Van.X > 640 {
			Van.Is = false
		}
	}

	// Silicon
	op3 := ButtonOptions()
	op3.X = 60
	op3.Y = 160
	op3.Xsize = 100
	op3.Ysize = 100
	if TestButton(op3) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		Silicon += float32((Upgrades[0].Tier + 1) * (Upgrades[0].Tier + 1) * boosts.Total)
		SiliconWav.SetPosition(0)
		SiliconWav.Play()
		SiliconClicked = 5
		Particles = append(Particles, Particle{
			X:       rand.Float32() * 250,
			Y:       0,
			XVel:    0,
			YVel:    -0.8,
			Image:   SiliconImg,
			Gravity: 0.2,
			Timer:   240,
			Scale:   0.6,
		})
		Particles = append(Particles, Particle{
			X:       float32(mouse.X),
			Y:       float32(mouse.Y + -10),
			YVel:    -2.4,
			Gravity: 0.04,
			Timer:   60,
			Scale:   1,
			Text:    fmt.Sprintf("+%d", (Upgrades[0].Tier+1)*(Upgrades[0].Tier+1)*boosts.Total),
		})
	}

	// Quit
	op3 = ButtonOptions()
	op3.X = 20
	op3.Y = 410
	op3.Xsize = 85
	op3.Ysize = 66
	if TestButton(op3) {
		SaveGame(SaveData{
			Silicon,
			Upgrades,
			Machines,
			Prestiges,
			PrestigeCost,
			PrestigeTokens,
			time.Now(),
			AFKswitch,
		})
		return ebiten.Termination
	}

	// Upgrades
	op3 = ButtonOptions()
	op3.X = 130
	op3.Y = 410
	op3.Xsize = 155
	op3.Ysize = 66

	if TestButton(op3) {
		state = "Upgrades"
		ScrollState = 0
		ClickWav.SetPosition(0)
		ClickWav.Play()
	}

	// Prestige

	op3 = ButtonOptions()
	op3.X = 305
	op3.Y = 410
	op3.Xsize = 145
	op3.Ysize = 66
	if TestButton(op3) {
		state = "PrestigeMenu"
		ScrollState = 0
		ClickWav.SetPosition(0)
		ClickWav.Play()
	}

	// Van collision
	if Van.Is {
		op3 = ButtonOptions()
		op3.X = float64(Van.X)
		op3.Y = float64(Van.Y)
		op3.Xsize = 108
		op3.Ysize = 72

		if TestButton(op3) {
			Van.Is = false
			VanWav.SetPosition(0)
			VanWav.Play()
			Particles = append(Particles, Particle{
				X:       float32(Van.X),
				Y:       float32(Van.Y),
				XVel:    0,
				YVel:    -0.8,
				Image:   VanImg,
				Gravity: 0.2,
				Timer:   240,
				Scale:   6,
			})
			Silicon += (SiliconRate * 60)
			for i := 0; i < 15; i++ {
				Particles = append(Particles, Particle{
					X:       rand.Float32() * 250,
					Y:       0,
					XVel:    0,
					YVel:    -0.8,
					Image:   SiliconImg,
					Gravity: 0.2,
					Timer:   240,
					Scale:   0.6,
				})
			}
		}
	}

	// Machines
	for i := 0; i < len(Machines); i++ {
		op3 = ButtonOptions()
		op3.X = 490
		op3.Y = float64((i*90)+ScrollState) + 10
		op3.Xsize = 140
		op3.Ysize = 90

		if TestButton(op3) {
			if Silicon >= float32(Machines[i].Cost) {
				if i == len(Machines) && Machines[i].Count == 0 {
					VanWav.SetPosition(0)
					VanWav.Play()
				} else {
					ClickWav.SetPosition(0)
					ClickWav.Play()
				}
				Silicon = Silicon - float32(Machines[i].Cost)
				Machines[i].Count++
				Machines[i].Cost = int(float32(Machines[i].Cost) * 1.2)
			}
		}
	}

	// Particles
	for i := 0; i < len(Particles); i++ {
		var Thisparticle = &Particles[i]

		Thisparticle.X = Thisparticle.X + Thisparticle.XVel
		Thisparticle.Y = Thisparticle.Y + Thisparticle.YVel

		Thisparticle.Timer = Thisparticle.Timer - 1
		Thisparticle.YVel = Thisparticle.YVel + Thisparticle.Gravity
		if Thisparticle.Timer <= 0 || Thisparticle.Y > 640 {
			Particles = append(Particles[:i], Particles[i+1:]...)
		}
	}

	return nil
}

// </Simulate>
// <Simulate>
func SimulateUpgrade(g *Game) error {

	// Scroll Limiter
	if ScrollState < -800 {
		ScrollState = -800
	}

	// Exit upgrades
	op3 := ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 60
	op3.Ysize = 60

	if TestButton(op3) {
		state = "Main"
		ScrollState = 0
		ClickWav.SetPosition(0)
		ClickWav.Play()
	}

	// Upgrades
	for i := 0; i < len(Upgrades); i++ {
		if Upgrades[i].Tier < 5 {
			op3 = ButtonOptions()
			op3.X = 100
			op3.Y = float64((i*60)+ScrollState) + 90
			op3.Xsize = 50
			op3.Ysize = 50

			if TestButton(op3) {
				if Silicon >= float32(Upgrades[i].Cost) {
					Silicon = Silicon - float32(Upgrades[i].Cost)
					if Upgrades[i].Tier == 4 {
						VanWav.SetPosition(0)
						VanWav.Play()
					} else {
						ClickWav.SetPosition(0)
						ClickWav.Play()
					}
					Upgrades[i].Tier++
					Upgrades[i].Cost = Upgrades[i].Cost * 3
					for i2 := 0; i2 < len(Machines); i2++ {
						if Machines[i2].Name == Upgrades[i].Machine {
							Machines[i2].Speed = Machines[i2].Speed * Upgrades[i].Power
						}
					}
				}
			}
		}
	}
	return nil
}

// </Simulate>
// <Simulate>
func SimulatePrestigeMenu(g *Game) (err error) {
	// Particles
	for i := 0; i < len(Particles); i++ {
		var Thisparticle = &Particles[i]

		Thisparticle.X = Thisparticle.X + Thisparticle.XVel
		Thisparticle.Y = Thisparticle.Y + Thisparticle.YVel

		Thisparticle.Timer = Thisparticle.Timer - 1
		Thisparticle.YVel = Thisparticle.YVel + Thisparticle.Gravity
		if Thisparticle.Timer <= 0 || Thisparticle.Y > 640 {
			Particles = append(Particles[:i], Particles[i+1:]...)
		}
	}

	// Exit prestige
	op3 := ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 90
	op3.Ysize = 90

	if TestButton(op3) {
		state = "Main"
		ScrollState = 0
		ClickWav.SetPosition(0)
		ClickWav.Play()
	}

	// Newgame Button
	op3 = ButtonOptions()
	op3.X = 150
	op3.Y = 30
	op3.Xsize = 250
	op3.Ysize = 90

	if TestButton(op3) && ebiten.IsKeyPressed(ebiten.KeyShift) {
		os.Remove("save.json")
		ResetMachines(true)
		Silicon = 0
		PrestigeCost = 100000000
		PrestigeTokens = 0
	}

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
	if TestButton(op3) {
		if PrestigeCost < int(Silicon) {
			ResetMachines(false)
			Silicon = 0
			PrestigeCost = int(float32(PrestigeCost+50000000) * 1.5)
			PrestigeTokens += boosts.Prestige
			Particles = append(Particles, Particle{
				X:       -50,
				Y:       -600,
				XVel:    0,
				YVel:    8,
				Image:   SiliconImg,
				Gravity: 0,
				Timer:   360,
				Scale:   15,
			})
		}
	} else {
		op3.Text = "Upgrades"
		op3.Y = 240
		if TestButton(op3) {
			state = "PrestigeTree"
		} else {
			op3.Y = 330
			if TestButton(op3) {
				AFKswitch = !AFKswitch
			}
		}
	}

	return nil
}

func SimulatePrestigeTree(g *Game) (err error) {

	// Exit tree
	op3 := ButtonOptions()
	op3.X = 40
	op3.Y = 30
	op3.Xsize = 90
	op3.Ysize = 90

	if TestButton(op3) {
		state = "PrestigeMenu"
		ScrollState = 0
		ClickWav.SetPosition(0)
		ClickWav.Play()
	}

	for i := 0; i < len(Prestiges); i++ {
		for i2 := 0; i2 < len(Prestiges); i2++ {
			if (Prestiges[i2].Name == Prestiges[i].Connected && Prestiges[i2].Brought) || Prestiges[i].Connected == "" {

				op3 := ButtonOptions()
				op3.X = float64(Prestiges[i].X)
				op3.Y = float64(Prestiges[i].Y)
				op3.Xsize = 50
				op3.Ysize = 50

				if TestButton(op3) && Prestiges[i].Cost <= PrestigeTokens && !Prestiges[i].Brought {
					PrestigeTokens = PrestigeTokens - Prestiges[i].Cost
					Prestiges[i].Brought = true
					VanWav.SetPosition(0)
					VanWav.Play()
				}
			}
		}
	}

	return nil
}

// <Simulate>

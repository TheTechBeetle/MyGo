//<core>

package main

import (
	"bytes"
	"embed"
	"fmt"
	"image/png"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// </core>
// <core>
//

//go:embed Assets/*
var assets embed.FS

type mousetype struct {
	X     int
	Y     int
	In    bool
	JSTIn bool
}

type Machine struct {
	Name  string
	Speed float32
	Image *ebiten.Image
	Cost  int
	Count int
	name2 string
}

type Upgrade struct {
	Name    string
	Power   float32
	Image   *ebiten.Image
	Machine string
	Cost    int
	Tier    int
}

type Particle struct {
	X       float32
	Y       float32
	XVel    float32
	YVel    float32
	Image   *ebiten.Image
	Gravity float32
	Timer   int
	Scale   float32
	Text    string
}

type VanType struct {
	X  int
	Y  int
	Is bool
}

type Prestige struct {
	Brought     bool
	Cost        int
	X           float32
	Y           float32
	Connected   string
	Image       *ebiten.Image
	Name        string
	Description string
	Base        int
}

type SaveData struct {
	Silicon        float32
	Upgrades       []Upgrade
	Machines       []Machine
	Prestige       []Prestige
	PrestigeCost   int
	PrestigeTokens int
	Savetime       time.Time
	AFK            bool
}

type options struct {
	X           float64
	Y           float64
	Xsize       float64
	Ysize       float64
	Text        string
	Image       *ebiten.Image
	TextSize    float64
	Tint        bool
	LeftMargin  float64
	TopMargin   float64
	BorderWidth int
	SideSize    int
	Hover       bool
}

type prestigeBoosts struct {
	Total    int
	Prestige int
	auto     int
	afk      float32
}

type DisectedButton struct {
	Side   *ebiten.Image
	Corner *ebiten.Image
	Center *ebiten.Image
}

var Particles []Particle

var state string = "Main"

var mouse mousetype

//var Silicon float32 = 9999999999999

var Silicon float32

var SiliconRate float32

var SiliconClicked int

var MousePower float32

var ScrollState int

var PrestigeCost int

var PrestigeTokens int

var AFKswitch bool

type Game struct {
	face text.Face
}

// </core>
// <Core>
func loadWav(path string) (*audio.Player, error) {
	data, err := assets.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d, err := wav.Decode(audioContext, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return audioContext.NewPlayer(d)
}

func loadImage(path string) *ebiten.Image {
	data, err := assets.ReadFile(path)
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func BoostCase(boost string) bool {
	for i := 0; i < len(Prestiges); i++ {
		if Prestiges[i].Brought && Prestiges[i].Name == boost {
			return true
		}
	}
	return false
}

var boosts prestigeBoosts

func Calcrates() {
	boosts = prestigeBoosts{}

	// Boosts
	boosts.Total++
	if BoostCase("Mult 1") {
		boosts.Total += 1
	}
	if BoostCase("Mult 2") {
		boosts.Total += 2
	}
	if BoostCase("Mult 3") {
		boosts.Total += 3
	}

	boosts.Prestige++
	if BoostCase("Tokens 1") {
		boosts.Prestige += 1
	}
	if BoostCase("Tokens 2") {
		boosts.Prestige += 2
	}
	if BoostCase("Tokens 3") {
		boosts.Prestige += 3
	}

	if BoostCase("AFK 1") {
		boosts.afk += 0.05
	}
	if BoostCase("AFK 2") {
		boosts.afk += 0.1
	}
	if BoostCase("AFK 3") {
		boosts.afk += 0.2
	}

	// Silicon/Sec calculation
	SiliconRate = 0
	for i := 0; i < len(Machines); i++ {
		SiliconRate = SiliconRate + float32(Machines[i].Count)*Machines[i].Speed
	}
	SiliconRate = SiliconRate * float32(boosts.Total)
	Silicon = Silicon + (SiliconRate / 60)

}

func (g *Game) Update() error {
	// Mouse
	var _, Scroll = ebiten.Wheel()
	ScrollState += int(Scroll * 30)
	ScrollState = min(ScrollState, 0)

	mouse.JSTIn = ebiten.IsMouseButtonPressed(ebiten.MouseButton0) && !mouse.In
	mouse.In = ebiten.IsMouseButtonPressed(ebiten.MouseButton0)
	mouse.X, mouse.Y = ebiten.CursorPosition()

	// Dev
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) &&
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) &&
		ebiten.IsKeyPressed(ebiten.KeyArrowLeft) &&
		ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		Silicon = Silicon + float32(Machines[len(Machines)-1].Cost)
	}
	Calcrates()

	// SimSwitch
	switch state {
	case "Main":
		{
			var err = SimulateMain(g)
			if err != nil {
				return err
			}
		}
	case "Upgrades":
		{
			var err = SimulateUpgrade(g)
			if err != nil {
				return err
			}
		}
	case "PrestigeMenu":
		{
			var err = SimulatePrestigeMenu(g)
			if err != nil {
				return err
			}

		}
	case "PrestigeTree":
		{
			var err = SimulatePrestigeTree(g)
			if err != nil {
				return err
			}

		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	// DrawSwitch
	switch state {
	case "Main":
		{
			DrawMain(screen)
		}
	case "Upgrades":
		{
			DrawUpgrade(screen)
		}
	case "PrestigeMenu":
		{
			DrawPrestigeMenu(screen)
		}
	case "PrestigeTree":
		{
			DrawPrestigeTree(screen)
		}
	}
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return 640, 480
}

var Machines []Machine

var Upgrades []Upgrade

var Prestiges []Prestige

var Bases []*ebiten.Image

var PBases []*ebiten.Image

var Van VanType

// </Core>
// <Core>
func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("SiliconClicker")

	SiliconWav, _ = loadWav("Assets/Sounds/Silicon.wav")
	VanWav, _ = loadWav("Assets/Sounds/Van.wav")
	ClickWav, _ = loadWav("Assets/Sounds/Click.wav")

	Bases = []*ebiten.Image{
		loadImage("Assets/Upgrades/Bases/Tier1.png"),
		loadImage("Assets/Upgrades/Bases/Tier2.png"),
		loadImage("Assets/Upgrades/Bases/Tier3.png"),
		loadImage("Assets/Upgrades/Bases/Tier4.png"),
		loadImage("Assets/Upgrades/Bases/Tier5.png"),
	}

	PBases = []*ebiten.Image{
		loadImage("Assets/Prestige/Bases/Base1.png"),
		loadImage("Assets/Prestige/Bases/Base2.png"),
		loadImage("Assets/Prestige/Bases/Base3.png"),
	}

	PrestigeCost = 100000000

	ResetMachines(true)

	var Save, err = LoadGame()
	if err == nil {
		Silicon = Save.Silicon
		PrestigeCost = Save.PrestigeCost
		PrestigeTokens = Save.PrestigeTokens
		AFKswitch = Save.AFK
		if len(Machines) == len(Save.Machines) {
			for i := range Machines {
				Machines[i].Count = Save.Machines[i].Count
				Machines[i].Speed = Save.Machines[i].Speed
				Machines[i].Cost = Save.Machines[i].Cost
			}
		}
		if len(Upgrades) == len(Save.Upgrades) {
			for i := range Upgrades {
				Upgrades[i].Tier = Save.Upgrades[i].Tier
				Upgrades[i].Cost = Save.Upgrades[i].Cost
			}
		}
		if len(Upgrades) == len(Save.Upgrades) {
			for i := range Prestiges {
				Prestiges[i].Brought = Save.Prestige[i].Brought
			}
		}
		if AFKswitch {
			Calcrates()
			DoAFK(time.Since(Save.Savetime).Seconds())
		}
	}

	ebiten.RunGame(&Game{})
}

func DoAFK(duration float64) {
	if !BoostCase("AFK Buy") {
		Silicon += SiliconRate * boosts.afk * float32(duration)
		return
	}

	if time.Duration(duration) > 172800 {
		duration = 172800
	}

	var i = 0
	for i = len(Machines) - 1; i > 0 && Machines[i].Count == 0; i -= 1 {
	}

	Machine := &Machines[i]
	remaining := duration
	SiliconRate := SiliconRate * boosts.afk
	for remaining > 0 {
		if Silicon >= float32(Machine.Cost) {
			Silicon -= float32(Machine.Cost)
			Machine.Count++
			Machine.Cost = int(float32(Machine.Cost) * 1.2)
			SiliconRate += float32(Machine.Speed) *
				float32(boosts.Total) *
				float32(boosts.afk)
		}
		wait := (float32(Machine.Cost) - Silicon) / SiliconRate
		if float64(wait) > remaining {
			Silicon += SiliconRate * float32(remaining)
			break
		}
		Silicon += SiliconRate * wait
		remaining -= float64(wait)
	}
}

// </Core>
// <Core>
func large(in float32) (out string) {
	if in >= 1000000000000000000 {
		out = "IDUNU"
	} else if in >= 1000000000000000 {
		out = fmt.Sprintf("%.1fQ", in/1000000000000000)
	} else if in >= 1000000000000 {
		out = fmt.Sprintf("%.1fT", in/1000000000000)
	} else if in >= 1000000000 {
		out = fmt.Sprintf("%.1fB", in/1000000000)
	} else if in >= 1000000 {
		out = fmt.Sprintf("%.1fM", in/1000000)
	} else if in >= 1000 {
		out = fmt.Sprintf("%.1fK", in/1000)
	} else {
		out = fmt.Sprintf("%.1f", in)
	}
	return out
}

// </Core>

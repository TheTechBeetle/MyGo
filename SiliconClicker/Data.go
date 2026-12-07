package main

import (
	"bytes"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// <Data>
var data, _ = os.ReadFile("Assets/Font.ttf")
var r = bytes.NewReader(data)
var src, _ = text.NewGoTextFaceSource(r)

var audioContext = audio.NewContext(48000)

var face = &text.GoTextFace{
	Source:    src,
	Size:      32,
	Direction: text.DirectionLeftToRight,
}

// </Data>
// <Data>
var SiliconImg = loadImage("Assets/Images/Silicon.png")
var StatBoxImg = loadImage("Assets/Images/StatBox.png")
var BroughtImg = loadImage("Assets/Prestige/Brought.png")
var UnBroughtImg = loadImage("Assets/Prestige/Unbrought.png")
var VanImg = loadImage("Assets/Images/Van.png")
var XbuttonImg = loadImage("Assets/Images/Xbutton.png")
var ShiftImg = loadImage("Assets/Images/Shift.png")

var SiliconWav *audio.Player
var VanWav *audio.Player
var ClickWav *audio.Player

// </Data
// <Data>
func ResetMachines(Full bool) {
	Upgrades = []Upgrade{
		{
			"NPN Cursor",
			2,
			loadImage("Assets/Upgrades/Upgrades/Mouse.png"),
			"Mouse",
			150,
			0,
		},
		{
			"Glass Matrix",
			1.5,
			loadImage("Assets/Upgrades/Upgrades/Slicer.png"),
			"Slicer",
			50,
			0,
		},
		{
			"Better Toner",
			1.5,
			loadImage("Assets/Upgrades/Upgrades/Printer.png"),
			"Printer",
			300,
			0,
		},
		{
			"Better LEDs",
			1.5,
			loadImage("Assets/Upgrades/Upgrades/Exposer.png"),
			"Exposer",
			800,
			0,
		},
		{
			"RadioAcid",
			2,
			loadImage("Assets/Upgrades/Upgrades/Etcher.png"),
			"Etcher",
			1500,
			0,
		},
		{
			"New Servos",
			2,
			loadImage("Assets/Upgrades/Upgrades/Assembler.png"),
			"Assembler",
			5000,
			0,
		},
		{
			"Thermo Crystals",
			2,
			loadImage("Assets/Upgrades/Upgrades/Wafer.png"),
			"Wafer Fab",
			20000,
			0,
		},
		{
			"Intagrated Casing",
			2,
			loadImage("Assets/Upgrades/Upgrades/ChipLine.png"),
			"Chip Packing",
			100000,
			0,
		},
		{
			"Nuclear Forge",
			2,
			loadImage("Assets/Upgrades/Upgrades/Foundry.png"),
			"Automated",
			2000000,
			0,
		},
		{
			"Entanglement",
			2,
			loadImage("Assets/Upgrades/Upgrades/Quantum.png"),
			"Quantum",
			10000000,
			0,
		},
		{
			"Atomic Precision",
			2,
			loadImage("Assets/Upgrades/Upgrades/NanoFab.png"),
			"NanoFab",
			400000000,
			0,
		},
		{
			"Neural Optimization",
			2.5,
			loadImage("Assets/Upgrades/Upgrades/AI.png"),
			"AI",
			2000000000,
			0,
		},
		{
			"Orbital Logistics",
			2.5,
			loadImage("Assets/Upgrades/Upgrades/Orbital.png"),
			"Orbital",
			15000000000,
			0,
		},
		{
			"Matter Reclamation",
			2.5,
			loadImage("Assets/Upgrades/Upgrades/Molecular.png"),
			"Molecular",
			800000000000,
			0,
		},
		{
			"Sturdy Circuits",
			3,
			loadImage("Assets/Upgrades/Upgrades/Plasma.png"),
			"Plasma Etcher",
			4600000000000,
			0,
		},
		{
			"Shift Cooling",
			3,
			loadImage("Assets/Upgrades/Upgrades/Dark.png"),
			"Dark Silicon",
			150000000000000,
			0,
		},
		{
			"Spacetime Routing",
			3,
			loadImage("Assets/Upgrades/Upgrades/Void.png"),
			"Void Core",
			10000000000000000,
			0,
		},
	}

	Machines = []Machine{
		{
			"Slicer",
			1,
			loadImage("Assets/Machines/Slicer.png"),
			15,
			0,
			"",
		},
		{
			"Printer",
			5,
			loadImage("Assets/Machines/Printer.png"),
			50,
			0,
			"",
		},
		{
			"Exposer",
			20,
			loadImage("Assets/Machines/Exposer.png"),
			150,
			0,
			"",
		},
		{
			"Etcher",
			60,
			loadImage("Assets/Machines/Etcher.png"),
			1000,
			0,
			"",
		},
		{
			"Assembler",
			120,
			loadImage("Assets/Machines/Assembler.png"),
			3000,
			0,
			"",
		},
		{
			"Wafer Fab",
			250,
			loadImage("Assets/Machines/Wafer.png"),
			12000,
			0,
			"",
		},
		{
			"Chip Packing",
			750,
			loadImage("Assets/Machines/ChipLine.png"),
			60000,
			0,
			"Line",
		},
		{
			"Automated",
			2250,
			loadImage("Assets/Machines/Foundry.png"),
			300000,
			0,
			"Foundry",
		},
		{
			"Quantum",
			6750,
			loadImage("Assets/Machines/Quantum.png"),
			1500000,
			0,
			"Fabricator",
		},
		{
			"NanoFab",
			30000,
			loadImage("Assets/Machines/NanoFab.png"),
			10000000,
			0,
			"",
		},
		{
			"AI Compiler",
			100000,
			loadImage("Assets/Machines/AI.png"),
			100000000,
			0,
			"",
		},
		{
			"Orbital",
			3500000,
			loadImage("Assets/Machines/Orbital.png"),
			1800000000,
			0,
			"Foundry",
		},
		{
			"Molecular",
			80000000,
			loadImage("Assets/Machines/Molecular.png"),
			50000000000,
			0,
			"Assembler",
		},
		{
			"Plasma Etcher",
			500000000,
			loadImage("Assets/Machines/Plasma.png"),
			800000000000,
			0,
			"",
		},
		{
			"Dark Silicon",
			6000000000,
			loadImage("Assets/Machines/Dark.png"),
			20000000000000,
			0,
			"Reactor",
		},
		{
			"Void Core",
			40000000000,
			loadImage("Assets/Machines/Void.png"),
			1000000000000000,
			0,
			"Fabricator",
		},
	}
	if Full {
		Prestiges = []Prestige{
			{
				false,
				15,
				420,
				100,
				"AFK 3",
				loadImage("Assets/Prestige/Prestige/Buy.png"),
				"AFK Buy",
				"",
				3,
			},
			{
				false,
				6,
				420,
				200,
				"AFK 1",
				loadImage("Assets/Prestige/Prestige/Buy.png"),
				"Auto Buy",
				"",
				2,
			},
			{
				false,
				10,
				340,
				100,
				"AFK 2",
				loadImage("Assets/Prestige/Prestige/AFK.png"),
				"AFK 3",
				"+20% Ofline prod",
				3,
			},
			{
				false,
				5,
				340,
				200,
				"AFK 1",
				loadImage("Assets/Prestige/Prestige/AFK.png"),
				"AFK 2",
				"+10% Ofline prod",
				2,
			},
			{
				false,
				2,
				340,
				300,
				"Origin",
				loadImage("Assets/Prestige/Prestige/AFK.png"),
				"AFK 1",
				"+5% Ofline prod",
				1,
			},
			{
				false,
				10,
				200,
				100,
				"Mult 2",
				loadImage("Assets/Prestige/Prestige/Mult.png"),
				"Mult 3",
				"+3 Silicon mult",
				3,
			},
			{
				false,
				5,
				200,
				200,
				"Mult 1",
				loadImage("Assets/Prestige/Prestige/Mult.png"),
				"Mult 2",
				"+2 Silicon mult",
				2,
			},
			{
				false,
				2,
				200,
				300,
				"Origin",
				loadImage("Assets/Prestige/Prestige/Mult.png"),
				"Mult 1",
				"+1 Silicon mult",
				1,
			},
			{
				false,
				8,
				270,
				100,
				"Tokens 2",
				loadImage("Assets/Prestige/Prestige/Tokens.png"),
				"Tokens 3",
				"+3 tokens/prestige",
				3,
			},
			{
				false,
				3,
				270,
				200,
				"Tokens 1",
				loadImage("Assets/Prestige/Prestige/Tokens.png"),
				"Tokens 2",
				"+2 tokens/prestige",
				2,
			},
			{
				false,
				1,
				270,
				300,
				"Origin",
				loadImage("Assets/Prestige/Prestige/Tokens.png"),
				"Tokens 1",
				"+1 tokens/prestige",
				1,
			},
			{
				true,
				1,
				270,
				400,
				"",
				nil,
				"Origin",
				"",
				0,
			},
		}
	}
}

// </Data>

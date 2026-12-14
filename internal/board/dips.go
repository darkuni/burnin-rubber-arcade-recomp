package board

import "github.com/darkuni/burnin-rubber-arcade-recomp/internal/dipui"

// DIP switch banks, as MAME documents them (brubber). Bits are active low.
const (
	DefaultDSW1 = 0x3f // 1 coin 1 credit both chutes, upright
	DefaultDSW2 = 0xf7 // 3 lives, bonus every 30000, continue on, easy
)

var coinage = []dipui.Setting{{Value: 0x00, Name: "2 COINS 1 CREDIT"}, {Value: 0x03, Name: "1 COIN 1 CREDIT"}, {Value: 0x02, Name: "1 COIN 2 CREDITS"}, {Value: 0x01, Name: "1 COIN 3 CREDITS"}}

func shifted(s []dipui.Setting, sh uint) []dipui.Setting {
	out := make([]dipui.Setting, len(s))
	for i, v := range s {
		out[i] = dipui.Setting{Value: v.Value << sh, Name: v.Name, Warn: v.Warn}
	}
	return out
}

// DIPSpec is Burnin' Rubber's two switch banks.
var DIPSpec = &dipui.Spec{
	Title: "BURNIN' RUBBER DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW1", Port: "DSW1", Default: DefaultDSW1, Switch: dipui.Straight},
		{Name: "SW2", Port: "DSW2", Default: DefaultDSW2, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x03, Name: "COIN A", Settings: coinage},
		{Bank: 0, Mask: 0x0c, Name: "COIN B", Settings: shifted(coinage, 2)},
		{Bank: 0, Mask: 0x40, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x40, Name: "COCKTAIL"}}},
		{Bank: 1, Mask: 0x01, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x01, Name: "3"}, {Value: 0x00, Name: "5"}}},
		{Bank: 1, Mask: 0x06, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x06, Name: "EVERY 30000"}, {Value: 0x04, Name: "EVERY 70000"}, {Value: 0x02, Name: "20000 ONLY"}, {Value: 0x00, Name: "30000 ONLY"}}},
		{Bank: 1, Mask: 0x08, Name: "CONTINUE", Settings: []dipui.Setting{{Value: 0x00, Name: "YES"}, {Value: 0x08, Name: "NO"}}},
		{Bank: 1, Mask: 0x10, Name: "DIFFICULTY", Settings: []dipui.Setting{{Value: 0x10, Name: "EASY"}, {Value: 0x00, Name: "HARD"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S BTIME DRIVER (BRUBBER). SAVED WITH YOUR SETTINGS.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}

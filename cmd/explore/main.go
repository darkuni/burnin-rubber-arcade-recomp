// Command explore plays Burnin' Rubber headless with a wandering stick for
// RAM research.
//
//	explore brubber.zip frames ram.bin
//
// Writes the 2 KB of work RAM after every frame. WRITES=addr,.. logs main
// CPU writes there with the PC; WATCH=pc,.. logs those PCs with registers.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/assets"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
)

func hexes(s string) []uint16 {
	var o []uint16
	for _, p := range strings.Split(s, ",") {
		if v, err := strconv.ParseUint(p, 16, 16); err == nil {
			o = append(o, uint16(v))
		}
	}
	return o
}

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	n, _ := strconv.Atoi(os.Args[2])
	out, _ := os.Create(os.Args[3])
	defer out.Close()
	b := board.New(roms)
	f := 0
	if w := hexes(os.Getenv("WATCH")); len(w) > 0 {
		b.Watch(w...)
		b.OnPC = func(pc uint16) {
			c := b.CPU()
			fmt.Printf("f%d pc %04x a%02x x%02x y%02x s%02x ret %02x%02x\n", f, pc, c.A, c.X, c.Y, c.S, b.Read(0x100+uint16(c.S)+2), b.Read(0x100+uint16(c.S)+1))
		}
	}
	if w := hexes(os.Getenv("WRITES")); len(w) > 0 {
		set := map[uint16]bool{}
		for _, a := range w {
			set[a] = true
		}
		b.OnWrite = func(a uint16, v byte) {
			if set[a] {
				fmt.Printf("f%d w %04x=%02x pc %04x\n", f, a, v, b.PC())
			}
		}
	}
	seed := uint32(99)
	dir := byte(0)
	for f = 0; f < n; f++ {
		b.P1, b.System = 0xff, 0xff
		if f >= 300 && f < 305 {
			b.System &^= board.Coin1
		}
		if f >= 400 && f < 405 {
			b.System &^= board.Start1
		}
		if f%20 == 0 {
			seed = seed*1103515245 + 12345
			dir = []byte{0, board.JoyLeft, board.JoyRight, board.JoyUp, board.JoyUp, board.JoyDown, board.JoyUp | board.JoyLeft, board.JoyUp | board.JoyRight}[seed>>16%8]
		}
		if f > 500 {
			b.P1 &^= dir
			if (f/7)%9 == 0 {
				b.P1 &^= board.JoyFire
			}
		}
		if os.Getenv("HOLD") != "" && f > 600 {
			b.RAM[0x1a] = 2
		}
		b.RunFrame()
		b.DrainSamples()
		out.Write(b.RAM[:])
		if os.Getenv("VR") != "" {
			out.Write(b.VRAM[:])
		}
	}
}

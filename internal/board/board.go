// Package board is the Burnin' Rubber PCB (Data East's Bump 'n' Jump
// hardware): a DECO C10707 CPU module (a 6502 with scrambled opcodes) at
// 750 kHz, the 32x32 character layer with sprites drawn from video RAM,
// the scrolling road layer, and a sound board with its own 6502 and two
// AY-3-8910s. Memory map, video and sound follow MAME's btime driver (bnj).
package board

import (
	"image/color"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/assets"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/ay8910"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/m6502"
)

// Input bits (active low).
const (
	JoyRight = 0x01 // P1 / P2
	JoyLeft  = 0x02
	JoyUp    = 0x04
	JoyDown  = 0x08
	JoyFire  = 0x10 // jump
	Tilt     = 0x01 // SYSTEM
	Start1   = 0x08
	Start2   = 0x10
	Coin1    = 0x40
	Coin2    = 0x80
)

// Timing: 12 MHz / 2 pixel clock, 384 x 272 frame; main CPU 12 MHz / 16,
// sound CPU 12 MHz / 24.
const (
	CPUClock    = 750000
	SoundClock  = 500000
	LinesPerFrm = 272
	mainPerLine = 48 // 384 pixels at 6 MHz = 64 us
	sndPerLine  = 32
	ayPerLine   = 96 // 1.5 MHz / 15625 Hz
)

// Board is the whole machine.
type Board struct {
	cpu, snd *m6502.CPU
	roms     *assets.ROMs
	mbus     mainBus
	sbus     soundBus

	RAM    [0x800]byte // $0000-$07ff
	VRAM   [0x400]byte // $4000
	CRAM   [0x400]byte // $4400
	BGRAM  [0x200]byte // $5000
	RAM2   [0x200]byte // $5200
	PalRAM [16]byte    // $5c00
	Scroll [2]byte     // $5400, $5800
	SndRAM [0x400]byte

	// Inputs, active low.
	P1, P2, System byte
	DSW1, DSW2     byte

	vblank     bool
	latch      byte
	latchFull  bool
	nmiEnable  bool
	nmiLine    bool
	AY         [2]*ay8910.Chip
	ayAddr     [2]byte
	ayAcc      int
	Rate       int64
	sumL, sumN float64
	snAcc      int64
	hp, hpPrev float64
	lp1, lp2   float64
	samples    []float32

	chars [1024][64]byte
	spr   [256][256]byte
	road  [64][256]byte

	// Frame is the last rendered picture in palette indices, 256x256 in
	// the board's own orientation. Tiles is the character layer alone.
	Frame [256 * 256]byte
	Tiles [256 * 256]byte

	// HideHUD, if set, leaves those character cells (upright column and
	// row) out of Frame on the road screens, so the widescreen layout can
	// move them into the side bars. Tiles always has every cell.
	HideHUD func(cx, cy int) bool

	Frames  uint64
	OnWrite func(addr uint16, v byte)
	OnPC    func(pc uint16)
	watch   [0x10000]bool
}

// Watch registers main CPU addresses for OnPC.
func (b *Board) Watch(addrs ...uint16) {
	for _, a := range addrs {
		b.watch[a] = true
	}
}

type mainBus struct{ b *Board }
type soundBus struct{ b *Board }

func bitswap56(v byte) byte { return v&0x9f | (v>>1)&0x20 | (v<<1)&0x40 }

// New builds the board and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{roms: r, P1: 0xff, P2: 0xff, System: 0xff, DSW1: DefaultDSW1, DSW2: DefaultDSW2}
	b.mbus.b, b.sbus.b = b, b
	b.cpu = &m6502.CPU{Bus: &b.mbus, OpDecrypt: bitswap56}
	b.snd = &m6502.CPU{Bus: &b.sbus}
	b.AY[0], b.AY[1] = ay8910.New(), ay8910.New()
	b.decode()
	b.Reset()
	return b
}

// Reset is the cabinet's reset.
func (b *Board) Reset() {
	b.cpu.IRQ = false
	b.cpu.Reset()
	b.snd.IRQ = false
	b.snd.Reset()
	b.latchFull = false
	b.nmiEnable, b.nmiLine = false, false
	b.Scroll = [2]byte{}
}

// PowerOn clears the RAMs as well.
func (b *Board) PowerOn() {
	b.RAM = [0x800]byte{}
	b.VRAM = [0x400]byte{}
	b.CRAM = [0x400]byte{}
	b.BGRAM = [0x200]byte{}
	b.Reset()
}

// Read is a debug read of the main CPU's address space.
func (b *Board) Read(a uint16) byte { return b.mbus.Read(a) }

// CPU exposes the main 6502.
func (b *Board) CPU() *m6502.CPU { return b.cpu }

// PC is the main CPU's program counter.
func (b *Board) PC() uint16 { return b.cpu.PC }

func swapXY(a uint16) uint16 { return (a%32)*32 + a/32 }

func (m *mainBus) Read(a uint16) byte {
	b := m.b
	switch {
	case a < 0x0800:
		return b.RAM[a]
	case a == 0x1000:
		v := b.DSW1 & 0x7f
		if b.vblank {
			v |= 0x80
		}
		return v
	case a == 0x1001:
		return b.DSW2
	case a == 0x1002:
		return b.P1
	case a == 0x1003:
		return b.P2
	case a == 0x1004:
		return b.System
	case a >= 0x4000 && a < 0x4400:
		return b.VRAM[a-0x4000]
	case a >= 0x4400 && a < 0x4800:
		return b.CRAM[a-0x4400]
	case a >= 0x4800 && a < 0x4c00:
		return b.VRAM[swapXY(a-0x4800)]
	case a >= 0x4c00 && a < 0x5000:
		return b.CRAM[swapXY(a-0x4c00)]
	case a >= 0x5000 && a < 0x5200:
		return b.BGRAM[a-0x5000]
	case a >= 0x5200 && a < 0x5400:
		return b.RAM2[a-0x5200]
	case a >= 0x5c00 && a < 0x5c10:
		return b.PalRAM[a-0x5c00]
	case a >= 0xc000:
		return b.roms.Main[a-0xc000]
	}
	return 0
}

func (m *mainBus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a < 0x0800:
		b.RAM[a] = v
		if b.OnWrite != nil {
			b.OnWrite(a, v)
		}
	case a == 0x1002:
		b.latch = v
		b.latchFull = true
		b.snd.IRQ = true
	case a >= 0x4000 && a < 0x4400:
		b.VRAM[a-0x4000] = v
	case a >= 0x4400 && a < 0x4800:
		b.CRAM[a-0x4400] = v
	case a >= 0x4800 && a < 0x4c00:
		b.VRAM[swapXY(a-0x4800)] = v
	case a >= 0x4c00 && a < 0x5000:
		b.CRAM[swapXY(a-0x4c00)] = v
	case a >= 0x5000 && a < 0x5200:
		b.BGRAM[a-0x5000] = v
	case a >= 0x5200 && a < 0x5400:
		b.RAM2[a-0x5200] = v
	case a == 0x5400:
		b.Scroll[0] = v
	case a == 0x5800:
		b.Scroll[1] = v
	case a >= 0x5c00 && a < 0x5c10:
		b.PalRAM[a-0x5c00] = v
	}
}

func (m *soundBus) Read(a uint16) byte {
	b := m.b
	switch {
	case a < 0x2000:
		return b.SndRAM[a&0x3ff]
	case a >= 0xa000 && a < 0xc000:
		b.latchFull = false
		b.snd.IRQ = false
		return b.latch
	case a >= 0xe000:
		return b.roms.Sound[a&0xfff]
	}
	return 0
}

func (m *soundBus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a < 0x2000:
		b.SndRAM[a&0x3ff] = v
	case a < 0x4000:
		b.AY[0].Write(v)
	case a < 0x6000:
		b.AY[0].Address(v)
	case a < 0x8000:
		b.AY[1].Write(v)
	case a < 0xa000:
		b.AY[1].Address(v)
	case a >= 0xc000 && a < 0xe000:
		b.setNMI(v&1 != 0, b.nmiLine)
	}
}

// setNMI updates the sound CPU's NMI: the enable bit AND the 8V clock, the
// CPU taking one on the rising edge of the result.
func (b *Board) setNMI(enable, line bool) {
	before := b.nmiEnable && b.nmiLine
	b.nmiEnable, b.nmiLine = enable, line
	if !before && enable && line {
		b.snd.NMI()
	}
}

// RunFrame emulates one video frame and renders the picture.
func (b *Board) RunFrame() {
	// coins are an NMI while the switch is closed
	if b.System&(Coin1|Coin2) != Coin1|Coin2 {
		b.cpu.NMI()
	}
	var mainDebt, sndDebt int
	for line := 0; line < LinesPerFrm; line++ {
		b.vblank = line < 8 || line >= 248
		if line == 248 {
			b.render()
		}
		b.setNMI(b.nmiEnable, line&8 != 0)
		mainDebt += mainPerLine
		for mainDebt > 0 {
			if b.watch[b.cpu.PC] && b.OnPC != nil {
				b.OnPC(b.cpu.PC)
			}
			mainDebt -= b.cpu.Step()
		}
		sndDebt += sndPerLine
		for sndDebt > 0 {
			sndDebt -= b.snd.Step()
		}
		b.runAY(ayPerLine)
	}
	b.Frames++
}

// Palette is the current palette: RAM at $5c00, BGR 2-3-3, inverted.
func (b *Board) Palette() *[256]color.RGBA {
	var p [256]color.RGBA
	for i := 0; i < 16; i++ {
		v := int(^b.PalRAM[i])
		r := v & 7
		g := v >> 3 & 7
		bl := v >> 6 & 3
		p[i] = color.RGBA{uint8(r * 255 / 7), uint8(g * 255 / 7), uint8(bl * 255 / 3), 255}
	}
	return &p
}

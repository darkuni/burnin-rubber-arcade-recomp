package m6502

import (
	"os"
	"testing"
)

type ram [0x10000]byte

func (r *ram) Read(a uint16) byte     { return r[a] }
func (r *ram) Write(a uint16, v byte) { r[a] = v }

// TestFunctional runs Klaus Dormann's 6502 functional test when its binary
// is given in $M6502_TEST (success: the loop at $3469).
func TestFunctional(t *testing.T) {
	f := os.Getenv("M6502_TEST")
	if f == "" {
		t.Skip("M6502_TEST not set")
	}
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	m := &ram{}
	copy(m[:], b)
	c := &CPU{Bus: m}
	c.PC = 0x400
	c.S = 0xff
	last := uint16(0)
	for i := 0; i < 200_000_000; i++ {
		c.Step()
		if c.PC == last {
			break
		}
		last = c.PC
	}
	if c.PC != 0x3469 {
		t.Fatalf("trapped at %04x (cycles %d)", c.PC, c.Cycles)
	}
	t.Logf("passed, %d cycles", c.Cycles)
}

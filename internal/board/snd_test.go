package board_test

import (
	"math"
	"os"
	"testing"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/assets"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
)

// TestSound checks the sound board makes noise once a game starts.
// ROM: $ROM_ZIP.
func TestSound(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	var e float64
	n := 0
	for f := 0; f < 1200; f++ {
		b.System = 0xff
		if f >= 300 && f < 305 {
			b.System &^= board.Coin1
		}
		if f >= 400 && f < 405 {
			b.System &^= board.Start1
		}
		b.RunFrame()
		s := b.DrainSamples()
		if f > 400 {
			for _, v := range s {
				e += float64(v) * float64(v)
				n++
			}
		}
	}
	rms := math.Sqrt(e / float64(n))
	t.Logf("rms %.4f over %d samples", rms, n)
	if rms < 0.005 {
		t.Fatal("silent")
	}
}

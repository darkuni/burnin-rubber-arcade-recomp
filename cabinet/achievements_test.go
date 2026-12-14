package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/achieve"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/assets"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (lives held) and lists what
// unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	dirs := []byte{board.JoyLeft, board.JoyUp, board.JoyRight, board.JoyDown}
	for f := 0; f < 60000; f++ {
		p1, coins := byte(0xff), byte(0xff)
		switch {
		case f >= 300 && f < 306:
			coins &^= board.Coin1
		case f >= 360 && f < 366:
			coins &^= board.Start1
		}
		if f > 400 {
			p1 &^= dirs[(f/90+f/37)%4]
			if (f/7)%9 == 0 {
				p1 &^= board.JoyFire
			}
		}
		b.P1, b.System = p1, coins
		if f < 58000 && a.tr.Active {
			b.RAM[0x1a] = 2 // lives held
		}
		b.RunFrame()
		b.DrainSamples()
		a.tr.Frame()
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d score %d: %s", f, a.tr.Score(), d.Title)
			}
		}
	}
	c := a.tr.Game
	t.Logf("counts %+v", c)
	n, total, p, all := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
}

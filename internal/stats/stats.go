// Package stats keeps the Burnin' Rubber+ statistics and draws them in the
// side panels. It only watches the game (its RAM and which of its own
// routines run); it never changes how the game plays.
//
// Every score the game awards goes through one routine (DBC5) with the
// award's table index in A; its callers say what happened: CE05 is a car
// destroyed by landing on it (200, 300 or 500), CEE7 the 1,000 point bonus,
// D51A the 8 points a stretch of road is worth.
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
)

// RAM the tracker reads.
const (
	ramCredited = 0x10 // a credited game (through its game over)
	ramPlaying  = 0x12 // a car on the road under the player's control
	ramLives    = 0x1a // BCD cars in reserve; $99 after the last
	ramScore    = 0x1b // 3 bytes BCD, low first
)

// Routine addresses.
const (
	pcCrush = 0xce05
	pcBonus = 0xcee7
	pcRoad  = 0xd51a
)

// Counts are one set of totals (this game, or all games).
type Counts struct {
	Games     int
	Crushed   int // cars landed on
	Crush200  int
	Crush300  int
	Crush500  int
	Bonuses   int // 1,000 point bonuses
	Road      int // 8 point stretches of road
	Deaths    int
	BestCrush int // most cars in one game
	BestScore int
}

// Tracker follows the game.
type Tracker struct {
	Game, Life Counts
	Active     bool
	Dirty      bool
	// this car: since the last life began
	CarCrushed, CarRoad int

	b       *board.Board
	lives   byte
	playing bool
}

func New() *Tracker { return &Tracker{} }

func bcd(v byte) int { return int(v>>4)*10 + int(v&15) }

// Score is the score as the game keeps it.
func (t *Tracker) Score() int {
	return bcd(t.b.Read(ramScore+2))*10000 + bcd(t.b.Read(ramScore+1))*100 + bcd(t.b.Read(ramScore))
}

// Lives is the cars in reserve (-1 after the last).
func (t *Tracker) Lives() int {
	v := t.b.Read(ramLives)
	if v == 0x99 {
		return -1
	}
	return bcd(v)
}

// Attach starts watching the board.
func (t *Tracker) Attach(b *board.Board) {
	t.b = b
	b.Watch(pcCrush, pcBonus, pcRoad)
	b.OnPC = t.onPC
}

func (t *Tracker) both(f func(c *Counts)) {
	f(&t.Game)
	f(&t.Life)
	t.Dirty = true
}

func (t *Tracker) onPC(pc uint16) {
	if !t.Active {
		return
	}
	switch pc {
	case pcCrush:
		a := t.b.CPU().A
		t.CarCrushed++
		t.both(func(c *Counts) {
			c.Crushed++
			switch a {
			case 6:
				c.Crush200++
			case 9:
				c.Crush300++
			case 12:
				c.Crush500++
			}
		})
	case pcBonus:
		t.both(func(c *Counts) { c.Bonuses++ })
	case pcRoad:
		t.CarRoad++
		t.both(func(c *Counts) { c.Road++ })
	}
}

// Frame is called once per emulated frame.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	playing := t.b.Read(ramPlaying) != 0 && t.b.Read(ramCredited) != 0
	if playing && !t.playing {
		// a game started
		t.Game = Counts{}
		t.both(func(c *Counts) { c.Games++ })
		t.lives = t.b.Read(ramLives)
		t.CarCrushed, t.CarRoad = 0, 0
	}
	t.playing = playing
	t.Active = playing
	if !playing {
		return
	}
	if l := t.b.Read(ramLives); l != t.lives {
		if l < t.lives || l == 0x99 {
			t.both(func(c *Counts) { c.Deaths++ })
			t.CarCrushed, t.CarRoad = 0, 0
		}
		t.lives = l
	}
	sc := t.Score()
	for _, c := range []*Counts{&t.Game, &t.Life} {
		if sc > c.BestScore {
			c.BestScore = sc
			t.Dirty = true
		}
		if t.Game.Crushed > c.BestCrush {
			c.BestCrush = t.Game.Crushed
			t.Dirty = true
		}
	}
}

// Total is the all-time counts.
func (t *Tracker) Total() Counts { return t.Life }

type saved struct{ Life Counts }

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(saved{t.Life}, "", " ")
	if err != nil {
		return err
	}
	t.Dirty = false
	return os.WriteFile(file, d, 0o644)
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	d, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var s saved
	if json.Unmarshal(d, &s) == nil {
		t.Life = s.Life
	}
}

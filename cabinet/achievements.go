package cabinet

import (
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/achieve"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/board"
	"github.com/darkuni/burnin-rubber-arcade-recomp/internal/stats"
)

// Burnin' Rubber's achievements are MonroeWorld's own set, for the factory
// DIP switches. The counts come from the Burnin' Rubber+ tracker, which
// follows the game's own scoring calls.
const achievementGame = "brubber"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Road Kill", Desc: "Crush a car", Points: 3},
	{ID: 2, Title: "Demolition Derby", Desc: "Crush 10 cars in one game", Points: 10},
	{ID: 3, Title: "Wrecking Crew", Desc: "Crush 25 cars in one game", Points: 25},
	{ID: 4, Title: "Top Dollar", Desc: "Crush a 500 point car", Points: 5},
	{ID: 5, Title: "Bonus Round", Desc: "Earn a 1,000 point bonus", Points: 10},
	{ID: 6, Title: "Clean Driving", Desc: "Score 5,000 without losing a car", Points: 10},
	{ID: 7, Title: "Ten Grand", Desc: "Score 10,000", Points: 5},
	{ID: 8, Title: "Burnin' Up", Desc: "Score 25,000", Points: 10},
	{ID: 9, Title: "Burnin' Rubber", Desc: "Score 50,000", Points: 25},
}

type achRun struct {
	started bool
}

// stockDIPs: lives, bonus life, continue and difficulty at the factory
// setting (coinage and the cabinet type don't change the game).
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.b.DSW2&0x1f != board.DefaultDSW2&0x1f {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

func (a *Cabinet) checkAchievements() {
	c := a.tr.Game
	score := a.tr.Score()
	if c.Crushed >= 1 {
		a.ach.Unlock(1)
	}
	if c.Crushed >= 10 {
		a.ach.Unlock(2)
	}
	if c.Crushed >= 25 {
		a.ach.Unlock(3)
	}
	if c.Crush500 >= 1 {
		a.ach.Unlock(4)
	}
	if c.Bonuses >= 1 {
		a.ach.Unlock(5)
	}
	if score >= 5000 && c.Deaths == 0 {
		a.ach.Unlock(6)
	}
	if score >= 10000 {
		a.ach.Unlock(7)
	}
	if score >= 25000 {
		a.ach.Unlock(8)
	}
	if score >= 50000 {
		a.ach.Unlock(9)
	}
}

var _ = stats.Counts{}

package levels

import (
	"math"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
)

// FR-095.
func TestTheLevels(t *testing.T) {
	t.Parallel()
	if len(All) != 8 {
		t.Fatalf("%d levels", len(All))
	}
	last := Level{}
	for i, l := range All {
		if l.Name == "" || l.Thinks < last.Thinks || l.Elo != 0 && l.Elo <= last.Elo || (l.Asks > 1) != (i < 2) || (l.wide > 0) != (i < 2) {
			t.Errorf("level %d is %+v", i+1, l)
		}
		last = l
	}
	if last.Elo != 0 || last.Thinks != 3*time.Second {
		t.Errorf("the highest level is held back: %+v", last)
	}
}

// FR-096: the better a move, the more often it is played; one chance gives one move.
func TestTheChanceOfALevel(t *testing.T) {
	t.Parallel()
	values := []int{50, 20, -30, -50, -90, -250, -900, math.MinInt}
	const tries = 1_000_000
	played := [2][candidates]int{}
	for level := range played {
		for chance := range uint64(tries) {
			at := All[level].Choose(values, chance)
			played[level][at]++
		}
		for i := 1; i < candidates; i++ {
			if played[level][i] > played[level][i-1] {
				t.Errorf("level %d plays the worse of two more often: %v", level+1, played[level])
			}
		}
	}
	if played[0][0] >= played[1][0] || played[0][6] <= played[1][6] || played[0][6] == 0 {
		t.Errorf("level 2 does not play better than level 1: %v", played)
	}
	if one, again := All[0].Choose(values, 7), All[0].Choose(values, 7); one != again {
		t.Error("one chance gives two moves")
	}
	for _, l := range All {
		if got := l.Choose(nil, 1); got != None {
			t.Errorf("%s chooses %d among none", l.Name, got)
		}
		if got := l.Choose([]int{math.MinInt}, math.MaxUint64); got != 0 {
			t.Errorf("%s chooses %d of one", l.Name, got)
		}
		if got := l.Choose([]int{math.MaxInt, math.MinInt}, 0); got != 0 {
			t.Errorf("%s chooses %d of a mate and a loss", l.Name, got)
		}
	}
	if got := All[7].Choose([]int{-10, 30, 20}, 5); got != 1 {
		t.Errorf("full strength plays candidate %d", got)
	}
}

// FR-097.
func TestThinkingWithAClock(t *testing.T) {
	t.Parallel()
	total := gameclock.Setting{Kind: gameclock.Total, Base: 5 * time.Minute}
	adds := gameclock.Setting{Kind: gameclock.Increment, Base: 5 * time.Minute, Extra: 3 * time.Second}
	for _, c := range []struct {
		level int
		clock gameclock.Setting
		left  time.Duration
		want  time.Duration
	}{
		{8, total, 30 * time.Second, time.Second},
		{8, adds, 30 * time.Second, 2500 * time.Millisecond},
		{8, adds, 5 * time.Minute, 3 * time.Second},
		{1, adds, 5 * time.Minute, time.Second},
		{8, gameclock.Setting{}, 0, 3 * time.Second},
		{8, total, 0, 0},
	} {
		if got := All[c.level-1].Think(c.clock, c.left); got != c.want {
			t.Errorf("level %d with %v left thinks for %v, want %v", c.level, c.left, got, c.want)
		}
	}
}

// FR-112.
func TestAnOfferToTheComputer(t *testing.T) {
	t.Parallel()
	if TakesDraw(50) || !TakesDraw(0) || !TakesDraw(-1) {
		t.Error("the computer takes a draw at +0.50 or refuses it at 0.00")
	}
}

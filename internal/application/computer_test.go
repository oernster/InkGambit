package application_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	. "inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/winnable"
)

type winnableAnswer = winnable.Answer

func answers(of ...string) (out []Candidate) {
	for _, m := range of {
		out = append(out, Candidate{Move: m})
	}
	return out
}

// FR-063, FR-095, FR-111 and FR-100.
func TestTheComputerAnswers(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(8)...)
	k.Taps("d2", "d4")
	says(t, k, "The computer is thinking.")
	has(t, k, true, gamedesk.MoveNow, gamedesk.Pause, ToMoves)
	if v := k.Table(); v.Live || v.At.At(27) == 0 || v.Plates[1].Under != "Level 8" || v.Club != "Full strength" {
		t.Errorf("%+v", v.Table)
	}
	k.Taps("d7")
	j, _ := k.Job()
	if j.Within != 3*time.Second || j.Level != 7 {
		t.Errorf("%+v", j)
	}
	late := Answer{}
	k.Do(gamedesk.TakeBack, 0)
	k.Took(j, late, nil)
	texts(t, k, "")
	k.Taps("d2", "d4")
	k.Engine.Says = answers("d7d5")
	k.Do(ToMoves, 0)
	if err := k.Thinks(); err != nil || k.Page() != Written {
		t.Error(err, k.Page())
	}
	texts(t, k, "d2d4 d7d5")
	if q := k.Engine.Asked[0]; q.Elo != 0 || q.Asks != 1 || !slices.Equal(q.Moves, []string{"d2d4"}) || q.From != "" {
		t.Errorf("%+v", q)
	}
	k.Do(ToGame, 0)
	has(t, k, true, gamedesk.TryMove, gamedesk.TakeBack, ToMoves, ToDraw, gamedesk.Resign)
	has(t, k, false, gamedesk.Pause)
}

// FR-096 and FR-097.
func TestWhatTheEngineIsAsked(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(append(sample.Against(1), tap(SetSides, int(ChangeOver)), sample.Clocks(6))...)
	j, ok := k.Job()
	if !ok || j.Within != time.Second || j.Chance == 0 {
		t.Errorf("%+v", j)
	}
	k.Engine.Says = answers("e2e4")
	if err := k.Thinks(); err != nil || k.Engine.Asked[0].Asks != 8 {
		t.Error(err, k.Engine.Asked)
	}
	k.Plays("e5")
	if next, _ := k.Job(); next.Chance == j.Chance {
		t.Error("one chance for two moves")
	}
	k.Plays("Nf3")
	acts, _ := k.Extras()
	if !slices.Contains(acts, ToMoves) || slices.Contains(k.Table().Tools, ToMoves) {
		t.Errorf("the moves are not in the menu: %v", acts)
	}
}

// FR-101, FR-103 and FR-104.
func TestTheEngineFails(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(append(sample.Against(4), sample.Clocks(3))...)
	k.Taps("d2", "d4")
	k.Engine.Fails = []error{errDisk}
	k.Engine.Says = answers("g8f6")
	if err := k.Thinks(); err != nil || k.Engine.Closed != 1 {
		t.Error(err, k.Engine.Closed)
	}
	for _, wrong := range []string{"e2e5", "(none)", "0000", "", "e7e9q"} {
		k.Taps("c2", "c4")
		k.Engine.Says = answers(wrong, wrong)
		if err := k.Thinks(); !errors.Is(err, ErrAnswer) {
			t.Errorf("%q: %v", wrong, err)
		}
		says(t, k, "The computer opponent has stopped. The game is saved.")
		if k.Clocked() != 0 {
			t.Error("the clocks run on")
		}
		k.Stands(false)
		if k.Clocked() != 0 {
			t.Error("a menu starts the clocks")
		}
		if _, asks := k.Job(); asks {
			t.Error("it is asked again unasked")
		}
		k.Do(gamedesk.TryAgain, 0)
		if k.Clocked() == 0 {
			t.Error("the clocks still stand")
		}
		k.Do(gamedesk.TakeBack, 0)
	}
	k.Taps("c2", "c4")
	k.Engine.Fails = []error{nil}
	k.Engine.Says = nil
	if k.Thinks() == nil {
		t.Error("no candidate is an answer")
	}
	k.Do(AsTwo, 0)
	if g := k.Last(); g.Seats[1].Who != played.Guest || len(g.Moves) != 3 {
		t.Errorf("%+v", g.Seats)
	}
}

// FR-105.
func TestNoEngineThere(t *testing.T) {
	t.Parallel()
	const why = "There is no room for it."
	k := sample.New()
	k.Chooses(sample.Against(4)...)
	k.Taps("d2", "d4")
	k.Engine.Fails = []error{Unready{why}}
	if err := k.Thinks(); err == nil || err.Error() != why || len(k.Engine.Asked) != 1 {
		t.Error(err, len(k.Engine.Asked))
	}
	says(t, k, "There is no computer to play against.")
	says(t, k, why)
	k.Do(gamedesk.GoNew, 0)
	v := k.Setup()
	if v.Without != why || v.Stands == "" || len(v.Seats[1].Who) != 4 || len(v.Seats[0].Who) != 3 {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.Start, 0)
	if k.Page() != gamedesk.New {
		t.Error("a game against nobody starts")
	}
	k.Do(gamedesk.SeatGuest, 1)
	if v := k.Setup(); len(v.Seats[1].Who) != 3 || v.Stands != "" {
		t.Errorf("%+v", v)
	}
	k.Do(TryEngine, 0)
	if v := k.Setup(); v.Without != "" || len(v.Seats[1].Who) != 4 {
		t.Errorf("%+v", v)
	}
}

// FR-112 and FR-025.
func TestDrawsWithTheComputer(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(4)...)
	k.Plays("e4 e5")
	for _, c := range []struct {
		value int
		over  bool
	}{{50, false}, {0, true}} {
		k.Taps("g1", map[bool]string{false: "f3", true: "h3"}[c.over])
		k.Engine.Says = []Candidate{{Move: map[bool]string{false: "b8c6", true: "g8f6"}[c.over], Value: c.value}}
		if err := k.Thinks(); err != nil {
			t.Fatal(err)
		}
		k.Does(tap(ToDraw, 0), tap(Offer, 0))
		if c.over != k.Last().Over() {
			t.Errorf("at %d the game is over: %v", c.value, k.Last().Over())
		}
		if !c.over {
			says(t, k, "The computer refuses the draw.")
			k.Taps("f3", "g1")
			k.Engine.Says = answers("c6b8")
			if err := k.Thinks(); err != nil {
				t.Fatal(err)
			}
		}
	}
	ends(t, k, played.End{Winner: played.Nobody, Reason: played.Agreed, How: "agreed"})

	k.Chooses()
	k.Plays(twice)
	k.Engine.Says = []Candidate{{Move: "a7a6"}}
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	ends(t, k, played.End{Winner: played.Nobody, How: "third time"})

	k.From("3k4/8/8/p2p2p1/P2P2P1/8/3K4/8 w - - 0 1")
	k.Taps("d2", "d3")
	asked := len(k.Engine.Asked)
	if err := k.Thinks(); err != nil || len(k.Engine.Asked) != asked {
		t.Error(err, "the engine is asked about a dead position")
	}
	ends(t, k, played.End{Winner: played.Nobody, How: "dead"})
}

// FR-012: what the rules refuse leaves the game as it was, whoever says it.
func TestAMoveTheRulesRefuse(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(4)...)
	k.Taps("d2", "d4")
	j, _ := k.Job()
	k.Took(j, Answer{}, nil)
	says(t, k, "nothing was changed")
	texts(t, k, "d2d4")
	if _, asks := k.Job(); asks {
		t.Error("it is asked again unasked")
	}
	has(t, k, true, gamedesk.TryAgain, AsTwo)
}

func TestAJobThatMakesNoSense(t *testing.T) {
	t.Parallel()
	of := NewThinker(&sample.Engine{}, sample.New().Clock.Now)
	for _, j := range []Job{{Moves: "e2e5"}, {From: "nothing"}} {
		if _, err := of.Think(j, func() bool { return false }); err == nil {
			t.Errorf("%+v is answered", j)
		}
	}
}

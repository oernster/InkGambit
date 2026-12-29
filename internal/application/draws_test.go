package application_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	. "inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/gambit"
)

const (
	twice  = "Nf3 Nf6 Ng1 Ng8 Nf3 Nf6 Ng1"
	knight = "8/8/8/8/6n1/7k/Q7/7K w - - 0 1"
	walls  = "3k4/8/8/p2p2p1/P2P2P1/8/3K4/8 w - - 0 1"
)

var drawn = func(why played.Reason, how string) played.End {
	return played.End{Winner: played.Nobody, Reason: why, How: how}
}

// FR-019 to FR-022.
func TestClaimingADraw(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Plays(twice)
	k.Do(ToDraw, 0)
	says(t, k, "Black may claim: Ng8 brings this position for the third time.")
	k.Do(gamedesk.No, 0)
	k.Plays("Ng8")
	says(t, k, "Player 1 may claim a draw")
	k.Do(ToDraw, 0)
	says(t, k, "White may claim: this position has come for the third time.")
	k.Do(Claim, 9)
	k.Do(Claim, 0)
	ends(t, k, drawn(played.Ruled, "third time"))
	says(t, k, "Draw: the same position for the third time.")

	k.Chooses()
	k.Plays(twice)
	k.Do(ToDraw, 0)
	k.Do(Claim, 0)
	texts(t, k, "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 claim f6g8")
	says(t, k, "Claimed with Ng8")
	k.Restart()
	says(t, k, "Claimed with Ng8")

	k.Chooses()
	k.Plays(twice + " Ng8 " + twice + " Ng8")
	ends(t, k, drawn(played.Ruled, "fifth time"))
	says(t, k, "fifth time")
}

// FR-020, FR-023 and FR-024.
func TestMovesWithoutACapture(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ from, moves, said string }{
		{"7k/8/8/8/8/8/R7/K7 w - - 99 80", "", "completes 50 moves"},
		{"7k/8/8/8/8/8/R7/K7 w - - 99 80", "Rb2", "Black may claim: 50 moves each"},
	} {
		k := sample.New()
		k.From(c.from)
		k.Plays(c.moves)
		k.Do(ToDraw, 0)
		says(t, k, c.said)
		if v := k.Table(); c.moves == "" && (len(v.Buttons) != 3 || !strings.HasPrefix(v.Buttons[1].Label, "Claim with ")) {
			t.Errorf("%+v", v.Buttons)
		}
		k.Do(Claim, 0)
		ends(t, k, drawn(played.Ruled, "50 moves"))
	}
	k := sample.New()
	k.From("7k/8/6K1/8/8/8/R7/8 w - - 149 120")
	k.Plays("Rb2")
	ends(t, k, drawn(played.Ruled, "75 moves"))
	k.From("7k/8/6K1/8/8/8/R7/8 w - - 149 120")
	k.Plays("Ra8")
	ends(t, k, played.End{How: "mate"})
	k.From("7k/8/6K1/8/8/8/8/5Q2 w - - 0 1")
	k.Plays("Qf7")
	ends(t, k, drawn(played.Ruled, "stalemate"))
}

// FR-029.
func TestOfferingADraw(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Plays("e4")
	k.Do(Offer, 0)
	has(t, k, false, ToDraw)
	k.Plays("e5")
	k.Do(ToDraw, 0)
	says(t, k, "White may offer a draw")
	k.Do(Offer, 0)
	says(t, k, "your offer of a draw goes with your next move")
	k.Plays("Nf3")
	texts(t, k, "e2e4 e7e5 g1f3=")
	k.Restart()
	says(t, k, "Player 1 offers a draw. Player 2?")
	k.Do(Refuse, 0)
	texts(t, k, "e2e4 e7e5 g1f3=-")
	has(t, k, false, Accept, Refuse)
	k.Does(tap(ToDraw, 0), tap(Offer, 0))
	k.Plays("Nc6 Bb5")
	texts(t, k, "e2e4 e7e5 g1f3=- b8c6= f1b5")
	k.Does(tap(ToDraw, 0), tap(Offer, 0))
	k.Plays("a6")
	k.Do(Accept, 0)
	ends(t, k, drawn(played.Agreed, "agreed"))
	says(t, k, "Draw: both agreed on it.")
}

// FR-030 and FR-031.
func TestResigning(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Player 1 resigns? Player 2 then wins.")
	k.Do(gamedesk.No, 0)
	k.Do(gamedesk.Resign, 0)
	k.Do(gamedesk.Yes, 0)
	ends(t, k, played.End{Winner: 1, Reason: played.Resigned})
	says(t, k, "Player 2 wins: Player 1 resigned.")
	k.From(knight)
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Player 1 resigns? It is a draw all the same.")
	k.Do(gamedesk.Yes, 0)
	ends(t, k, drawn(played.Resigned, "unwinnable"))
	says(t, k, "the other can never mate")
}

// FR-025 and FR-027.
func TestNobodyCanWin(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.From(walls)
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	texts(t, k, "dead")
	ends(t, k, drawn(played.Ruled, "dead"))
	says(t, k, "neither side can still mate")
	k.Chooses()
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	if _, more := k.Job(); more {
		t.Error("it is looked for again")
	}
	k.Do(gamedesk.Resign, 0)
	if _, asks := k.Job(); asks {
		t.Error("it is looked for behind a question")
	}
}

// FR-028.
func TestALongerLook(t *testing.T) {
	t.Parallel()
	k := sample.New()
	for _, c := range []struct{ from, said string }{
		{"6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", "White can still mate: 1. "},
		{knight, "White can still mate: "}, {knight, "Black can never mate."},
	} {
		k.From(c.from)
		k.Does(tap(ToDraw, 0), tap(NobodyWins, 0))
		says(t, k, "Looking whether")
		if err := k.Thinks(); err != nil {
			t.Fatal(err)
		}
		says(t, k, c.said)
		k.Do(gamedesk.No, 0)
	}
	k.Does(tap(ToDraw, 0), tap(NobodyWins, 0))
	j, _ := k.Job()
	k.Took(j, Answer{}, nil)
	says(t, k, "For White it was not decided.")
	m := gambit.Move{From: 0, To: 1}
	k.Does(tap(gamedesk.No, 0), tap(ToDraw, 0), tap(NobodyWins, 0))
	k.Took(j, Answer{Can: [2]winnableAnswer{1, 0}, Line: [2][]gambit.Move{{m, m, m, m}}}, nil)
	says(t, k, "White can still mate and so on.")
	k.From(walls)
	k.Does(tap(ToDraw, 0), tap(NobodyWins, 0))
	if err := k.Thinks(); err != nil {
		t.Fatal(err)
	}
	ends(t, k, drawn(played.Ruled, "dead"))
}

// FR-075 to FR-077.
func TestTheTimeIsUp(t *testing.T) {
	t.Parallel()
	const blitz, lasts = 6, 4 * time.Minute // 3 + 2
	for _, c := range []struct {
		from string
		want played.End
		said string
	}{
		{"8/8/8/8/6n1/7k/8/5R1K w - - 0 1", played.End{Winner: 1, Reason: played.TimeUp}, "Player 1's time is up. Player 2 wins."},
		{knight, drawn(played.TimeUp, "unwinnable"), "It is a draw all the same."},
		{"8/8/8/8/8/B7/8/kbK5 b - - 0 1", played.End{Winner: 0, Reason: played.TimeUp}, "Player 2's time is up."},
		{"k7/8/1K6/3N4/3N4/8/8/8 b - - 0 1", played.End{Winner: 0, Reason: played.TimeUp}, "Player 1 wins."},
		{"5b2/p7/Pp3k2/1Pp1pBp1/2P1P1P1/5K2/8/8 w - - 0 1", drawn(played.TimeUp, "unwinnable"), "could end in mate by Player 2"},
	} {
		k := sample.New()
		k.From(c.from, sample.Clocks(blitz))
		k.Passes(lasts)
		if j, open := k.Job(); open && j.Kind == ToEnd {
			says(t, k, "Looking whether")
			k.Restart()
			if err := k.Thinks(); err != nil {
				t.Fatal(err)
			}
		}
		ends(t, k, c.want)
		says(t, k, c.said)
	}
}

// FR-077.
func TestTheTimeIsUpAndNothingIsDecided(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.From("5b2/p7/Pp3k2/1Pp1pBp1/2P1P1P1/5K2/8/8 w - - 0 1", sample.Clocks(6), tap(SetKind, 1))
	g := &k.Games.Kept[0]
	g.Left[0], g.Paused = 0, true
	k.Restart()
	says(t, k, "Player 1's time is up. Looking whether Player 2 could still win.")
	if v := k.Table(); v.Upright.Key != "" || v.Plates[1].Clock != "3:02" {
		t.Errorf("beside it %q and %s", v.Upright.Key, v.Plates[1].Clock)
	}
	j, _ := k.Job()
	k.Games.Err = errDisk
	k.Took(j, Answer{}, nil)
	if _, asks := k.Job(); asks {
		t.Error("what cannot be saved is looked for without end")
	}
	has(t, k, true, gamedesk.TryAgain)
	k.Games.Err = nil
	k.Do(gamedesk.TryAgain, 0)
	j, _ = k.Job()
	k.Took(j, Answer{}, nil)
	ends(t, k, played.End{Winner: 1, Reason: played.TimeUp, How: "undecided", Void: true})
	says(t, k, "Whether it could still be won was not decided")
	if k.Last().Counts() {
		t.Error("it counts for the ratings")
	}
	k.Do(Settle, 0)
	ends(t, k, drawn(played.Agreed, "settled"))
	k.Do(Settle, 0)
	ends(t, k, drawn(played.Agreed, "settled"))
}

// FR-128 and FR-129.
func TestAGameWithoutAResult(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Plays("e4")
	acts, labels := k.Extras()
	if !slices.Contains(acts, Abandon) || len(acts) != len(labels) {
		t.Errorf("%v %v", acts, labels)
	}
	k.Do(Abandon, 0)
	says(t, k, "End this game without a result?")
	k.Do(gamedesk.Yes, 0)
	ends(t, k, played.End{Winner: played.Nobody, Reason: played.Agreed, How: "abandoned", Void: true})
	if p := k.Everyone(4).Of[0]; p.Played != "no games yet" || k.Player().Tables[0].Rows[2].Of[0] != 0 {
		t.Errorf("%+v", p)
	}
	k.Chooses()
	k.Do(gamedesk.Delete, 0)
	says(t, k, "Delete this game?")
	k.Do(gamedesk.Yes, 0)
	if k.Page() != gamedesk.Front || len(k.Games.Kept) != 1 {
		t.Error("the game is still there")
	}
}

// FR-071, FR-073, FR-078, FR-079, FR-080 and FR-074.
func TestClocks(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Clocks(5), tap(SetKind, 1)) // 5 + 3
	clock := func(seat int, want string) {
		t.Helper()
		if got := k.Table().Plates[seat].Clock; got != want {
			t.Errorf("seat %d has %s, not %s", seat, got, want)
		}
	}
	clock(0, gameclock.Shown(5*time.Minute+10*time.Second)) // 5:03 in steps of 10 s
	if wait := k.Clocked(); wait != 10*time.Second {
		t.Errorf("it is looked at every %v", wait)
	}
	k.Passes(4*time.Minute + 10*time.Second)
	if wait := k.Clocked(); wait != time.Second {
		t.Errorf("in the last minute every %v", wait)
	}
	clock(0, gameclock.Shown(53*time.Second))
	k.Plays("e4")
	k.Restart()
	says(t, k, "The clocks are stopped.")
	has(t, k, true, gamedesk.Resume, gamedesk.MakeCasual)
	k.Do(gamedesk.MakeCasual, 0)
	says(t, k, "casual?")
	if !k.Table().Covered {
		t.Error("the board shows behind the question")
	}
	k.Do(gamedesk.Yes, 0)
	has(t, k, false, gamedesk.MakeCasual)
	k.Do(gamedesk.Resume, 0)
	k.Clock.Pass(time.Hour)
	if !k.Tick() || k.Table().Beside == "" || k.Clocked() != 0 {
		t.Error("the tablet slept and nothing says so")
	}
	k.Do(gamedesk.Resume, 0)
	k.Do(gamedesk.Pause, 0)
	says(t, k, "The board is covered.")
}

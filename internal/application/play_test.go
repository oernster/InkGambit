package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"

	. "inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/gambit"
)

var (
	tap     = kit.On
	errDisk = errors.New("no room")
)

func says(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if v := k.Table(); !strings.Contains(strings.Join([]string{v.Said, v.Beside, v.Key, v.Upright.Said, v.Upright.Key}, " "), want) {
		t.Errorf("the page says %q, %q, %q, not %q", v.Said, v.Beside, v.Key, want)
	}
}

func texts(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if got := strings.Join(k.Last().Texts(), " "); got != want {
		t.Errorf("the game is %q, not %q", got, want)
	}
}

func has(t *testing.T, k *sample.Kit, want bool, acts ...gamedesk.Act) {
	t.Helper()
	v := k.Table()
	for _, a := range acts {
		if found := slices.Contains(v.Tools, a) || slices.ContainsFunc(v.Buttons, func(b gamedesk.Button) bool { return b.Act == a }); found != want {
			t.Errorf("act %d is on the page: %v", a, found)
		}
	}
}

func ends(t *testing.T, k *sample.Kit, want played.End) {
	t.Helper()
	if got := k.Ends(); got != want {
		t.Errorf("it ended %+v, not %+v", got, want)
	}
}

func names(of []gambit.Square) (out string) {
	for _, s := range of {
		out += s.Name()
	}
	return out
}

// FR-042, FR-044, FR-045, FR-002 and FR-004.
func TestChoosingAndMoving(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	says(t, k, "Player 1, tap a piece.")
	says(t, k, "White moves first.")
	k.Taps("e5", "e7")
	if v := k.Table(); v.Chosen != gambit.Nowhere {
		t.Error("an empty square or a piece of the other side is chosen")
	}
	k.Taps("e2", "g1")
	if v := k.Table(); v.Chosen.Name() != "g1" || names(v.Free) != "h3f3" || len(v.Takes) != 0 {
		t.Errorf("%s may go to %s", v.Chosen.Name(), names(v.Free))
	}
	says(t, k, "Tap where the knight goes.")
	k.Taps("g1")
	if k.Table().Chosen != gambit.Nowhere {
		t.Error("a second tap does not let go")
	}
	k.Taps("h1")
	says(t, k, "No legal move for the rook.")
	k.Plays("e4 d5 exd5")
	k.Taps("d8")
	if v := k.Table(); names(v.Takes) != "d5" || v.Last[1].Name() != "d5" || len(v.Taken[0]) != 1 || len(v.Taken[1]) != 0 {
		t.Errorf("takes %s, taken %v", names(v.Takes), v.Taken)
	}
	k.Do(Square, -1)
	k.Do(Square, gambit.Squares)
	k.Restart()
	texts(t, k, "e2e4 d7d5 e4d5")
	if v := k.Table(); v.At.Turn() != gambit.Black || v.Chosen != gambit.Nowhere {
		t.Error("the game is not back")
	}
}

// FR-046.
func TestATapAtTheOldPicture(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Taps("e2", "e4")
	k.Clock.Pass(Settles - 1)
	k.Do(Square, int(gambit.At(4, 6)))
	if k.Table().Chosen != gambit.Nowhere {
		t.Error("a tap before the panel has settled chooses a piece")
	}
	k.Clock.Pass(1)
	k.Do(Square, int(gambit.At(4, 6)))
	k.Do(Square, int(gambit.At(4, 4))) // at once, the position being the same
	texts(t, k, "e2e4 e7e5")
}

// FR-047 and FR-015.
func TestAPawnBecomesAPiece(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.From("6k1/1P3ppp/8/8/8/5N2/r4PPP/6K1 w - - 0 41")
	k.Do(Becomes, 0)
	k.Taps("b7", "b8")
	says(t, k, "Pawn to b8: choose its new piece.")
	says(t, k, "The clock runs on")
	k.Taps("f3")
	k.Do(Becomes, len(gambit.Promotions))
	if v := k.Table(); !v.Pawn || v.Live || v.Chosen.Name() != "b7" || len(v.Free) != 1 {
		t.Errorf("%+v", v.Shown)
	}
	k.Do(LeavePawn, 0)
	if v := k.Table(); v.Pawn || v.Chosen.Name() != "b7" {
		t.Error("the pawn is not still chosen")
	}
	k.Taps("b8")
	k.Do(Becomes, 3)
	texts(t, k, "b7b8n")
}

// FR-048.
func TestAMoveShownBeforeItIsPlayed(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetAsks, 1))
	k.Taps("e2", "e4")
	says(t, k, "Play 1. e4?")
	if v := k.Table(); v.At.At(gambit.At(4, 3)) == 0 || v.Plates[0].Tag != "to move" {
		t.Error("the move is not shown")
	}
	k.Taps("e7")
	k.Do(NotSeen, 0)
	k.Do(PlaySeen, 0)
	texts(t, k, "")
	k.Taps("d2", "d4")
	k.Do(PlaySeen, 0)
	texts(t, k, "d2d4")
}

// FR-041, FR-049 and FR-050.
func TestHowTheBoardLies(t *testing.T) {
	t.Parallel()
	k := sample.New()
	flips := func(want bool, after string) {
		t.Helper()
		if k.Table().Flip != want {
			t.Errorf("%s: Black near is %v", after, !want)
		}
	}
	k.Chooses()
	flips(false, "a new game")
	k.Do(TurnBoard, 0)
	flips(true, "turned by hand")
	k.Restart()
	flips(true, "after a restart")
	k.Do(TurnBoard, 0)
	flips(false, "turned back")
	k.Do(TurnBoard, 0)
	k.Chooses(tap(SetLies, int(Turns)))
	flips(false, "another game")
	k.Plays("e4")
	flips(true, "after a move")
	k.Chooses(tap(SetLies, int(Facing)))
	k.Plays("e4 e5")
	flips(false, "face to face")
	if v := k.Table(); !v.Facing || !slices.Equal(v.Tools, []gamedesk.Act{gamedesk.GoHome, gamedesk.TakeBack, ToDraw, gamedesk.Resign}) {
		t.Errorf("%v, tools %v", v.Facing, v.Tools)
	}
	k.Chooses(append(sample.Against(3), tap(SetSides, int(ChangeOver)))...)
	flips(true, "a person with Black")
	k.Chooses(tap(SetIts, 1))
	flips(false, "the computer's side near")
	k.Does(tap(gamedesk.Resign, 0), tap(gamedesk.No, 0))
	k.Do(AsTwo, 0)
	flips(false, "two people from then on")
	k.Do(AsTwo, 0)
	if k.Last().Seats[0].Who != played.Guest || k.Last().Set.Lies != Stays {
		t.Errorf("%+v", k.Last().Start)
	}
}

// FR-085 to FR-088.
func TestTakingBack(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	has(t, k, false, gamedesk.TakeBack, ToDraw)
	k.Do(gamedesk.TakeBack, 0)
	k.Plays("e4 e5 Nf3 Nc6")
	k.Do(gamedesk.TakeBack, 0)
	says(t, k, "Player 1 asks to take back 2. Nf3 and 2... Nc6. Player 2?")
	if v := k.Table(); v.At.Number() != 2 || !strings.HasSuffix(v.Info, "move 2 again") || v.Plates[1].Tag != "to answer" {
		t.Errorf("%q, %+v", v.Info, v.Plates)
	}
	k.Do(gamedesk.No, 0)
	texts(t, k, "e2e4 e7e5 g1f3 b8c6")
	k.Do(gamedesk.TakeBack, 0)
	k.Do(Fewer, 0)
	says(t, k, "Player 2 asks to take back 2... Nc6. Player 1?")
	k.Do(gamedesk.Yes, 0)
	texts(t, k, "e2e4 e7e5 g1f3")
	k.Chooses(tap(SetKind, 1))
	k.Plays("e4 e5")
	has(t, k, false, gamedesk.TakeBack, gamedesk.TryMove, gamedesk.Pause)
	k.Do(gamedesk.TakeBack, 0)
	texts(t, k, "e2e4 e7e5")

	k.Chooses(append([]kit.Tap{tap(SetKind, 0)}, sample.Against(1)...)...)
	k.Plays("e4 e5 Nf3")
	k.Do(gamedesk.TakeBack, 0) // while the computer thinks
	texts(t, k, "e2e4 e7e5")
	k.Do(gamedesk.TakeBack, 0)
	texts(t, k, "")
}

// FR-089 to FR-091.
func TestTryingAMove(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(4)...)
	k.Plays("d4 Nf6")
	k.Do(gamedesk.PlayTried, 0)
	k.Do(gamedesk.TryMove, 0)
	has(t, k, false, gamedesk.PlayTried, gamedesk.TakeBack)
	k.Do(gamedesk.TakeBack, 0)
	k.Taps("c2")
	says(t, k, "Blue frame")
	k.Taps("c4")
	says(t, k, "2. c4 was tried first")
	k.Do(WouldPlay, 0)
	says(t, k, "looks for its move")
	k.Taps("a7")
	k.Engine.Says = []Candidate{{Move: "e7e6"}}
	if err := k.Thinks(); err != nil || k.Engine.Asked[1].Elo != 1600 {
		t.Error(err, k.Engine.Asked)
	}
	if v := k.Table(); v.Plates[0].Tag != "to move" || v.Info != "the game waits" || len(v.Rows) != 2 {
		t.Errorf("%+v", v.Table)
	}
	k.Do(gamedesk.TakeBack, 0)
	k.Do(WouldPlay, 0)
	if k.Thinks() == nil {
		t.Error("a silent engine is no error")
	}
	says(t, k, "The computer gave no answer.")
	texts(t, k, "d2d4 g8f6")
	k.Do(gamedesk.PlayTried, 0)
	texts(t, k, "d2d4 g8f6 c2c4")
	k.Restart()
	texts(t, k, "d2d4 g8f6 c2c4")
	k.Plays("e6")
	k.Does(tap(gamedesk.TryMove, 0), tap(gamedesk.LeaveTrying, 0))
	if k.Page() != gamedesk.Play {
		t.Error("the way back leads elsewhere")
	}
}

// FR-089: a pawn that becomes a piece and a mate in the branch.
func TestTheEndOfABranch(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.From("6k1/1P3ppp/8/8/8/5N2/r4PPP/6K1 w - - 0 41", sample.Against(1)...)
	k.Do(gamedesk.TryMove, 0)
	k.Taps("b7", "b8")
	says(t, k, "choose its new piece")
	k.Do(Becomes, 0)
	if v := k.Table(); v.Live || v.Check.Name() != "g8" {
		t.Errorf("%+v", v.Shown)
	}
	has(t, k, false, WouldPlay)
	k.Do(WouldPlay, 0)
	texts(t, k, "")
}

// FR-032 and FR-012.
func TestWhatDoesNotHappen(t *testing.T) {
	t.Parallel()
	k := sample.New()
	for _, a := range []gamedesk.Act{Square, gamedesk.Yes, gamedesk.TakeBack} {
		k.Passes(Settles)
		k.Do(a, 1) // with no game open
	}
	k.Chooses()
	k.Plays("f3 e5 g4 Qh4")
	ends(t, k, played.End{Winner: 1, How: "mate"})
	k.Taps("e2", "e3")
	k.Does(tap(gamedesk.TakeBack, 0), tap(Accept, 0), tap(Refuse, 0), tap(Offer, 0), tap(ToDraw, 0), tap(Claim, 0), tap(AsTwo, 0))
	texts(t, k, "f2f3 e7e5 g2g4 d8h4")
	says(t, k, "Checkmate. Player 2 wins.")
	k.Do(gamedesk.Rematch, 0)
	if g := k.Last(); g.Seats[0].Player != 2 || g.Seats[1].Player != 1 {
		t.Errorf("%+v", g.Seats)
	}
	k.Games.Err = errDisk
	k.Taps("e2", "e4")
	says(t, k, "could not be saved")
	k.Does(tap(AsTwo, 0))
	k.Games.Err = nil
	k.Chooses(sample.Against(1)...)
	k.Games.Err = errDisk
	k.Do(AsTwo, 0)
	says(t, k, "could not be saved")
}

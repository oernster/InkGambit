package application_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	. "inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/control"
	"inkgambit/internal/domain/gambit"
)

const (
	mated  = "e4 e5 Bc4 Nc6 Qh5 Nf6 Qxf7#"
	passes = "e4 e5 Nf3 Nc6 Bb5 a6 Ba4 Nf6 O-O Be7 Re1 b5"
)

// on is the button that is chosen of a row.
func on(of []gamedesk.Choice) int {
	return slices.IndexFunc(of, func(c gamedesk.Choice) bool { return c.On })
}

// FR-060, FR-061, FR-064, FR-070, FR-072 and FR-082.
func TestThePageOfANewGame(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	v := k.Setup()
	if on(v.Sides) != 0 || on(v.Clocks) != 0 || on(v.Kinds) != 0 || on(v.Lies) != 0 || v.Asks || v.Stands != "" || v.Base.Value != "" || k.Look() != Staunton {
		t.Errorf("%+v", v)
	}
	if v.Clocks[1].Name.Typed != "90 + 30" || len(v.Clocks) != 8 || v.Seats[0].Side != "White" {
		t.Errorf("%+v", v.Clocks)
	}
	k.Does(sample.Clocks(Own), tap(SetBase, 0), tap(SetExtra, 1), tap(SetLate, 1), tap(SetKind, 1), tap(SetAsks, 1))
	for range 30 {
		k.Do(SetBase, 0)
	}
	for range 30 {
		k.Do(SetExtra, 0)
	}
	if v := k.Setup(); v.Base.Down || v.Extra.Down || len(v.Late) != 0 || v.ClockNote == "" || v.KindNote == "" || !v.Asks {
		t.Errorf("%+v", v)
	}
	k.Do(SetExtra, 1)
	if v := k.Setup(); on(v.Late) != 1 {
		t.Errorf("%+v", v.Late)
	}
	k.Do(gamedesk.Start, 0)
	if g := k.Last(); !g.Rated || g.Clock != control.Late(time.Minute, time.Second) {
		t.Errorf("%+v", g.Clock)
	}
	k.Chooses(tap(SetLate, 0))
	if g := k.Last(); g.Clock != control.Own(time.Minute, time.Second) {
		t.Errorf("%+v", g.Clock)
	}
	k.Do(gamedesk.GoNew, 0)
	k.Does(sample.Against(3)...)
	k.Do(SetIts, 1)
	if v := k.Setup(); !v.Computer || len(v.Kinds) != 1 || on(v.Lies) != 1 || len(v.Seats[1].Levels) != 8 || v.Seats[1].Levels[2].Name.Typed != "3" || v.Seats[1].Levels[2].Under != "Casual" {
		t.Errorf("%+v", v)
	}
	k.Chooses(tap(SetIts, 0))
	if g := k.Last(); g.Rated || g.Seats[1].Level != 2 || g.Set.Lies != Stays {
		t.Errorf("%+v", g.Start)
	}
}

// FR-061.
func TestWhiteByLot(t *testing.T) {
	t.Parallel()
	k := sample.New()
	whites := map[int]int{}
	for range 8 {
		k.Chooses(tap(SetSides, int(ByLot)))
		whites[k.Last().Seats[0].Player]++
		says(t, k, "has White.")
	}
	if len(whites) != 2 {
		t.Errorf("White went to %v", whites)
	}
}

// FR-116, FR-117 and FR-120.
func TestSetsAndBoards(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Does(tap(gamedesk.GoLooks, 0), tap(gamedesk.SetLook, int(Plain)), tap(SetBoard, int(Green)), tap(SetBare, 1))
	k.Restart()
	v := k.Equipment()
	board, letters := k.Board()
	if !v.Sets[Plain].On || on(v.Boards) != int(Green) || on(v.Letters) != 1 || board != Green || letters || k.Look() != Plain {
		t.Errorf("%+v", v)
	}
	k.Do(SetBare, 0)
	if on(k.Equipment().Letters) != 0 {
		t.Error("the letters are not back")
	}
}

// FR-001 and FR-126.
func TestTheFrontPageAndTheList(t *testing.T) {
	t.Parallel()
	k := sample.New()
	if v := k.Front(); v.Open != nil || v.Games != "" {
		t.Errorf("%+v", v)
	}
	k.Chooses(sample.Clocks(3))
	k.Plays("f3 e5 g4 Qh4")
	k.Chooses(sample.Clocks(4))
	k.Plays("c4 e5")
	if v := k.Front(); v.Turn[2] != "casual, 10 + 5" {
		t.Errorf("%q", v.Turn)
	}
	k.Chooses(sample.Clocks(0))
	k.Plays(passes)
	k.Do(gamedesk.GoHome, 0)
	if acts, _ := k.Extras(); acts != nil {
		t.Errorf("acts of a game: %v", acts)
	}
	v := k.Front()
	if v.Open == nil || !slices.Equal(v.Turn, []string{"Move 7", "White to move", "casual, no clock"}) || v.More == "" || v.Games != "3 kept" {
		t.Errorf("%+v", v)
	}
	if b := Small(v.Open.Game); b.At.Number() != 7 || b.Last[1].Name() != "b5" {
		t.Errorf("%+v", b.Last)
	}
	k.Do(gamedesk.GoGames, 0)
	of := k.Desk.Games(8)
	if len(of.Rows) != 3 || of.Rows[2].How[1].Typed != " won by mate" || of.Rows[2].What != "casual, 15 + 10, 2 moves" || of.Rows[1].What != "casual, 10 + 5, move 2" {
		t.Errorf("%+v", of.Rows)
	}
	for _, c := range []struct{ times, rows int }{{1, 1}, {1, 0}, {1, 2}} { // without a clock, classical, rapid
		for range c.times {
			k.Do(gamedesk.Narrow, 1)
		}
		if n := len(k.Desk.Games(8).Rows); n != c.rows {
			t.Errorf("%d games, not %d", n, c.rows)
		}
	}
	k.Do(gamedesk.GoGames, 0)
	for range 3 {
		k.Do(gamedesk.Narrow, 2) // draws
	}
	if n := k.Desk.Games(8); len(n.Rows) != 0 {
		t.Errorf("%+v", n.Rows)
	}
}

// How each end is told, on the game's page, in the list and beside a game played through.
func TestHowEndsAreTold(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		end               played.End
		said, how, beside string
	}{
		{played.End{Winner: 1, Reason: played.Resigned}, "Player 2 wins: Player 1 resigned.", "Player 2 won, resigned", "Player 2 won as the other side resigned after move 4."},
		{played.End{Winner: 0, Reason: played.TimeUp}, "Player 2's time is up. Player 1 wins.", "Player 1 won, time up", "Player 1 won on time after move 4."},
		{played.End{Winner: played.Nobody, Reason: played.Agreed, How: "settled"}, "after the time was up", "Draw agreed", "Draw agreed, after move 4."},
		{played.End{Winner: played.Nobody, Reason: played.Agreed, How: "abandoned", Void: true}, "Ended without a result.", "No result", "No result, after move 4."},
	} {
		k := sample.New()
		k.Chooses()
		k.Plays(strings.TrimSuffix(mated, " Qxf7#"))
		g := &k.Games.Kept[0]
		g.End = &c.end
		if err := Check(*g); err != nil {
			t.Error(err)
		}
		k.Restart()
		says(t, k, c.said)
		how := ""
		for _, w := range k.Desk.Desk.Games(8).Rows[0].How {
			how += w.Typed
		}
		k.Does(tap(gamedesk.OpenGame, g.ID), tap(gamedesk.Step, 2))
		if v := k.Table(); how != c.how || strings.ReplaceAll(v.Beside, "move 3", "move 4") != c.beside {
			t.Errorf("%q and %q", how, v.Beside)
		}
	}
}

// FR-127 and FR-055.
func TestAGamePlayedThrough(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Clocks(4), tap(SetKind, 1))
	k.Plays(mated)
	says(t, k, "Both ratings changed.")
	if v := k.Front(); v.Open != nil {
		t.Error("an ended game waits to go on")
	}
	k.Do(gamedesk.OpenGame, k.Last().ID)
	if v := k.Table(); v.Step != 7 || v.Steps != 7 || !strings.HasPrefix(v.Said, "Checkmate") || v.Plates[0].Tag != "won" {
		t.Errorf("%+v", v.Table)
	}
	for _, c := range []struct {
		step      int
		said, tag string
	}{{0, "Before the first move.", ""}, {3, "After White's move 2 of 4.", "moved"}, {4, "After move 2 of 4.", ""}} {
		k.Do(gamedesk.Step, c.step)
		v := k.Table()
		if says(t, k, c.said); c.step == 3 && v.Plates[0].Tag != c.tag || v.At.Turn() != gambit.Side(c.step%2) || v.Plates[0].Clock == "" {
			t.Errorf("step %d: %+v", c.step, v.Table)
		}
	}
	k.Do(ToMoves, 0)
	v := k.Pairs(3)
	if v.Pages != 2 || len(v.Rows) != 1 || !v.Last || v.Rows[0].White != "Qxf7#" || !strings.HasSuffix(v.Info, "4 moves") {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.Turn, 0)
	if v := k.Pairs(3); len(v.Rows) != 3 || v.Last || !slices.Contains(v.Tools, gamedesk.Notes) {
		t.Errorf("%+v", v)
	}
	k.Restart()
	if k.Page() == Written {
		t.Error("a page of no game shows")
	}
	k.Does(tap(gamedesk.OpenGame, 1), tap(ToMoves, 0), tap(ToGame, 0))
	if k.Page() != gamedesk.Replay {
		t.Errorf("page %d", k.Page())
	}
	k.Chooses()
	k.Plays("e4")
	k.Do(ToMoves, 0)
	if v := k.Pairs(3); !strings.HasSuffix(v.Info, "move 1") || slices.Contains(v.Tools, gamedesk.Notes) { // it is rated still
		t.Errorf("%+v", v)
	}
}

// A check within a game played through.
func TestACheckIsShown(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap(SetKind, 0))
	k.Plays("e4 e5 Nf3 d6 d4 exd4 Bb5")
	says(t, k, "Check. Player 2, your king is attacked.")
	k.Plays("c6")
	k.Does(tap(gamedesk.Resign, 0), tap(gamedesk.Yes, 0), tap(gamedesk.OpenGame, 1), tap(gamedesk.Step, 7))
	says(t, k, "Red double frame: the king in check.")
	k.Chooses()
	k.Does(tap(gamedesk.Resign, 0), tap(gamedesk.Yes, 0))
	says(t, k, "Saved under Games.")
}

// FR-066, FR-067 and FR-070.
func TestAPlayersPage(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Clocks(3), tap(SetKind, 1))
	k.Plays(mated)
	k.Chooses(append(sample.Against(4), sample.Clocks(0))...)
	k.Plays(mated)
	k.Does(tap(gamedesk.GoPlayers, 0))
	if p := k.Everyone(4); p.Of[0].Played != "2 games: 2 won, 0 drawn, 0 lost" || p.Of[0].Rating != "1216" || p.Of[1].Rating != "1184" {
		t.Errorf("%+v", p.Of)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	v := k.Player()
	if v.Title != "Local rapid rating" || v.Tables[0].Rows[0].Of[1] != 1 || v.Tables[1].Rows[3].Of[1] != 1 || !strings.Contains(v.Says, "rated games, 1 so far") {
		t.Errorf("%+v", v)
	}
	for _, want := range []string{"blitz", "bullet", "classical"} {
		k.Do(OtherClass, 0)
		if v := k.Player(); v.Title != "Local "+want+" rating" || v.Rated != 0 {
			t.Errorf("%q", v.Title)
		}
	}
}

// FR-007 and FR-008.
func TestLessons(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoHow, 0)
	for i := range Lessons {
		k.Do(gamedesk.Turn, i)
		l, at, of := k.Lesson()
		if at != i || of != Lessons || l.Title == "" {
			t.Errorf("page %d of %d: %+v", at, of, l.Title)
		}
		if i == Lessons-1 {
			if len(l.Laws) != 9 || !strings.Contains(l.Laws[0].Says, "FIDE Laws of Chess, 1 January 2023") {
				t.Errorf("%+v", l.Laws)
			}
			continue
		}
		if l.At == (gambit.Position{}) || l.Says == "" || l.Under == "" {
			t.Errorf("page %d has no board", i)
		}
		if l.Chosen != gambit.Nowhere && len(l.Free)+len(l.Takes) == 0 {
			t.Errorf("page %d marks nothing", i)
		}
	}
	k.Do(gamedesk.Turn, 5)
	if l, _, _ := k.Lesson(); len(l.Arrows) != 2 || !l.At.Allows(gambit.Move{From: l.Chosen, To: l.Free[0]}) || !l.At.Allows(gambit.Move{From: l.Chosen, To: l.Free[1]}) {
		t.Errorf("castling: %+v", l)
	}
	k.Do(gamedesk.Turn, 6)
	if l, _, _ := k.Lesson(); names(l.Takes) != "d6" {
		t.Errorf("in passing: %+v", l.Takes)
	}
	k.Do(gamedesk.Turn, 8)
	if l, _, _ := k.Lesson(); !l.At.Mate() {
		t.Error("the mate is none")
	}
	k.Do(gamedesk.Turn, 9)
	if l, _, _ := k.Lesson(); !l.At.Stalemate() {
		t.Error("the draw is none")
	}
}

// What was remembered is put right where this app could not have written it.
func TestAStateThatIsNotSound(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoHome, 0)
	s, _ := k.State.Read()
	s.Setup.Clock, s.Board, s.Class = 99, 99, 99
	if err := k.State.Write(s); err != nil {
		t.Fatal(err)
	}
	k.Restart()
	if board, _ := k.Board(); board != Wood || on(k.Setup().Clocks) != 0 || k.Player().Title != "Local rapid rating" {
		t.Error("it is taken as it is")
	}
}

// FR-012, FR-130: a kept game that the rules could not have come to.
func TestGamesThatCannotBe(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Plays("e4 e5")
	good := k.Last()
	if err := Check(good); err != nil {
		t.Fatal(err)
	}
	for name, spoils := range map[string]func(*Game){
		"a level":         func(g *Game) { g.Seats[1].Level = 8 },
		"two computers":   func(g *Game) { g.Seats[0].Who, g.Seats[1].Who = played.Machine, played.Machine },
		"another starter": func(g *Game) { g.Starter = 1 },
		"how it lies":     func(g *Game) { g.Set.Lies = 9 },
		"its position":    func(g *Game) { g.Set.From = "8/8" },
		"a move":          func(g *Game) { g.Moves[1].Text = "e7e4" },
		"an end":          func(g *Game) { g.End = &played.End{Winner: 1, How: "mate"} },
		"no end":          func(g *Game) { *g = g.With("agreed") },
	} {
		g := good
		g.Seats, g.Moves = slices.Clone(g.Seats), slices.Clone(g.Moves)
		if spoils(&g); Check(g) == nil {
			t.Errorf("%s: it is taken", name)
		}
	}
	mate := good.With("f1c4").With("b8c6").With("d1h5").With("g8f6").With("h5f7")
	mate.End = &played.End{How: "mate"}
	if err := Check(mate); err != nil {
		t.Error(err)
	}
}

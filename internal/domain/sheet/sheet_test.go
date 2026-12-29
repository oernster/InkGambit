package sheet

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"inkgambit/internal/domain/gambit"
)

func position(t *testing.T, fen string) gambit.Position {
	t.Helper()
	p, err := gambit.ReadFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// play goes on with a game by moves as people write them.
func play(t *testing.T, g Game, written string) Game {
	t.Helper()
	for _, w := range strings.Fields(written) {
		m, err := g.Position().Find(w)
		if err != nil {
			t.Fatal(err)
		}
		if g, err = g.Play(Action{Move: m}); err != nil {
			t.Fatalf("%s: %v", w, err)
		}
	}
	return g
}

const round = " Nf3 Nf6 Ng1 Ng8"

func rounds(n int) string { return strings.Repeat(round, n) }

// FR-018.
func TestTheSamePosition(t *testing.T) {
	t.Parallel()
	for moves, want := range map[string]int{
		rounds(2):             3,
		"e4 a6 e5 d5" + twice: 2, // the first time exd6 was possible
		"e4 a6 e5 d5" + twice + " Nf3 Nc6 Ng1 Nb8": 3,
		"e4 e5 Ke2 Ke7 Ke1 Ke8":                    1, // the rights to castle are gone
		"e4 Nc6 Nf3 Nb8 Ng1 Nc6 Nf3 Nb8 Ng1":       3, // nothing could ever take on e3
		"":                                         1,
		"Nf3 Nf6 Ng1":                              1,
	} {
		if got := play(t, New(gambit.First), moves).Times(); got != want {
			t.Errorf("after %s the position has come %d times, want %d", moves, got, want)
		}
	}
}

const twice = " Nf3 Nc6 Ng1 Nb8 Nf3 Nc6 Ng1 Nb8"

func ends(t *testing.T, g Game, how How, winner gambit.Side) {
	t.Helper()
	if h, w := g.Ended(); h != how || w != winner || g.Over() != (how != GoesOn) {
		t.Errorf("%v: it stands at %d, won by %d, want %d and %d", g.Texts(), h, w, how, winner)
	}
}

// FR-019 and FR-022.
func TestTheThirdAndTheFifthTime(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), rounds(2))
	claims := g.Claims()
	if len(claims) != 1 || claims[0].How != ThirdTime || claims[0].Move != OnTheBoard || g.Turn() != gambit.White {
		t.Fatalf("White may claim %+v", claims)
	}
	ends(t, g, GoesOn, gambit.Neither)
	claimed, err := g.Play(claims[0].Action)
	if err != nil {
		t.Fatal(err)
	}
	ends(t, claimed, ThirdTime, gambit.Neither)
	if m, with := claimed.Claimed(); with || m != OnTheBoard {
		t.Error("a move is claimed with")
	}
	if last := play(t, New(gambit.First), rounds(3)+" Nf3 Nf6 Ng1"); last.Over() || play(t, last, "Ng8").Len() != 16 {
		t.Error("it is over before the fifth time")
	}
	ends(t, play(t, New(gambit.First), rounds(4)), FifthTime, gambit.Neither)
}

// FR-020 and FR-023.
func TestFiftyAndSeventyFiveMoves(t *testing.T) {
	t.Parallel()
	at := func(quiet, moves string) Game {
		return play(t, New(position(t, "7k/8/8/8/8/8/R7/K7 w - - "+quiet+" 80")), moves)
	}
	if claims := at("99", "Rb2").Claims(); len(claims) != 1 || claims[0].How != FiftyMoves || claims[0].Move != OnTheBoard {
		t.Errorf("after 100 half-moves: %+v", claims)
	}
	claims := at("98", "Rb2").Claims()
	if len(claims) != 3 { // Kg8, Kg7 and Kh7
		t.Errorf("after 99 half-moves: %+v", claims)
	}
	for _, c := range claims {
		if c.How != FiftyMoves || c.Move == OnTheBoard {
			t.Errorf("claimed with a move: %+v", c)
		}
	}
	if claims := at("97", "Rb2").Claims(); claims != nil {
		t.Errorf("after 98 half-moves: %+v", claims)
	}
	last := position(t, "7k/8/6K1/8/8/8/R7/8 w - - 149 120")
	ends(t, play(t, New(last), "Rb2"), SeventyFive, gambit.Neither)
	ends(t, play(t, New(last), "Ra8#"), Mate, gambit.White) // FR-024
	ends(t, New(position(t, "7k/8/6K1/8/8/8/R7/8 w - - 150 120")), SeventyFive, gambit.Neither)
}

// FR-021: the move is written down, not played.
func TestAClaimWithAMove(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), round+" Nf3 Nf6 Ng1")
	claims := g.Claims()
	if len(claims) != 1 || claims[0].How != ThirdTime || g.Position().Written(claims[0].Move) != "Ng8" {
		t.Fatalf("Black may claim %+v", claims)
	}
	claimed, err := g.Play(claims[0].Action)
	if err != nil {
		t.Fatal(err)
	}
	ends(t, claimed, ThirdTime, gambit.Neither)
	if m, with := claimed.Claimed(); !with || m != claims[0].Move || claimed.Len() != g.Len() || claimed.Position() != g.Position() || claimed.Claims() != nil {
		t.Error("the move of the claim is played")
	}
	e5, _ := g.Position().Find("e5")
	for _, m := range []gambit.Move{OnTheBoard, e5, {From: 1, To: 2}} {
		if same, err := g.Play(Action{Does: Claims, Move: m}); !errors.Is(err, ErrClaim) || same.Over() {
			t.Errorf("a claim with %s: %v", m.Text(), err)
		}
	}
}

// FR-016, FR-017, FR-032.
func TestAfterTheEnd(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), "f3 e5 g4 Qh4#")
	ends(t, g, Mate, gambit.Black)
	e4, _ := gambit.ReadMove("e2e4")
	for _, a := range []Action{{Move: e4}, {Does: Claims}, {Does: Agrees}, {Does: Dead}} {
		if same, err := g.Play(a); !errors.Is(err, ErrOver) || same.Len() != g.Len() {
			t.Errorf("%s after mate: %v", a.Text(), err)
		}
	}
	if _, err := g.Marked(Offered); !errors.Is(err, ErrOver) || g.MayOffer() || g.Offers() != gambit.Neither {
		t.Errorf("an offer after mate: %v", err)
	}
	ends(t, New(position(t, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1")), Stalemate, gambit.Neither)
}

// FR-025 as the sheet keeps it: the word of the app that neither side can mate.
func TestADeadPosition(t *testing.T) {
	t.Parallel()
	g, err := New(position(t, "8/8/4k3/4b3/8/3KB3/8/8 w - - 0 1")).Play(Action{Does: Dead})
	if err != nil {
		t.Fatal(err)
	}
	ends(t, g, DeadEnd, gambit.Neither)
}

// FR-029.
func TestAnOfferOfADraw(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), "e4")
	if _, err := g.Play(Action{Does: Agrees}); !errors.Is(err, ErrEarly) || g.MayOffer() {
		t.Errorf("agreed before Black has moved: %v", err)
	}
	if _, err := g.Marked(Offered); !errors.Is(err, ErrEarly) {
		t.Errorf("offered before Black has moved: %v", err)
	}
	if _, err := New(gambit.First).Play(Action{Move: g.Halves()[0].Move, Offer: Offered}); !errors.Is(err, ErrEarly) {
		t.Errorf("offered with the first move: %v", err)
	}
	g = play(t, g, "e5")
	offered, err := g.Marked(Offered)
	if err != nil || offered.Offers() != gambit.Black || g.Offers() != gambit.Neither || !g.MayOffer() || offered.Written(1) != "e5 (=)" {
		t.Errorf("Black offers: %v, %v", err, offered.Offers())
	}
	refused, _ := offered.Marked(Refused)
	if refused.Offers() != gambit.Neither || refused.Written(1) != "e5 (=)" {
		t.Error("a refused offer stands or is forgotten")
	}
	if on := play(t, offered, "Nf3"); on.Offers() != gambit.Neither {
		t.Error("a move refuses the offer too")
	}
	agreed, err := offered.Play(Action{Does: Agrees})
	if err != nil {
		t.Fatal(err)
	}
	ends(t, agreed, Agreed, gambit.Neither)
	if got := strings.Join(agreed.Texts(), " "); got != "e2e4 e7e5= agreed" {
		t.Errorf("written as %s", got)
	}
}

// FR-087: whatever is taken back, all is as it was.
func TestTakingBack(t *testing.T) {
	t.Parallel()
	for _, moves := range []string{
		"e4 a6 e5 d5" + twice + " Nf3 Nc6 Ng1 Nb8",
		"e4 Nf6 e5 d5 exd6 e5 Nf3 Be7 Bc4 O-O O-O",
		"a4 b5 axb5 a6 bxa6 Bb7 axb7 Nc6 bxa8=Q",
		rounds(4), "f3 e5 g4 Qh4#",
	} {
		games := []Game{New(gambit.First)}
		for _, w := range strings.Fields(moves) {
			games = append(games, play(t, games[len(games)-1], w))
		}
		last := games[len(games)-1]
		for n, want := range games {
			got := last.Back(n)
			h1, w1 := got.Ended()
			h2, w2 := want.Ended()
			if got.Position() != want.Position() || got.Times() != want.Times() || h1 != h2 || w1 != w2 || !slices.Equal(got.Texts(), want.Texts()) {
				t.Errorf("%s: back to %d half-moves is another game", moves, n)
			}
		}
		if again := play(t, last.Back(1), "Nf6"); last.Len() == again.Len() || last.Halves()[1].Move != games[2].Halves()[1].Move {
			t.Error("going on from there changed the game it was taken from")
		}
	}
}

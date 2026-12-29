package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
)

// Shown is a board with what is marked on it.
type Shown struct {
	At   gambit.Position
	Flip bool // Black is near
	// Last are the squares of the last move, both gambit.Nowhere for none; Check is the king that is attacked.
	Last  [2]gambit.Square
	Check gambit.Square
	// Chosen is the piece that is, which may go to Free and take on Takes.
	Chosen      gambit.Square
	Free, Takes []gambit.Square
}

// Upright are words that are said in another way where the board has all of the width; empty for the same ones.
type Upright struct{ Said, Key string }

// Table is a game's page: the game itself, moves being tried in it or an ended one played through.
type Table struct {
	gamedesk.Table
	Shown
	Upright Upright
	// Taken are the pieces each side has taken, Rows the moves for the column beside the board.
	Taken [2][]gambit.Kind
	Rows  []sheet.Row
	// Club is what the computer's level is called, said where there is room.
	Club string
	// Pawn reports a pawn that waits for its new piece.
	Pawn bool
	// Facing has the pieces, the name and the questions of the far player stand upside down; To is whose turn it is
	// to read.
	Facing bool
	To     gambit.Side
	// Usual reports that there is nothing to say but whose turn it is.
	Usual bool
}

// What tells the marks on the board (FR-043).
const (
	lastKey  = "Yellow corners: the last move."
	marksKey = "Blue frame: the piece chosen. Green disc: a free square. Orange corners: it can take there. " + lastKey
	shortKey = "Blue: the piece chosen. Green: free. Orange corners: it can take. Yellow: the last move."
	checkKey = "Red double frame: the king in check. "
	waitsKey = "The clock runs on until a piece is chosen."
	saved    = " Saved under Games."
)

// says are the words of the page, the second ones upright.
func (v *Table) says(wide, upright string) { v.Said, v.Upright.Said = wide, upright }
func (v *Table) keys(wide, upright string) { v.Key, v.Upright.Key = wide, upright }

// shown is the game as the page has it: with the branch, as far as it is played through or before what is to be
// taken back.
func (t *Desk) shown() sheet.Game {
	switch {
	case t.S.Page == gamedesk.Trying:
		return t.branch
	case t.S.Page == gamedesk.Replay && t.S.Step < t.of.Len():
		return t.of.Back(t.S.Step)
	case t.Ask == gamedesk.AskBack:
		return t.of.Back(t.of.Len() - t.goes)
	case t.seen != nil:
		of, _ := t.of.Play(sheet.Action{Move: *t.seen}) // one of the legal ones
		return of
	}
	return t.of
}

// drawn is a board as a page shows it.
func drawn(of sheet.Game) Shown {
	p := of.Position()
	s := Shown{At: p, Last: [2]gambit.Square{gambit.Nowhere, gambit.Nowhere}, Check: gambit.Nowhere, Chosen: gambit.Nowhere}
	if n := of.Len(); n > 0 {
		m := of.Halves()[n-1].Move
		s.Last = [2]gambit.Square{m.From, m.To}
	}
	if p.Check() {
		s.Check = p.King(p.Turn())
	}
	return s
}

// chooses marks a piece with where it may go.
func (s *Shown) chooses(at gambit.Square) {
	s.Chosen = at
	for _, m := range s.At.From(at) {
		of := &s.Free
		if s.At.Takes(m) != gambit.Nowhere {
			of = &s.Takes
		}
		if n := len(*of); n == 0 || (*of)[n-1] != m.To { // a pawn has four moves to one square
			*of = append(*of, m.To)
		}
	}
}

// Table is the game's page as it stands.
func (t *Desk) Table() Table {
	g, of := t.Sit.Game(), t.shown()
	v := Table{Table: t.Desk.Table(colour), Shown: drawn(of), Rows: of.Rows(), Facing: g.Set.Lies == Facing}
	v.Flip, v.To, v.Info, v.Key = t.flipped(), of.Turn(), t.informs(of), lastKey
	t.steps(&v)
	for side := range v.Taken {
		v.Taken[side] = of.Taken(gambit.Side(side))
		if g.Seats[side].Who == played.Machine {
			v.Plates[side].Under, v.Club = fmt.Sprintf("Level %d", g.Seats[side].Level+1), levels.All[g.Seats[side].Level].Name
		}
	}
	if t.chosen != gambit.Nowhere {
		v.chooses(t.chosen)
	}
	if of.Len() == 0 {
		v.keys("", "White moves first.")
	}
	switch {
	case t.S.Page == gamedesk.Trying:
		t.trying(&v)
	case t.S.Page == gamedesk.Replay:
		t.replay(&v)
	case g.Over():
		t.over(&v)
	case t.settling():
		seat, other := t.Sit.Turn(), 1-t.Sit.Turn()
		v.Said, v.Tools = fmt.Sprintf("%s's time is up. Looking whether %s could still win.", t.Spoken(g, seat), t.Spoken(g, other)), home
		v.Upright.Key = ""
		if v.tags(seat, "time up"); t.Failed {
			v.button("Try again", gamedesk.TryAgain, 0)
		}
	case t.Ask != gamedesk.Nothing:
		t.question(&v)
	case g.Paused:
		t.Paused(&v.Table, "The board")
		if g.Rated {
			v.Buttons = []gamedesk.Button{{Label: "Go on as rated", Act: gamedesk.Resume, Strong: true}, {Label: "Make it casual", Act: gamedesk.MakeCasual}}
		}
	default:
		t.playing(&v)
	}
	if t.Says != "" {
		v.says(t.Says, "")
	}
	return v
}

// home is the way out that every page has.
var home = []gamedesk.Act{gamedesk.GoHome}

// colour is the line beneath a name.
func colour(_ Game, seat int) string { return gambit.Side(seat).Name() }

// tags says something on one plate alone.
func (v *Table) tags(seat int, says string) {
	for i := range v.Plates {
		if v.Plates[i].Tag = ""; i == seat {
			v.Plates[i].Tag = says
		}
	}
}

func (v *Table) button(label string, act gamedesk.Act, at int) {
	v.Buttons = append(v.Buttons, gamedesk.Button{Label: label, Act: act, At: at, Strong: len(v.Buttons) == 0})
}

// informs is the line under the title: what the game counts for, its clock and how far it is.
func (t *Desk) informs(of sheet.Game) string {
	g := t.Sit.Game()
	s := gamedesk.Counts(g)
	if g.Clock.Timed() {
		s += ", " + clockName(g.Clock)
	}
	switch {
	case t.S.Page == gamedesk.Replay:
		return s
	case g.Over():
		return s + ", " + moved(t.of)
	}
	s += fmt.Sprintf(", move %d", of.Position().Number())
	if t.Ask == gamedesk.AskBack {
		s += " again"
	}
	return s
}

// moved is how many moves a game has had, one of both sides being one.
func moved(of sheet.Game) string { return gamedesk.Many(len(of.Rows()), "move") }

// tools are those of a game that goes on.
func (t *Desk) tools() []gamedesk.Act {
	g, out := t.Sit.Game(), []gamedesk.Act{gamedesk.GoHome}
	computer := gamedesk.Machine(g) != gamedesk.None
	if t.canTakeBack() {
		out = append(out, gamedesk.TakeBack)
	}
	if g.Set.Lies == Facing {
		if t.of.MayOffer() {
			out = append(out, ToDraw)
		}
		return append(out, gamedesk.Resign)
	}
	if t.of.Len() == 0 {
		out = append(out, TurnBoard)
	}
	if computer && t.Live() {
		out = append(out, gamedesk.TryMove)
	}
	if t.of.Len() > 0 && !(computer && t.Live() && g.Clock.Timed()) { // else in the corner menu
		out = append(out, ToMoves)
	}
	if t.of.MayOffer() && t.Live() {
		out = append(out, ToDraw)
	}
	if !g.Rated && (!computer || !t.Live() || g.Clock.Timed() || t.of.Len() == 0) {
		out = append(out, gamedesk.Pause)
	}
	return append(out, gamedesk.Resign)
}

// playing fills in a game that goes on.
func (t *Desk) playing(v *Table) {
	g, turn := t.Sit.Game(), t.Sit.Turn()
	name := t.Spoken(g, turn)
	v.Tools = t.tools()
	if v.Check != gambit.Nowhere {
		v.Key = checkKey + lastKey
	}
	switch by := t.of.Offers(); {
	case t.Failed:
		t.fault(v)
	case !v.Live:
		v.Said, v.Buttons = "The computer is thinking.", []gamedesk.Button{{Label: "Move now", Act: gamedesk.MoveNow}}
	case t.pawn != nil:
		v.Said, v.Tools, v.Pawn, v.Live, v.Rows = t.becomes(), home, true, false, nil
		v.keys("", waitsKey)
	case t.seen != nil:
		v.Said, v.Tools, v.Live = "Play "+named(t.shown(), t.of.Len())+"?", home, false
		v.button("Play", PlaySeen, 0)
		v.button("Not this", NotSeen, 0)
		v.tags(turn, "to move")
	case t.chosen != gambit.Nowhere:
		t.choosing(v)
	case by != gambit.Neither:
		who := t.Spoken(g, int(by)) + " offers a draw. " + name
		v.says(who+"?", who+", do you accept?")
		v.keys("Moving a piece refuses the offer too. "+lastKey, "")
		v.Tools = home
		v.button("Accept", Accept, 0)
		v.button("Refuse", Refuse, 0)
	case t.offers:
		v.Said = name + ", your offer of a draw goes with your next move."
	case v.Check != gambit.Nowhere:
		v.Said = "Check. " + name + ", your king is attacked."
	case len(t.claims) > 0 && t.claims[0].Move == sheet.OnTheBoard:
		v.Said = name + " may claim a draw: tap Draw."
	case g.Clock.Timed():
		v.Said, v.Usual = name+"'s clock is running.", true
		v.Key += " Above a minute the clocks show steps of 10 s."
	default:
		v.Said, v.Usual = name+", tap a piece.", true
	}
}

// choosing fills in that a piece is chosen.
func (t *Desk) choosing(v *Table) {
	kind := gamedesk.Lower(v.At.At(t.chosen).Kind().Name())
	v.Said = "Tap where the " + kind + " goes."
	if len(v.Free)+len(v.Takes) == 0 {
		v.Said = "No legal move for the " + kind + "."
	}
	v.keys(marksKey, shortKey)
}

func (t *Desk) becomes() string { return "Pawn to " + t.pawn.To.Name() + ": choose its new piece." }

// fault fills in that the computer cannot do what it has to (FR-104).
func (t *Desk) fault(v *Table) {
	v.Said, v.Tools = "The computer opponent has stopped. The game is saved.", home
	if t.without != "" {
		v.Said, v.Beside = "There is no computer to play against. The game is saved.", t.without
	}
	v.button("Try again", gamedesk.TryAgain, 0)
	v.button("Go on as two people", AsTwo, 0)
	v.button("Leave it for later", gamedesk.GoHome, 0)
}

// trying fills in the branch (FR-089).
func (t *Desk) trying(v *Table) {
	v.Title, v.Info, v.Said, v.Trying, v.Live = "Trying", "the game waits", "Trying: nothing here counts.", true, !t.branch.Over() && !t.would && t.pawn == nil
	v.tags(int(t.branch.Turn()), "to move")
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	from := t.of.Len()
	if t.branch.Len() > from {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
		first := named(t.branch, from)
		v.keys(first+" was tried first and is what would be played. "+lastKey, "")
		v.button("Play "+first, gamedesk.PlayTried, 0)
	}
	switch {
	case t.pawn != nil:
		v.Said, v.Pawn, v.Rows, v.Buttons, v.Tools = t.becomes(), true, nil, nil, home
		v.keys("", "Nothing here counts.")
		return
	case t.would:
		v.Said = "Trying: the computer looks for its move."
	case t.chosen != gambit.Nowhere:
		v.keys(marksKey, shortKey)
	}
	if v.Live {
		v.button("What would it play?", WouldPlay, 0)
	}
	v.button("Back to the game", gamedesk.LeaveTrying, 0)
}

// replay fills in an ended game as far as it is played through (FR-127).
func (t *Desk) replay(v *Table) {
	g := t.Sit.Game()
	v.Steps, v.Step, v.Rows = t.of.Len(), t.S.Step, nil
	if v.Step == v.Steps {
		steps := v.Steps
		t.over(v)
		v.Steps, v.Buttons = steps, nil
	} else {
		of := t.shown()
		v.Said, v.Beside = "Before the first move.", t.noted(g)
		if v.Step > 0 {
			v.Said = fmt.Sprintf("After move %d of %d.", len(of.Rows()), len(t.of.Rows()))
			if of.Turn() == gambit.Black {
				v.Said = fmt.Sprintf("After White's move %d of %d.", len(of.Rows()), len(t.of.Rows()))
			}
			v.tags(int(of.Turn().Other()), "moved")
		}
		if v.Check != gambit.Nowhere {
			v.Key = checkKey + lastKey
		}
		t.clocks(v)
	}
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.GoGames, ToMoves, gamedesk.Notes, gamedesk.Rematch}
}

// lists gives a game its words in the list of them.
func (t *Desk) lists(r *gamedesk.Row[Set]) {
	if r.Game.Over() {
		r.How = t.how(r.Game)
	}
}

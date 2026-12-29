package application

import (
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
)

// draws answers a tap on what ends a game without a move.
func (t *Desk) draws(a gamedesk.Act, at int) {
	switch a {
	case ToDraw:
		if t.puts(); t.Live() {
			t.Ask = askDraw // the clock goes on
		}
	case Claim:
		if at >= 0 && at < len(t.claims) {
			t.does(t.claims[at].Action)
		}
	case Offer:
		t.offersDraw()
	case Accept:
		if t.of.Offers() != gambit.Neither {
			t.does(sheet.Action{Does: sheet.Agrees})
		}
	case Refuse:
		if of, err := t.of.Marked(sheet.Refused); err == nil && t.of.Offers() != gambit.Neither {
			texts := of.Texts()
			t.Saves(func() error { return t.Sit.Amend(texts[len(texts)-1]) })
		}
	case NobodyWins:
		t.Ask = askLook
	case Settle:
		t.Saves(func() error {
			return t.Sit.Settle(played.End{Winner: played.Nobody, Reason: played.Agreed, How: settled})
		})
	case Abandon:
		t.puts()
		t.Asks(askLeave)
	case gamedesk.Yes:
		t.agrees(at)
	default:
		t.Does(a, at)
	}
}

// agrees does what was asked about.
func (t *Desk) agrees(at int) {
	switch t.Ask {
	case gamedesk.AskBack:
		t.goesBack()
	case gamedesk.AskResign:
		t.resigns()
	case askLeave:
		t.Saves(func() error {
			return t.Sit.Ends(played.End{Winner: played.Nobody, Reason: played.Agreed, How: abandoned, Void: true})
		})
	default:
		t.Does(gamedesk.Yes, at)
	}
}

// offersDraw has the next move carry an offer to a person (9.1.2 of the Laws); the computer answers at once by what
// its last search found (FR-112).
func (t *Desk) offersDraw() {
	if !t.of.MayOffer() {
		return
	}
	t.Asks(gamedesk.Nothing)
	switch g := t.Sit.Game(); {
	case gamedesk.Machine(g) == gamedesk.None:
		t.offers = true
	case t.valued == g.ID && levels.TakesDraw(t.value):
		t.does(sheet.Action{Does: sheet.Agrees})
	default:
		t.Says = "The computer refuses the draw. It plays on."
	}
}

// resigns ends the game as lost, else as a draw where the other side can never mate (FR-030 and FR-031).
func (t *Desk) resigns() {
	loses := t.Resigns()
	end := played.End{Winner: 1 - loses, Reason: played.Resigned}
	if t.could(gambit.Side(end.Winner)) == winnable.Cannot {
		end = played.End{Winner: played.Nobody, Reason: played.Resigned, How: unwinnable}
	}
	t.Saves(func() error { return t.Sit.Ends(end) })
}

// glance is how many positions are looked at where the page waits for it: most games are told by them.
const glance = 200

// could is whether a side can still mate, as far as is known or a glance tells.
func (t *Desk) could(side gambit.Side) winnable.Answer {
	if known := t.can[side]; known != winnable.Undecided {
		return known
	}
	return winnable.Look(t.of.Position(), side, glance, nil).Answer
}

// late is the end of a game in which a seat's time ran out: lost, unless the other side can never mate. Where a
// glance does not tell, the game stands until it was looked at longer (FR-075 to FR-077).
func (t *Desk) late(_ Game, out int) *played.End {
	other := gambit.Side(1 - out)
	return timeUp(other, t.could(other), nil)
}

// settling reports a game whose time ran out with its end still being looked for.
func (t *Desk) settling() bool {
	g := t.Sit.Game()
	return g.Clock.Timed() && g.Paused && !g.Over() && g.Left[turn(g)] == 0
}

// finds takes what a search found of whether each side can still mate: where neither can, the game is drawn at once
// (FR-025).
func (t *Desk) finds(can [2]winnable.Answer) (over bool) {
	t.can, t.checked = can, true
	if can != [2]winnable.Answer{winnable.Cannot, winnable.Cannot} {
		return false
	}
	t.does(sheet.Action{Does: sheet.Dead})
	return true
}

// Extras are the acts of a game in the corner menu, with their labels.
func (t *Desk) Extras() (acts []gamedesk.Act, labels []string) {
	acts, labels = t.Desk.Extras()
	if t.Sit == nil || t.S.Page != gamedesk.Play && t.S.Page != gamedesk.Replay {
		return acts, labels
	}
	own, named := []gamedesk.Act{}, []string{}
	if t.Sit.Game().Set.Lies != Facing { // where each has a side already
		own, named = append(own, TurnBoard), append(named, "Turn the board")
	}
	if t.Live() && !slices.Contains(t.tools(), ToMoves) {
		own, named = append(own, ToMoves), append(named, "The moves so far")
	}
	if acts != nil {
		acts, labels = append(acts, Abandon), append(labels, "End it without a result")
	}
	return append(own, acts...), append(named, labels...)
}

package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
)

// named is a half-move with its number: 2. Nf3 or 2... Nc6.
func named(of sheet.Game, half int) string {
	before := of.At(half)
	dots := "."
	if before.Turn() == gambit.Black {
		dots = "..."
	}
	return fmt.Sprintf("%d%s %s", before.Number(), dots, before.Written(of.Halves()[half].Move))
}

// question fills in what is asked with its answers.
func (t *Desk) question(v *Table) {
	g := t.Sit.Game()
	v.Tools = home
	switch t.Ask {
	case gamedesk.AskBack:
		t.asksBack(v)
	case gamedesk.AskResign:
		loses := t.Resigns()
		who := t.Spoken(g, loses) + " resigns? "
		if v.Said = who + t.Spoken(g, 1-loses) + " then wins."; t.can[1-loses] == winnable.Cannot {
			v.Said = who + "It is a draw all the same."
		}
		v.button("Yes, resign", gamedesk.Yes, 0)
		v.button("No, play on", gamedesk.No, 0)
	case askLeave:
		v.Said, v.Beside = "End this game without a result?", "It stays under Games and counts for nobody."
		v.button("Yes, end it", gamedesk.Yes, 0)
		v.button("No, play on", gamedesk.No, 0)
	case askDraw:
		t.drawing(v)
	case askLook:
		v.Said = "Looking whether a side can still mate."
		v.button("Play on", gamedesk.No, 0)
	case askFound:
		v.Said = t.found
		v.button("Play on", gamedesk.No, 0)
	default:
		t.Question(&v.Table)
		v.Covered = g.Paused
	}
}

// asksBack fills in that a player asks to take back: the one who made the first of the moves that go (FR-085).
func (t *Desk) asksBack(v *Table) {
	g, from := t.Sit.Game(), t.of.Len()-t.goes
	asks := int(t.of.At(from).Turn())
	gone := named(t.of, from)
	last := named(t.of, t.of.Len()-1)
	if t.goes > 1 {
		gone += " and " + last
	}
	v.Said = fmt.Sprintf("%s asks to take back %s. %s?", t.Spoken(g, asks), gone, t.Spoken(g, 1-asks))
	v.Key = "The board shows what would come back. The clocks stand meanwhile."
	v.tags(1-asks, "to answer")
	v.To = gambit.Side(1 - asks)
	v.button("Agree", gamedesk.Yes, 0)
	v.button("Decline", gamedesk.No, 0)
	if t.goes > 1 {
		v.button("Only "+last, Fewer, 0)
	}
}

// claimed is most of the claims there is a button for.
const claimed = 2

// drawing fills in what can be claimed and offered (FR-019 to FR-021 and FR-028).
func (t *Desk) drawing(v *Table) {
	side := t.of.Turn().Name()
	v.Said = side + " may offer a draw. There is none to claim."
	for i, c := range t.claims[:min(claimed, len(t.claims))] {
		label, what := "Claim a draw", "this position has come for the third time."
		if c.How == sheet.FiftyMoves {
			what = "50 moves each without a capture or a pawn's move."
		}
		if c.Move != sheet.OnTheBoard {
			move := t.of.Position().Written(c.Move)
			what = move + " brings this position for the third time."
			if c.How == sheet.FiftyMoves {
				what = move + " completes 50 moves each without a capture or a pawn's move."
			}
			if len(t.claims) > 1 {
				label = "Claim with " + move
			}
		}
		if i == 0 {
			v.Said = side + " may claim: " + what
			v.keys(lastKey, "A claim that is shown is right: the game ends as a draw at once.")
		}
		v.button(label, Claim, i)
	}
	if t.of.MayOffer() {
		v.button("Offer a draw", Offer, 0)
	}
	if len(t.claims) == 0 { // else a claim ends it sooner
		v.button("Nobody can win", NobodyWins, 0)
	}
	v.button("Play on", gamedesk.No, 0)
}

// line is how many moves of the way to a mate are told.
const line = 3

// tells is what a longer look found (FR-028).
func (t *Desk) tells(a Answer) string {
	var out []string
	for side, can := range a.Can {
		name := gambit.Side(side).Name()
		switch can {
		case winnable.Can:
			says := name + " can still mate"
			of, moves := t.of, a.Line[side]
			for i, m := range moves[:min(line, len(moves))] {
				of, _ = of.Play(sheet.Action{Move: m}) // the search plays by the rules
				if of.Len() <= t.of.Len()+i {
					break
				}
				says += [...]string{": ", " ", " "}[i] + named(of, t.of.Len()+i)
			}
			if len(moves) > line {
				says += " and so on"
			}
			out = append(out, says+".")
		case winnable.Cannot:
			out = append(out, name+" can never mate.")
		default:
			out = append(out, "For "+name+" it was not decided.")
		}
	}
	return strings.Join(out, " ")
}

// over fills in a game that has ended.
func (t *Desk) over(v *Table) {
	g := t.Sit.Game()
	v.Live, v.Tools = false, []gamedesk.Act{gamedesk.GoHome, gamedesk.Rematch, gamedesk.GoGames, gamedesk.Notes}
	v.Upright.Key = "" // nobody moves first any more
	t.ends(v, g)
	mated := g.End.Reason == played.Ruled && g.End.Winner != played.Nobody
	switch {
	case g.End.How == unwinnable && g.End.Reason == played.TimeUp:
		v.Key = fmt.Sprintf("No series of moves the rules allow could end in mate by %s, so nobody wins.", t.Spoken(g, 1-turn(g)))
	case mated:
		v.Key = "Red double frame: the king mated." + saved
	case t.of.Len() > 0:
		v.Key += saved
	default:
		v.keys(strings.TrimSpace(saved), "")
	}
	if g.Counts() {
		v.Key += " Both ratings changed."
	}
	switch {
	case g.End.Reason == played.TimeUp && g.End.Winner == played.Nobody:
		v.tags(turn(g), "time up")
	default:
		v.tags(g.End.Winner, "won")
	}
	if g.End.How == undecided {
		v.button("Both call it a draw", Settle, 0)
	}
}

// drawnBy are the words of a draw by the rules.
var drawnBy = map[string]string{
	ruled[sheet.Stalemate]: "Draw: no legal move and no check.",
	ruled[sheet.DeadEnd]:   "Draw: neither side can still mate.",
	ruled[sheet.FifthTime]: "Draw: the same position for the fifth time.", ruled[sheet.SeventyFive]: "Draw: 75 moves each without a capture or a pawn's move.",
	ruled[sheet.ThirdTime]: "Draw: the same position for the third time.", ruled[sheet.FiftyMoves]: "Draw: 50 moves each without a capture or a pawn's move.",
	agreed: "Draw: both agreed on it.", settled: "Draw: both agreed on it after the time was up.", abandoned: "Ended without a result.",
}

// ends says how a game ended.
func (t *Desk) ends(v *Table, g Game) {
	e := *g.End
	if e.Winner == played.Nobody {
		if e.How == unwinnable {
			if e.Reason == played.TimeUp {
				who := t.Spoken(g, turn(g)) + "'s time is up. "
				v.says(who+"Still a draw.", who+"It is a draw all the same.")
				return
			}
			v.Said = "Draw: one side resigned, the other can never mate."
			return
		}
		v.Said = drawnBy[e.How]
		if m, with := t.of.Claimed(); with {
			v.Beside = "Claimed with " + t.of.Position().Written(m) + ", which was written and not played."
		}
		return
	}
	wins, loses := t.Spoken(g, e.Winner), t.Spoken(g, 1-e.Winner)
	switch {
	case e.Reason == played.Ruled:
		v.Said = "Checkmate. " + wins + " wins."
	case e.Reason == played.Resigned:
		v.Said = wins + " wins: " + loses + " resigned."
	default:
		v.Said = loses + "'s time is up. " + wins + " wins."
	}
	if e.How == undecided {
		v.Beside = "Whether it could still be won was not decided, so it counts for nobody."
	}
}

// briefly are the ways a draw is told in a list.
var briefly = map[string]string{
	ruled[sheet.Stalemate]: "Draw, no legal move", ruled[sheet.DeadEnd]: "Draw, nobody can win", unwinnable: "Draw, nobody can win",
	ruled[sheet.FifthTime]: "Draw, fifth time", ruled[sheet.SeventyFive]: "Draw, 75 moves", ruled[sheet.ThirdTime]: "Draw, third time",
	ruled[sheet.FiftyMoves]: "Draw, 50 moves", agreed: "Draw agreed", settled: "Draw agreed", abandoned: "No result",
}

// how is how a game ended as the list has it.
func (t *Desk) how(g Game) []ink.Words {
	e := *g.End
	if e.Winner == played.Nobody {
		return []ink.Words{gamedesk.Said(briefly[e.How])}
	}
	by := map[played.Reason]string{played.Ruled: " won by mate", played.Resigned: " won, resigned", played.TimeUp: " won, time up"}[e.Reason]
	return []ink.Words{t.Sitter(g, e.Winner), gamedesk.Said(by)}
}

// noted is how a game ended beside it as it is played through.
func (t *Desk) noted(g Game) string {
	e, after := *g.End, fmt.Sprintf(" after move %d.", len(t.of.Rows()))
	if e.Winner == played.Nobody {
		return briefly[e.How] + "," + after
	}
	by := map[played.Reason]string{played.Ruled: " won by mate", played.Resigned: " won as the other side resigned", played.TimeUp: " won on time"}[e.Reason]
	return t.Spoken(g, e.Winner) + by + after
}

// steps has the clocks of a game that goes on show what they are looked at for: above a minute no more than every
// tenth second, rounded up (FR-074).
func (t *Desk) steps(v *Table) {
	g := t.Sit.Game()
	if !g.Clock.Timed() || g.Over() || t.settling() {
		return
	}
	for i := range v.Plates {
		if left := t.Sit.Left(i); left > watch.Little {
			v.Plates[i].Clock = gameclock.Shown((left + watch.Pace - 1).Truncate(watch.Pace))
		}
	}
}

// clocks are those of the plates as they were after the move that shows.
func (t *Desk) clocks(v *Table) {
	g := t.Sit.Game()
	if !g.Clock.Timed() {
		return
	}
	for i, left := range g.First(t.S.Step).Left {
		v.Plates[i].Clock = gameclock.Shown(left)
	}
}

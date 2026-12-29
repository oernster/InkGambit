package application

import (
	"errors"
	"slices"
	"strings"

	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
)

// How a game ended, in the words a kept game has for it beside those of the sheet.
const (
	mate       = "mate"
	agreed     = "agreed"
	unwinnable = "unwinnable" // time was up or the game was given up; the other side could never mate
	undecided  = "undecided"  // time was up; whether the other side could still mate was not found out
	settled    = "settled"    // the draw both agreed on after that
	abandoned  = "abandoned"  // left without a result
)

// ruled are those of the sheet.
var ruled = [sheet.Hows]string{
	sheet.Mate: mate, sheet.Stalemate: "stalemate", sheet.DeadEnd: "dead", sheet.FifthTime: "fifth time", sheet.SeventyFive: "75 moves",
	sheet.ThirdTime: "third time", sheet.FiftyMoves: "50 moves", sheet.Agreed: agreed,
}

// What a game that was kept is refused for.
var (
	errSet   = errors.New("not a game of chess this app has")
	errEnded = errors.New("it did not end as its moves did")
)

// Check refuses a game that the rules could not have come to.
func Check(g Game) error {
	machines := 0
	for _, s := range g.Seats {
		if s.Who == played.Machine {
			machines++
		}
		if s.Level < 0 || s.Level >= len(levels.All) {
			return errSet
		}
	}
	if len(g.Seats) != 2 || machines > 1 || g.Starter != 0 || g.Set.Lies < 0 || g.Set.Lies >= lies {
		return errSet
	}
	of, err := written(g)
	if err != nil {
		return err
	}
	if want := ended(of); want != nil {
		if g.End == nil || *g.End != *want {
			return errEnded
		}
		return nil
	}
	if g.End == nil {
		return nil
	}
	end := *g.End
	if end.Winner == 1 {
		end.Winner = 0
	}
	if !slices.Contains(otherwise, end) {
		return errEnded
	}
	return nil
}

// otherwise are the ends that no move brings, White standing for either winner.
var otherwise = []played.End{
	{Reason: played.Resigned},
	{Reason: played.TimeUp},
	{Reason: played.TimeUp, How: undecided, Void: true},
	{Winner: played.Nobody, Reason: played.Resigned, How: unwinnable},
	{Winner: played.Nobody, Reason: played.TimeUp, How: unwinnable},
	{Winner: played.Nobody, Reason: played.Agreed, How: settled},
	{Winner: played.Nobody, Reason: played.Agreed, How: abandoned, Void: true},
}

// written is the sheet of a game.
func written(g Game) (sheet.Game, error) { return replayed(g.Set.From, g.Texts()) }

func replayed(from string, texts []string) (sheet.Game, error) {
	first := gambit.First
	if from != "" {
		p, err := gambit.ReadFEN(from)
		if err != nil {
			return sheet.Game{}, err
		}
		first = p
	}
	return sheet.Replay(first, texts)
}

// halves is how many half-moves a game has: an entry that is no move only ever ends one.
func halves(g Game) int {
	n := len(g.Moves)
	if n > 0 {
		if a, err := sheet.Read(g.Moves[n-1].Text); err == nil && a.Does != sheet.Moves {
			n--
		}
	}
	return n
}

// turn is the seat whose move it is.
func turn(g Game) int {
	n := halves(g)
	if strings.Contains(g.Set.From, " b ") {
		n++
	}
	return n % len(g.Seats)
}

// ended is how the rules end a game; nil while it goes on.
func ended(of sheet.Game) *played.End {
	how, winner := of.Ended()
	switch how {
	case sheet.GoesOn:
		return nil
	case sheet.Agreed:
		return &played.End{Winner: played.Nobody, Reason: played.Agreed, How: agreed}
	}
	return &played.End{Winner: int(winner), How: ruled[how]} // Neither is Nobody
}

// timeUp is that end by what was found out of the other side; open where nothing was.
func timeUp(other gambit.Side, found winnable.Answer, open *played.End) *played.End {
	switch found {
	case winnable.Can:
		return &played.End{Winner: int(other), Reason: played.TimeUp}
	case winnable.Cannot:
		return &played.End{Winner: played.Nobody, Reason: played.TimeUp, How: unwinnable}
	}
	return open
}

// result reports a game that ended with one: neither going on nor abandoned (FR-128).
func result(g Game) bool { return g.Over() && g.End.How != abandoned }

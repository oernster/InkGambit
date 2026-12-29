package uci

import (
	"slices"
	"strconv"

	"inkgambit/internal/application"
)

// won is the value of a mate, less its moves away: beyond that of any position without one.
const won = 100_000

// most is how many lines a program may number; one asked for eight has no more.
const most = 100

// lines are the latest moves a program told of by the number it gave each, the best being 1.
type lines map[int]application.Candidate

// read takes one line of a search; what is no such line or is not a whole one is passed over. The value of a bound is
// not one, though its move counts.
func (l lines) read(words []string) {
	if len(words) == 0 || words[0] != "info" {
		return
	}
	at := 1
	var c application.Candidate
	valued := false
	for i := 1; i < len(words); i++ {
		next := func(n int) (int, bool) {
			if i+n >= len(words) {
				return 0, false
			}
			v, err := strconv.Atoi(words[i+n])
			return v, err == nil
		}
		switch words[i] {
		case "string":
			return // the rest is for people
		case "multipv":
			if v, ok := next(1); ok {
				at = v
			}
		case "score":
			if v, ok := next(2); ok {
				c.Value, valued = worth(words[i+1], v)
			}
		case "lowerbound", "upperbound":
			valued = false
		case "pv":
			if i+1 < len(words) && valued && at > 0 && at <= most {
				c.Move = words[i+1]
				l[at] = c
			}
			return
		}
	}
}

// worth is a value in hundredths of a pawn for the side that moves.
func worth(unit string, v int) (int, bool) {
	switch {
	case unit == "cp":
		return max(-won, min(won, v)), true
	case unit != "mate":
		return 0, false
	case v > 0:
		return won - min(v, won), true
	}
	return -won - max(v, -won), true
}

// candidates are the moves told of, the best first, where more than one was asked for; else the one the program
// decided on. That need not be the best where it plays below its strength.
func (l lines) candidates(best string, asks int) []application.Candidate {
	var out []application.Candidate
	for at := 1; at <= most; at++ {
		c, ok := l[at]
		if ok && !slices.ContainsFunc(out, func(o application.Candidate) bool { return o.Move == c.Move }) {
			out = append(out, c)
		}
	}
	if asks > 1 && len(out) > 0 {
		return out[:min(asks, len(out))]
	}
	decided := application.Candidate{Move: best}
	if len(out) > 0 {
		decided.Value = out[0].Value
	}
	for _, c := range out {
		if c.Move == best {
			decided = c
		}
	}
	return []application.Candidate{decided}
}

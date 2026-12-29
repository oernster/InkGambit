// Package levels is how well the computer plays: the eight levels with what the engine is told for each, how
// long it may think and which move the two lowest choose.
//
// The app asks the engine with Elo and Asks of the level and the time Think answers. Where Asks is more than 1
// the engine names that many candidates with a value each, in hundredths of a pawn for the computer; Choose then
// says which one is played. Its chance is a number handed in: made of the seed of the game and how many moves
// it has, so that one seed gives one game. TakesDraw answers an offer.
package levels

import (
	"slices"
	"time"

	"remarkablepro-common/domain/gameclock"
)

// Level is one strength of the computer.
type Level struct {
	Name string
	// Elo is what the engine is told to play at; 0 for no limit.
	Elo int
	// Asks is how many candidates the engine is asked for.
	Asks int
	// Thinks is the most a search may take.
	Thinks time.Duration
	// wide is by how many hundredths of a pawn a move may be worse than the best and still be played a quarter as
	// often.
	wide int
}

// candidates is how many moves the two lowest levels choose among.
const candidates = 8

// All are the levels of FR-095, the weakest first. How wide the first two choose was settled by the games of
// tests/strength: narrower, they beat the engine's own weakest setting.
var All = []Level{
	{Name: "First steps", Asks: candidates, Thinks: time.Second, wide: 1200},
	{Name: "Learner", Asks: candidates, Thinks: time.Second, wide: 400},
	{Name: "Casual", Elo: 1320, Asks: 1, Thinks: time.Second},
	{Name: "Club", Elo: 1600, Asks: 1, Thinks: time.Second},
	{Name: "Strong club", Elo: 1900, Asks: 1, Thinks: time.Second},
	{Name: "Expert", Elo: 2200, Asks: 1, Thinks: 2 * time.Second},
	{Name: "Master", Elo: 2600, Asks: 1, Thinks: 2 * time.Second},
	{Name: "Full strength", Asks: 1, Thinks: 3 * time.Second},
}

// None is no candidate.
const None = -1

const (
	share = 10_000 // how often the best move counts
	limit = 10_000 // hundredths of a pawn: a value beyond, that of a mate among them, counts as this
)

// Choose is the candidate a level plays by a chance, None where there are none (FR-096). The best counts most; one
// worse by d counts (w / (w + d))² as much, w being how wide the level chooses. A level that is not wide plays the
// best.
func (l Level) Choose(values []int, chance uint64) int {
	if len(values) == 0 {
		return None
	}
	best := slices.Max(values)
	if l.wide == 0 {
		return slices.Index(values, best)
	}
	best = within(best)
	weights, sum := make([]uint64, len(values)), uint64(0)
	for i, v := range values {
		rest := l.wide + best - within(v)
		weights[i] = uint64(share * l.wide * l.wide / (rest * rest))
		sum += weights[i]
	}
	at := 0
	for left := chance % sum; left >= weights[at]; at++ {
		left -= weights[at]
	}
	return at
}

func within(value int) int { return max(-limit, min(limit, value)) }

// part of the time left is the most one search may use.
const part = 30

// Think is how long a level may think with so much time left on its clock (FR-097).
func (l Level) Think(clock gameclock.Setting, left time.Duration) time.Duration {
	if !clock.Timed() {
		return l.Thinks
	}
	most := left / part
	if clock.Adds() {
		most += clock.Extra / 2
	}
	return min(l.Thinks, most)
}

// TakesDraw reports whether the computer accepts a draw or claims one, by the value its last search gave it
// (FR-112).
func TakesDraw(value int) bool { return value <= 0 }

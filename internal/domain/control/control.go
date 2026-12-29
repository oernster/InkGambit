// Package control is the time a game of chess is played with: the clocks offered, a time of one's own and the
// class a time belongs to, in which ratings are kept.
//
// The page of a new game offers Offered. For a time of one's own it steps through Minutes and Seconds with
// gameclock.Step, then calls Own or Late with what was chosen. The clock itself is the shared gameclock.
package control

import (
	"time"

	"remarkablepro-common/domain/gameclock"
)

// added is so many minutes with seconds added before each move, the first with it (FR-071).
func added(minutes, seconds int) gameclock.Setting {
	return Own(time.Duration(minutes)*time.Minute, time.Duration(seconds)*time.Second)
}

// Offered are the clocks of FR-070 in the order of the page, the first being none at all.
var Offered = []gameclock.Setting{{}, added(90, 30), added(25, 10), added(15, 10), added(10, 5), added(5, 3), added(3, 2)}

// The limits of a time of one's own.
const (
	Least   = time.Minute
	Most    = 180 * time.Minute
	Longest = 60 * time.Second // that a move may add or wait for
)

// Own is a time of one's own: so much for all moves with extra added before each. What lies beyond the limits is
// brought within them.
func Own(base, extra time.Duration) gameclock.Setting {
	return within(gameclock.Increment, base, extra)
}

// Late is a time that begins to count only once a move has taken longer than the delay (FR-072).
func Late(base, delay time.Duration) gameclock.Setting { return within(gameclock.Free, base, delay) }

func within(kind gameclock.Kind, base, extra time.Duration) gameclock.Setting {
	s := gameclock.Setting{Kind: kind, Base: min(Most, max(Least, base)), Extra: min(Longest, max(0, extra))}
	if s.Extra == 0 {
		s.Kind = gameclock.Total
	}
	s.Ahead = s.Kind == gameclock.Increment
	return s
}

// steps are the times from one to another, both with it.
func steps(ladder []time.Duration, to, each time.Duration) []time.Duration {
	for ladder[len(ladder)-1] < to {
		ladder = append(ladder, ladder[len(ladder)-1]+each)
	}
	return ladder
}

// Minutes and Seconds are the steps of a time of one's own, wider the longer it is.
var (
	Minutes = steps(steps(steps([]time.Duration{Least}, 20*time.Minute, time.Minute), time.Hour, 5*time.Minute), Most, 15*time.Minute)
	Seconds = steps(steps([]time.Duration{0}, 10*time.Second, time.Second), Longest, 5*time.Second)
)

// Class is a class of time.
type Class int

const (
	Untimed Class = iota
	Classical
	Rapid
	Blitz
	Bullet
	Classes // the number of them
)

// Name is what a class is called.
func (c Class) Name() string {
	return [Classes]string{"No clock", "Classical", "Rapid", "Blitz", "Bullet"}[c]
}

const (
	moves     = 60        // that a class reckons with
	classical = time.Hour // from here on
	blitz     = 10 * time.Minute
	quick     = 3 * time.Minute // fewer for all moves is a time the panel is slow for
)

// Of is the class of a time: what a player has for sixty moves. Bullet is this app's own name for less than 3
// minutes; 2 minutes with a second a move, 3 in all, are bullet as well while 3 minutes with nothing added are blitz.
func Of(s gameclock.Setting) Class {
	whole := s.Base + moves*s.Extra
	switch {
	case !s.Timed():
		return Untimed
	case whole >= classical:
		return Classical
	case whole > blitz:
		return Rapid
	case whole <= quick && Slow(s):
		return Bullet
	}
	return Blitz
}

// Slow reports a time so short that the half second the panel takes to show a move counts (FR-082).
func Slow(s gameclock.Setting) bool { return s.Timed() && s.Base < quick }

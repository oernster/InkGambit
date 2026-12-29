// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"strconv"
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	byhand "remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/gameroom/shots"

	"inkgambit/internal/application"
	"inkgambit/internal/application/sample"
)

// Moves of the samples.
const (
	Spanish = "e4 e5 Nf3 Nc6 Bb5 a6"
	further = Spanish + " Ba4 Nf6 O-O Be7 Re1 b5"
	Long    = further + " Bb3 d6 c3 O-O h3 Na5 Bc2 c5 d4 Qc7 Nbd2 cxd4 cxd4 Nc6 Nb3 a5 Be3 a4 Nbd2 Bd7 Rc1 Rfc8"
	indian  = "d4 Nf6 c4 e6 Nc3"
	scholar = "e4 e5 Bc4 Nc6 Qh5 Nf6 Qxf7#"
	fool    = "f3 e5 g4 Qh4#"
	twice   = "Nf3 Nf6 Ng1 Ng8 Nf3 Nf6 Ng1"
)

// Positions of the samples.
const (
	Promoting = "6k1/1P3ppp/8/8/8/5N2/r4PPP/6K1 w - - 0 41"
	flagging  = "8/8/8/8/6n1/7k/Q7/7K w - - 0 63"
	stuck     = "7k/8/6K1/8/8/8/8/5Q2 w - - 0 58"
	alone     = "8/8/3bk3/4N3/8/3KB3/8/8 b - - 0 71"
	open      = "4k3/8/8/8/8/p7/P7/4K3 w - - 0 63"
)

// Clocks by their place on the page of a new game.
const (
	fifteen = 3
	ten     = 4
	five    = 5
)

// Sample is a page with a desk that shows it.
type Sample = shots.Shot[*application.Desk]

// written is a name by hand.
var written = byhand.ByHand("player three")

type taps = []tap.Tap

var (
	rated = tap.On(application.SetKind, 1)
	home  = tap.On(gamedesk.GoHome, 0)
)

func who(seat, player int) taps {
	return taps{tap.On(gamedesk.SeatAnother, seat), tap.On(gamedesk.OpenPlayer, player)}
}

func all(of ...taps) (out taps) {
	for _, t := range of {
		out = append(out, t...)
	}
	return out
}

// On is a kit with a game that has had moves, chosen so.
func On(k *sample.Kit, moves string, of ...tap.Tap) *sample.Kit {
	k.Chooses(append(taps{tap.On(gamedesk.SeatNamed, 0), tap.On(gamedesk.SeatNamed, 1), tap.On(application.SetKind, 0), sample.Clocks(0)}, of...)...)
	k.Plays(moves)
	return k
}

func fresh(moves string, of ...tap.Tap) *sample.Kit { return On(sample.New(), moves, of...) }

// from is a game that began with a position of its own.
func from(k *sample.Kit, fen, moves string, of ...tap.Tap) *sample.Kit {
	k.From(fen, of...)
	k.Plays(moves)
	return k
}

func at(k *sample.Kit, of ...tap.Tap) *application.Desk {
	k.Does(of...)
	return k.Desk
}

// added is a kit with two more players, one of them with a name by hand.
func added() *sample.Kit {
	k := sample.New()
	k.Do(gamedesk.AddPlayer, 0)
	k.Named(written)
	k.Does(tap.On(gamedesk.KeepName, 0), tap.On(gamedesk.AddPlayer, 0))
	k.Named(ink.Words{Typed: "Player 4"})
	k.Do(gamedesk.KeepName, 0)
	return k
}

// Kept is a kit with games of every kind behind it, the last an unfinished one.
func Kept() *sample.Kit {
	k := added()
	timed := func(clock int, of ...taps) taps { return append(all(of...), sample.Clocks(clock), rated) }
	resigns := taps{tap.On(gamedesk.Resign, 0), tap.On(gamedesk.Yes, 0)}
	for i := range 5 {
		if On(k, []string{scholar, fool}[i%2], timed(fifteen)...); i == 3 {
			On(k, twice+" Ng8 "+twice+" Ng8", timed(ten)...)
		}
	}
	at(On(k, "e4 e5", timed(five, who(0, 3), who(1, 1))...), resigns...)
	On(k, fool, timed(five, who(0, 3), who(1, 2))...)
	from(k, alone, "Bxe5", timed(five, who(0, 3), who(1, 1))...)
	k.Thinks() // it finds that nobody can win
	from(k, stuck, "Qf7", sample.Against(3)...)
	On(k, scholar)
	On(k, "c4 e5", append(who(0, 2), tap.On(gamedesk.SeatGuest, 1), sample.Clocks(ten))...)
	On(k, indian+" Bb4", sample.Against(4)...)
	return On(k, further, all(who(0, 1), who(1, 2))...)
}

// All are the pages in the order they were drawn in, those that were not drawn after them.
func All() []Sample {
	of := played()
	of = append(of, lists()...)
	for i := range application.Lessons {
		of = append(of, Sample{Name: "how-" + strconv.Itoa(i+1), Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, i))})
	}
	return append(of, more()...)
}

// Clocked is a rated game with clocks that have run for a while.
func Clocked(of ...tap.Tap) *sample.Kit {
	const each = 23 * time.Second
	k := fresh("", append(taps{rated, sample.Clocks(fifteen)}, of...)...)
	for i, m := range strings.Fields(Long) {
		k.Passes(each + time.Duration(i%2*-5)*time.Second)
		k.Plays(m)
	}
	return k
}

// late is a game on a clock in which White's time ran out.
func late(fen string) *sample.Kit {
	k := from(sample.New(), fen, "", sample.Clocks(five))
	for range 6 {
		k.Passes(time.Minute)
		k.Sit.Touch() // somebody is there
	}
	return k
}

func new(of ...tap.Tap) *application.Desk {
	return at(sample.New(), append(taps{tap.On(gamedesk.GoNew, 0)}, of...)...)
}

// ownTime is a clock of two minutes and a second a move.
func ownTime() taps {
	of := taps{sample.Clocks(application.Own)}
	for range 20 { // as low as it goes, then a step up
		of = append(of, tap.On(application.SetBase, 0), tap.On(application.SetExtra, 0))
	}
	return append(of, tap.On(application.SetBase, 1), tap.On(application.SetExtra, 1))
}

// tries is a game against the computer with moves tried in it.
func tries(moves string) *sample.Kit {
	k := fresh(indian+" Bb4", sample.Against(4)...)
	k.Do(gamedesk.TryMove, 0)
	k.Plays(moves)
	return k
}

func played() []Sample {
	chosen := fresh(Spanish)
	chosen.Taps("b5")
	promotes := from(sample.New(), Promoting, "")
	promotes.Taps("b7", "b8")
	stopped := fresh(indian, sample.Against(4)...)
	stopped.Thinks()
	return []Sample{
		{Name: "front", Desk: at(Kept(), home)},
		{Name: "new-game", Desk: new()},
		{Name: "new-computer", Desk: new(sample.Against(3)...)},
		{Name: "new-clock", Desk: new(append(ownTime(), rated)...)},
		{Name: "game", Desk: chosen.Desk},
		{Name: "start", Desk: fresh("").Desk},
		{Name: "promotion", Desk: promotes.Desk},
		{Name: "check", Desk: fresh("e4 e5 Nf3 d6 d4 exd4 Bb5+").Desk},
		{Name: "computer", Desk: fresh(indian, sample.Against(4)...).Desk},
		{Name: "clocks", Desk: at(Clocked(), tap.On(gamedesk.SetLook, int(application.Plain)), tap.On(application.SetBoard, int(application.Green)))},
		{Name: "mate", Desk: fresh(scholar).Desk},
		{Name: "draw", Desk: at(fresh(twice), tap.On(application.ToDraw, 0))},
		{Name: "offer", Desk: offered(fresh(Long)).Desk},
		{Name: "agree", Desk: at(fresh("e4 e5 Nf3 Nc6"), tap.On(gamedesk.TakeBack, 0))},
		{Name: "trying", Desk: tries("e3 O-O Bd3").Desk},
		{Name: "resign", Desk: at(fresh(Long), tap.On(gamedesk.Resign, 0))},
		{Name: "time", Desk: late(flagging).Desk},
		{Name: "slept", Desk: restarted(Clocked()).Desk},
		{Name: "engine", Desk: stopped.Desk},
		{Name: "facing", Desk: fresh(Spanish, facing).Desk},
		{Name: "moves", Desk: at(fresh(Long), tap.On(application.ToMoves, 0))},
	}
}

var facing = tap.On(application.SetLies, int(application.Facing))

// restarted is the app started again after the tablet had it closed.
func restarted(k *sample.Kit) *sample.Kit {
	k.Restart()
	return k
}

// offered has Black offer a draw with the last move, played once more.
func offered(k *sample.Kit) *sample.Kit {
	k.Does(tap.On(gamedesk.TakeBack, 0), tap.On(application.Fewer, 0), tap.On(gamedesk.Yes, 0), tap.On(application.Offer, 0))
	k.Plays("Rfc8")
	return k
}

func lists() []Sample {
	replay := fresh(Long, sample.Clocks(ten))
	replay.Does(tap.On(gamedesk.Resign, 0), tap.On(gamedesk.Yes, 0), home, tap.On(gamedesk.OpenGame, replay.Last().ID), tap.On(gamedesk.Step, 20))
	return []Sample{
		{Name: "games", Desk: at(Kept(), tap.On(gamedesk.GoGames, 0))},
		{Name: "replay", Desk: replay.Desk},
		{Name: "players", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0))},
		{Name: "player", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1))},
		{Name: "sets", Desk: at(sample.New(), tap.On(gamedesk.GoLooks, 0))},
	}
}

func more() []Sample {
	name := func(of ...tap.Tap) *sample.Kit {
		k := sample.New()
		k.Does(append(taps{tap.On(gamedesk.AddPlayer, 0)}, of...)...)
		return k
	}
	hand, keys := name(), name(tap.On(gamedesk.TypeName, 0))
	hand.Named(written)
	keys.Named(ink.Words{Typed: "Player 3"})
	without := sample.New()
	without.Without = "The computer opponent needs 200 MB of free room on the tablet. There are 120 MB."
	without.Restart()
	turned := fresh("e4", tap.On(application.SetLies, int(application.Turns)))
	turned.Taps("d7")
	far := from(sample.New(), "6k1/5ppp/8/8/8/5N2/1p3PPP/6K1 b - - 0 41", "", facing)
	far.Taps("b2", "b1")
	farChecked := fresh("e4 e5 Nf3 d6 d4 exd4 Bb5+", facing)
	near := fresh(twice, facing)
	undecided := late(open)
	if j, ok := undecided.Job(); ok { // a look that found nothing out
		undecided.Took(j, application.Answer{}, nil)
	}
	small := int(application.HighContrast)
	return []Sample{
		{Name: "new-own", Desk: new(append(append(ownTime(), sample.Against(8)...), tap.On(application.SetLate, 1))...)},
		{Name: "new-alone", Desk: at(without, append(append(taps{tap.On(gamedesk.GoNew, 0)}, ownTime()...), rated)...)},
		{Name: "new-refused", Desk: new(tap.On(gamedesk.SeatGuest, 1), rated)},
		{Name: "game-computer", Desk: fresh(indian+" Bb4", append(sample.Against(4), sample.Clocks(fifteen))...).Desk},
		{Name: "black-near", Desk: at(turned, tap.On(gamedesk.SetLook, small), tap.On(application.SetBoard, int(application.Hatched)))},
		{Name: "asks", Desk: fresh("e4", tap.On(application.SetAsks, 1)).Desk},
		{Name: "draw-none", Desk: at(fresh(Long), tap.On(application.ToDraw, 0))},
		{Name: "casual-paused", Desk: at(fresh(Spanish, sample.Clocks(ten)), tap.On(gamedesk.Pause, 0))},
		{Name: "settling", Desk: late(open).Desk},
		{Name: "undecided", Desk: undecided.Desk},
		{Name: "trying-start", Desk: tries("").Desk},
		{Name: "facing-far", Desk: farChecked.Desk},
		{Name: "facing-pawn", Desk: far.Desk},
		{Name: "facing-draw", Desk: at(near, tap.On(application.ToDraw, 0))},
		{Name: "facing-resign", Desk: at(fresh(Spanish, facing), tap.On(gamedesk.Resign, 0))},
		{Name: "facing-over", Desk: fresh(scholar, facing).Desk},
		{Name: "moves-none", Desk: at(fresh(""), tap.On(application.ToMoves, 0))},
		{Name: "menu", Desk: fresh(Spanish).Desk, Menu: true},
		{Name: "name", Desk: hand.Desk},
		{Name: "name-typed", Desk: keys.Desk},
		{Name: "front-first", Desk: sample.New().Desk},
	}
}

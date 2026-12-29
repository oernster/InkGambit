package application

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
)

// Question is what an engine is asked: the moves from a position on (empty for the usual one), how strong it is to
// play (0 for no limit), how many moves it is to name and for how long it may think.
type Question struct {
	From   string
	Moves  []string
	Elo    int
	Asks   int
	Within time.Duration
}

// Candidate is a move an engine names, as engines write it, with its value in hundredths of a pawn for the side
// that moves.
type Candidate struct {
	Move  string
	Value int
}

// Engine is the program that plays for the computer. Halted has it answer with the best it has. What it names is
// not known to be legal.
type Engine interface {
	Move(q Question, halted func() bool) ([]Candidate, error)
	// Close ends the program; the next question starts it again.
	Close()
}

// Unready says that there is no engine to ask, in words for the page.
type Unready struct{ Why string }

func (u Unready) Error() string { return u.Why }

// Kind is what a job is for.
type Kind int

const (
	ToPlay  Kind = iota // the computer's move
	ToTry               // the move it would make in the branch
	ToCheck             // whether anybody can still win
	ToLook              // the same for longer, as a player asked
	ToEnd               // whether the other side could still win as time ran out
)

// Job is something to find out beside the page: in which game, after how many half-moves, for which time of asking.
// Two that are equal ask for the same.
type Job struct {
	Kind
	Game, Half, Try int
	Level           int
	Within          time.Duration
	Chance          uint64
	From, Moves     string
}

// Job is what there is to find out now; false for nothing.
func (t *Desk) Job() (Job, bool) {
	if t.Sit == nil || t.Sit.Game().Over() {
		return Job{}, false
	}
	g := t.Sit.Game()
	j := Job{Game: g.ID, Half: t.of.Len(), Try: t.Tries, From: g.Set.From, Moves: strings.Join(t.of.Texts(), " ")}
	machine := gamedesk.Machine(g)
	switch {
	case t.Failed || g.Paused && !t.settling():
		return Job{}, false
	case g.Paused:
		j.Kind = ToEnd
		return j, true
	case t.S.Page == gamedesk.Trying && t.would:
		j.Kind, j.Half, j.Moves = ToTry, t.branch.Len(), strings.Join(t.branch.Texts(), " ")
	case t.Ask == askLook:
		j.Kind = ToLook
		return j, true
	case t.Ask != gamedesk.Nothing || t.S.Page != gamedesk.Play && t.S.Page != Written:
		return Job{}, false
	case t.ToMove().Who == played.Machine:
		j.Kind = ToPlay
	default:
		j.Kind = ToCheck
		return j, !t.checked
	}
	j.Level = g.Seats[machine].Level
	j.Within = levels.All[j.Level].Think(g.Clock, 0)
	if g.Clock.Timed() {
		j.Within = levels.All[j.Level].Think(g.Clock, g.Left[machine])
	}
	j.Chance = chance(g.Seed, j.Half)
	return j, true
}

// chance is another number for each half-move of a game, the same one each time it is asked for.
func chance(seed uint64, half int) uint64 {
	h := fnv.New64a()
	_ = binary.Write(h, binary.LittleEndian, [2]uint64{seed, uint64(half)}) // a hash takes all there is
	return h.Sum64()
}

// Answer is what a job came to: a move with its value for the computer, whether each side can still mate and the
// moves that show it for one that can.
type Answer struct {
	Move  gambit.Move
	Value int
	Can   [2]winnable.Answer
	Line  [2][]gambit.Move
}

// Took takes what a job came to. An answer to one that is no longer the one to do is dropped (FR-100).
func (t *Desk) Took(j Job, a Answer, err error) {
	if now, ok := t.Job(); !ok || now != j {
		return
	}
	t.Says = ""
	switch j.Kind {
	case ToPlay:
		t.replies(j, a, err)
	case ToTry:
		if t.would = false; err != nil {
			t.Says = "The computer gave no answer."
			break
		}
		t.branch, _ = t.branch.Play(sheet.Action{Move: a.Move}) // the thinker checked it
	case ToCheck:
		t.finds(a.Can)
	case ToLook:
		if !t.finds(a.Can) {
			t.found, t.Ask = t.tells(a), askFound
		}
	case ToEnd:
		other := gambit.Side(1 - t.Sit.Turn())
		open := played.End{Winner: int(other), Reason: played.TimeUp, How: undecided, Void: true}
		t.Failed = !t.Saves(func() error { return t.Sit.Ends(*timeUp(other, a.Can[other], &open)) })
	}
	t.looks()
	t.Keep()
}

// replies plays the computer's move, else claims a draw it would take (FR-112).
func (t *Desk) replies(j Job, a Answer, err error) {
	if err != nil {
		t.Faulted(err)
		t.Sit.Stands(true)
		var none Unready
		if errors.As(err, &none) {
			t.without = none.Why
		}
		return
	}
	t.value, t.valued = a.Value, j.Game
	with := sheet.Action{Move: a.Move}
	if len(t.claims) > 0 && levels.TakesDraw(a.Value) {
		with = t.claims[0].Action
	}
	if !t.finds(a.Can) && !t.does(with) { // what cannot be saved is not tried again and again
		t.Failed = true
		t.Sit.Stands(true)
	}
}

// Thinker answers jobs apart from the run loop, one at a time.
type Thinker struct {
	engine Engine
	now    func() time.Time
}

// NewThinker is a thinker with an engine and a clock.
func NewThinker(e Engine, now func() time.Time) *Thinker { return &Thinker{e, now} }

// ErrAnswer is an answer of the engine that is no legal move.
var ErrAnswer = errors.New("the computer named no legal move")

const (
	// tries is how often the engine is asked before it has failed (FR-103).
	tries = 2
	// first is the share of the computer's time in which it is looked for whether anybody can still win.
	first = 4
)

// Think answers a job once it is done or halted says so.
func (t *Thinker) Think(j Job, halted func() bool) (a Answer, err error) {
	of, err := replayed(j.From, strings.Fields(j.Moves))
	if err != nil {
		return a, err
	}
	p := of.Position()
	switch j.Kind {
	case ToPlay:
		until := t.now().Add(j.Within / first)
		if a.look(p, winnable.Short, func() bool { return halted() || t.now().After(until) }); a.Can == [2]winnable.Answer{winnable.Cannot, winnable.Cannot} {
			return a, nil
		}
		a.Move, a.Value, err = t.asks(j, of, halted)
	case ToTry:
		a.Move, a.Value, err = t.asks(j, of, halted)
	case ToCheck:
		a.look(p, winnable.Short, halted)
	default:
		a.look(p, winnable.Long, halted)
	}
	return a, err
}

func (a *Answer) look(p gambit.Position, limit int, stop winnable.Stop) {
	for side := range a.Can {
		found := winnable.Look(p, gambit.Side(side), limit, stop)
		a.Can[side], a.Line[side] = found.Answer, found.Line
	}
}

// asks has the engine name a move and holds it to the rules (FR-101).
func (t *Thinker) asks(j Job, of sheet.Game, halted func() bool) (gambit.Move, int, error) {
	l := levels.All[j.Level]
	q := Question{From: j.From, Moves: bare(of), Elo: l.Elo, Asks: l.Asks, Within: j.Within}
	var err error
	for range tries {
		var named []Candidate
		if named, err = t.engine.Move(q, halted); err == nil {
			var m gambit.Move
			var value int
			if m, value, err = chosen(l, of.Position(), named, j.Chance); err == nil {
				return m, value, nil
			}
		}
		if errors.As(err, new(Unready)) {
			break
		}
		t.engine.Close()
	}
	return gambit.Move{}, 0, err
}

// bare are the moves of a game without the offers beside them.
func bare(of sheet.Game) (out []string) {
	for _, h := range of.Halves() {
		out = append(out, h.Move.Text())
	}
	return out
}

// chosen is the one a level plays of those an engine names, every one of them being legal.
func chosen(l levels.Level, p gambit.Position, of []Candidate, chance uint64) (gambit.Move, int, error) {
	moves, values := make([]gambit.Move, len(of)), make([]int, len(of))
	for i, c := range of {
		m, err := gambit.ReadMove(c.Move)
		if err != nil || !p.Allows(m) {
			return m, 0, fmt.Errorf("%w: %.20q", ErrAnswer, c.Move)
		}
		moves[i], values[i] = m, c.Value
	}
	at := l.Choose(values, chance)
	if at == levels.None {
		return gambit.Move{}, 0, ErrAnswer
	}
	return moves[at], values[at], nil
}

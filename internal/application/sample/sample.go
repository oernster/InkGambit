// Package sample is the app on stores in memory with a clock moved by hand and an engine that says what it is told
// to, for its pictures and its tests.
package sample

import (
	"errors"
	"slices"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

// Engine answers with the moves it is given, one after another; with none left it has none.
type Engine struct {
	Says []application.Candidate
	// Fails are the errors it answers with first.
	Fails  []error
	Asked  []application.Question
	Closed int
}

// ErrSilent is an engine that has nothing to say.
var ErrSilent = errors.New("the engine gave no answer")

func (e *Engine) Move(q application.Question, _ func() bool) ([]application.Candidate, error) {
	e.Asked = append(e.Asked, q)
	if len(e.Fails) > 0 {
		err := e.Fails[0]
		e.Fails = e.Fails[1:]
		return nil, err
	}
	if len(e.Says) == 0 {
		return nil, ErrSilent
	}
	of := e.Says[:1]
	e.Says = e.Says[1:]
	return of, nil
}

func (e *Engine) Close() { e.Closed++ }

// Kit is a desk with all it stands on.
type Kit struct {
	*application.Desk
	*sample.Kit[application.Set, application.State]
	Engine *Engine
	// Without is why there is no engine as the app starts.
	Without string
}

// New is a kit of an app started for the first time.
func New() *Kit {
	k := &Kit{Kit: sample.New[application.Set, application.State](), Engine: &Engine{}}
	k.Restart()
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	k.Desk = application.Open(k.Deps(), k.State, k.Without)
	k.On = k.Desk
}

// Taps taps squares by their names, each once the panel has settled.
func (k *Kit) Taps(names ...string) {
	for _, name := range names {
		at, _ := gambit.ReadSquare(name)
		k.Passes(application.Settles)
		k.Do(application.Square, int(at))
	}
}

// Plays makes moves written as people read them, the first by whoever is to move. What the computer answers is
// among them where it is its turn.
func (k *Kit) Plays(moves string) {
	for _, w := range strings.Fields(moves) {
		m := find(k.Table().At, w)
		if j, ok := k.Job(); ok && j.Kind == application.ToPlay {
			k.Engine.Says = append(k.Engine.Says, application.Candidate{Move: m.Text()})
			k.Thinks()
			continue
		}
		k.Taps(m.From.Name(), m.To.Name())
		if m.Becomes != gambit.None {
			k.Do(application.Becomes, slices.Index(gambit.Promotions, m.Becomes))
		}
	}
}

// find is a legal move by its words, whose + or # may be left out.
func find(p gambit.Position, w string) gambit.Move {
	for _, sign := range []string{"", "+", "#"} {
		if m, err := p.Find(w + sign); err == nil {
			return m
		}
	}
	panic(w + " is no move of " + p.FEN())
}

// Thinks does the job there is and answers what became of it.
func (k *Kit) Thinks() error {
	j, ok := k.Job()
	if !ok {
		return nil
	}
	a, err := application.NewThinker(k.Engine, k.Clock.Now).Think(j, func() bool { return false })
	k.Took(j, a, err)
	return err
}

// Clocks are the acts that choose a clock of those offered.
func Clocks(at int) sample.Tap { return sample.On(application.SetClock, at) }

// Against are the acts that seat the computer at a level, from 1, as Black.
func Against(level int) []sample.Tap {
	return []sample.Tap{sample.On(gamedesk.SeatMachine, 1), sample.On(gamedesk.SeatLevel, levelsOf+level-1)}
}

// levelsOf is how many levels a seat has.
const levelsOf = 8

// From begins a game with a position of its own (no page offers one) and what is chosen beside it.
func (k *Kit) From(fen string, of ...sample.Tap) {
	k.Chooses(of...)
	k.Games.Kept[len(k.Games.Kept)-1].Set.From = fen
	k.Restart()
	if k.Last().Clock.Timed() {
		k.Do(gamedesk.Resume, 0)
	}
}

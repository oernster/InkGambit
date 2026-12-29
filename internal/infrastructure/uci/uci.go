// Package uci asks a chess engine that speaks the Universal Chess Interface over its standard input and output for
// moves. It knows how to start such a program, how long to wait for it and how to end it. What is legal it never
// decides, nor does it trust that anything the program says is.
package uci

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"remarkablepro-common/application/logging"

	"inkgambit/internal/application"
)

// Limits of what is asked and waited for.
const (
	// prepares is how long a program has to get ready, the first time from a cold disk.
	prepares = 15 * time.Second
	// grace is how much longer than it was given a search may take before it is told to stop.
	grace = time.Second
	// answers is how long it has to answer once it was told to stop.
	answers = 2 * time.Second
	// idle is how long a program runs on with nothing to do (FR-109).
	idle = time.Minute
)

// always are the options that no question changes: one search at a time on one of the tablet's cores (FR-108).
var always = []string{"setoption name Threads value 1", "setoption name Hash value 16"}

// Engine is a program as the app's opponent. It runs from the first question until Close or until it had nothing to
// do for a while. Questions come one at a time; Close may come at any moment between them.
type Engine struct {
	command func() (*exec.Cmd, error)
	log     logging.Logger
	idle    time.Duration

	mu     sync.Mutex
	runs   *program
	played []string // the game the program knows of, with where it began
	asked  int      // how many questions there were
	rests  *time.Timer
}

var _ application.Engine = (*Engine)(nil)

// New is an engine that runs what command answers.
func New(command func() (*exec.Cmd, error), log logging.Logger) *Engine {
	return &Engine{command: command, log: log, idle: idle}
}

// Close ends the program, if it runs.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ends()
}

func (e *Engine) ends() {
	if e.runs == nil {
		return
	}
	if said := e.runs.stop(); said != "" {
		e.log.Printf("the engine's last words: %s", said)
	}
	e.runs = nil
}

// Move is what the program would play, the best first. Halted has it answer with the best it has so far. After any
// failure the program is ended, so that no answer to one question is ever taken for one to another.
func (e *Engine) Move(q application.Question, halted func() bool) (out []application.Candidate, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.asked++; e.rests != nil {
		e.rests.Stop()
	}
	defer func() {
		if err != nil {
			e.log.Printf("the engine: %v", err)
			e.ends()
			return
		}
		now := e.asked
		e.rests = time.AfterFunc(e.idle, func() { e.rest(now) })
	}()
	if err := e.starts(); err != nil {
		return nil, err
	}
	if err := e.lays(q); err != nil {
		return nil, err
	}
	return e.searches(q, halted)
}

// rest ends a program that was asked nothing since that question.
func (e *Engine) rest(since int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.asked == since {
		e.ends()
	}
}

// starts has the program running and ready.
func (e *Engine) starts() error {
	if e.runs != nil {
		return nil
	}
	cmd, err := e.command()
	if err != nil {
		return err
	}
	if e.runs, err = start(cmd); err != nil {
		return errors.Join(application.Unready{Why: "The computer opponent could not be started."}, err)
	}
	e.played = nil
	if err := e.runs.asks("uci", "uciok", prepares); err != nil {
		return err
	}
	return e.says(always...)
}

func (e *Engine) says(all ...string) error {
	for _, words := range all {
		if err := e.runs.say(words); err != nil {
			return err
		}
	}
	return nil
}

// lays tells how strong to play and which position it is, by the moves that led to it.
func (e *Engine) lays(q application.Question) error {
	limited := q.Elo > 0
	of := []string{
		"setoption name MultiPV value " + strconv.Itoa(max(1, q.Asks)),
		"setoption name UCI_LimitStrength value " + strconv.FormatBool(limited),
	}
	if limited {
		of = append(of, "setoption name UCI_Elo value "+strconv.Itoa(q.Elo))
	}
	from := "startpos"
	if q.From != "" {
		from = "fen " + q.From
	}
	game := append([]string{from}, q.Moves...)
	if before := e.played; len(before) > len(game) || len(before) == 0 || !slices.Equal(before, game[:len(before)]) {
		of = append(of, "ucinewgame")
	}
	e.played = game
	if err := e.says(of...); err != nil {
		return err
	}
	if err := e.runs.asks("isready", "readyok", prepares); err != nil {
		return err
	}
	at := "position " + from
	if len(q.Moves) > 0 {
		at += " moves " + strings.Join(q.Moves, " ")
	}
	return e.says(at)
}

// searches has the program look for a move. It is told to stop when nobody waits any more or when it goes on past its
// time.
func (e *Engine) searches(q application.Question, halted func() bool) ([]application.Candidate, error) {
	if err := e.says(fmt.Sprintf("go movetime %d", max(1, q.Within.Milliseconds()))); err != nil {
		return nil, err
	}
	stop := time.Now().Add(q.Within + grace)
	until, stopped := stop.Add(answers), false
	often := func() error {
		if stopped || !halted() && time.Now().Before(stop) {
			return nil
		}
		stopped, until = true, time.Now().Add(answers)
		return e.says("stop")
	}
	found, best := lines{}, ""
	err := e.runs.hears(func() time.Time { return until }, often, func(s string) bool {
		words := strings.Fields(s)
		if len(words) > 1 && words[0] == "bestmove" {
			best = words[1]
			return true
		}
		found.read(words)
		return false
	})
	if err != nil {
		return nil, fmt.Errorf("%w: a move", err)
	}
	return found.candidates(best, q.Asks), nil
}

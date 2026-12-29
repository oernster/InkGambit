// Command strength plays each level of the computer against the one below it and says what it scored, with a
// Stockfish 19 for this computer:
//
//	go run ./tests/strength -engine <stockfish 19 for this computer> -games 200
//
// The app's own code picks every move and referees every game. A search ends after as many positions as the tablet
// looks at in the level's time, told to Stockfish by its option nodestime. This computer has to be faster than the
// tablet, by however much. Stockfish draws its weaker moves by the time of day, so no run repeats another exactly.
//
// With -clock it measures instead how long each level takes for a move on this computer's own time.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
	"inkgambit/internal/infrastructure/uci"
)

const (
	// opening is how many half-moves by chance a game starts with, fair how far from even it may then be, in
	// hundredths of a pawn as the strongest level sees it.
	opening, fair = 8, 100
	// sure is how many standard errors make 95 in 100.
	sure = 1.96
	// relay has the command stand between the app and Stockfish, to say one line more than the app does.
	relay = "INKGAMBIT_RELAY"
)

func main() {
	if os.Getenv(relay) != "" {
		if err := relays(os.Args[1], os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	engine := flag.String("engine", "", "Stockfish 19 for this computer")
	nodes := flag.Int("nodes", 9, "positions the tablet looks at in a thousandth of a second (5.5 to 13 measured)")
	games := flag.Int("games", 200, "games for each pair, every opening being played with either colour")
	level := flag.Int("level", 0, "the one level to play, 0 for all")
	below := flag.Int("below", 0, "the level it plays, 0 for the one below it")
	at := flag.Int("at", 20, "games at a time")
	seed := flag.Uint64("seed", 1, "for the openings and the moves by chance")
	clock := flag.Bool("clock", false, "measure how long a move takes instead")
	flag.Parse()
	if *engine == "" {
		flag.Usage()
		os.Exit(2)
	}
	if *clock {
		clocks(*engine, *seed)
		return
	}
	for l := 2; l <= len(levels.All); l++ {
		if *level != 0 && l != *level {
			continue
		}
		under := l - 1
		if *below != 0 {
			under = *below
		}
		fmt.Println(match(*engine, *nodes, l, under, *games, *at, *seed))
	}
}

// relays passes on what the app says to Stockfish after having it count its time in positions.
func relays(engine, nodes string) error {
	cmd := exec.Command(engine)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), relay+"=")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_, err = fmt.Fprintf(in, "setoption name nodestime value %s\n", nodes)
	_, copied := io.Copy(in, os.Stdin)
	return errors.Join(err, copied, in.Close(), cmd.Wait())
}

// quiet is a log that keeps nothing: what fails here ends the run.
type quiet struct{}

func (quiet) Printf(string, ...any) {}

// player is a level with an engine of its own.
type player struct {
	level  int // from 0
	engine *uci.Engine
	thinks *application.Thinker
}

func seat(level int, command func() (*exec.Cmd, error)) player {
	e := uci.New(command, quiet{})
	return player{level, e, application.NewThinker(e, time.Now)}
}

// counted is Stockfish with its time in positions.
func counted(engine string, nodes int) func() (*exec.Cmd, error) {
	return func() (*exec.Cmd, error) {
		own, err := os.Executable()
		if err != nil {
			return nil, err
		}
		cmd := exec.Command(own, engine, fmt.Sprint(nodes))
		cmd.Env = append(os.Environ(), relay+"=1")
		return cmd, nil
	}
}

// moves asks a player as the app does in a game without a clock.
func (p player) moves(of sheet.Game, chance uint64) (application.Answer, error) {
	return p.thinks.Think(application.Job{
		Kind: application.ToPlay, Level: p.level, Within: levels.All[p.level].Thinks, Chance: chance, Moves: strings.Join(of.Texts(), " "),
	}, func() bool { return false })
}

// result is what a level scored: games won, drawn and lost.
type result struct {
	level, below     int
	won, drawn, lost int
}

func (r result) String() string {
	n := float64(r.won + r.drawn + r.lost)
	w, d := float64(r.won)/n, float64(r.drawn)/n
	points := w + d/2
	off := sure * math.Sqrt((w+d/4-points*points)/n)
	return fmt.Sprintf("level %d against %d: %d won, %d drawn, %d lost, %.1f%% of the points (95 in 100: %.1f to %.1f)",
		r.level, r.below, r.won, r.drawn, r.lost, 100*points, 100*(points-off), 100*(points+off))
}

// match plays so many games, two from each opening.
func match(engine string, nodes, level, below, games, at int, seed uint64) result {
	r := result{level: level, below: below}
	var mu sync.Mutex
	var all sync.WaitGroup
	pairs := make(chan int)
	for range at {
		all.Go(func() {
			strong, weak := seat(level-1, counted(engine, nodes)), seat(below-1, counted(engine, nodes))
			judge := seat(len(levels.All)-1, counted(engine, nodes))
			defer strong.engine.Close()
			defer weak.engine.Close()
			defer judge.engine.Close()
			for pair := range pairs {
				chance := rand.New(rand.NewPCG(seed, uint64(pair)))
				from := opened(judge, chance)
				for side := range 2 {
					by := [2]player{weak, weak}
					by[side] = strong
					points := plays(from, by, chance)
					mu.Lock()
					switch points[side] {
					case 2:
						r.won++
					case 1:
						r.drawn++
					default:
						r.lost++
					}
					mu.Unlock()
				}
			}
		})
	}
	for pair := range games / 2 {
		pairs <- pair
	}
	close(pairs)
	all.Wait()
	return r
}

// opened is a game begun by chance that neither side is ahead in.
func opened(judge player, chance *rand.Rand) sheet.Game {
	for {
		of := sheet.New(gambit.First)
		for of.Len() < opening && !of.Over() {
			legal := of.Position().Legal()
			of = put(of, sheet.Action{Move: legal[chance.IntN(len(legal))]})
		}
		if of.Over() {
			continue
		}
		if a := asked(judge, of, 0); max(a.Value, -a.Value) <= fair {
			return of
		}
	}
}

func asked(p player, of sheet.Game, chance uint64) application.Answer {
	a, err := p.moves(of, chance)
	if err != nil {
		panic(fmt.Sprintf("level %d after %v: %v", p.level+1, of.Texts(), err))
	}
	return a
}

func put(of sheet.Game, a sheet.Action) sheet.Game {
	next, err := of.Play(a)
	if err != nil {
		panic(fmt.Sprintf("%v after %v: %v", a, of.Texts(), err))
	}
	return next
}

// plays a game to its end as the desk does: a draw is claimed by whoever would take one. The points are 2 for a win
// and 1 each for a draw.
func plays(of sheet.Game, by [2]player, chance *rand.Rand) (points [2]int) {
	for !of.Over() {
		a := asked(by[of.Turn()], of, chance.Uint64())
		does := sheet.Action{Move: a.Move}
		if claims := of.Claims(); a.Can == [2]winnable.Answer{winnable.Cannot, winnable.Cannot} {
			does = sheet.Action{Does: sheet.Dead}
		} else if len(claims) > 0 && levels.TakesDraw(a.Value) {
			does = claims[0].Action
		}
		of = put(of, does)
	}
	how, wins := of.Ended()
	if how != sheet.Mate {
		return [2]int{1, 1}
	}
	points[wins] = 2
	return points
}

// clocks has every level think in positions from games by chance and says how long that took, the look at who can
// still win and the talk with the program among it.
func clocks(engine string, seed uint64) {
	const positions, longest = 25, 60
	for l := range levels.All {
		p := seat(l, func() (*exec.Cmd, error) { return exec.Command(engine), nil })
		chance := rand.New(rand.NewPCG(seed, uint64(l)))
		asked(p, sheet.New(gambit.First), 0) // starts the program
		var most, sum time.Duration
		for range positions {
			of := sheet.New(gambit.First)
			for n := chance.IntN(longest); of.Len() < n; {
				legal := of.Position().Legal()
				next := put(of, sheet.Action{Move: legal[chance.IntN(len(legal))]})
				if next.Over() {
					break
				}
				of = next
			}
			began := time.Now()
			asked(p, of, chance.Uint64())
			took := time.Since(began)
			most, sum = max(most, took), sum+took
		}
		p.engine.Close()
		fmt.Printf("level %d, told to think for %v: %v on the average, %v at most\n", l+1, levels.All[l].Thinks,
			(sum / positions).Round(time.Millisecond), most.Round(time.Millisecond))
	}
}

package gambit

import (
	"fmt"
	"slices"
)

// Move is a move from one square to another. Becomes is what a pawn on the last rank turns into, None for any
// other move. Castling is the king's move of two squares.
type Move struct {
	From, To Square
	Becomes  Kind
}

// Text is a move as engines write it, such as e2e4, e7e8q or e1g1.
func (m Move) Text() string {
	text := m.From.Name() + m.To.Name()
	if m.Becomes != None {
		text += string(m.Becomes.Letter()[0] | small)
	}
	return text
}

// small is what a letter has more than its capital.
const small = 'a' - 'A'

// squared is how long a move's two squares are in writing.
const squared = 4

// ReadMove is the move of a text such as e2e4, whether or not a position allows it.
func ReadMove(text string) (Move, error) {
	refused := fmt.Errorf("%w: %q", ErrIllegal, text)
	if len(text) != squared && len(text) != squared+1 {
		return Move{}, refused
	}
	from, one := ReadSquare(text[:squared/2])
	to, two := ReadSquare(text[squared/2 : squared])
	m := Move{From: from, To: to}
	if !one || !two {
		return Move{}, refused
	}
	if len(text) == squared {
		return m, nil
	}
	for _, m.Becomes = range Promotions {
		if m.Text() == text {
			return m, nil
		}
	}
	return Move{}, refused
}

// usual is more moves than most positions have.
const usual = 48

// Legal are the moves the rules allow.
func (p Position) Legal() []Move {
	out := make([]Move, 0, usual)
	guard := p.guarding()
	for from, m := range p.men {
		if m.Side() == p.turn {
			out = p.from(out, Square(from), guard)
		}
	}
	return out
}

// From are the legal moves of the piece on a square; none for Nowhere and for a piece of the other side.
func (p Position) From(at Square) []Move {
	if at == Nowhere || p.men[at].Side() != p.turn {
		return nil
	}
	return p.from(nil, at, p.guarding())
}

// Allows reports whether a move is legal.
func (p Position) Allows(m Move) bool {
	return p.holds(m.From) && p.holds(m.To) && slices.Contains(p.From(m.From), m)
}

func (p *Position) holds(s Square) bool { return s >= 0 && s < Squares }

// moves reports whether there is any legal move.
func (p *Position) moves() bool {
	guard := p.guarding()
	for from, m := range p.men {
		if m.Side() == p.turn && len(p.from(nil, Square(from), guard)) > 0 {
			return true
		}
	}
	return false
}

// guarding are the squares a piece may be needed on for the king of the side to move: every one in line with
// the king, all of them while it is in check. A piece on any other square may go wherever it can.
func (p *Position) guarding() (out [Squares]bool) {
	king := p.kings[p.turn]
	if p.Attacked(king, p.turn.Other()) {
		for i := range out {
			out[i] = true
		}
		return out
	}
	out[king] = true
	for _, line := range rays[king] {
		for _, s := range line {
			out[s] = true
		}
	}
	return out
}

// from adds the legal moves of the piece on a square.
func (p *Position) from(out []Move, from Square, guard [Squares]bool) []Move {
	start := len(out)
	man := p.men[from]
	switch man.Kind() {
	case Pawn:
		out = p.pawn(out, from)
	case Knight, King:
		for _, to := range man.Steps(from) {
			if p.men[to].Side() != p.turn {
				out = append(out, Move{From: from, To: to})
			}
		}
	default:
		for _, line := range man.Kind().Lines(from) {
			for _, to := range line {
				on := p.men[to]
				if on.Side() != p.turn {
					out = append(out, Move{From: from, To: to})
				}
				if on != 0 {
					break
				}
			}
		}
	}
	if guard[from] || p.passing != Nowhere && man.Kind() == Pawn {
		kept := slices.DeleteFunc(out[start:], func(m Move) bool { return !p.safe(m) })
		out = out[:start+len(kept)]
	}
	if man.Kind() == King {
		out = p.castling(out)
	}
	return out
}

// safe reports whether a move leaves the king of its side out of check.
func (p *Position) safe(m Move) bool {
	next := p.After(m)
	return !next.Attacked(next.kings[p.turn], next.turn)
}

// pawn adds what a pawn can do, the king left out of account.
func (p *Position) pawn(out []Move, from Square) []Move {
	rank, ahead := from.Rank(), p.turn.ahead()
	if one := At(from.File(), rank+ahead); p.men[one] == 0 {
		out = arrives(out, from, one)
		if two := At(from.File(), rank+2*ahead); rank == p.turn.rank(1) && p.men[two] == 0 {
			out = append(out, Move{From: from, To: two})
		}
	}
	for _, to := range strikes[p.turn][from] {
		if p.men[to].Side() == p.turn.Other() || to == p.passing {
			out = arrives(out, from, to)
		}
	}
	return out
}

// arrives adds a pawn's move, on the last rank one for each piece it can become.
func arrives(out []Move, from, to Square) []Move {
	if to.Rank() != 0 && to.Rank() != Files-1 {
		return append(out, Move{From: from, To: to})
	}
	for _, k := range Promotions {
		out = append(out, Move{From: from, To: to, Becomes: k})
	}
	return out
}

// castlings are what each right needs, on a side's own first rank: the squares that have to be empty and the
// ones that may not be attacked, the king's own first and the one it goes to last.
var castlings = [...]struct {
	right       [sides]Rights
	empty, safe []int
}{
	{[sides]Rights{WhiteShort, BlackShort}, []int{fileF, fileG}, []int{fileE, fileF, fileG}},
	{[sides]Rights{WhiteLong, BlackLong}, []int{fileD, fileC, fileA + 1}, []int{fileE, fileD, fileC}},
}

// castling adds the castlings (3.8.2 of the Laws).
func (p *Position) castling(out []Move) []Move {
	rank := p.turn.rank(0)
	for _, c := range castlings {
		if p.rights&c.right[p.turn] == 0 {
			continue
		}
		stands := func(file int) bool { return p.men[At(file, rank)] != 0 }
		attacked := func(file int) bool { return p.Attacked(At(file, rank), p.turn.Other()) }
		if !slices.ContainsFunc(c.empty, stands) && !slices.ContainsFunc(c.safe, attacked) {
			out = append(out, Move{From: At(fileE, rank), To: At(c.safe[len(c.safe)-1], rank)})
		}
	}
	return out
}

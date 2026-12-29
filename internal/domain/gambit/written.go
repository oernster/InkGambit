package gambit

import (
	"fmt"
	"strings"
)

// The castlings, towards the near rook and the far one, with the signs of check and mate as moves are written.
const (
	near  = "O-O"
	far   = "O-O-O"
	check = "+"
	mate  = "#"
)

// Written is a legal move as people read it (FR-054): the letter of the piece, whatever tells it from another
// of its kind that can go there, x for a capture, the square, the new piece, + or #.
func (p Position) Written(m Move) string {
	var out strings.Builder
	man := p.men[m.From]
	switch {
	case p.castles(m) && m.To.File() == fileG:
		out.WriteString(near)
	case p.castles(m):
		out.WriteString(far)
	default:
		out.WriteString(man.Kind().Letter())
		takes := p.Takes(m) != Nowhere
		switch {
		case man.Kind() != Pawn:
			out.WriteString(p.apart(m))
		case takes:
			out.WriteString(m.From.Name()[:1])
		}
		if takes {
			out.WriteString("x")
		}
		out.WriteString(m.To.Name())
		if m.Becomes != None {
			out.WriteString("=" + m.Becomes.Letter())
		}
	}
	if next := p.After(m); next.Mate() {
		out.WriteString(mate)
	} else if next.Check() {
		out.WriteString(check)
	}
	return out.String()
}

// apart is what tells the piece of a move from others of its kind that can go to the same square: its file,
// else its rank, else both.
func (p *Position) apart(m Move) string {
	alike, file, rank := false, false, false
	for from, man := range p.men {
		at := Square(from)
		if at == m.From || man != p.men[m.From] || !p.Allows(Move{From: at, To: m.To}) {
			continue
		}
		alike = true
		file = file || at.File() == m.From.File()
		rank = rank || at.Rank() == m.From.Rank()
	}
	name := m.From.Name()
	switch {
	case !alike:
		return ""
	case !file:
		return name[:1]
	case !rank:
		return name[1:]
	}
	return name
}

// Find is the legal move that is written so.
func (p Position) Find(written string) (Move, error) {
	for _, m := range p.Legal() {
		if p.Written(m) == written {
			return m, nil
		}
	}
	return Move{}, fmt.Errorf("%w: %q", ErrIllegal, written)
}

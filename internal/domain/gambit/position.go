package gambit

import "errors"

// Rights are the castlings that are not lost for good.
type Rights uint8

const (
	WhiteShort Rights = 1 << iota
	WhiteLong
	BlackShort
	BlackLong
	noRights Rights = 0
	all             = WhiteShort | WhiteLong | BlackShort | BlackLong
)

// The files of what stands at the start and where castling takes it.
const (
	fileA, fileC, fileD, fileE = 0, 2, 3, 4
	fileF, fileG, fileH        = 5, 6, 7
)

// Position is a position: the pieces on their squares, the side to move, the rights to castle, the square
// behind a double step, the half-moves without a capture or a pawn's move and the number of the move. Two of
// them can be compared.
type Position struct {
	men     [Squares]Piece
	kings   [sides]Square
	turn    Side
	rights  Rights
	passing Square
	quiet   int
	number  int
}

// First is the position a game starts from.
var First = begins()

func begins() Position {
	p := Position{rights: all, passing: Nowhere, number: 1}
	for file, k := range []Kind{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook} {
		for _, s := range []Side{White, Black} {
			p.put(At(file, s.rank(0)), Of(s, k))
			p.put(At(file, s.rank(1)), Of(s, Pawn))
		}
	}
	return p
}

// Place is a position with these pieces, no right to castle and no count. The error says why it cannot be
// played.
func Place(turn Side, men map[Square]Piece) (Position, error) {
	p := Position{turn: turn, passing: Nowhere, number: 1}
	for at, m := range men {
		p.put(at, m)
	}
	return p, p.playable()
}

func (p *Position) put(at Square, m Piece) {
	p.men[at] = m
	if m.Kind() == King {
		p.kings[m.Side()] = at
	}
}

// At is the piece on a square, Turn the side to move, King where a side's king stands.
func (p Position) At(s Square) Piece     { return p.men[s] }
func (p Position) Turn() Side            { return p.turn }
func (p Position) King(side Side) Square { return p.kings[side] }

// Number is the number of the move, one for both sides; Quiet how many half-moves have passed without a
// capture and without a pawn's move.
func (p Position) Number() int { return p.number }
func (p Position) Quiet() int  { return p.quiet }

// Passing is the square behind a pawn that has just made a double step; Nowhere after any other move.
func (p Position) Passing() Square { return p.passing }

// Attacked reports whether a side attacks a square, even with a piece that may not move.
func (p *Position) Attacked(at Square, by Side) bool {
	// Whoever a pawn of the other side would attack from here attacks this square with a pawn.
	for _, from := range strikes[by.Other()][at] {
		if p.men[from] == Of(by, Pawn) {
			return true
		}
	}
	for _, from := range leaps[at] {
		if p.men[from] == Of(by, Knight) {
			return true
		}
	}
	for _, from := range around[at] {
		if p.men[from] == Of(by, King) {
			return true
		}
	}
	for i, line := range rays[at] {
		along := Of(by, Bishop)
		if i < len(straight) {
			along = Of(by, Rook)
		}
		for _, from := range line {
			if m := p.men[from]; m != 0 {
				if m == along || m == Of(by, Queen) {
					return true
				}
				break
			}
		}
	}
	return false
}

// Check reports whether the king of the side to move is attacked.
func (p Position) Check() bool { return p.Attacked(p.kings[p.turn], p.turn.Other()) }

// Mate and Stalemate report that the side to move has no legal move, in check and out of it.
func (p Position) Mate() bool      { return p.Check() && !p.moves() }
func (p Position) Stalemate() bool { return !p.Check() && !p.moves() }

// ErrIllegal refuses a move that the rules do not allow.
var ErrIllegal = errors.New("not a legal move")

// Play is the position after a move, the same one where the move is not legal.
func (p Position) Play(m Move) (Position, error) {
	if !p.Allows(m) {
		return p, ErrIllegal
	}
	return p.After(m), nil
}

// lost are the rights that end once a piece leaves a square or is taken there.
var lost = [Squares]Rights{
	fileA: WhiteLong, fileE: WhiteLong | WhiteShort, fileH: WhiteShort,
	last + fileA: BlackLong, last + fileE: BlackLong | BlackShort, last + fileH: BlackShort,
}

// last is where the last rank begins.
const last = Squares - Files

// After is Play for a move that is known to be legal, as those of Legal are.
func (p Position) After(m Move) Position {
	man := p.men[m.From]
	p.quiet++
	if man.Kind() == Pawn || p.men[m.To] != 0 {
		p.quiet = 0
	}
	if taken := p.passes(m); taken != Nowhere {
		p.men[taken] = 0
	}
	p.passing = Nowhere
	switch {
	case m.Becomes != None:
		man = Of(p.turn, m.Becomes)
	case man.Kind() == Pawn && m.From.Rank()-m.To.Rank() == -2*p.turn.ahead():
		p.passing = At(m.From.File(), m.From.Rank()+p.turn.ahead())
	case p.castles(m):
		rank := m.From.Rank()
		corner, beside := At(fileH, rank), At(fileF, rank)
		if m.To.File() == fileC {
			corner, beside = At(fileA, rank), At(fileD, rank)
		}
		p.men[corner], p.men[beside] = 0, p.men[corner]
	}
	p.men[m.From] = 0
	p.put(m.To, man)
	if p.rights != noRights {
		p.rights &^= lost[m.From] | lost[m.To]
	}
	if p.turn == Black {
		p.number++
	}
	p.turn = p.turn.Other()
	return p
}

// passes is where the pawn stands that a move takes in passing; Nowhere for any other move.
func (p *Position) passes(m Move) Square {
	if p.men[m.From].Kind() != Pawn || m.To != p.passing || m.From.File() == m.To.File() {
		return Nowhere
	}
	return At(m.To.File(), m.From.Rank())
}

// castles reports whether a move is a castling: the king goes two squares.
func (p *Position) castles(m Move) bool {
	apart := m.From.File() - m.To.File()
	return p.men[m.From].Kind() == King && (apart == 2 || apart == -2)
}

// Takes is where a piece stands that a move captures; Nowhere where it captures none.
func (p Position) Takes(m Move) Square {
	if p.men[m.To] != 0 {
		return m.To
	}
	return p.passes(m)
}

// Bare is the position as the Laws compare it (9.2.3): without its counts and with a double step only where
// that pawn can be taken in passing by a legal move.
func (p Position) Bare() Position {
	p.quiet, p.number = 0, 0
	if p.passing != Nowhere && !p.canPass() {
		p.passing = Nowhere
	}
	return p
}

// canPass reports whether a legal move takes in passing.
func (p *Position) canPass() bool {
	// Whoever a pawn of the other side would attack from the square can take there.
	for _, from := range strikes[p.turn.Other()][p.passing] {
		if p.men[from] == Of(p.turn, Pawn) && p.safe(Move{From: from, To: p.passing}) {
			return true
		}
	}
	return false
}

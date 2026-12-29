// Package gambit is the rules of chess, the FIDE Laws in force from 1 January 2023: a position, its legal
// moves, what a move leaves, check, mate and stalemate, how positions and moves are written.
//
// A position is a value and is never changed: Play answers another one. First is the one a game starts from,
// ReadFEN one that is written down. Legal are its moves, From those of one square, Play makes one of them.
// Move.Text and ReadMove are the notation engines use (e2e4, e7e8q), Written and Find the one people read
// (e4, e8=Q). What takes a whole game to know, such as a third repetition, is in the package sheet.
package gambit

// Side is who plays a colour.
type Side int8

const (
	White Side = iota
	Black
	sides // the number of them
)

// Neither is no side: whose piece an empty square holds, who wins a draw.
const Neither Side = -1

// Other is the other side.
func (s Side) Other() Side { return White + Black - s }

// Name is what a side is called.
func (s Side) Name() string { return [sides]string{"White", "Black"}[s] }

// ahead is how a side's pawns move, in ranks.
func (s Side) ahead() int { return 1 - 2*int(s) }

// rank is a rank counted from the side's own first one, as the board counts it.
func (s Side) rank(own int) int {
	if s == White {
		return own
	}
	return Files - 1 - own
}

// Kind is a kind of piece.
type Kind int8

const (
	None Kind = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
	Kinds // the number of them
)

// Name is what a kind is called.
func (k Kind) Name() string {
	return [Kinds]string{"", "pawn", "knight", "bishop", "rook", "queen", "king"}[k]
}

// Letter is a kind in writing; a pawn has none in the moves people read.
func (k Kind) Letter() string {
	return [Kinds]string{"", "", "N", "B", "R", "Q", "K"}[k]
}

// Promotions are what a pawn can become, in the order they are offered.
var Promotions = []Kind{Queen, Rook, Bishop, Knight}

// Piece is a kind with its side. The zero value is an empty square.
type Piece int8

// blacks is what a piece of Black has more than the same one of White.
const blacks = 8

// Of is a side's piece of a kind.
func Of(s Side, k Kind) Piece { return Piece(k) + Piece(s)*blacks }

// Kind is what a piece is; None for an empty square.
func (p Piece) Kind() Kind { return Kind(p % blacks) }

// Side is whose a piece is; Neither for an empty square.
func (p Piece) Side() Side {
	if p == 0 {
		return Neither
	}
	return Side(p / blacks)
}

// Ahead is the square before a pawn on another one; Nowhere at the end of the board.
func (p Piece) Ahead(from Square) Square { return At(from.File(), from.Rank()+p.Side().ahead()) }

// Files is how many files a board has, which is how many ranks it has; Squares how many squares.
const (
	Files   = 8
	Squares = Files * Files
)

// Square is a place on the board, along the ranks from a1 as 0 to h8 as 63.
type Square int8

// Nowhere is no square.
const Nowhere Square = -1

// At is the square of a file and a rank, both from 0; Nowhere outside the board.
func At(file, rank int) Square {
	if file < 0 || file >= Files || rank < 0 || rank >= Files {
		return Nowhere
	}
	return Square(rank*Files + file)
}

// File and Rank are where a square lies, from 0.
func (s Square) File() int { return int(s) % Files }
func (s Square) Rank() int { return int(s) / Files }

// Light reports a light square; h1 is one.
func (s Square) Light() bool { return (s.File()+s.Rank())%2 == 1 }

// Name is a square in writing, such as e4.
func (s Square) Name() string { return string([]byte{'a' + byte(s.File()), '1' + byte(s.Rank())}) }

// ReadSquare is the square of a name such as e4.
func ReadSquare(name string) (Square, bool) {
	if len(name) != 2 {
		return Nowhere, false
	}
	s := At(int(name[0])-'a', int(name[1])-'1')
	return s, s != Nowhere
}

// way is a step over the board in files and ranks.
type way struct{ file, rank int }

var (
	straight = []way{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	slanting = []way{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	jumps    = []way{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
)

// rays are the squares from each one outwards, a line for each way: the straight ones first, then the
// slanting. leaps are those a knight reaches, around those next to a square, strikes those a side's pawn
// attacks from it.
var (
	rays    = lines()
	leaps   = reached(jumps)
	around  = reached(append(straight[:len(straight):len(straight)], slanting...))
	strikes = [sides][Squares][]Square{
		reached([]way{{-1, White.ahead()}, {1, White.ahead()}}),
		reached([]way{{-1, Black.ahead()}, {1, Black.ahead()}}),
	}
)

func lines() (out [Squares][][]Square) {
	for s := range out {
		for _, w := range append(straight[:len(straight):len(straight)], slanting...) {
			var line []Square
			at := Square(s)
			for at = At(at.File()+w.file, at.Rank()+w.rank); at != Nowhere; at = At(at.File()+w.file, at.Rank()+w.rank) {
				line = append(line, at)
			}
			out[s] = append(out[s], line)
		}
	}
	return out
}

func reached(ways []way) (out [Squares][]Square) {
	for s := range out {
		at := Square(s)
		for _, w := range ways {
			if to := At(at.File()+w.file, at.Rank()+w.rank); to != Nowhere {
				out[s] = append(out[s], to)
			}
		}
	}
	return out
}

// Lines are the ways a rook, a bishop or a queen can go from a square, each from the nearest square outwards;
// none for any other kind.
func (k Kind) Lines(from Square) [][]Square {
	switch k {
	case Rook:
		return rays[from][:len(straight)]
	case Bishop:
		return rays[from][len(straight):]
	case Queen:
		return rays[from]
	}
	return nil
}

// Steps are the squares a knight or a king reaches from a square on an empty board and those a pawn of a side
// attacks; none for any other kind.
func (p Piece) Steps(from Square) []Square {
	switch p.Kind() {
	case Pawn:
		return strikes[p.Side()][from]
	case Knight:
		return leaps[from]
	case King:
		return around[from]
	}
	return nil
}

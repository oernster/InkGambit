package gambit

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Why a position that is written down cannot be played (FR-156). ErrWriting is one that is not written as a
// FEN is.
var (
	ErrWriting = errors.New("not written as a FEN")
	ErrKings   = errors.New("not one king a side")
	ErrPawns   = errors.New("a pawn on the first or the last rank")
	ErrMany    = errors.New("more than 16 pieces or 8 pawns a side")
	ErrLeft    = errors.New("the side that has just moved is in check")
	ErrCastle  = errors.New("a right to castle without king and rook in place")
	ErrPassing = errors.New("a double step that cannot have been made")
)

const (
	// letters are the pieces in a FEN, in the order of their kinds, White's; Black's are small.
	letters = " PNBRQK"
	// written is how many parts a FEN has and nothing how it writes that there is none.
	written = 6
	nothing = "-"
	// longest is as long as any FEN is read. Most is the highest count one may hold.
	longest = 100
	most    = 9999
)

// castles are the rights in the order a FEN writes them.
var castles = []struct {
	letter string
	right  Rights
}{{"K", WhiteShort}, {"Q", WhiteLong}, {"k", BlackShort}, {"q", BlackLong}}

// FEN is a position in writing. The square behind a double step is there after every one of them.
func (p Position) FEN() string {
	var ranks []string
	for r := range Files {
		ranks = append(ranks, p.row(Files-1-r))
	}
	rights := ""
	for _, c := range castles {
		if p.rights&c.right != 0 {
			rights += c.letter
		}
	}
	if rights == "" {
		rights = nothing
	}
	passing := nothing
	if p.passing != Nowhere {
		passing = p.passing.Name()
	}
	return strings.Join([]string{strings.Join(ranks, "/"), turns[p.turn], rights, passing, strconv.Itoa(p.quiet), strconv.Itoa(p.number)}, " ")
}

// turns is how a FEN writes the side to move.
var turns = [sides]string{"w", "b"}

// row is a rank of a FEN, a figure for each run of empty squares.
func (p *Position) row(rank int) string {
	var out strings.Builder
	empty := 0
	counted := func() {
		if empty > 0 {
			out.WriteString(strconv.Itoa(empty))
		}
		empty = 0
	}
	for file := range Files {
		m := p.men[At(file, rank)]
		if m == 0 {
			empty++
			continue
		}
		counted()
		letter := letters[m.Kind()]
		if m.Side() == Black {
			letter |= small
		}
		out.WriteByte(letter)
	}
	counted()
	return out.String()
}

// ReadFEN is the position of a FEN, which has to be written exactly as FEN writes it and to be one that can be
// played.
func ReadFEN(text string) (Position, error) {
	none := Position{}
	if len(text) > longest {
		return none, ErrWriting
	}
	parts := strings.Split(text, " ")
	if len(parts) != written {
		return none, ErrWriting
	}
	p := Position{passing: Nowhere, kings: [sides]Square{Nowhere, Nowhere}}
	p.places(strings.Split(parts[0], "/"))
	if parts[1] == turns[Black] {
		p.turn = Black
	}
	for _, c := range castles {
		if strings.Contains(parts[2], c.letter) {
			p.rights |= c.right
		}
	}
	p.passing, _ = ReadSquare(parts[3])
	// A figure that is none reads as 0, which is then written otherwise than it was.
	p.quiet, _ = strconv.Atoi(parts[4])
	p.number, _ = strconv.Atoi(parts[5])
	if p.quiet < 0 || p.quiet > most || p.number < 1 || p.number > most || p.FEN() != text {
		return none, ErrWriting
	}
	if err := p.playable(); err != nil {
		return none, fmt.Errorf("%w: %s", err, text)
	}
	return p, nil
}

// places puts the pieces of a FEN on the board, as far as they can be read. Whatever cannot be leaves the
// position written otherwise than the text.
func (p *Position) places(rows []string) {
	for i, row := range rows {
		file := 0
		for _, c := range []byte(row) {
			if c >= '1' && c <= '0'+Files {
				file += int(c - '0')
				continue
			}
			side, kind := White, strings.IndexByte(letters, c)
			if kind < 0 {
				side, kind = Black, strings.IndexByte(letters, c&^small)
			}
			if at := At(file, Files-1-i); at != Nowhere && kind > 0 {
				p.put(at, Of(side, Kind(kind)))
			}
			file++
		}
	}
}

// playable is why a position cannot be played; nil where it can.
func (p *Position) playable() error {
	const men, pawns = 2 * Files, Files
	var count [sides][Kinds]int
	var total [sides]int
	for at, m := range p.men {
		if m == 0 {
			continue
		}
		count[m.Side()][m.Kind()]++
		total[m.Side()]++
		if rank := Square(at).Rank(); m.Kind() == Pawn && (rank == 0 || rank == Files-1) {
			return ErrPawns
		}
	}
	switch {
	case count[White][King] != 1 || count[Black][King] != 1:
		return ErrKings
	case max(total[White], total[Black]) > men || max(count[White][Pawn], count[Black][Pawn]) > pawns:
		return ErrMany
	case p.Attacked(p.kings[p.turn.Other()], p.turn):
		return ErrLeft
	case !p.rightful():
		return ErrCastle
	case p.passing != Nowhere && !p.stepped():
		return ErrPassing
	}
	return nil
}

// rightful reports whether each right to castle has its king and its rook in place.
func (p *Position) rightful() bool {
	for at, right := range lost {
		// Where a right begins the first position has the piece it needs.
		if p.rights&right != 0 && p.men[at] != First.men[at] {
			return false
		}
	}
	return true
}

// stepped reports whether the last move can have been the double step written down: the pawn is there, the two
// squares behind it are empty and the king of the side to move was not in check before that step.
func (p *Position) stepped() bool {
	by := p.turn.Other()
	file, ahead := p.passing.File(), by.ahead()
	from, to := At(file, by.rank(1)), At(file, by.rank(1)+2*ahead)
	if p.passing != At(file, by.rank(1)+ahead) || p.quiet != 0 || p.men[to] != Of(by, Pawn) || p.men[p.passing] != 0 || p.men[from] != 0 {
		return false
	}
	before := *p
	before.men[to], before.men[from] = 0, Of(by, Pawn)
	return !before.Attacked(p.kings[p.turn], by)
}

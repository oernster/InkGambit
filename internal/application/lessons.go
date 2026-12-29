package application

import (
	"strings"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/sheet"
)

// Lesson is a page of how to play: a board with what it shows. The page where the app differs from the Laws has
// Laws in its place.
type Lesson struct {
	Title, Says, Under string
	Shown
	// Arrows are drawn from square to square; Low has them at the foot of their squares.
	Arrows [][2]gambit.Square
	Low    bool
	Laws   []Law
}

// Law is one place where the app differs from the Laws (RULES.md, section 5).
type Law struct{ Title, Says string }

type lesson struct {
	title, says, under string
	from, moves        string // the usual position where from is empty
	chosen, only       string // squares
	arrows             string // pairs of squares
	low                bool
}

var told = []lesson{
	{title: "The board", says: "Eight by eight squares, a pale one at each player's right hand. White moves first, then the players take turns.",
		under: "In the corners the rooks, then knights and bishops. The queen starts on a square of her own colour, the king beside her."},
	{title: "Rook, bishop, queen", says: "The rook goes any way along ranks and files. The bishop goes slantwise. The queen does both.",
		under: "This is the queen. She takes by landing on a piece of the other side. She cannot jump over any piece.", from: "4k3/1p6/8/4P3/2Q5/8/8/2n1K3 w - - 0 1", chosen: "c4"},
	{title: "The knight", says: "Two squares straight, then one to the side. It is the only piece that jumps over others.",
		under: "It lands on a square of the other colour each time.", from: "4k3/8/2p1p3/3p4/2PNP3/8/8/4K3 w - - 0 1", chosen: "d4"},
	{title: "The king", says: "One square in any direction, never onto a square that a piece of the other side attacks.",
		under: "Here the black rook guards the whole d file, so the king may not go there.", from: "3r3k/8/8/8/4K3/8/8/8 w - - 0 1", chosen: "e4"},
	{title: "The pawn", says: "One square forwards; two from where it starts. It takes slantwise, one square forwards.",
		under: "The pawn on e2 may go to e3 or e4 or take on d3.", from: "4k3/8/8/8/8/3p4/4P3/4K3 w - - 0 1", chosen: "e2"},
	{title: "Castling", says: "Once in a game the king goes two squares towards a rook and the rook jumps to his other side. Tap the king, then a green disc.",
		under: "Neither may have moved before. Nothing stands between them. The king is not in check and crosses no attacked square. The arrows: the rooks.",
		from:  "4k3/8/8/8/8/8/5PPP/R3K2R w KQ - 0 1", chosen: "e1", only: "c1g1", arrows: "h1f1a1d1", low: true},
	{title: "Taking in passing", says: "A pawn that has just gone two squares can be taken as if it had gone one, by a pawn beside it, on the very next move only.",
		under: "Black has just played d7 to d5. White's pawn goes to d6 and takes it. The app offers it like any other move.",
		from:  "4k3/3p4/8/4P3/8/8/8/4K3 b - - 0 1", moves: "d5", chosen: "e5", arrows: "e5d6"},
	{title: "Promotion", says: "A pawn that reaches the last rank becomes a queen, a rook, a bishop or a knight at once.",
		under: "It may be a second queen. The app asks which piece it shall be.", from: "8/1P4k1/8/8/8/8/5K2/8 w - - 0 1", chosen: "b7"},
	{title: "Check and mate", says: "A king that is attacked is in check: the next move has to end that. If no move can, it is mate and the game is over.",
		under: "The rook gives check along the last rank. The black king's own pawns shut him in: mate.", from: "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", moves: "Ra8#"},
	{title: "Draws", says: "Nobody wins if the side to move has no legal move yet is not in check, if neither side can ever mate or if both agree.",
		under: "A player may claim a draw when a position comes for the third time or after 50 moves each with no capture and no pawn moved. Here Black has no legal move.",
		from:  "7k/8/6K1/8/8/8/8/5Q2 w - - 0 1", moves: "Qf7"},
	{title: "Reading the moves", says: "K king, Q queen, R rook, B bishop, N knight. A pawn has no letter. Then comes the square.",
		under: "4. Bxc6 means: on move 4 the bishop takes on c6. x takes, + check, # mate, O-O castles towards the h file, O-O-O towards the a file.", moves: "e4 e5 Nf3 Nc6 Bb5 a6 Bxc6"},
}

// laws are where the app differs from the Laws (FR-008).
var laws = []Law{
	{"The rules followed", "FIDE Laws of Chess, 1 January 2023, except as told here."},
	{"Touching a piece", "The Laws: a piece touched has to move. Here you may tap another as often as you like, which costs no claim of a draw either."},
	{"Pressing the clock", "The Laws have the player press it. Here a move passes the clock on by itself."},
	{"A move that is not allowed", "The Laws punish it. Here it cannot be made."},
	{"Claiming a draw", "The Laws punish a wrong claim. Here the button Draw shows every claim that is right and no other."},
	{"Offering a draw", "It stands until it is answered. The other side refuses it by moving, not by touching a piece."},
	{"Taking back", "The Laws do not know it. Here both may agree to it in a casual game."},
	{"Pausing", "The Laws leave the clocks to an arbiter. Here a casual game may be paused."},
	{"Time is up", "As in the Laws you lose, unless the other side could never mate: then it is a draw."},
}

// Lessons is how many pages of how to play there are.
const Lessons = 12

// Lesson is the page of how to play that shows, which of them it is and how many there are.
func (t *Desk) Lesson() (l Lesson, page, pages int) {
	if t.S.Told >= len(told) {
		return Lesson{Title: "Where the app differs from the Laws", Laws: laws}, t.S.Told, Lessons
	}
	return told[t.S.Told].page(), t.S.Told, Lessons
}

func (l lesson) page() Lesson {
	p, moves := gambit.First, []string{}
	if l.from != "" {
		p, _ = gambit.ReadFEN(l.from) // a test reads them all
	}
	at := p
	for _, w := range strings.Fields(l.moves) {
		m, _ := at.Find(w)
		at = at.After(m)
		moves = append(moves, m.Text())
	}
	of, _ := sheet.Replay(p, moves)
	out := Lesson{Title: l.title, Says: l.says, Under: l.under, Shown: drawn(of), Low: l.low}
	if l.chosen != "" {
		at, _ := gambit.ReadSquare(l.chosen)
		out.chooses(at)
	}
	if l.only != "" {
		out.Free = squares(l.only)
	}
	for of := squares(l.arrows); len(of) > 0; of = of[2:] {
		out.Arrows = append(out.Arrows, [2]gambit.Square{of[0], of[1]})
	}
	return out
}

// squares are those written one after another.
func squares(names string) (out []gambit.Square) {
	for ; names != ""; names = names[2:] {
		s, _ := gambit.ReadSquare(names[:2])
		out = append(out, s)
	}
	return out
}

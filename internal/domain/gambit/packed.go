package gambit

// Packed is a bare position in as little room as it takes: two squares to a byte, then the side to move, the
// rights to castle and the square behind a double step. A search keeps many of them.
type Packed [Squares/2 + 3]byte

// Where in a Packed the rest of a position begins and how far apart the two squares of a byte are.
const (
	packedTurn = Squares / 2
	half       = 4
	low        = 1<<half - 1
)

// Pack is a position packed, without its counts.
func (p Position) Pack() (out Packed) {
	bare := p.Bare()
	for i := range packedTurn {
		out[i] = byte(bare.men[2*i]) | byte(bare.men[2*i+1])<<half
	}
	out[packedTurn], out[packedTurn+1], out[packedTurn+2] = byte(bare.turn), byte(bare.rights), byte(bare.passing)
	return out
}

// Unpack is the bare position that was packed.
func (k Packed) Unpack() (p Position) {
	for i := range packedTurn {
		p.put(Square(2*i), Piece(k[i]&low))
		p.put(Square(2*i+1), Piece(k[i]>>half))
	}
	p.turn, p.rights, p.passing = Side(k[packedTurn]), Rights(k[packedTurn+1]), Square(k[packedTurn+2])
	return p
}

package winnable

import (
	"slices"

	"inkgambit/internal/domain/gambit"
)

// node is a position met, with the one it was met from and the move between.
type node struct {
	gambit.Packed
	move   gambit.Move
	parent int32
}

// looking is a search under way: every position met once and the ones still to be gone on from.
type looking struct {
	side  gambit.Side
	nodes []node
	// known finds a position among the nodes: its place there, from 1, where its mix points or soon after.
	known []int32
	open  queue
	// patterns are the mates to steer for where nothing but minor pieces is left; nil until they are needed.
	patterns []pattern
	last     int // the one that was nearest last time
}

const (
	// crowded is how many places of known there are for each one taken, at the least.
	crowded = 2
	// between is how many positions are gone on from between one asking of Stop and the next.
	between = 64
	first   = 1 << 10
)

// search goes on from the position that seems nearest to a mate, over and over, until it finds one, none is
// left or its limit is reached. A position that over calls hopeless is left out: it is asked after captures
// alone, since hardly anything else makes one so.
func search(p gambit.Position, side gambit.Side, limit int, stop Stop, over func(gambit.Position, gambit.Side) bool) Found {
	l := &looking{side: side, known: make([]int32, first)}
	l.meets(p, gambit.Move{}, -1)
	for turn := 0; ; turn++ {
		at := l.open.take()
		if at < 0 {
			return Found{Answer: Cannot, Positions: len(l.nodes)}
		}
		on := l.nodes[at].Unpack()
		moves := on.Legal()
		if len(moves) == 0 && on.Turn() != side && on.Check() {
			return Found{Answer: Can, Line: l.line(at), Positions: len(l.nodes)}
		}
		if turn%between == between-1 && stop != nil && stop() {
			return Found{Positions: len(l.nodes)}
		}
		for _, m := range moves {
			next := on.After(m)
			if on.Takes(m) != gambit.Nowhere && over(next, side) {
				continue
			}
			if len(l.nodes) >= limit {
				return Found{Positions: len(l.nodes)}
			}
			l.meets(next, m, at)
		}
	}
}

// meets takes a position in, unless it was met before.
func (l *looking) meets(p gambit.Position, m gambit.Move, parent int32) {
	key := p.Pack()
	at := l.place(key)
	if l.known[at] != 0 {
		return
	}
	l.nodes = append(l.nodes, node{key, m, parent})
	l.known[at] = int32(len(l.nodes))
	if len(l.nodes)*crowded > len(l.known) {
		l.known = make([]int32, len(l.known)*crowded)
		for i := range l.nodes {
			l.known[l.place(l.nodes[i].Packed)] = int32(i + 1)
		}
	}
	l.open.put(l.away(&p), int32(len(l.nodes)-1))
}

// place is where a position is in known, else where it goes.
func (l *looking) place(key gambit.Packed) int {
	mask := len(l.known) - 1
	at := int(mix(key)) & mask
	for l.known[at] != 0 && l.nodes[l.known[at]-1].Packed != key {
		at = (at + 1) & mask
	}
	return at
}

// mix scatters positions over a table (FNV-1a, whose constants these are).
func mix(key gambit.Packed) uint64 {
	const basis, prime, fold = 14695981039346656037, 1099511628211, 32
	h := uint64(basis)
	for _, b := range key {
		h = (h ^ uint64(b)) * prime
	}
	return (h ^ h>>fold) >> 1
}

// line are the moves that led to a position.
func (l *looking) line(at int32) (out []gambit.Move) {
	for ; l.nodes[at].parent >= 0; at = l.nodes[at].parent {
		out = append(out, l.nodes[at].move)
	}
	slices.Reverse(out)
	return out
}

// queue holds nodes by how far from a mate they seem.
type queue struct {
	far  [farthest + 1][]int32
	from int // the nearest that may hold one
}

func (q *queue) put(away int, node int32) {
	q.far[away] = append(q.far[away], node)
	q.from = min(q.from, away)
}

// take is the nearest node, the last one put there of several; below 0 where there is none.
func (q *queue) take() int32 {
	for ; q.from <= farthest; q.from++ {
		if left := q.far[q.from]; len(left) > 0 {
			q.far[q.from] = left[:len(left)-1]
			return left[len(left)-1]
		}
	}
	return -1
}

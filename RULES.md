# InkGambit: the rules it relies on

Every line is a paraphrase, not a quotation. The pages were read through a tool that answers questions about a page.

## 1. The edition

**FIDE Laws of Chess, in force from 1 January 2023** (approved on 7 August 2022): <https://handbook.fide.com/chapter/E012023>

- The handbook's own list (<https://handbook.fide.com/>) shows this as the newest edition; the ones before it ended on 31 December
  2022.
- A new edition is being drafted: decision CM2-2026/20 of the FIDE Council was to discuss the draft further, with no date from which it
  would hold (<https://www.fide.com/category/fide-events/2026-2nd-fide-council/>). The edition is checked again before each release.

## 2. The Laws

All in the edition above. "A game can no longer be won by a side" means that no series of legal moves whatever leads to its mate of the
other king; the Laws never speak of counting pieces.

| Article | What it says | Used by |
|---|---|---|
| 1.4 | The aim is to put the other king under attack so that it has no legal way out; a king is never captured nor left under attack | FR-011, FR-016 |
| 1.5, 5.2.2 | If neither side can ever be mated by any series of legal moves, then the game is drawn at once, the move that led there having been legal | FR-025 |
| 2.1 to 2.3 | The corner square nearest each player's right hand is a light one; the first position | FR-010, FR-041 |
| 3.7 | How a pawn moves and captures; taking in passing is legal only on the move straight after the double step; on the last rank it is exchanged for a queen, rook, bishop or knight, whatever has been captured | FR-014, FR-015 |
| 3.8.2.1 | The right to castle is lost for good once the king has moved; with one rook, once that rook has moved | FR-013, FR-018 |
| 3.8.2.2 | Castling is prevented for the time being while the king's square, the one it crosses or the one it reaches is attacked or while a piece stands between king and rook | FR-013 |
| 3.9 | A king is in check while attacked, even by a piece that is itself pinned; no move may leave one's own king in check | FR-011, FR-016 |
| 3.10 | A move is legal if it meets 3.1 to 3.9; a position is illegal if no series of legal moves can lead to it | FR-011, FR-156 |
| 4.2 to 4.7 | A touched piece is moved or taken; a released one stays | Not taken over: section 5 |
| 5.1.1 | Checkmate ends the game at once | FR-016 |
| 5.1.2 | Who resigns loses, unless the other side could never mate by any series of legal moves: then it is a draw | FR-031 |
| 5.2.1 | Stalemate is a draw at once | FR-017 |
| 5.2.3 | Both may agree on a draw once each has made at least one move | FR-029 |
| 6.3.2 | With a delay, the main time runs only after the fixed extra time is used up; a move made within it leaves the main time as it was | FR-072 |
| 6.6 | White's clock is started at the start of the game | FR-073 |
| 6.9 | Who does not make the moves in the time allowed loses, unless the other side could never mate by any series of legal moves: then it is a draw | FR-075, FR-076 |
| 7.5 | An illegal move is taken back and costs time, the second one the game | Cannot happen: section 5 |
| 9.1.2 | A draw is offered after one's move, before the clock is pressed; an offer has no conditions, cannot be withdrawn and stands until accepted, refused in words, refused by touching a piece or until the game ends | FR-029 |
| 9.2.1 | The player to move may claim a draw when the move they are about to make, written down first, brings a position for at least the third time | FR-021 |
| 9.2.2 | The player to move may claim when the position before them has just come for at least the third time; the repetitions need not follow one another | FR-019 |
| 9.2.3 | Positions are the same when the same side is to move, the same kinds of pieces of each colour stand on the same squares and all possible moves are the same | FR-018 |
| 9.2.3.1 | They differ if a pawn could have been taken in passing in the first of them | FR-018 |
| 9.2.3.2 | They differ if a right to castle has been lost since; it is lost only by moving the king or the rook | FR-018 |
| 9.3 | The player to move may claim after 50 moves by each side with no pawn moved and nothing captured; also with a written move that completes them | FR-020, FR-021 |
| 9.4 | Who touches a piece loses the right to claim on that move | Not taken over: section 5 |
| 9.5 | A right claim ends the game as a draw at once; a wrong one gives the other side two minutes, one in rapid play and blitz (A.3) | FR-019; no wrong claim can be made |
| 9.6.1 | The game is drawn, unasked, when the same position has come at least five times | FR-022 |
| 9.6.2 | The game is drawn, unasked, after at least 75 moves by each side with no pawn moved and nothing captured; if the last of them mates, then the mate stands | FR-023, FR-024 |
| 11.3.1 | No notes, sources, advice or analysis on another board during a game | FR-092 (rated games) |
| A.1 | Rapid: more than 10 and less than 60 minutes a player, counted as the time allowed plus 60 times the extra time a move | FR-070 |
| B.1 | Blitz: 10 minutes or less, counted the same way | FR-070 |
| C.2 to C.13 | Letters K, Q, R, B, N, none for a pawn; squares a1 to h8; the file, else the rank, else both tell two like pieces apart; the letter of a new piece straight after the square; castling, check, mate and capture signs | FR-054 |
| Glossary | Cumulative or Fischer mode gives the extra time before each move, the first included; delay or Bronstein mode is that of 6.3.2 | FR-071, FR-072 |
| Guidelines II | Chess960: the king between the rooks, bishops on squares of both colours, Black mirroring White; after castling the pieces stand where they do in the common game; all squares the two pass must be free of others | FR-194 |
| Guidelines III.3.1.2 | Both flags down in the last period with no knowing which was first: a draw | Cannot happen: one clock runs at a time |

What the Laws leave open:

- **A pawn that could be taken in passing only by an illegal move** (the capturer is pinned). 9.2.3.1 does not name the case. 9.2.3 asks
  that all possible moves be the same, so InkGambit counts only a legal capture. This is a reading, not a sentence of the Laws.
- **Whether the 75 moves bound "any series of legal moves".** InkGambit leaves them out of that question: a side that could mate only after
  move 75 counts as able to mate. This is a reading too.
- **How a claim is made with no arbiter.** The app is the arbiter: it counts exactly.

## 3. Whether a side can still mate

| Source | What was read |
|---|---|
| M. Ambrona, "A Practical Algorithm for Chess Unwinnability", FUN 2022, <https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.FUN.2022.2> (CC BY 4.0) | Finds for a position whether a side can still mate with the other's help; its abstract says it is sound, complete and quick enough for use; tried on over three billion games |
| <https://github.com/miguel-ambrona/D3-Chess> (MIT, in Rust) | A fast check that is never wrong when it says "cannot" yet may miss one; a full search that answers "can" with a line of moves, "cannot" or nothing when its limit of positions is reached; its page says that completeness holds for every position tried and is not proved |
| <https://raw.githubusercontent.com/miguel-ambrona/D3-Chess/main/tests/positions.txt> | A list of positions, each marked for who can mate: both, White alone, Black alone or neither |

Counted here with python-chess 1.11.2 by placing the pieces in every way (kings, one piece a side, no search):

| The side that would mate has | The other has | A mate exists |
|---|---|---|
| Knight | Queen | none |
| Knight | Rook, bishop, knight or pawn | yes, one kind at a time |
| Bishop | Queen or rook | none |
| Bishop | Bishop on squares of the same colour | none |
| Bishop | Bishop on squares of the other colour, knight or pawn | yes, one kind at a time |

A count of pieces therefore gives a wrong answer both ways: a lone knight can mate a king that has a rook; a wall of pawns leaves a full
board where nobody can.

## 4. Notation, the engine's protocol and data

| Page | What is relied on |
|---|---|
| <https://www.chessprogramming.org/Perft_Results> | Six positions with the number of move sequences to each depth |
| <https://www.saremba.de/chessgml/standards/pgn/pgn-complete.htm> (the PGN standard) | Seven tags in the order Event, Site, Date, Round, White, Black, Result; results 1-0, 0-1, 1/2-1/2 and *; a set-up position in SetUp "1" with FEN; castling with the letter O; + and #; variations in brackets, nested; $0 to $255; TimeControl such as "300" and "4500+60"; Termination "time forfeit" and others; export lines under 80 characters; the square behind a double step written after every one of them |
| <https://backscattering.de/chess/uci/> (the UCI protocol of April 2006) | `isready` is always answered, during a search too; `stop` ends a search and each `go` gets its `bestmove`; a score is from the side to move, in centipawns or in moves to mate, minus when it is being mated; bounds are marked; `ucinewgame` between games; moves as e2e4, e7e8q, e1g1; `searchmoves` |
| <https://stockfishchess.org/blog/2026/stockfish-19/> | One program for every processor of a kind; on a position or a command it judges wrong it writes CRITICAL ERROR and **ends itself at once** |
| <https://official-stockfish.github.io/docs/stockfish-wiki/Stockfish-FAQ.html> | UCI_Elo works only with UCI_LimitStrength, overrides Skill Level and is turned into one; a weaker move is picked among at least four at depth 1 + level; it states no way to compare it with people |
| <https://raw.githubusercontent.com/official-stockfish/Stockfish/master/README.md> | GPL-3.0; whoever passes it on gives the licence with the full source or a pointer to it, enough to make the very program passed on; the network is inside the program; its training data are those of Leela Chess Zero under the ODbL |
| <https://database.lichess.org/> | Games, puzzles and evaluations under CC0; 6,217,718 puzzles with position, moves, rating, themes |
| <https://github.com/lichess-org/chess-openings> | Names of openings with ECO codes under CC0, as move sequences and positions |

Not read: Stockfish's own page "UCI & Commands", which would not open; a search's summary of it said that UCI_Elo was matched at 60
seconds plus 0.6 a move. Nothing here rests on that.

## 5. Where the app differs from the Laws

| The Laws | The app | Why |
|---|---|---|
| A touched piece must move | A piece may be chosen and let go again | A tap on glass is not a hand on a piece |
| The player presses the clock | A move that is accepted passes the clock | There is no button to press |
| An illegal move costs time, the second one the game | It cannot be made | The board refuses it |
| A wrong claim gives the other side two minutes | Only a right claim is offered | The app counts exactly |
| Touching a piece ends the right to claim | Choosing a piece changes nothing | As the first line |
| An offer of a draw stands until answered | The same; the next move of the other side refuses it | The Laws' own rule, touching replaced by moving |
| No taking back | By agreement, in casual games | A game among friends |
| Clocks stop only for an arbiter | A pause, in casual games | There is no arbiter |

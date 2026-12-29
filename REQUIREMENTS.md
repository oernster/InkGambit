# InkGambit: Requirements

What InkGambit does, rule by rule. Phase 1 is built but for two rules that say so (FR-051 and FR-068): Appendix C names the test behind each of
its rules. Phases 2 and 3 are written down but not built, so nothing in the app does what they say. What still has to be measured on the
tablet is in Appendix B.

## 1. Introduction

### 1.1 Purpose

Chess on the reMarkable Paper Pro: a board that looks like a board, for two people with one tablet between them and for one person
against the computer. The rules are kept to the letter, the clocks are true, a game is never lost and what was played can be studied
afterwards. All of it is built in: the rules, the opponent, the sets, the puzzles.

### 1.2 Intended audience

Whoever plays on the tablet and whoever builds and maintains the app.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | The whole of standard chess, two people or the computer, clocks, draws, taking back, trying a move, saved games, results and local ratings, three sets and three boards, notes by hand, how to play |
| 2 | 1.1.0 | Analysis with variations and candidate moves, review of a finished game, positions set up by hand, PGN and FEN in and out, statistics, a carved set |
| 3 | 1.2.0 | Puzzles, openings, endgames, overlays, games of the past, history, studies, Chess960 |

Won't this time:

- Tablebases of endgames: the sets for up to five pieces are 939 MiB and their terms were not found on a page of their makers.
- Several periods in one time control, such as 40 moves in 90 minutes, then 30 minutes more.
- Other variants than Chess960; the older forms of the game are told of in History (phase 3), not played.
- Pictures of players (avatars): a name and the notes by hand serve.
- A piece that follows the finger: the panel takes about half a second to redraw.
- Rosewood, mahogany, olivewood, brass, silver and jade as separate materials: each has to be told apart on the panel first (A-3).
- Settings of the engine for experts beyond FR-147: hash and threads are fixed at what was measured.

Out of scope (decided, not deferred):

- Playing over a network, accounts, ranking lists outside the tablet.
- Official ratings of any body: every rating here is local and says so.
- Punishing an illegal move, a touched piece or a wrong claim: none of them can happen here (RULES.md, section 5).
- Judging a strong or a weak move in sentences of the app's own: numbers, moves and named patterns only.
- Sound, animation, telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-002).
- Copied artwork, names or page designs of any chess site or maker of sets.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| Laws | The FIDE Laws of Chess in force from 1 January 2023, as read in RULES.md |
| Position | The pieces on their squares, the side to move, the rights to castle, the square behind a double step, the count of moves without a capture or a pawn's move, the number of the move |
| Half-move | One move by one side |
| Record | What was played in a game, half-move by half-move, with the clocks beside each |
| Branch | Moves tried from a position of a record; it never changes the record |
| Revision | A number that grows with every change of what is on the board: a move, a taking back, a branch, another game |
| Can mate | There is a series of legal moves, the other side helping, that ends in mate by that side |
| Dead position | Neither side can mate |
| Rated game | A game whose result changes the local ratings of both players |
| Casual game | Any other game |
| Near side, far side | The edge of the board nearest the person who holds the tablet; the edge opposite |
| Engine | The program that proposes moves and values, here Stockfish 19. It never decides what is legal |
| Candidate | A move the engine proposes with its value and the moves it expects after it |
| Set, board | The look of the pieces; the look of the squares and the frame |
| Shared | Provided by reMarkablePro-common for all five games: players, results, ratings, clocks, taking back, trying a move, saved games, the page of a new game |

### 1.5 References

- RULES.md: every rule and every page relied on, with its address
- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- InkBrew: REQUIREMENTS.md (shape); InkBoard: REQUIREMENTS.md, section 2.3 (tablet), FR-030 and FR-043 (turning)
- reMarkablePro-common: ARCHITECTURE.md, section 2

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module. The engine is a program of
its own that the app starts and talks to over its input and output (the UCI protocol).

### 2.2 User classes

| Who | Needs | May not |
|---|---|---|
| A player | To move, claim, offer, take back, pause, resign | Change what was played without the other side's agreement |
| The other player at the same tablet | To see the board and both clocks, to answer an offer | The same |
| A student (phases 2 and 3) | To try, compare and keep lines | Change a finished game or a rating |

Two people at one tablet trust each other. The app shows whose answer is asked for; it cannot check whose finger answers.

### 2.3 Operating environment

Measured on the tablet, the engine by itself:

| Fact | Value |
|---|---|
| Processor, memory | 4 Cortex-A53 cores at 1.8 GHz, 2 GB with about 1.4 GB free, aarch64 Linux |
| Surface | 1620 × 2160 px (2160 × 1620 px turned); 229 pixels to the inch as its maker gives it, so 1 mm is 9 px |
| Redraw | About 0.5 s for a full one in colour; a part of the panel redraws without a flash of the whole |
| Sleep | Within seconds of the last touch; every program stands still until it wakes |
| Room on `/home` | 45.8 GB free when measured |
| Pull from the top | AppLoad keeps a downward pull that starts in the top 100 px for itself |
| Stockfish 19, official linux-arm64 | Runs; 100,531,200 bytes; 336 MB of memory at 16 MB of hash and one to three threads |
| Its speed | One thread 5,500 to 13,000 positions a second at the end of a second's search, depth 8 in a middle game and 12 in the first position; three threads 10,000 to 24,000 |
| Its settings | `UCI_Elo` 1320 to 3190, `Skill Level` 0 to 20 |

Read in the code of InkFoundry 1.10.0: a package may hold the app's one program, `icon.png`, `external.manifest.json`, `LICENSE` and
`NOTICE.md`. **A package that holds anything else is refused whole.** Only the program is marked as one that can run. One file may be up to
1 GiB. This decides how the engine is carried (C-8).

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkGambit"; its folder is
  `/home/root/xovi/exthome/appload/inkgambit`.
- C-2: All application files live under `/home`.
- C-3: Go only. The engine is the one exception; it is the makers' own build, unchanged, its SHA-256 recorded.
- C-4: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests; domain and
  application at 100% coverage.
- C-5: The rules, the clocks and the ratings are domain code with no clock, file or program of their own. The domain is written for this app:
  the one maintained Go library found, `corentings/chess` v3, is still a beta, calls a position dead by counting pieces and has breaking
  changes under way.
- C-6: No engine ever decides what is legal, what the result is or whose turn it is.
- C-7: Code the five games share comes from `reMarkablePro-common`; this document names it where it is used and specifies only what is
  peculiar to chess.
- C-8: The engine is built into the app's one program as data and written out once to `/home/root/.cache/inkgambit` (FR-106). InkFoundry
  as it is accepts such a package. The price is the engine twice on the tablet, packed in the app and written out.
- C-9: A button that leads nowhere is not shown; an arrow may go grey at its end. A mark on a board has its key on the same page.
- C-10: Smallest text 30 px; sentences, buttons and figures at least 34 px.
- C-11: No user-specific data in source code, documentation or tests. Players in examples are Player 1 and Player 2.
- C-12: No picture, position, name or line of moves is released until its terms allow it to be passed on, commercially as well.
- C-13: Everything but the pieces and boards is drawn in ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff, 8000ff, black, white or a grey;
  colour never tells anything alone.
- C-14: InkGambit is GPL-3.0, as the engine is. The source of the exact build of the engine with its network is published beside each
  release that holds it.

### 2.5 Assumptions and dependencies

| ID | Assumption | To be confirmed on the tablet by |
|---|---|---|
| A-1 | Four changed squares and two clocks redraw together within 0.5 s of the frame being handed over | A timing run |
| A-2 | A clock redrawn every second is steady and leaves no ghost | Looking at the last minute of a game |
| A-3 | Pale and dark wood pieces are told apart on pale and dark wood squares on the panel | Looking at the Staunton set |
| A-4 | The engine ends by itself when its input closes, so a killed app leaves none behind. Its source says so; a stand-in is tested | Killing the app during a search |
| A-5 | The search for whether a side can mate answers within the budget of NFR-SPEED-003 | `tests/speed` |
| A-6 | The shared hold on sleep keeps the panel's page in place, not only the programs running, for 90 minutes | A long game |

### 2.6 The page of the board, in pixels

The board is **the same size both ways**, so one picture of each piece serves both layouts and nothing is ever scaled.

| Part | Portrait 1620 × 2160 | Landscape 2160 × 1620 |
|---|---|---|
| Square | 190 × 190 (21 mm) | 190 × 190 |
| Board | x 60 to 1580, y 226 to 1746 | x 70 to 1590, y 30 to 1550 |
| Rank figures and file letters, 30 px | At the left of the board and under it | The same |
| The players: piece, name 46 px, clock 50 px, whose move it is | Two plates side by side over the board, 762 × 136 | Two plates one over the other at the right, 490 wide |
| Words: what is asked, check, what the marks mean | Over the board and under it | Under the plates |
| Pieces taken | In the plates | Under the words |
| List of moves | On a page of its own | The last ones under the words, all on a page of their own |
| Buttons of a question | In a row under the board | One under another beside the board |
| Tools: Home, Take back, Draw, Resign and others | In a row at the foot | Two to a row at the lower right |
| Corner menu | The shared place, bottom right | The same |

In landscape the plates are narrow. Beside a clock of five characters or more a name is written smaller, down to 34 px; a name that still does not
fit is cut with an ellipsis. Face to face the plates lie over and under the board, the far one upside down.

A square is over twice the 90 px that a finger needs. The hard part is therefore not hitting a square but the half second in which the panel
still shows the old position: FR-046 answers it. No target on this page is under 90 px.

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could. A release waits for every Must; a Should is planned for it and goes
to the next one only by a decision written here. "Phase 1" is 1.0.0, "phase 2" is 1.1.0, "phase 3" is 1.2.0. Moves are written in the notation
of FR-054, positions as FEN. Every position below was checked with python-chess 1.11.2.

### 3.1 The app and every page

**FR-001 Front page** (Must, phase 1)
InkGambit shall show a front page with one tile for each of its subjects in that release.
Acceptance: 1.0.0 shows Continue, New game, Games, Players, Sets and boards, How to play; 1.1.0 adds Analyse; 1.2.0 adds Study. With no
unfinished game New game stands in the place of Continue.

**FR-002 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkGambit shall draw whatever is showing again in the landscape layout for codes 1 and 2 and in the portrait
layout for codes 0 and 3, keeping the chosen piece, the open question and the page of a list.
Acceptance: with the knight on g1 chosen, a turn shows it still chosen; a tap on f3 of the new layout plays Nf3.

**FR-003 Corner menu** (Should, phase 1)
InkGambit shall offer in the shared corner menu About, Licence and Close InkGambit, with what else a game's page has: turning the board, making the
game casual, deleting it, ending it without a result.
Acceptance: Close returns to the tablet's interface; Licence shows the licence of the app, of the engine and where the engine's source is.

**FR-004 Open where it was** (Must, phase 1)
When InkGambit starts after it was closed or killed with a game on the screen, InkGambit shall show that game as it was after its last accepted
action.
Acceptance: kill the app after 1. e4 e5 2. Nf3; it opens on that position with Black to move.

**FR-005 What cannot be saved** (Should, phase 1; the failure path of FR-125)
If an action cannot be saved, then InkGambit shall not do it and shall say so on the page.
Acceptance: with the folder read-only a move leaves the board and the clocks as they were, with "That could not be saved, so nothing was changed."

**FR-006 Notes by hand** (Should, phase 1)
When the reader taps Notes on the page of a casual or finished game, InkGambit shall open the shared notebook for that game.
Acceptance: a note is there after a restart. A rated game under way offers no Notes, since the Laws allow none (11.3.1).

**FR-007 How to play** (Must, phase 1)
InkGambit shall tell the rules on twelve pages, eleven of them with a drawn board: the board, each piece, castling, taking in passing, promotion,
check and mate, the draws, reading the moves.
Acceptance: a test plays every move that a page draws through the rules of FR-011.

**FR-008 Where the app differs from the Laws** (Should, phase 1)
InkGambit shall list on the last page of How to play each place where it differs from the Laws, as section 5 of RULES.md gives them, with the
edition it follows.
Acceptance: every line of that section is told; the page says "FIDE Laws of Chess, 1 January 2023".

### 3.2 The rules

**FR-010 A position** (Must, phase 1)
InkGambit shall hold a position as defined in section 1.4, apart from how it is drawn.
Acceptance: the first position is `rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1`; a1 is dark, h1 is light.

**FR-011 Legal moves** (Must, phase 1)
InkGambit shall find exactly the legal moves of a position.
Acceptance: the number of move sequences is:

| Position | Depth 1 | 2 | 3 | 4 |
|---|---|---|---|---|
| The first position | 20 | 400 | 8,902 | 197,281 |
| `r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1` | 48 | 2,039 | 97,862 | 4,085,603 |
| `8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1` | 14 | 191 | 2,812 | 43,238 |
| `r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1` | 6 | 264 | 9,467 | 422,333 |
| `rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8` | 44 | 1,486 | 62,379 | 2,103,487 |
| `r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10` | 46 | 2,079 | 89,890 | 3,894,594 |

**FR-012 Nothing else is accepted** (Must, phase 1; the failure path of FR-011)
If a move that is not legal is asked for by a tap, a file or the engine, then InkGambit shall leave the position as it was.
Acceptance: `4r1k1/8/8/8/8/8/4N3/4K3 w - - 0 1` lets the king alone move (Kd1, Kd2, Kf1, Kf2); the pinned knight has no move.

**FR-013 Castling** (Must, phase 1)
While its conditions in the Laws (3.8.2) hold, InkGambit shall allow castling as one move of the king and the rook.
Acceptance:

| Position | Legal |
|---|---|
| `r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1` | O-O and O-O-O, 26 moves in all |
| `4k3/8/8/8/8/5r2/8/R3K2R w KQ - 0 1` | O-O-O alone: f1 is attacked |
| `1r2k3/8/8/8/8/8/8/R3K3 w Q - 0 1` | O-O-O: the rook alone crosses the attacked b1 |
| `4r1k1/8/8/8/8/8/8/R3K2R w KQ - 0 1` | Neither: the king is in check |

**FR-014 Taking in passing** (Must, phase 1)
When a pawn has just made a double step past a square that a pawn of the other side attacks, InkGambit shall allow that pawn to take it there
on the very next half-move, if that leaves its own king out of check.
Acceptance: `4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1` allows exd6. `8/8/8/K2pP2r/8/8/8/7k w - d6 0 1` does not: both pawns would leave the rank and open
it to the rook. `8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1`, in check, allows exd3.

**FR-015 Promotion** (Must, phase 1)
When a pawn reaches the last rank, InkGambit shall exchange it within the same move for the queen, rook, bishop or knight that the player
chooses.
Acceptance: `1n5k/P7/8/8/8/8/8/K7 w - - 0 1` has 11 legal moves, eight of them promotions. In `8/5P1k/5K2/8/8/8/8/8 w - - 0 1` f8=Q is
stalemate, f8=R is not.

**FR-016 Check and mate** (Must, phase 1)
When the side to move is in check with no legal move, InkGambit shall end the game as won by the other side.
Acceptance: 1. f3 e5 2. g4 Qh4# ends 0-1. `R5k1/5ppp/8/8/8/8/8/6K1 b - - 0 1` is mate.

**FR-017 Stalemate** (Must, phase 1)
When the side to move is out of check with no legal move, InkGambit shall end the game as a draw.
Acceptance: `7k/5Q2/6K1/8/8/8/8/8 b - - 0 1` is a draw by stalemate.

**FR-018 The same position** (Must, phase 1)
InkGambit shall count two positions as the same when the side to move, the pieces on their squares, the rights to castle and a legal capture in
passing are the same.
Acceptance, each from the first position:

| Moves | The last position has come |
|---|---|
| Nf3 Nf6 Ng1 Ng8, twice | 3 times (after 8 half-moves) |
| e4 a6 e5 d5, then Nf3 Nc6 Ng1 Nb8 twice | 2 times: the first time exd6 was possible |
| The same with three rounds | 3 times (after 16 half-moves) |
| e4 e5 Ke2 Ke7 Ke1 Ke8 | Once: the position after e4 e5 had the rights to castle |
| e4 Nc6 Nf3 Nb8 Ng1 Nc6 Nf3 Nb8 Ng1 | 3 times: nothing could ever take on e3 |

**FR-019 Claim: third time** (Must, phase 1)
While the position on the board has come at least three times, InkGambit shall offer the player to move the claim of a draw.
Acceptance: after Nf3 Nf6 Ng1 Ng8 twice White is offered it; with no claim the game goes on.

**FR-020 Claim: fifty moves** (Must, phase 1)
While 100 half-moves or more have passed with no capture and no move of a pawn, InkGambit shall offer the player to move the claim of a draw.
Acceptance: `7k/8/8/8/8/8/R7/K7 w - - 99 80`: after Rb2 Black is offered it; at 98 followed by Rb2 only the claim of FR-021 is there.

**FR-021 Claim with the move about to be made** (Must, phase 1)
When the player to move opens Draw, InkGambit shall offer as a claim a legal move that would bring a position for the third time or complete the
100 half-moves; of several it shows the first two.
Acceptance: after Nf3 Nf6 Ng1 Ng8 Nf3 Nf6 Ng1 Black finds "Ng8 brings this position for the third time" there; a tap ends the game as a draw with that
move written as claimed, not played.

**FR-022 Fifth time** (Must, phase 1)
When a position comes for the fifth time, InkGambit shall end the game as a draw.
Acceptance: Nf3 Nf6 Ng1 Ng8 four times ends it after 16 half-moves.

**FR-023 Seventy-five moves** (Must, phase 1)
When 150 half-moves have passed with no capture and no move of a pawn, InkGambit shall end the game as a draw.
Acceptance: `7k/8/6K1/8/8/8/R7/8 w - - 149 120` with Rb2 is a draw.

**FR-024 Mate comes first** (Must, phase 1)
If the half-move that would end the game by FR-022, FR-023 or FR-025 gives mate, then InkGambit shall end the game as won.
Acceptance: the position of FR-023 with Ra8# is 1-0.

**FR-025 Dead position** (Must, phase 1)
When an accepted move leaves a position in which InkGambit has proved that neither side can mate, InkGambit shall end the game as a draw.
Acceptance:

| Position | Verdict |
|---|---|
| `8/8/4k3/4b3/8/3KB3/8/8 w - - 0 1`, bishops on squares of one colour | Dead |
| `3k4/8/8/p2p2p1/P2P2P1/8/3K4/8 w - - 0 1`, a wall of six pawns | Dead; a count of pieces misses it |
| `k7/P1K5/8/8/8/8/8/8 b - - 0 1`, where the one legal move takes the last pawn | Dead before that move is made |
| `5b2/p7/Pp3k2/1Pp1pBp1/2P1P1P1/5K2/8/8 w - - 0 1` | Not dead: White can mate, Black cannot |
| `8/8/8/8/8/B7/8/kbK5 b - - 0 1`, bishops on squares of both colours | Not dead: Ba2 Bb2# |

**FR-026 Whether a side can still mate** (Must, phase 1)
InkGambit shall answer for a position and a side one of three things: it can (with moves that show it), it cannot, not decided.
Acceptance: "it can" always comes with a line that the rules accept and that ends in mate; the published list of RULES.md section 3 gives no
answer that contradicts it.

**FR-027 Not decided** (Must, phase 1; the failure path of FR-025 and FR-026)
If the search of FR-026 reaches its limit of positions without an answer, then InkGambit shall let the game go on.
Acceptance: with the limit set to 1 the wall of pawns is played on; the log has the position.

**FR-028 Ask for a longer look** (Should, phase 1)
When a player taps "Nobody can win" on the page Draw, InkGambit shall search as in FR-026 with a hundred times the limit and show what it
found. The button is not there while a claim is, since that ends the game sooner.
Acceptance: a dead position ends the game; "White can still mate" shows the first moves of the line; "it was not decided" leaves the game as it was.

**FR-029 Draw by agreement** (Must, phase 1)
When a player offers a draw after both sides have moved, InkGambit shall let the offer go with that player's next move and show it to the other
player until that player accepts it, refuses it or moves.
Acceptance: before Black's first move there is no such button; accepted, the game ends 1/2-1/2; the offer stands in the list of moves as (=).

**FR-030 Resigning** (Must, phase 1)
When a player taps Resign and then confirms it on a question that names them, InkGambit shall end the game as lost by that player.
Acceptance: "Player 1 resigns?" with No leaves all as it was.

**FR-031 Resigning to a side that cannot mate** (Must, phase 1; the exception to FR-030)
If a player resigns while InkGambit has proved that the other side cannot mate, then InkGambit shall end the game as a draw.
Acceptance: White resigns in `8/8/8/8/6n1/7k/Q7/7K w - - 0 1`: a draw, since no mate exists of a king with a queen by a lone knight.

**FR-032 After the end** (Must, phase 1)
While a game has a result, InkGambit shall accept no move, claim, offer or taking back in it.
Acceptance: a tap on a piece after mate changes nothing; the page offers another game; from 1.1.0 it offers Analyse as well.

### 3.3 The board and what a tap does

**FR-040 The board at its size** (Must, phase 1)
InkGambit shall draw the board and its surroundings at the places of section 2.6.
Acceptance: a test finds each square 190 px wide in both layouts and no two parts of the page over each other.

**FR-041 Which way round** (Must, phase 1)
InkGambit shall draw the board from White's side or from Black's, with h1 at the right hand of White and a8 at the right hand of Black.
Acceptance: turned either way, a tap in the middle of each of the 64 squares answers that square; h1 is light.

**FR-042 Choosing a piece** (Must, phase 1)
When the player to move taps a piece of their own, InkGambit shall mark it as chosen and mark each square it can move to.
Acceptance: a second piece of one's own is chosen in place of the first; a tap on the chosen piece lets it go; a piece with no legal move is
framed and the line of words says "No legal move".

**FR-043 The marks** (Must, phase 1)
InkGambit shall tell the marks apart by shape: the chosen piece by a frame, a free square by a disc, a capture by four corners, the last move by a
triangle in the corner of both squares, a king in check by a double frame.
Acceptance: each is told apart in the golden images turned to grey; the page tells the marks whenever a piece is chosen.

**FR-044 Moving** (Must, phase 1)
When the player taps a marked square, InkGambit shall play the move and draw the new position in one redraw.
Acceptance: with e2 chosen, a tap on e4 plays e4. In `r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1` with e1 chosen a tap on g1 castles; a tap on h1 chooses
the rook.

**FR-045 A tap that means nothing** (Should, phase 1; the failure path of FR-042 and FR-044)
If a tap on the board falls on neither a piece of the player to move nor a marked square, then InkGambit shall let the chosen piece go without a
move.
Acceptance: with nothing chosen, a tap on an empty square redraws nothing; a tap on the last pixel of a square answers that square and never
its neighbour.

**FR-046 A tap at the old picture** (Must, phase 1)
If a tap lands on the board within 600 ms after a new position, a turn of the board or a question was handed to the panel, then InkGambit shall
ignore the tap.
Acceptance: a tap 599 ms after a move changes nothing, one at 601 ms chooses a piece. After choosing a piece no tap is ignored, since the
position is the same; a player short of time may tap both squares at once. 600 ms is the 0.5 s of a full redraw with a margin of 100 ms (A-1).

**FR-047 The page of a promotion** (Must, phase 1)
When a move needs a promotion, InkGambit shall show the four pieces with their names and a button that leaves the pawn.
Acceptance: the clock of that player runs on until a piece is chosen; leaving puts the pawn where it stood, still chosen.

**FR-048 Asking before a move** (Should, phase 1)
Where "Ask before each move" is on, InkGambit shall show the move and play it only when Play is tapped.
Acceptance: it is off at first; on, e2 and e4 show "e4" with Play and Not this; Not this restores the position.

**FR-049 Whose way round** (Should, phase 1)
InkGambit shall let the players choose how the board lies: as it is, turned to the side to move after each move or face to face (FR-050). A button
turns it by hand.
Acceptance: with the second, the board after 1. e4 shows Black near; the change comes in the same redraw as the move. Against the computer the choice is which
side is near, the player's own at first.

**FR-050 Face to face** (Should, phase 1)
Where "Face to face" is chosen for two people, InkGambit shall draw the pieces of the far player, their name, their clock and what is asked of them
upside down.
Acceptance: the tablet lies flat between the two and nothing turns; a promotion or a question for the far player stands upside down for the
near one.

**FR-051 Dragging** (Could, phase 1)
When a finger goes down on a piece that can move and lifts on a square it can move to, InkGambit shall play that move.
Not built in 1.0.0: two taps do the same and the panel cannot show the piece on its way.
Acceptance: the piece moves only as the finger lifts.

**FR-052 Only what changed** (Should, phase 1)
When a move is played with the board lying as before, InkGambit shall hand the panel only the squares and strips that changed.
Acceptance: 1. e4 hands over e2, e4 and their marks, the clocks and the line of words; castling four squares.

**FR-053 Pieces taken** (Should, phase 1)
InkGambit shall show the pieces that each player has taken.
Acceptance: after 1. e4 d5 2. exd5 Qxd5 each shows one pawn; a taking back shows them as they were. Face to face leaves them out.

**FR-054 The moves in writing** (Should, phase 1)
InkGambit shall write moves in the PGN form of the algebraic notation: English letters, the file, else the rank, else both to tell like pieces
apart, x, =, O-O, + and #.
Acceptance: `4k3/8/8/8/8/2N5/8/4K1N1 w - - 0 1` has Nce2 and Nge2; `4k3/8/8/R7/8/8/8/R3K3 w - - 0 1` has R1a3 and R5a3;
`6k1/8/8/8/4Q2Q/8/8/K6Q w - - 0 1` has Qh4e1, Qee1 and Q1e1.

**FR-055 The list of moves** (Should, phase 1)
InkGambit shall show the moves of the game in pairs by number: beside the board in landscape, on a page of their own in portrait.
Acceptance: 60 moves take whole pages with arrows; in a game under way a tap on a move shows nothing but its place in the list.

### 3.4 A new game and its players

**FR-060 The page of a new game** (Must, phase 1)
InkGambit shall open the page of a new game with what was chosen last, at first two players, no clock, casual and White for the first player.
Acceptance: on a fresh install New game and then Start begins a game.

**FR-061 Colours** (Should, phase 1)
InkGambit shall let the players keep the colours as the names stand, change them over or draw lots.
Acceptance: over many lots with a seeded source each colour comes about half the time; the result of the lot is shown before White moves.

**FR-062 Another game** (Should, phase 1)
When the players tap Rematch after a result, InkGambit shall start another game with the same choices and the colours changed over.
Acceptance: Player 2 has White; New game has every other choice.

**FR-063 Against the computer** (Must, phase 1)
InkGambit shall let a player play against the computer at one of the levels of FR-095.
Acceptance: as Black the player sees the computer move first; White moves first always.

**FR-064 Casual or rated** (Must, phase 1)
InkGambit shall let two named players choose before the first move whether their game is rated, with what a rated game leaves out shown beside
it.
Acceptance: a guest or the computer at the board leaves the choice out; the page says "local rating, not an official one".

**FR-065 A rated game made casual** (Should, phase 1)
When the players ask for it, InkGambit shall make a rated game casual for good, after a question that says so. Nothing that a rated game leaves out
is there before.
Acceptance: a rated game offers no taking back, no pause and no notes until it is made casual; the ratings are the same after the game as before it.

**FR-066 The ratings** (Must, phase 1)
When a rated game ends with a result, InkGambit shall hand the shared rating that result once, in the pool of its time class.
Acceptance: 1200 beats 1200: 1216 and 1184. 1400 beats 1200: 1407.69 and 1192.31, shown as 1408 and 1192. A rating is worked out from the games
kept, never stored, so a result cannot count twice or be lost.

**FR-067 Results against the computer** (Should, phase 1)
InkGambit shall count the results against the computer by level, apart from every rating.
Acceptance: Player 1's page has a row for each level with games won, drawn and lost; the rating is untouched.

**FR-068 Computer against computer** (Could, phase 1)
InkGambit shall let the computer play both sides at two chosen levels, one half-move at each tap on Next.
Not built in 1.0.0.
Acceptance: such a game counts for nobody.

### 3.5 Clocks

**FR-070 Time allowed** (Must, phase 1)
InkGambit shall offer no clock, 90 minutes + 30 s, 25 + 10, 15 + 10, 10 + 5, 5 + 3, 3 + 2 and a time of one's own from 1 to 180 minutes with 0 to 60 s
a move.
Acceptance: the class is worked out as minutes + seconds a move (60 moves): 25 + 10 is 35, rapid; 5 + 3 is 8, blitz; 10 + 0 is blitz; 15 + 0
is rapid; 60 + 0 is classical; under 3 is bullet, a name of the app's own.

**FR-071 Time added each move** (Must, phase 1)
Where time is added each move, InkGambit shall add it to a player's clock before each of that player's moves, the first included.
Acceptance: 5 + 3 starts both at 5:03. White uses 10 s: 4:53 as Black's clock starts, 4:56 when White is to move again.

**FR-072 Delay** (Should, phase 1)
Where a delay is chosen instead, InkGambit shall start to count down a player's time only after the delay of that move has passed.
Acceptance: 5:00 with a delay of 3 s: a move after 2 s leaves 5:00, one after 10 s leaves 4:53.

**FR-073 When a clock runs** (Must, phase 1)
When a move is accepted, InkGambit shall stop that player's clock at the moment of the last tap and start the other's.
Acceptance: the redraw is charged to nobody but the next to move; White's clock starts as Start is tapped; a turn of the tablet, a chosen piece
and a refused tap leave the clock running.

**FR-074 What a clock shows** (Should, phase 1)
While a clock runs, InkGambit shall redraw it every 10 s above a minute and every second below it.
Acceptance: above a minute it shows minutes and seconds in steps of 10 s, rounded up; the time counted is exact to 10 ms whatever is shown.

**FR-075 The time is up** (Must, phase 1)
When a player's time reaches 0, InkGambit shall end the game as lost by that player.
Acceptance: a tap 1 ms before 0 that mates wins; `8/8/8/8/6n1/7k/8/5R1K w - - 0 1` with White's time up is lost by White, though Black has a lone
knight: Rg1 Nf2# is legal.

**FR-076 The time is up against a side that cannot mate** (Must, phase 1; the exception to FR-075)
If a player's time reaches 0 while InkGambit has proved that the other side cannot mate, then InkGambit shall end the game as a draw.
Acceptance:

| Position | Time up | Result |
|---|---|---|
| `8/8/8/8/6n1/7k/Q7/7K w - - 0 1` | White | Draw: a knight never mates a king with a queen |
| `8/8/8/8/8/B7/8/kbK5 b - - 0 1` | Black | White wins: Ba2 Bb2# |
| `k7/8/1K6/3N4/3N4/8/8/8 b - - 0 1` | Black | White wins: Kb8 Nc6+ Ka8 Nc7#, though two knights cannot force it |
| `5b2/p7/Pp3k2/1Pp1pBp1/2P1P1P1/5K2/8/8 w - - 0 1` | White | Draw: Black has a bishop and four pawns and can never mate |

**FR-077 The time is up and nothing is decided** (Should, phase 1; the failure path of FR-076)
If the search of FR-026 does not decide within its longer limit, then InkGambit shall record the game as lost on time with the words "Whether it could
still be won was not decided, so it counts for nobody".
Acceptance: `4k3/8/8/8/8/p7/P7/4K3 w - - 0 63` with White's time up is looked at longer before it ends. A game recorded so changes no rating; both players
may call it a draw, once.

**FR-078 A pause** (Should, phase 1)
When a player taps Pause in a casual game, InkGambit shall stop both clocks and cover the board.
Acceptance: Go on starts the clock that ran, with not a second added or lost. A rated game has no Pause.

**FR-079 The tablet slept** (Must, phase 1)
If the tablet slept while a clock ran or nobody touched it for five minutes, then InkGambit shall show the game paused with the clocks as last saved.
Acceptance: the time used on the move under way is given back to the player; the page says that the clocks stand as they were last saved.

**FR-080 Stopped in the middle** (Must, phase 1)
When a game with a clock is opened after the app was closed or killed, InkGambit shall show it paused with the clocks as last saved.
Acceptance: only the time used on the move under way is lost, always in the player's favour. A rated game offers "Go on as rated" and "Make it
casual".

**FR-081 Kept awake** (Must, phase 1)
While a clock runs, InkGambit shall hold the tablet awake with the shared hold.
Acceptance: a test counts one hold from Start to the result, none while paused and none in a game without a clock.

**FR-082 The panel is slow** (Should, phase 1)
Where less than 3 minutes a player are chosen, InkGambit shall write beside the choice that the screen takes about half a second to show a move.
Acceptance: 1 + 0 shows the words and can still be played.

### 3.6 Taking back and trying a move

**FR-085 Asking to take back** (Must, phase 1)
When a player of a casual game for two asks to take back, InkGambit shall show the other player, by name, the position that would come back and
which half-moves go: the last two. A tap chooses the last one alone.
Acceptance: after 1. e4 e5 2. Nf3 Nc6 the question names both moves and offers "Only 2... Nc6"; the board takes no move and both clocks stand until the
answer.

**FR-086 Refused** (Must, phase 1; the failure path of FR-085)
If the other player refuses, then InkGambit shall go on with the position and both clocks as they were when it was asked.
Acceptance: the same millisecond on both.

**FR-087 What comes back** (Must, phase 1)
When a taking back is accepted, InkGambit shall restore in one step the whole position, the count of each earlier position, both clocks and what is
derived from them.
Acceptance: a test takes back each of the 16 half-moves of FR-018's third row, a capture in passing, a castling and a promotion and compares all with
what was saved before; an app killed in between opens on one state or the other.

**FR-088 Taking back against the computer** (Must, phase 1)
When a player takes back in a game against the computer, InkGambit shall undo the computer's answer with the player's own move, without asking.
Acceptance: after 1. e4 e5 the first position is back; asked while the computer thinks, its search ends first and only the player's move goes.

**FR-089 Trying a move** (Must, phase 1)
When a player taps Try a move in a casual game against the computer, InkGambit shall open the shared branch at the position on the board, marked
"Trying: nothing here counts".
Acceptance: moves for both sides may be tried and undone back to the root; the clocks stand; the record, the counts of FR-018 and the result are
untouched.

**FR-090 The computer's answer in a branch** (Should, phase 1)
When the player taps "What would it play?" in a branch, InkGambit shall ask the engine for a move at that game's level and play it in the branch
alone.
Acceptance: the page is still marked as trying; the game has no move more.

**FR-091 Playing what was tried** (Must, phase 1)
When the player taps Play with the first move of a branch, InkGambit shall play the first move of the branch in the game and drop the rest.
Acceptance: a branch of e4 c5 Nf3 plays e4 alone; the computer then chooses afresh. Back without it leaves the game as it was, bit for bit.

**FR-092 Not in a rated game** (Must, phase 1)
While a game is rated, InkGambit shall offer no trying of a move, no candidate and no value.
Acceptance: a test finds none of them on any page that a rated game leads to.

### 3.7 The computer

**FR-095 The levels** (Must, phase 1)
InkGambit shall offer eight levels with these settings, said to be approximate and not a rating of people:

| Level | Name | How | Thinks for |
|---|---|---|---|
| 1 | First steps | Chosen by the app among eight candidates (FR-096) | 1 s |
| 2 | Learner | The same with less chance | 1 s |
| 3 | Casual | `UCI_Elo` 1320 | 1 s |
| 4 | Club | 1600 | 1 s |
| 5 | Strong club | 1900 | 1 s |
| 6 | Expert | 2200 | 2 s |
| 7 | Master | 2600 | 2 s |
| 8 | Full strength | No limit set | 3 s |

Acceptance: over 200 games with as many positions a search as the tablet looks at in the level's time, each level takes at least 55% of the points
from the one below it. Measured with 1,000 games a pair (Q-8).

**FR-096 Weaker than the engine can be told to be** (Should, phase 1)
Where level 1 or 2 is chosen, InkGambit shall choose by a seeded chance among the engine's candidates, the better ones more likely, with a rule written
down in the domain: one that is worse by d hundredths of a pawn counts (w / (w + d))² as often as the best, w being 1200 at level 1 and 400 at level 2.
Acceptance: the same seed gives the same game; level 1 loses at least 90 of 100 games to level 3, level 2 at least 70. Measured: level 1 lost 189 of 200, level 2 833 of 1,000 (Q-8). The
engine's own lowest is 1320, beyond a beginner.

**FR-097 How long it thinks with a clock** (Should, phase 1)
While the computer plays with a clock, InkGambit shall give each search at most a thirtieth of its time left plus half of the time added each move,
never more than its level allows.
Acceptance: with 30 s left and nothing added level 8 thinks for at most 1 s; the time counts on the computer's clock alone and the computer can lose on
time.

**FR-098 A search has an end** (Must, phase 1)
When InkGambit asks the engine, it shall name the time allowed, send `stop` 1 s after that time if no answer came and end the program 2 s after the
`stop`.
Acceptance: a stand-in engine that never answers is ended 4 s after a request of 1 s.

**FR-099 Cancelled** (Must, phase 1)
When what is on the board changes, the page is left, the game ends or the app closes, InkGambit shall send the engine `stop` and give it no new
request until the answer to the old one has come and been thrown away.
Acceptance: a stand-in engine that answers late: the late move is played nowhere; the page answers the player's tap within NFR-SPEED-001 all the
same.

**FR-100 An answer belongs to a position** (Must, phase 1)
InkGambit shall take an answer only while the game, the branch, the revision and the number of the request are those it was asked with.
Acceptance: a test answers after a taking back that led to the same position by another way: the answer is thrown away.

**FR-101 The rules have the last word** (Must, phase 1)
When the engine answers with a move, InkGambit shall play it only if FR-011 finds it legal.
Acceptance: a stand-in that answers e2e5, `(none)`, `0000` or nothing readable is treated as in FR-103.

**FR-102 Never asked about an impossible position** (Should, phase 1)
InkGambit shall ask the engine only about positions that its own rules have led to from the first position and that have a legal move, given as the
first position with the moves played since.
Acceptance: Stockfish 19 ends itself on a position it judges wrong; no job of the app names one.

**FR-103 The engine fails** (Should, phase 1; the failure path of FR-098 and FR-101)
If the engine ends, hangs or answers nonsense, then InkGambit shall start it once more and repeat the request.
Acceptance: a stand-in that dies once: the game goes on with no word but in the log.

**FR-104 It fails again** (Must, phase 1; the failure path of FR-103)
If the engine fails with no try of FR-103 left, then InkGambit shall keep the game, stop the clocks and offer "Try again", "Go on as two
people" and "Leave it for later".
Acceptance: each of the three does what it says; games for two people never need the engine and start without it.

**FR-105 No engine there** (Must, phase 1)
If the engine cannot be written out or cannot be started, then InkGambit shall leave the computer out of New game and say there why.
Acceptance: with the folder read-only the page says that the computer opponent could not be prepared and names the reason: no room, not allowed or
damaged. A build without the engine says that. Try again stands beside the words.

**FR-106 Making the engine ready** (Must, phase 1)
When the computer is first needed after an install or an update, InkGambit shall write the engine it carries to the folder of C-8, compare its SHA-256
and mark it as a program before its first start.
Acceptance: killed in the middle, the next need writes it anew; a copy with the right SHA-256 is not written again; an older one is removed. Meanwhile
the page says that the computer is thinking and its clock runs.

**FR-107 Room for it** (Should, phase 1; the failure path of FR-106)
If less than 200 MB are free on `/home`, then InkGambit shall not write the engine out.
Acceptance: FR-105 names the room needed and the room there is.

**FR-108 One at a time** (Should, phase 1)
InkGambit shall run at most one engine with at most one search, with 16 MB of hash and one thread in a game.
Acceptance: one program answers every question of a game; three threads are used in phase 2 alone (FR-147).

**FR-109 Not left behind** (Must, phase 1)
When InkGambit closes, is killed or has asked nothing for 60 s, InkGambit shall leave no engine running.
Acceptance: 5 s after a kill of the app no engine is left on the tablet (A-4); a test does it with a stand-in.

**FR-110 Awake while it thinks** (Must, phase 1)
While a search runs, InkGambit shall hold the tablet awake, from the request until the answer is drawn.
Acceptance: the count of holds is one during a search and none after it.

**FR-111 It thinks, says the page** (Should, phase 1)
When a player has moved, InkGambit shall show that move on the board before the computer's answer, with "The computer is
thinking" and a button Move now.
Acceptance: two redraws, never one with both moves.

**FR-112 Offers and claims to the computer** (Should, phase 1)
When a player offers the computer a draw, InkGambit shall answer for it by one rule: accepted if the last search gave it 0 or less.
Acceptance: at +0.50 for the computer it is refused, at 0.00 accepted. The computer claims a draw it is offered by FR-019 or FR-020 under the same rule; it
never resigns.

### 3.8 Sets and boards

**FR-115 Three sets** (Must, phase 1)
InkGambit shall offer three sets of twelve pieces: Staunton in dark and pale wood drawn as solid pieces, Plain as flat shapes and Colour in blue
for Black and yellow for White, each piece of the last two with a strong line or edge round it. That line is never thinner than 2.4 px, however small the board.
Acceptance: every piece lies within its 190 px square, has the same foot line and is told apart from the other eleven in grey at that size by the user on the
tablet.

**FR-116 Three boards** (Should, phase 1)
InkGambit shall offer three boards: walnut and maple, green and cream, cyan and white.
Acceptance: h1 is light on each; frames and ornament lie outside the squares.

**FR-117 Seen before chosen** (Should, phase 1)
InkGambit shall show each set on its board in the position after 1. e4 e5 2. Nf3 Nc6 3. Bb5 a6 before it is chosen. A set brings its own board; another
board can be chosen for it.
Acceptance: `r1bqkbnr/1ppp1ppp/p1n5/1B2p3/4P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 0 4`; the game goes on with the new look, nothing else changed.

**FR-118 Too much alike** (Should, phase 1)
Each set shall stand out from each board: along the edge of every piece by a contrast of at least 1.5 to 1 against either square.
Acceptance: a test measures all nine pairs on the pictures. The least are 2.5 for Staunton and for Plain on wood; Colour on the cyan board has 6.8. So every
pair is offered. Whether 1.5 is enough on the panel is A-3.

**FR-119 A damaged picture** (Should, phase 1)
If a picture of the Staunton set or of the wooden board cannot be read, then InkGambit shall draw the Colour set on the cyan board in its
place and log it.
Acceptance: a test with one picture cut short.

**FR-120 Figures and letters** (Should, phase 1)
InkGambit shall let the players turn the figures and letters round the board on or off.
Acceptance: on at first; off, the board stays where it is.

**FR-121 A carved set** (Should, phase 2)
InkGambit shall offer a fourth set, carved, with its own shape for each of the six pieces.
Acceptance: as FR-115.

**FR-122 Stone** (Could, phase 2)
InkGambit shall offer the Staunton set in marble and onyx with a board of marble.
Acceptance: as FR-115 and FR-118.

**FR-123 More sets** (Could, phase 3)
InkGambit shall offer an Art Deco set, a Gothic set and an inlaid board.
Acceptance: as FR-115 and FR-118.

### 3.9 Saved games

**FR-125 Saved at once** (Must, phase 1)
When an action is accepted, InkGambit shall save the game before the next tap is read.
Acceptance: a test ends the app after each kind of action (move, claim, offer, answer, taking back, pause, result) and opens it again.

**FR-126 The games** (Must, phase 1)
InkGambit shall list its games, unfinished ones first, then the latest, with players, result, casual or rated, clock and number of moves. They can be
narrowed by player, clock, result and kind.
Acceptance: many games take whole pages with arrows; a game of any kind opens with one tap.

**FR-127 A finished game, move by move** (Should, phase 1)
InkGambit shall show a finished game with first, back, on and last under the board, the clocks as they were and what ended it.
Acceptance: the arrows go grey at the ends; the end is given in words, such as "Draw: the same position for the fifth time".

**FR-128 A game given up** (Should, phase 1)
When a player ends an unfinished game without a result, InkGambit shall keep it as such after asking.
Acceptance: it counts for no rating and no statistic; the list says "No result".

**FR-129 Deleting a game** (Should, phase 1)
When a player deletes an unfinished game, InkGambit shall first ask, saying what goes. A finished game cannot be deleted, since the ratings are worked
out from it.
Acceptance: No leaves the file as it was; Yes takes the game and its notes.

**FR-130 A damaged file** (Should, phase 1)
If a saved game cannot be read, then InkGambit shall set it aside, keep it and list the others.
Acceptance: a file cut in half: the front page says "Some of what was kept could not be read. It is set aside, not lost." Its bytes stay under a name
that ends in `.unread`.

**FR-131 A file of a later version** (Should, phase 1)
If a saved game was written by a later version of the app in a form that this one does not know, then InkGambit shall treat it as FR-130 does.
Acceptance: a file with a higher number of its form is the same byte for byte after a start, under its new name.

### 3.10 Phase 2: analysis

**FR-140 Opening a board to analyse** (Must, phase 2)
When the reader taps Analyse on a finished game, a casual game or a position, InkGambit shall open a tree of moves of its own with all that was
played.
Acceptance: the game itself is unchanged after any use of the tree; a rated game under way offers no Analyse.

**FR-141 The tree** (Must, phase 2)
InkGambit shall let the reader play moves at any place of the tree, go along it, put a branch first and delete a branch after asking.
Acceptance: three branches inside one another are drawn indented, each reached by a tap.

**FR-142 Words, signs and arrows** (Should, phase 2)
InkGambit shall keep with a place of the tree notes by hand, one of the signs !, ?, !!, ??, !? and ?!, marked squares and arrows.
Acceptance: an arrow is a tap on its first square and one on its last; turned round, the board shows it on the same squares.

**FR-143 The candidates** (Must, phase 2)
When the reader taps Look, InkGambit shall show up to three candidates, each with its value, its depth and up to six moves expected after it.
Acceptance: three candidates for the first position; every move shown is legal; the moves expected end where one is not.

**FR-144 Always from White's side** (Must, phase 2)
InkGambit shall show every value from White's side and say so.
Acceptance: the engine's +0.30 with Black to move shows as -0.30.

**FR-145 Mate is not a value** (Must, phase 2)
When the engine finds a mate, InkGambit shall write "White mates in 3" in place of a value.
Acceptance: `score mate -3` with White to move is "Black mates in 3"; no sum or difference is made of a mate.

**FR-146 An estimate** (Should, phase 2)
InkGambit shall write with every value its depth and time, mark one that is only a bound with "at least" or "at most" and call it an estimate.
Acceptance: `cp 9 lowerbound` for White is "at least +0.09".

**FR-147 How much looking** (Should, phase 2)
InkGambit shall let the reader choose 5 s, 20 s or 60 s a look and one to three candidates, with three threads.
Acceptance: Stop ends a look and keeps what was found; the panel is redrawn at most every 5 s during it.

**FR-148 Moves compared** (Should, phase 2)
When the reader picks two to four moves, InkGambit shall look at each for the same time and show them side by side.
Acceptance: `searchmoves` with one move each and the same time; a mate and a value are never subtracted.

**FR-149 A bar beside the board** (Could, phase 2)
InkGambit shall draw the value as a bar with its figure, full at 10 pawns, with "mate" in its place where there is one.
Acceptance: +14.2 fills it and shows +14.2.

**FR-150 Reviewing a whole game** (Must, phase 2)
When the reader taps Review, InkGambit shall look at every position of the game for the same time each and show how far it has come and how long it
will take.
Acceptance: 80 half-moves at 3 s say 4 minutes before it starts; it runs only while its page is open and holds the tablet awake.

**FR-151 Stopped halfway** (Must, phase 2; the failure path of FR-150)
If a review is stopped or the engine fails, then InkGambit shall keep what was found, mark the rest as not looked at and go on from there when asked.
Acceptance: after a kill at half-move 30 it goes on at 31; no value is shown for 31 before.

**FR-152 The line of a game** (Must, phase 2)
InkGambit shall chart the value against the moves with a gap where none was found and a sign of its own for a mate.
Acceptance: a tap on the line shows that position; the values lie between -10 and +10 on the chart, their figures as found.

**FR-153 Names for moves that lost much** (Should, phase 2)
InkGambit shall name a move an inaccuracy, a mistake or a blunder where its value fell by 0.5, 1 or 3 pawns below the best candidate at the same time a
move, with the limits written on the page.
Acceptance: 0.49 has no name, 0.50 is an inaccuracy; a bound or a missing value gives none; the page says that another look may differ.

**FR-154 A figure for accuracy** (Could, phase 2)
InkGambit shall show for each side the mean loss in pawns with the number of moves counted and its formula.
Acceptance: moves next to a mate or without a value are left out and counted as left out.

**FR-155 Setting up a position** (Must, phase 2)
InkGambit shall let the reader put pieces on a board, clear it, set the side to move, the rights to castle, the square of a capture in passing and both
counts.
Acceptance: a tap on a piece at the edge and then on squares puts it there; the first position is one tap.

**FR-156 A position that cannot be played** (Must, phase 2; the failure path of FR-155)
If a position has not one king a side, has a pawn on the first or last rank, more than 16 pieces or 8 pawns a side, the side that has just moved in
check, a right to castle without king and rook in place or a capture in passing that could not have come about, then InkGambit shall say which and offer
neither play nor analysis.
Acceptance: one position for each of the seven; `8/8/8/3b4/8/6k1/5B2/6K1 w - - 0 1` is refused, since Black is in check with White to move. The setting up itself is
kept.

**FR-157 Not known** (Should, phase 2)
Where a game or an analysis begins from a set-up position, InkGambit shall say that earlier repetitions are not known and count from there.
Acceptance: the words stand on the page Draw of such a game.

**FR-158 Out as PGN** (Must, phase 2)
When the reader asks for a copy of a game, InkGambit shall write it as PGN into the app's folder for copies and name the file on the screen.
Acceptance: the seven tags in order, TimeControl "300+3", Termination, SetUp and FEN where needed, clocks as `[%clk 0:04:53]`, lines under 80 characters; read
back it is the same tree. The page says that taking back, refusals and notes by hand are not in it.

**FR-159 In as PGN** (Must, phase 2)
When the reader chooses a PGN file in that folder, InkGambit shall list its games and bring in those picked, each move checked by FR-011.
Acceptance: branches four deep and the signs $1 to $6 come through; they count for no rating.

**FR-160 A file that is wrong** (Must, phase 2; the failure path of FR-159)
If a game of the file breaks the rules or a limit, then InkGambit shall leave that game out and name its number, its move and what is wrong.
Acceptance: limits of 20 MB a file, 10,000 games, 1,000 half-moves a line and 50 branches deep; nothing already kept changes.

**FR-161 A position as FEN** (Should, phase 2)
InkGambit shall show the FEN of any position and take one by the shared keys.
Acceptance: the six positions of FR-011 come back as they went in; a wrong one is answered as in FR-156.

**FR-162 A copy of it all** (Should, phase 2)
When the reader asks for a copy of everything, InkGambit shall write games, players, ratings and trees into one folder and bring such a folder back after
asking.
Acceptance: brought back on an empty tablet, every page is the same; a copy that is not whole is refused with the place of its fault.

**FR-163 Figures about players** (Should, phase 2)
InkGambit shall show for a player games won, drawn and lost by colour, by time class, against each other player and the line of the rating.
Acceptance: each figure equals a count over the saved games; a choice of games on the list (player, result, time class, year) gives the same numbers.

### 3.11 Phase 3: study

**FR-180 Puzzles** (Must, phase 3)
InkGambit shall offer puzzles by theme, each a position with the moves that solve it.
Acceptance: at least 2,000 from the CC0 file of lichess.org, chosen by a command that writes its rule down; each solution is legal; the source is named.

**FR-181 Solving one** (Must, phase 3)
When the reader plays the right move, InkGambit shall play the answer and go on until the puzzle is solved.
Acceptance: where the last move mates, every other mate counts as right.

**FR-182 A wrong move** (Must, phase 3; the failure path of FR-181)
If the reader plays another move, then InkGambit shall put it back and offer Try again, Show the piece and Show the answer.
Acceptance: the puzzle counts as solved only without them.

**FR-183 Again, later** (Should, phase 3)
InkGambit shall bring back a puzzle that was not solved after 1, 3, 7 and 21 days.
Acceptance: a test over the days with a clock that is set; solved at 21, it does not come back.

**FR-184 Puzzles out of one's own games** (Should, phase 3)
When a review found one move better than every other by at least 2 pawns in a second look of four times the length, InkGambit shall offer that position
as a puzzle.
Acceptance: a position with two such moves is not offered.

**FR-185 The name of an opening** (Must, phase 3)
InkGambit shall name the opening of a game by the last of its positions that has a name, with its ECO code.
Acceptance: the same position by another order of moves has the same name; no figure of how often it is played is shown but from the reader's own games.

**FR-186 Practising an opening** (Should, phase 3)
When the reader practises a line kept in a study, InkGambit shall play the other side of it and show where the reader left it.
Acceptance: a line of ten moves with a wrong seventh stops at the seventh.

**FR-187 One's own openings** (Could, phase 3)
InkGambit shall show the reader's results by opening and colour with the number of games beside each.
Acceptance: the sums equal the list of games.

**FR-188 Endgames** (Must, phase 3)
InkGambit shall teach at least twelve endings on boards to be played: the mates with a queen, a rook, two bishops, kings facing each other, a pawn brought
home, a move one would rather not make.
Acceptance: each side of each lesson is played through the rules; the words name their source.

**FR-189 Overlays** (Should, phase 3)
InkGambit shall lay one of these over an analysed board at a time, each with a pattern and its key: squares attacked, pieces nobody guards, passed, lone and
doubled pawns, open files, material.
Acceptance: worked out by the domain alone; a pinned piece's attacks are drawn apart from its legal moves; none is offered in a game under way.

**FR-190 Pins, forks and skewers** (Could, phase 3)
Where legal moves prove one, InkGambit shall mark a pin, a fork or a skewer on an analysed board.
Acceptance: `4r1k1/8/8/8/8/8/4N3/4K3 w - - 0 1` marks the knight as pinned; whether it matters is not said.

**FR-191 Games of the past** (Should, phase 3)
InkGambit shall show at least 30 games of the past with players, place, year and source.
Acceptance: each is played through the rules; the words about it are sentences of a named source.

**FR-192 The story of chess** (Should, phase 3)
InkGambit shall tell where the game comes from, how its rules and its pieces changed and who played it, in sentences of named sources.
Acceptance: a test compares every sentence with its recorded source.

**FR-193 Studies** (Should, phase 3)
InkGambit shall let the reader gather trees, positions and games in named studies with chapters and find one by its name.
Acceptance: a game in two studies is held once; deleting a study leaves it.

**FR-194 Chess960** (Could, phase 3)
InkGambit shall offer the 960 first positions of Chess960 by lot or by number, with castling as the Guidelines give it.
Acceptance: all 960 are different, have bishops on both colours and the king between the rooks; castling is a tap on the king and then on its own rook.

### 3.12 Non-functional requirements

| ID | Requirement | Phase | Measured by |
|---|---|---|---|
| NFR-SPEED-001 | From a tap on the board to the frame handed to AppLoad takes at most 100 ms at the 95th of 100 taps, on every page at most 500 ms | 1 | A timing run on the tablet |
| NFR-SPEED-002 | The legal moves of a position are found within 5 ms; a game of 300 moves is replayed within 1 s | 1 | A benchmark on the tablet |
| NFR-SPEED-003 | FR-026 after a move takes at most 200 ms, the longer look at most 20 s; its limit is a number of positions, so the same position gives the same answer on every machine | 1 | A benchmark on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch, with the engine or without | 1 | Stopwatch on the tablet |
| NFR-CANCEL-001 | The engine answers a `stop` within 500 ms in 100 of 100 tries | 1 | A run on the tablet |
| NFR-MEMORY-001 | App and engine together use at most 600 MB | 1 | `VmHWM` of both after a game of 100 moves against level 8 |
| NFR-CLOCK-001 | A clock is wrong by at most 50 ms after 100 moves | 1 | A test with a clock in hand; a run against a second clock on the tablet |
| NFR-RULES-001 | The rules agree with the counts of FR-011, with FR-013 to FR-025 and with the whole published list of RULES.md section 3 | 1 | Domain tests |
| NFR-COLOUR-001 | All but the pictures of sets and boards keeps to C-13; text on a colour is black or white, whichever has the higher WCAG 2 contrast | 1 | Tests over the theme |
| NFR-COLOUR-002 | The screen is opened in AppLoad's content refresh mode | 1 | The shared `qtfb` test |
| NFR-LEGIBLE-001 | C-10 holds; a clock's figures are 50 px and a name 46 px on the page of a game, both smaller only where a long clock stands beside a name in a narrow plate and never under 34 px | 1 | The golden images; no word may be cut |
| NFR-TOUCH-001 | Every place that answers a tap is at least 90 × 90 px | 1 | A test over every page in both layouts |
| NFR-NET-001 | The app asks for nothing over a network and opens no connection | 1 | A test counting requests; none of its packages but the shared ones brings a client |
| NFR-AWAKE-001 | The tablet is held awake only for a clock, a search, a review and writing the engine out, for at most 30 s after each ends | 1 | A test counting holds |
| NFR-DATA-001 | Losing power during a save leaves a game as it was before or after it, never part of each | 1 | The shared atomic write's test |
| NFR-RATING-001 | The ratings worked out again from the ledger equal those shown, digit for digit | 1 | A test over 1,000 results |
| NFR-LOG-001 | Failures and the engine's words before one go to a log under `/home`, capped as the other apps' is | 1 | The shared runtime's test |
| NFR-PRIV-001 | Names, games and ratings leave the tablet only in a copy the reader asked for | 2 | Inspection of the files written |

Not claimed: that a level plays like a person of that rating; that a value is the truth about a position; that every dead position is found at once (FR-027);
that the sleep of the tablet can be prevented when its button is pressed.

### 3.13 External interfaces

- AppLoad's qtfb protocol and the marker's device through the shared module.
- The engine: one interface in the application with start, new game, search (position, moves, time, candidates, limits of strength), cancel and close. What is
  needed of an engine: UCI; an offline program for aarch64 Linux; an answer to `stop` within 500 ms; a move at any time asked; strength that can be set; up to
  eight candidates with values; at most 400 MB of memory; terms that allow passing it on. The adapter reads lines of at most 64 KiB, passes over
  words it does not know, starts the program by its path with no shell and keeps its error output from filling.
- PGN and FEN (phase 2), as RULES.md section 4 gives them.

### 3.14 Data requirements

- **Game:** a stable number, the form of its file, the kind of chess, the first position, players, level, time allowed, casual or rated and since when, how
  the board lies, the record, offers and answers, whether it is paused, result and what ended it.
- **Half-move:** squares, new piece, its writing, the position after it, both clocks before and after, when it was made.
- **Branch and tree:** apart from the game, with the place each starts from.
- **Value:** the engine with its version, its settings, time, depth, whether it is a bound, White's side.
- **Set and board:** which of them is in use; the pictures are built in, each with its maker, terms and SHA-256 in SOURCES.md.
- **State kept:** games, players, ratings, trees, choices, the page showing. They stay until the reader deletes them; no update removes them.
- The engine written out is no data of the reader: it lies among what can be made again.

## 4. Other requirements

### 4.1 Legal

| Source | Terms | Used |
|---|---|---|
| Stockfish 19 with its network | GPL-3.0; the network was trained on data under the ODbL | Built in, unchanged; licence shown in the app; the exact source published beside each release (C-14) |
| FIDE Laws of Chess | Copyright of FIDE | Rules followed and told in words of the app's own; nothing copied |
| D3-Chess | MIT | The idea of the search and its list of positions for tests; its notice kept if code is ported |
| lichess.org puzzles, chess-openings | CC0 1.0 | Phase 3 |
| Pieces and boards | Made for this app | Named in About; each with its maker, terms and SHA-256 in SOURCES.md |

InkGambit is not connected with FIDE, Stockfish or lichess.org. About says so of the two whose work it uses; NOTICE.md of all three.

### 4.2 Localisation

English only, in British spelling; the letters K, Q, R, B and N.

### 4.3 Risk

A personal game; FMEA is disproportionate. The main risk is a result that is wrong under the Laws: FR-011 to FR-032 and FR-075 to FR-077 answer it with
positions. The next is a move the player did not mean: FR-046, FR-048 and FR-088. The next is a program of 100 MB that others wrote: FR-098 to FR-109.

## Appendix A: Where the plan's own sections went

| Plan | Subject | Where |
|---|---|---|
| 1 | Vision, platform, visual identity | 1.1, C-1 to C-14, FR-115 |
| 2 | Home, new game, defaults | FR-001, FR-060 to FR-064; Settings is no page of its own: each choice stands where it is used. Reference is How to play in phase 1, Study in phase 3 |
| 3 | Rules, draws, dead positions, timeouts | FR-010 to FR-032, FR-075 to FR-077; a library was weighed (C-5); claims are never made by the app unasked, so no such option is needed |
| 4 | Playing at one tablet | FR-040 to FR-055, FR-085 to FR-087; dragging is a Could (FR-051) |
| 5 | Opponent, UCI, licence | FR-095 to FR-112, 3.13, C-8, C-14; expert settings Won't, the measured ones are fixed |
| 6 | Trying a move, taking back, history | FR-085 to FR-092, 3.14; values in a branch wait for phase 2, where FR-143 gives them; keeping a branch as a study is FR-193 |
| 7 | Clocks and a game's life | FR-070 to FR-082, FR-125 to FR-131; several periods Won't |
| 8 | Sets and boards | FR-115 to FR-123; other materials Won't until A-3 is settled; colours of one's own for squares are left out, since most mixes turn grey on the panel |
| 9 | Analysis | FR-140 to FR-149, FR-155 to FR-157; a store of old searches is left out: a look is seconds long; bookmarks in a tree are served by FR-142 |
| 10 | Review | FR-150 to FR-154, FR-184; parts of the game (opening, middle, end) are left out, since no source gives their bounds |
| 11 | Overlays | FR-189, FR-190; shelter of the king and command of the centre are left out as matters of opinion |
| 12 | Study | FR-180 to FR-194; tablebases Won't |
| 13 | Profiles and ratings | FR-064 to FR-067, FR-163, shared players and ratings; pictures of players Won't |
| 14 | Library and exchange | FR-126 to FR-131, FR-158 to FR-162 |
| 15 | Architecture | C-4 to C-7 |
| 16 | E-ink, access | 2.6, FR-043, FR-052, FR-118, the table of 3.12 |
| 17 | Milestones | Its 1 to 4 are phase 1 with try-a-move and the ledger of ratings, its 5 and 6 phase 2, its 7 phase 3; its 8 ends each phase |
| 18 | Tests | The acceptance lines and Appendix C |
| 19 | Links | RULES.md |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-6 | How long does the engine take to its first `uciok`, to write out and to answer `stop`? | The maintainer, on the tablet | Before the release |
| Q-7 | Do the limits of the look at who can still mate meet NFR-SPEED-003? | The maintainer, on the tablet | Before the release |
| Q-8 | Does each level beat the one below it as FR-095 and FR-096 ask? | Answered | Yes, by the table below; against people nothing was measured, so strength is told as approximate |
| Q-9 | Does the battery last a game of 90 minutes a player with the tablet held awake? | The maintainer, on the tablet | With A-6 |
| Q-10 | Is there a newer edition of the Laws? | The maintainer | Before each release |
| Q-11 | Which 30 games, whose words and with what terms? | The maintainer | Before phase 3 |

Q-8 was measured by `tests/strength` on a computer with the app's own code for the levels and its own referee, 1,000 games a pair. Each
search was ended after 9,000 positions for each second it is given; the tablet looks at 5,500 to 13,000 a second. With the first settings of
FR-096 (300 and 80) level 3 took only 11.0% of the points from level 2, so both were widened and the pairs of levels 1 to 3 played again:

| Level | Against | Won | Drawn | Lost | Of the points |
|---|---|---|---|---|---|
| 2 Learner | 1 First steps | 805 | 15 | 180 | 81.2% |
| 3 Casual | 2 Learner | 833 | 32 | 135 | 84.9% |
| 4 Club | 3 Casual | 856 | 25 | 119 | 86.8% |
| 5 Strong club | 4 Club | 689 | 60 | 251 | 71.9% |
| 6 Expert | 5 Strong club | 738 | 75 | 187 | 77.5% |
| 7 Master | 6 Expert | 813 | 84 | 103 | 85.5% |
| 8 Full strength | 7 Master | 1000 | 0 | 0 | 100.0% |

## Appendix C: Traceability

The packages are under `internal/` unless they begin with `tests` or `cmd`. Phases 2 and 3 have no tests yet.

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001, FR-126 | `application`: `TestTheFrontPageAndTheList` |
| FR-002, FR-004, FR-125 | `infrastructure/kept`: `TestSavedAfterEveryAction`; the shared `ui/gameloop` tests |
| FR-003 | `ui/look`: `TestWhoseTheEngineIs`; `tests/fit`: the pages `menu`; the shared `ui/gameloop` tests |
| FR-005, FR-012, FR-032, FR-045 | `application`: `TestWhatDoesNotHappen`, `TestAMoveTheRulesRefuse`; `domain/gambit`: `TestNothingElseIsAccepted`; `domain/sheet`: `TestAfterTheEnd` |
| FR-006, FR-055 | `application`: `TestAGamePlayedThrough`; `domain/sheet`: `TestTheListOfMoves`; the shared `ui/writing` tests |
| FR-007, FR-008 | `application`: `TestLessons` |
| FR-010, FR-011, FR-054 | `domain/gambit`: `TestTheFirstPosition`, `TestTheCountsOfMoves`, `TestTheSameAsOtherRules`, `TestTellingLikePiecesApart` |
| FR-013 to FR-017 | `domain/gambit`: `TestCastling`, `TestTakingInPassing`, `TestPromotion`, `TestMateAndStalemate` |
| FR-018 to FR-024 | `domain/sheet`: `TestTheSamePosition`, `TestTheThirdAndTheFifthTime`, `TestFiftyAndSeventyFiveMoves`, `TestAClaimWithAMove`; `application`: `TestClaimingADraw`, `TestMovesWithoutACapture` |
| FR-025 to FR-028 | `domain/winnable`: `TestWhoCanStillMate`, `TestTheWallsAreNeverWrong`, `TestTheLimit`; `domain/sheet`: `TestADeadPosition`; `application`: `TestNobodyCanWin`, `TestALongerLook` |
| FR-029 to FR-031 | `domain/sheet`: `TestAnOfferOfADraw`; `application`: `TestOfferingADraw`, `TestResigning` |
| FR-040, FR-041 | `tests/fit`: `TestEverySquareAnswers`, `TestEveryPageFits` |
| FR-042 to FR-044, FR-046 to FR-050 | `application`: `TestChoosingAndMoving`, `TestATapAtTheOldPicture`, `TestAPawnBecomesAPiece`, `TestAMoveShownBeforeItIsPlayed`, `TestHowTheBoardLies`; `tests/fit`: the pages `facing` |
| FR-052, FR-111 | `tests/run`: `TestAMoveIsAnswered` |
| FR-053 | `domain/sheet`: `TestPiecesTaken` |
| FR-060 to FR-065 | `application`: `TestThePageOfANewGame`, `TestWhiteByLot`, `TestTheComputerAnswers`, `TestClocks`; the shared `application/gamedesk` tests |
| FR-066, FR-067, FR-128 | `application`: `TestAPlayersPage`, `TestAGameWithoutAResult`; the shared `domain/rating` and `application/gamebook` tests |
| FR-070 to FR-072, FR-082 | `domain/control`: `TestTheClasses`, `TestTimeAddedBeforeAMove`, `TestADelay`, `TestATimeOfOnesOwn` |
| FR-073 to FR-081 | `application`: `TestClocks`, `TestTheTimeIsUp`, `TestTheTimeIsUpAndNothingIsDecided`; the shared `application/sitting` and `ui/gameloop` tests |
| FR-085 to FR-088 | `domain/sheet`: `TestTakingBack`; `application`: `TestTakingBack` |
| FR-089 to FR-092 | `application`: `TestTryingAMove`, `TestTheEndOfABranch`, `TestWhatDoesNotHappen` |
| FR-095 to FR-097, FR-112 | `domain/levels`: `TestTheLevels`, `TestTheChanceOfALevel`, `TestThinkingWithAClock`, `TestAnOfferToTheComputer`; `application`: `TestDrawsWithTheComputer` |
| FR-098, FR-099, FR-108, FR-109 | `infrastructure/uci`: `TestWhatItIsTold`, `TestASearchHasAnEnd`, `TestItDies`, `TestOneThatNeverGetsReady`, `TestNoneIsLeftBehind` |
| FR-100 to FR-104, FR-110 | `application`: `TestTheComputerAnswers`, `TestWhatTheEngineIsAsked`, `TestAMoveTheRulesRefuse`, `TestTheEngineFails`, `TestAJobThatMakesNoSense`; `tests/run`: `TestAnEngineThatFails`; `infrastructure/uci`: `TestStrangeWords` |
| FR-105 to FR-107 | `infrastructure/engine`: `TestWritingItOut`, `TestWhatIsNotTheProgram`, `TestNoRoom`, `TestBuiltIn`; `application`: `TestNoEngineThere` |
| FR-115 to FR-120 | `ui/look`: `TestEveryPieceFitsItsSquare`, `TestTheContrastOfEveryPair`, `TestADamagedPicture`; `application`: `TestSetsAndBoards`; by eye on the tablet |
| FR-127 | `application`: `TestAGamePlayedThrough`, `TestHowEndsAreTold` |
| FR-129 | the shared `application/gamedesk` tests |
| FR-130, FR-131 | `infrastructure/kept`: `TestADamagedFile`, `TestFilesOfEveryRelease` |
| NFR-SPEED-001 to 003 | `tests/speed`, run on the tablet |
| NFR-START-001, NFR-CANCEL-001, NFR-MEMORY-001 | By hand on the tablet |
| NFR-CLOCK-001 | `application`: `TestClocks`; the shared `domain/gameclock` tests |
| NFR-RULES-001, NFR-RATING-001 | `domain/gambit`, `domain/winnable` and the shared rating's tests |
| NFR-COLOUR-001 and 002, NFR-LEGIBLE-001, NFR-TOUCH-001 | `tests/fit`, `tests/structural`, the shared `ui/theme` and `qtfb` tests |
| NFR-NET-001 | `tests/structural`: `TestNoNetwork` |
| NFR-AWAKE-001, NFR-DATA-001, NFR-LOG-001, NFR-PRIV-001 | the shared `ui/gameloop`, `atomic` and `logging` tests; `infrastructure/kept`: `TestTheLogNamesNobody` |
| C-3, C-14 | `cmd/packengine`: `TestAnotherIsRefused`, `TestAFolderOfThisComputer` |

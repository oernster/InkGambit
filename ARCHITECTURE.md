# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md), the rules of the game with their sources in [RULES.md](RULES.md). The
approved screens are the golden images in `tests/fit/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | Colours live in a `ui/theme` package alone, the shared one or this app's; what is drawn round the board keeps to pure hues, black, white and greys. Pieces and boards keep their own | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The rules say what is legal and how a game ends; the engine program is never asked | `TestAMoveTheRulesRefuse` in `internal/application` |
| I-7 | The legal moves are those of the Laws | `TestTheCountsOfMoves` and `TestTheSameAsOtherRules` in `internal/domain/gambit` |
| I-8 | "This side cannot mate" is said only with a proof; "it can" only with the moves that do it | `TestTheWallsAreNeverWrong` and `TestWhoCanStillMate` in `internal/domain/winnable` |
| I-9 | An action is saved before it is shown; one that cannot be saved did not happen | `TestSavedAfterEveryAction` in `internal/infrastructure/kept`; the shared `application/sitting` tests |
| I-10 | An answer that belongs to a position no longer there is dropped | `TestTheComputerAnswers` in `internal/application`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| I-11 | Ratings and results are worked out from the games kept, never stored beside them | the shared `application/gamebook` tests |
| I-12 | Without an engine program New game offers no computer and says why | `TestNoEngineThere` in `internal/application` |
| I-13 | The engine program that runs is byte for byte the one its makers published | `TestWritingItOut` and `TestBuiltIn` in `internal/infrastructure/engine`; `TestAnotherIsRefused` in `cmd/packengine` |
| I-14 | No engine program outlives the app | `TestNoneIsLeftBehind` in `internal/infrastructure/uci`, with a stand-in |
| I-15 | Every page draws as its golden image; no word is cut; every place that answers a tap is large enough and lies on no other; each of the 64 squares answers either way round | `tests/fit` |
| I-16 | Every set stands out from every board | `TestTheContrastOfEveryPair` in `internal/ui/look` |
| I-17 | InkGambit opens no network connection | `TestNoNetwork` in `tests/structural`, over everything the binary is built from |
| I-18 | No site or program of others is named in the app's text but the engine it carries | `TestNoTradeName` in `tests/structural` |
| I-19 | The log names no player | `TestTheLogNamesNobody` in `internal/infrastructure/kept` |

## 2. Layers

```
internal/domain/
  gambit                    a position and its legal moves; positions and moves in writing
  sheet                     a game: its moves, offers and claims, how often a position came, how it ended
  winnable                  whether a side can still mate: the count of pieces, walls that nothing passes, a search
  levels                    the eight levels: what the engine is told, how long it thinks, which move the lowest two play
  control                   the clocks offered and their classes, over the shared clock
internal/application        what the app does: the Desk, which answers a tap and gives each page as a view; the
                            Thinker, which has a question answered beside it
  sample                    the desk over stores in memory with an engine that says what it is told, for the tests and
                            the pictures
internal/infrastructure/
  engine                    Stockfish's bytes, built in; written out and checked before it is started
  uci                       a program asked over the Universal Chess Interface
  kept                      where games, players, notes and state are kept
internal/ui/
  theme                     the colours of the green board and of the flat pieces
  look                      the three sets and the three boards at any size
  paint                     the board and the pages that are this game's own, in both layouts, on the shared pages
  shot                      one of each kind of page, for the golden images and the pictures
cmd/inkgambit               the composition root
cmd/packengine              packs Stockfish as its makers published it for `engine`
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the pages as pictures
tools/                      make the pictures of the Staunton set and the wooden board
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/fit                   every page in both layouts, held to its golden image; every square answers
tests/run                   the whole app on a fake screen
tests/strength              plays the levels against each other, by hand
tests/structural            the shared guards over this tree, with the names of others and the network
tests/speed                 the pages, the rules and the look at who can still win timed, run on the tablet
```

## 3. How it runs

### 3.1 The rules

`gambit.Position` holds the men on their squares, whose move it is, the rights to castle, the square behind a double step and both
counts. A legal move is one after which the mover's own king is not attacked. `sheet.Game` is a list of actions replayed from a first
position: a move, an offer beside it or a claim. All else follows from the list, so a game that is taken back or opened again is
replayed and comes out the same.

### 3.2 Whether a side can still mate

The Laws ask it in three places: a dead position, a resignation and time running out. `winnable` answers "can" with a line of moves, "cannot"
or "not decided". Three things prove "cannot": too few pieces of the right kind, a wall of pawns that nothing gets past or every
position that can still come having been looked at. Its limit is a number of positions, never a time, so the same position gives the same
answer everywhere. There are two limits: a short one after each move and one a hundred times as long when a player asks or time runs out.

It never runs on the loop that answers taps. After a move of a person's it is a `Job` of its own; before a move of the computer's it is part of
that job and ends after a quarter of the time the computer has.

### 3.3 A tap

One goroutine, the shared `ui/gameloop`, owns the desk and the screen. A frame records the places on it that answer as it is drawn, so
what is drawn and what answers cannot differ. `Desk.Do` takes the act, the shared `sitting` saves what came of it, then the page is drawn
from a fresh view. After a move only the parts of the page that changed are shown again. A tap that comes before the panel can have shown
the new position is dropped.

### 3.4 The computer's move

When there is something to find out the loop asks the desk for a `Job` and has the `Thinker` do it on a goroutine of its own. The answer
comes back through a channel with the job it belongs to. Leaving the game, taking back or closing halts the search; an answer that
is no longer wanted is dropped. The engine gets a second try after a fault. If that fails too, the page offers Try again, Go on as two people and
Leave it for later.

### 3.5 The engine program

The program is packed into the binary. `engine` writes it to the app's cache folder when the computer is first needed, looks at its
checksum once a run before it is started and writes it again if it differs; an older one is removed. `uci` starts it on the first question,
tells it to use one thread with 16 MB of memory for positions, gives it the whole game with each question and ends it with the app or after
a minute with nothing to do. A search that has not answered a second after its time is told to stop; two seconds later the program is
ended. It is closed by the end of its input, so it goes when the app is killed too.

### 3.6 Clocks

A clock is worked out from the time a turn began; nothing counts down. The loop looks at it every ten seconds, in the last minute every
second. The tablet is held awake only while a clock or a search runs. After five minutes without a touch the game pauses with the
clocks as last saved, as it does when the tablet slept.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/inkgambit/state.json` | the page showing, the choices for a new game, the set and the board |
| `~/.config/inkgambit/players.json` | the players with their names, handwriting included |
| `~/.config/inkgambit/games/` | a file for each game: who sat where, what was chosen, every action with the clocks after it, how it ended |
| `~/.config/inkgambit/notes/` | one file for the notes on each game |
| `~/.cache/inkgambit/` | the log; the engine program, once the computer has played |

Every file is written whole or not at all. One that cannot be read or that holds what the rules do not know is moved aside and
kept, its name ending in `.unread`; the front page says so.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/played`, `infrastructure/gamefiles` | a game as it is kept, whatever its rules; the files of games and players |
| `application/gamebook`, `domain/rating` | the players with their figures and ratings, worked out from the games |
| `application/sitting`, `domain/gameclock` | a game being played: clocks, taking back, pausing, every action saved first |
| `application/gamedesk` | what every board game's app does the same: its pages, players, names, lists, questions and what it remembers |
| `ui/gameroom`, `ui/gamepage`, `ui/spots` | every page that is the same in such an app; the head and foot of a page, buttons, signs, the menu; what is drawn is what answers |
| `ui/gameloop` | the run: turns, taps, the pen, the clock and the search beside them |
| `application/notebook`, `ui/writing`, `domain/ink`, `infrastructure/notebooks` | notes by hand; names written by hand |
| `ui/keys`, `domain/letters` | a name typed |
| `infrastructure/launch`, `statefile`, `atomic`, `awake`, `genicon`, `pngfile`, `pinned` | the start, the state kept, whole files, staying awake, the launcher icon, the pictures, what is packed and its checksum |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, About and the licence |
| `testkit`, `testkit/deskkit`, `archtest` | golden images, the fake screen with a whole app on it, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The engine | a program of its own, spoken to over a pipe | its C++ code linked in | the binary stays without C; a fault or a wait in it ends that program alone |
| Its bytes | the makers' own build, kept out of git, packed by `cmd/packengine` | our own build; the bytes in the repository | anyone can check it against what the makers published; a clone stays small and is built and tested without it |
| Where it is carried | inside the app's one program, written out once | a second file beside the app | InkFoundry installs one program for each app |
| The rules | written for this app | a library | a dead position has to be proved; the one maintained Go library found counts pieces |
| A game | a list of actions, replayed | a stored position | taking back restores the counts and the rights by itself |
| Claims | counted by the app and shown when they are right | a claim made blind | no wrong claim, so no penalty for one |
| A drawn seat | this app's own beside the shared one | the shared one alone | a long clock runs into the name in a plate as narrow as this page's |
| A picture that is missing | the Colour set stands in for the whole of it | the app stops | a game can go on without wood |
| The Staunton set | pictures made by a script | drawn as the app runs | shading wood takes the tablet too long |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.

# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no device, no disk and no clock |
| `internal/infrastructure` | none | it joins the shared stores and the engine program to the app; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images in `tests/fit`, the run by `tests/run` and by the shared `ui/gameloop` tests |

## What each suite proves

`internal/domain/gambit`: the published counts of sequences of moves for six positions; castling, taking in passing, promotion and mate as in
REQUIREMENTS.md; games by chance written down beforehand with python-chess, in which every position, the number of its legal moves and
how they are written are compared; positions in writing that make no sense refused.

`internal/domain/sheet`: the third and the fifth time, 50 and 75 moves, a claim with a move that is not played, offers, a dead position, taking
back with everything that was counted.

`internal/domain/winnable`: who can still mate in the positions of REQUIREMENTS.md; every line that is said to mate does; whatever is called
hopeless is searched as if it were not and never turns out to be wrong.

`internal/domain/levels` and `internal/domain/control`: what each level asks and picks, how long it thinks; the classes of the clocks,
time added, a delay.

`internal/application`: every page and every act on it through the desk, over stores in memory with a clock that a test moves and an engine
that says what it is told. Moving, claims, offers, resigning, clocks, taking back, trying, the figures, the lists, answers that come late, are
not legal or do not come.

`internal/infrastructure/uci`: the whole conversation with an engine program, held with a stand-in, which is the test's own binary: what it is
told, a program that says nothing, says nonsense, says too much, dies or never gets ready; none is left behind.

`internal/infrastructure/engine`: the program written out once, checked and written again when it differs; no room, no permission, a damaged
one. Where Stockfish is packed, the packed one is written out and is a program for the tablet.

`internal/infrastructure/kept`: the app ended after every kind of action and opened again; damaged files set aside; the files of every
release so far opened; a log that names nobody.

`internal/ui/look`: every piece within its square; the contrast of all nine pairs of set and board; a picture that is damaged; every picture in
SOURCES.md with its checksum; what About and the licence page say with and without the engine program.

`cmd/packengine`: any other archive or program refused, as is a program that holds a folder path of the computer it was built on.

`tests/run`: the whole app on a fake screen, a move with its two taps and the computer's answer, an engine that fails. Turns, the pen, the
clock's pace and a search that is halted are proved by the shared `ui/gameloop` tests, on a small game made up for them.

`tests/fit`: every kind of page in both layouts is held to its golden image, with no word cut and every place that answers large enough
for a finger and clear of the others. Each of the 64 squares answers, either way round.

`tests/structural` runs the shared guards over this tree and two of its own: no site or program of others named and no network. A planted
violation proves the first; the shared module proves its own.

## What the tests never do

They never reach the network or the tablet. They do not start Stockfish: the one that is packed runs on the tablet alone. So they do not
say how the levels compare with each other: that is measured by hand (below). Neither do they say how long the program takes to start on the tablet.
How well a level plays against people is measured nowhere.

How the colours, the wood and the text read on the panel is checked by hand on a real tablet.

## Long runs by hand

The first counts the sequences of moves one move deeper. The second holds the proofs that a side cannot mate to a search over far
more positions. Each took less than half a minute on a computer with 24 threads:

```powershell
go test ./internal/domain/gambit -long -timeout 30m
```

```powershell
go test ./internal/domain/winnable -long -timeout 30m
```

## The levels against each other

`tests/strength` plays each level against the one below it. It needs a Stockfish 19 for your own computer, which is neither in the repository nor in
the app. It is run by hand after a change to a level or to the engine:

```powershell
go run ./tests/strength -engine <Stockfish 19 for this computer> -games 1000
```

The app's own code asks the engine, picks the moves, claims the draws and referees. Every game starts with eight half-moves by chance after
which neither side is ahead by more than a pawn; each such opening is played twice, once with either colour. One thread and 16 MB, as on the tablet.

A computer looks at far more positions in a second than the tablet, which was measured at 5,500 to 13,000. So a search ends after a number of
positions instead: 9,000 for each second the level is given, by Stockfish's option `nodestime`. The two lowest levels had first been set
to widths of 300 and 80 (FR-096). Level 3 then won 100 games of 1,000 against level 2, drew 20 and lost 880. They were widened to 1200 and 400.
With the settings the app now has, in games won, drawn and lost by the higher level:

| Level | Against | Won | Drawn | Lost | Of the points |
|---|---|---|---|---|---|
| 2 Learner | 1 First steps | 805 | 15 | 180 | 81.2% |
| 3 Casual | 2 Learner | 833 | 32 | 135 | 84.9% |
| 4 Club | 3 Casual | 856 | 25 | 119 | 86.8% |
| 5 Strong club | 4 Club | 689 | 60 | 251 | 71.9% |
| 6 Expert | 5 Strong club | 738 | 75 | 187 | 77.5% |
| 7 Master | 6 Expert | 813 | 84 | 103 | 85.5% |
| 8 Full strength | 7 Master | 1000 | 0 | 0 | 100.0% |

Level 3 against level 1, over 200 games: 189 won, 2 drawn, 9 lost.

With `-nodes 5` and `-nodes 13`, about the slowest and the fastest the tablet was seen to be, over 200 games a pair:

| Level | Against | At 5,000 a second | At 13,000 a second |
|---|---|---|---|
| 2 | 1 | 168, 5, 27: 85.2% | 164, 3, 33: 82.8% |
| 3 | 2 | 162, 10, 28: 83.5% | 160, 4, 36: 81.0% |
| 4 | 3 | 177, 6, 17: 90.0% | 172, 5, 23: 87.2% |
| 5 | 4 | 132, 18, 50: 70.5% | 132, 13, 55: 69.2% |
| 6 | 5 | 148, 17, 35: 78.2% | 149, 19, 32: 79.2% |
| 7 | 6 | 165, 13, 22: 85.8% | 159, 17, 24: 83.8% |
| 8 | 7 | 199, 1, 0: 99.8% | 198, 1, 1: 99.2% |

Stockfish draws its weaker moves by the time of day, so another run comes out a little differently. Nothing here says how a level fares against people.

With `-clock` it measures how long a move takes instead, from asking to having it, on the computer it runs on: 25 positions a level. The longest was 1.16
seconds at the levels that are given 1 second, 2.01 at those given 2 and 3.03 at the one given 3. The settings allow a quarter more, in which the app looks
whether anyone can still win.

## Golden images

A deliberate change to a page is drawn again with `-update`, then each image
in `tests/fit/testdata` is looked at before it is kept.

```powershell
go test ./tests/fit/ -update
```

## Timing on the tablet

`tests/speed` times each page, the rules and the look at who can still win. It holds no checks: read the times against the
NFR-SPEED lines of REQUIREMENTS.md. Close every other app first. Now and then the tablet runs up to five times slower for two or three
seconds, whatever it is asked, so run it several times and tell a slow moment from a slow page.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestCastling ./internal/domain/gambit/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.

# InkGambit

Chess on your eInk reMarkable Paper Pro device

![A game in landscape: turned wooden pieces on a walnut and maple board; the white bishop is chosen and the squares it can go to are marked](docs/inkgambit-game-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkgambit-trying-portrait.png).*

Chess for two people at one tablet or for one against the computer. The board fills the short side of the screen and looks like
wood. A game waits for as long as you like: put the tablet down in the middle of one and go on another day.

> **Commercial licences available.** InkGambit is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; Stockfish (the computer's play) and the third-party
> libraries keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes a quiet game with no sound, no advert and no clock they did not ask for.

![The front page in landscape: a game to go on with beside New game, Games, Players, Sets and boards and How to play](docs/inkgambit-front-landscape.png)

## Who it is not for

- An unmodified tablet.
- Anyone who wants to play somebody on another tablet: both players sit at this one.
- Anyone who wants to be told which move was best, to solve puzzles or to load PGN files. This release does none of these.
- Anyone who wants to set up a position or play Chess960: every game starts from the usual position.
- Anyone who plays bullet. The panel is slow, so a move takes about half a second to be seen.

## What it does

- **Two people** at one tablet. The board can stay as it is, turn to whoever moves or lie flat between you with the far side's pieces, name and
  questions upside down.
- **The computer** at eight levels, from First steps to Full strength. Their strength is approximate.
- **Two taps a move:** tap a piece, see where it can go, tap a square. You can have each move shown before it is played.
- **Every rule kept:** castling, taking in passing and promotion are offered when they are allowed. A move that is not allowed cannot be made.
- **Draws:** Draw shows a claim when there is one: the third time, fifty moves or a move that would complete either. The fifth time, 75
  moves, stalemate and a position in which neither side can ever mate end the game by themselves.
- **Running out of time or resigning** loses the game, unless the other side could never mate: then it is a draw, as the Laws say.
- **Clocks:** six to choose from or a time of your own from 1 to 180 minutes with time added for each move or a delay. They start at none.
- **Taking back:** against the computer at once, between two people only when the other agrees.
- **Try a move:** against the computer, play on from the game in a branch of its own. The game itself stays as it is.
- **Casual or rated.** A rated game allows no help and no pause.
- **Players** with names written by hand or typed, their results, a local rating for each kind of clock.
- **Games** all kept, played through move by move. An unfinished one can be deleted; a finished one stays.
- **Three sets and three boards:** turned wood, plain shapes, blue and yellow; walnut and maple, green and cream, cyan and white. Every set goes
  with every board.
- **Notes by hand** on a casual or a finished game.
- **How to play** in twelve short pages, with every place where the app differs from the Laws.
- **Turns with the tablet** between a landscape and a portrait layout.

![Face to face in portrait: the black pieces and Player 2's name stand upside down for the person on the far side](docs/inkgambit-facing-portrait.png)

Every move is saved before it is shown. A clock is drawn again every ten seconds, in the last minute every second, so the figure on the
page may be up to 10 seconds old; the clock itself is not. When nobody has touched the tablet for five minutes a timed game pauses
and the time spent on that move is given back.

A rating is worked out on this tablet from its own games. It says nothing beyond them and is not an official one. Games against
the computer or with a guest change no rating.

It asks for no account, uses no AI service and never opens a network connection.

### The rules it plays

The FIDE Laws of Chess in force from 1 January 2023. The last page of How to play says where the app differs from them, such as a piece that may
be let go again. [RULES.md](RULES.md) names where each rule was read.

Whether a side can still mate is looked for by the app itself. It never says "cannot" without a proof. Some rare positions stay open: the game then
goes on. If time runs out in such a position, it counts for nobody unless both call it a draw.

### The computer

It is Stockfish 19, built into the app unchanged. It runs on the tablet itself and judges positions with a trained network that its makers put inside it. Levels 3 to 7 use Stockfish's own setting for weaker play. Levels 1 and 2 choose by chance
among its better moves. InkGambit's own rules check every move it makes.

It is given 1 second a move at levels 1 to 5, 2 seconds at levels 6 and 7 and 3 seconds at level 8, less when its clock is short. Before that the
app may look for up to a quarter of that time whether anyone can still win, so the longest a move is meant to take is 3.75 seconds,
at level 8. Measured on a computer, not on the tablet, the longest was 3.03 seconds. A search that goes on past its time is ended within 3 seconds more
and asked for once again.

Each level was played against the one below it, 1,000 games a pair, from openings by chance with the colours in turn:

| Level | Against | Won | Drawn | Lost | Of the points |
|---|---|---|---|---|---|
| 2 Learner | 1 First steps | 805 | 15 | 180 | 81.2% |
| 3 Casual | 2 Learner | 833 | 32 | 135 | 84.9% |
| 4 Club | 3 Casual | 856 | 25 | 119 | 86.8% |
| 5 Strong club | 4 Club | 689 | 60 | 251 | 71.9% |
| 6 Expert | 5 Strong club | 738 | 75 | 187 | 77.5% |
| 7 Master | 6 Expert | 813 | 84 | 103 | 85.5% |
| 8 Full strength | 7 Master | 1000 | 0 | 0 | 100.0% |

These games were played on a computer too. Each search was ended after 9,000 positions for each second it is given, because the tablet looks at 5,500 to
13,000 a second. How any level fares against people has not been measured. [TESTING.md](TESTING.md) says how to play the games again.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code of its own |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| The computer's play | [Stockfish 19](https://stockfishchess.org/), a program of its own that InkGambit starts |
| Pieces and boards | drawn for InkGambit; [SOURCES.md](SOURCES.md) lists every picture |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkGambit/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkGambit and press Install.
4. Open AppLoad on the tablet and start InkGambit.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkGambit.git
Set-Location InkGambit
.\build.ps1 -WithoutComputer
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkGambit.git
cd InkGambit
./build.sh --without-computer
./deploy.sh <tablet address>
```

Built so, it is for two people only. Stockfish is not in the repository;
[DEVELOPMENT.md](DEVELOPMENT.md#the-computer-player) says how to put it in with one command.

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [RULES.md](RULES.md): the rules of the game, each with its source
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkGambit takes about 89 MB, nearly all of it Stockfish. The first game against the computer writes Stockfish out beside it, another 101 MB;
it needs 200 MB free for that and says so if there is less. InkFoundry keeps the old copy until an update is in place, so an update needs
about twice the 89 MB for a moment.

Your games and notes are kept as well and grow slowly. So about 400 MB free is a sensible amount.

## Supporting the project

InkGambit is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkGambit" width="120"></a>

## Licence

© Oliver Ernster. InkGambit is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

Stockfish is © the Stockfish developers, under the GNU General Public License, version 3. Its source is attached to each release. The
`golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts keep their own terms. [NOTICE.md](NOTICE.md) says what each licence
covers. InkGambit is not connected with FIDE, with Stockfish or with lichess.org.

# Development

How to work on InkGambit from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkGambit.git
```

```powershell
Set-Location InkGambit
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## The computer player

Stockfish's bytes are not in the repository. A clone without them builds and passes its tests; the app then offers no computer to play
against. This packs it, which downloads 80 MB from the release page of its makers:

```powershell
go run ./cmd/packengine
```

With an archive that was downloaded before, no network is needed:

```powershell
go run ./cmd/packengine -from <folder of stockfish-linux-arm64-universal.tar.gz>
```

It refuses any other archive by its checksum, as it does a program that holds a folder path of the computer it was built on. It takes the
program out of the archive and packs it into `internal\infrastructure\engine\packed`, from where `go build` takes it. Nothing in the
program is changed; [NOTICE.md](NOTICE.md) has its checksum and its source.

## Building

```powershell
.\build.ps1
```

It refuses to build without Stockfish unless it is told to:

```powershell
.\build.ps1 -WithoutComputer
```

On macOS and Linux that is `./build.sh --without-computer`. Such a build is never released.

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkgambit`.
4. Builds `cmd/inkgambit` for `linux/arm64` with no C code into
   `build\inkgambit\inkgambit`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkGambit first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkgambit/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkgambit\inkgambit).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkgambit/inkgambit"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| The log | `/home/root/.cache/inkgambit/inkgambit.log` |
| The engine program, once the computer has played | `/home/root/.cache/inkgambit/` |
| The page showing, the look and the choices for a new game | `/home/root/.config/inkgambit/state.json` |
| The players | `/home/root/.config/inkgambit/players.json` |
| The games, a file each | `/home/root/.config/inkgambit/games/` |
| The notes, one file for each game written about | `/home/root/.config/inkgambit/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkgambit/inkgambit.log"
```

Its pages can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Changing the looks

The Staunton set, the wooden board and the outlines of the six shapes are made from numbers alone by a script, which needs Python with
numpy, Pillow and scipy:

```powershell
python tools\looks.py
```

It writes the files of `internal\ui\look\art`. Put their new checksums into [SOURCES.md](SOURCES.md); a test holds each
file to its line there. The two other sets and the two other boards are drawn by `internal/ui/look` as the app runs.

## Removing it

These delete the app, then everything it kept: games, players and notes included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkgambit"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkgambit /home/root/.cache/inkgambit"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkGambit, deploy again |
| "That could not be saved, so nothing was changed." | the file of the game could not be written | the log says why; the game stands as it was before the tap |
| "The clocks stand as they were last saved." | the app was closed or the tablet slept in a timed game | tap Go on |
| "The computer opponent has stopped. The game is saved." | the engine program failed twice | tap Try again; the log says why |
| "There is no computer to play against." | the engine program is not in this build or could not be written out | the page says which; it needs 200 MB free |
| The build says that Stockfish is not packed | `cmd/packengine` was never run in this clone | run it or build with `-WithoutComputer` |
| A file whose name ends in `.unread` | it was damaged and was moved aside | the rest goes on without it; the file is kept |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About and the log; the
build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build. Attach `sf_19.tar.gz` too, Stockfish's source, which its licence asks for. This checks
   that it is the right one: `go run ./cmd/packengine -source -from <folder of sf_19.tar.gz>`.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- "Cannot mate" is said only with a proof; what is not decided is told as such.
- No engine decides what is legal or how a game ends.
- Stockfish is packed as its makers published it, never changed; its source goes with every release.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.

# What each licence covers

InkGambit's own code, its pieces, its boards and its icon are © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). [SOURCES.md](SOURCES.md) lists every picture with its checksum.

## Stockfish

The computer's moves come from Stockfish 19, a program of its own that InkGambit carries inside it, writes out and starts. It is © 2004 to
2026 the Stockfish developers, whose names are in the file `AUTHORS` of its source. It is under the GNU General Public License, version 3,
the text of which is in [LICENSE](LICENSE).

It is unchanged. The program is the one its makers built and published for 64-bit ARM processors under Linux:

| | |
|---|---|
| Archive | <https://github.com/official-stockfish/Stockfish/releases/download/sf_19/stockfish-linux-arm64-universal.tar.gz> |
| SHA-256 of the archive | `fe26cfd1d9db4c8af3d21e24d9ff34cacb31c1f940085a7583da11796f2bac01` |
| The program in it | `stockfish-linux-arm64-universal`, 100,531,200 bytes |
| SHA-256 of the program | `bb6599ef38b7a4ae79200a601c40e81a854219a49dba78b1110e7eb4620609bf` |

**Its source goes with it.** `sf_19.tar.gz`, the source of that very version, is attached to every release of InkGambit:

| | |
|---|---|
| From | <https://github.com/official-stockfish/Stockfish/archive/refs/tags/sf_19.tar.gz> |
| Size | 291,206 bytes |
| SHA-256 | `519b653d0d1ffb96531d982ccbe5c6a19425e8388e0e3c2f70f34b424ab32d76` |

GitHub makes that file when it is asked for, so the same source may one day come with another checksum. The copy attached to the release
is the one that counts.

**The network inside it.** Stockfish judges positions with a network, `nn-1a298aa575a0.nnue`, which its makers put into the
program. They trained it on data of the Leela Chess Zero project, which is under the Open Database License (ODbL).

A copy of InkGambit built without Stockfish has none of this in it and says so under About.

## Facts of others

The rules are those of the FIDE Laws of Chess. [RULES.md](RULES.md) says where each was read; the words there and in the app are
InkGambit's own. The way the app finds out whether a side can still mate was written for it, after the idea of a paper that RULES.md names.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it, as well as what this page says of Stockfish.

InkGambit is not connected with FIDE, with Stockfish or with lichess.org.

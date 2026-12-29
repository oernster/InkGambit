# Decisions and trade-offs

The deliberate choices InkGambit rests on: what was chosen, over what and what it costs. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is and is not

**The plain game first, whole.** Every rule, draw and ending of standard chess is there before any analysis, puzzle or opening. A player who
wants to study has to wait.

**Two people sit at one tablet.** Playing somebody elsewhere would need a network, accounts and a server. The app stays private
and simple; a friend in another town cannot join.

**No sound and no moving piece.** The panel takes about half a second to change, so a piece in flight would be a smear. A move shows as
the board before and the board after, with the last move marked. Fast games suffer: bullet is possible and no pleasure.

## Playing

**Two taps, no dragging.** A piece cannot follow the finger on this panel. Those used to dragging have to unlearn it.

**A piece may be let go again.** The Laws make a touched piece move. A tap on glass is not a hand on a piece, so the app is
kinder than a tournament. It says so.

**A move that is not allowed cannot be made.** Nobody loses a game over a slip. Players who want to practise for a tournament are not
warned as an arbiter would.

**The app shows a claim when there is one.** The Laws leave it to the players to notice a third repetition. The app tells both, in a
rated game as well. Counting by heart is no longer part of the game.

**A tap in the first moment after a move is dropped.** The panel still shows the old position then. A very quick player may have to
tap twice.

**The board is as large as the short side allows, in either layout.** The pieces are easy to see and to hit. What stands beside or
below it has to be brief, so a long name beside a long clock is cut short.

**Between two people a move is taken back only by agreement.** The tablet cannot tell who tapped. It rests on the good faith of both.

**A rated game allows no help.** Taking back, trying a move and notes are gone from it. A player who wants them has to make the game casual,
which cannot be undone.

**A clock is shown at the panel's pace.** Drawing every second would wear on the eye and the battery. The figure on the page lags; the
time that counts does not.

**A timed game pauses when nobody is there.** Holding the tablet awake for an absent player would empty the battery. Someone who thinks
for more than five minutes without a touch finds the game paused and that time given back.

## Who can still win

**A proof, not a count of pieces.** The Laws ask whether any series of legal moves could still mate. Counting pieces answers it wrongly both
ways, so the app looks for a proof. That is far more work than a table of pieces.

**An open question stays open.** The search has a limit, so some rare positions are not settled. The app says so, plays on and
lets both players call it a draw. It never guesses a result.

**The limit counts positions, not seconds.** The same game ends the same way on every tablet. A slow moment of the tablet makes the
answer later, never different.

## The computer

**An engine of others, not one of our own.** Stockfish is free and strong; one written for this app would take long and play worse. The app
grows to many times the size of its fellows and needs room to write the engine out.

**The makers' own build, unchanged.** Anyone can hold it against what they published. The app cannot make it smaller or tune it for
this tablet.

**A program beside the app, not code inside it.** A fault in it cannot take the game along. The app has to start it, watch it and end it.

**The app's own rules have the last word.** Every move the engine names is checked. It is never asked what is legal or who has won.

**The app is under the same licence as the engine.** Both are GPL. That settles what may be passed on together. The engine's source has to go
with every release.

**The lowest levels play by chance.** The engine's own weakest setting is beyond a beginner. Below it the app draws among the engine's better
moves, the worse ones less often. How wide it draws was settled by games between the levels, since the first guess made level 2 stronger than level 3.
How that feels to a beginner is not known yet.

**Strength is told as approximate.** The levels were measured against each other, never against people, so no level is said to match a rating. Its games change no rating.

**It never resigns.** It plays on to the end, which a strong player may find long. A beginner gets to deliver the mate.

**A copy without the engine offers no computer at all.** Anyone can build the app from its source without the second program. They see two
people's chess and nothing that leads nowhere.

## Players and results

**Everything is worked out from the games kept.** A rating cannot disagree with the games behind it. A finished
game therefore stays: the app offers no way to delete one.

**The rating is local and says so.** It uses a well known formula on the games of one tablet. It cannot be compared with a rating
from anywhere else.

**Names are written by hand first.** The pen is why people own this tablet. A name in handwriting cannot be put in a sentence,
so such a player is called by their side there.

## Looks

**A set that looks like wood, beside two that are plain.** Wood pleases the eye. The panel shows deep shades less clearly than pure
ones, so there is a flat set and one of pure blue and yellow. Its colours are not those the sides are named after, so the page where a set
is chosen says which is which.

**An edge round every piece.** A dark piece on a dark square would drown on this panel. A pale rim round dark pieces and a dark one
round pale pieces keep them apart, at the cost of a little truth to nature.

**Every mark has a shape of its own.** A frame, a disc, corners and triangles are told apart without their colours. The board looks a little
busier while a piece is chosen.

**The wooden set is made beforehand.** The tablet would take too long to shade it. A new size of board needs new pictures.

## Left for later

**Analysis, a position of one's own, PGN files, puzzles, openings and Chess960 are not in it.** Each is written down in the requirements.

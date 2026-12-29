#!/usr/bin/env bash
# Runs the gate, then builds the AppLoad app folder for the tablet in
# build/inkgambit, on Linux and macOS: the linux/arm64 binary, its manifest and
# its icon. The shared module is fetched beside this repository when missing
# (common.sh); the steps are its build-app.sh, the one every reMarkablePro
# app runs.
#
#   --without-computer   builds without Stockfish, with nobody to play against
#                        but another person; such a build is never released
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)

packed=no
[ -f "$here/internal/infrastructure/engine/packed/stockfish.gz" ] && packed=yes
if [ "$packed" = no ] && [ "${1:-}" != --without-computer ]; then
    echo 'Stockfish is not packed, so this build would have no computer player. Nothing was built.'
    echo 'Pack it with cmd/packengine (DEVELOPMENT.md says how) or build without it: ./build.sh --without-computer'
    exit 1
fi
common=$("$here/common.sh")
"$common/build-app.sh" "$here" inkgambit
if [ "$packed" = yes ]; then
    echo 'Stockfish is built in: the app offers a computer player.'
else
    echo 'Built WITHOUT Stockfish: the app offers no computer player. Not for release.'
fi

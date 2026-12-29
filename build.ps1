# Runs the gate, then builds the AppLoad app folder for the tablet in
# build\inkgambit: the linux/arm64 binary, its manifest and its icon. The
# shared module is fetched beside this repository when missing
# (common.ps1); the steps are its build-app.ps1, the one every
# reMarkablePro app runs.
#
#   -WithoutComputer   builds without Stockfish, with nobody to play against
#                      but another person; such a build is never released
param([switch]$WithoutComputer)

$packed = Test-Path (Join-Path $PSScriptRoot 'internal/infrastructure/engine/packed/stockfish.gz')
if (-not $packed -and -not $WithoutComputer) {
    Write-Host 'Stockfish is not packed, so this build would have no computer player. Nothing was built.'
    Write-Host 'Pack it with cmd/packengine (DEVELOPMENT.md says how) or build without it: .\build.ps1 -WithoutComputer'
    exit 1
}
& (Join-Path (& (Join-Path $PSScriptRoot 'common.ps1')) 'build-app.ps1') -Root $PSScriptRoot -Name 'inkgambit'
if ($packed) { Write-Host 'Stockfish is built in: the app offers a computer player.' }
else { Write-Host 'Built WITHOUT Stockfish: the app offers no computer player. Not for release.' }

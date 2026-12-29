// Command inkgambit is the composition root: it builds every adapter, hands them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/screens"

	"inkgambit"
	"inkgambit/internal/application"
	"inkgambit/internal/infrastructure/engine"
	"inkgambit/internal/infrastructure/kept"
	"inkgambit/internal/infrastructure/uci"
	"inkgambit/internal/ui/look"
	"inkgambit/internal/ui/paint"
)

const appName = "inkgambit"

func main() {
	os.Exit(run())
}

func run() int {
	session, ok := launch.Start(appName, inkgambit.Version, image.Pt(screens.ShortSide, screens.LongSide))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	program := engine.BuiltIn()
	opponent := program.In(session.Cache)
	player := uci.New(opponent.Command, log)
	defer player.Close()

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgambit.Manifest, Logo: inkgambit.Logo, Subtitle: application.Motto, Version: inkgambit.Version,
		Licence: look.Licence(inkgambit.Licence, program.Here()), Address: inkgambit.LicenceAddress, Credits: look.Credits(program.Here()),
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	art, err := look.New(fonts)
	if err != nil {
		log.Printf("%v", err) // the look that needs no picture stands in
	}
	// A clock that goes on while the tablet sleeps, which the one Go measures by does not.
	now := func() time.Time { return time.Now().Round(0) }
	deps, keeper := kept.In(session.Config, now, rand.Uint64, log)
	desk := application.Open(deps, keeper, opponent.Why())

	thinker := application.NewThinker(player, now)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	gameloop.New(gameloop.Tablet{
		Screen: session.Screen, Log: log, After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
	}, paint.New(fonts, art, info.About).App(desk, thinker.Think)).Run(ctx)
	return 0
}

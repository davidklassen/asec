package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"

	"github.com/davidklassen/asec/internal/cli"
	"github.com/davidklassen/asec/internal/store"
)

func main() {
	// The terminal sends Ctrl-C to both asec and the command that asec run
	// starts. Notify stops Ctrl-C from ending asec, so that asec waits for
	// the command and returns its exit code.
	if len(os.Args) > 1 && os.Args[1] == "run" {
		signal.Notify(make(chan os.Signal, 1), os.Interrupt)
	}
	info, _ := debug.ReadBuildInfo()
	os.Exit(cli.Main(context.Background(), os.Args[1:], cli.Env{
		Dir:     ".",
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Environ: os.Environ(),
		Version: info.Main.Version,
		Read:    store.Read,
	}))
}

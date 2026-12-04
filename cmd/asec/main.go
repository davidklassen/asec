package main

import (
	"context"
	"os"
	"os/signal"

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
	os.Exit(cli.Main(context.Background(), os.Args[1:], cli.Env{
		Dir:     ".",
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Environ: os.Environ(),
		Read:    store.Read,
	}))
}

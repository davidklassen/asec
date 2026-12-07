package main

import (
	"os"
	"runtime/debug"
	"syscall"

	"github.com/davidklassen/asec/internal/cli"
	"github.com/davidklassen/asec/internal/store"
)

func main() {
	info, _ := debug.ReadBuildInfo()
	os.Exit(cli.Main(os.Args[1:], cli.Env{
		Out:     os.Stdout,
		Err:     os.Stderr,
		Environ: os.Environ(),
		Version: info.Main.Version,
		Exec:    syscall.Exec,
		Read:    store.Read,
	}))
}

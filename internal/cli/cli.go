// Package cli is the asec command line.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"runtime"
	"slices"
	"strings"

	"github.com/davidklassen/asec/internal/store"
)

const (
	exitOK      = 0
	exitFailed  = 1
	exitInvalid = 2
)

const usage = `usage:
  asec run -- <command> [<argument>...]
  asec get <name>
  asec version

Docker Compose runs asec compose for a provider service of type asec.
`

type Env struct {
	Dir      string
	In       io.Reader
	Out, Err io.Writer
	// Environ is the environment of asec, as os.Environ gives it.
	Environ []string
	Version string
	// Read returns the secrets of a store, by name.
	Read func(ctx context.Context, c store.Config) (map[string]string, error)
}

// Main runs the command in args and returns the exit code.
func Main(ctx context.Context, args []string, env Env) int {
	if len(args) == 0 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	switch args[0] {
	case "compose":
		return compose(ctx, env, args[1:])
	case "run":
		return run(ctx, env, args[1:])
	case "get":
		return get(ctx, env, args[1:])
	case "version":
		fmt.Fprintf(env.Out, "asec %s %s/%s\n", env.Version, runtime.GOOS, runtime.GOARCH)
		return exitOK
	case "help", "-h", "--help":
		fmt.Fprint(env.Out, usage)
		return exitOK
	}
	fmt.Fprintf(env.Err, "asec: unknown command %q\n%s", args[0], usage)
	return exitInvalid
}

func (env Env) secrets(ctx context.Context) (map[string]string, error) {
	c, err := store.Load(env.Dir)
	if err != nil {
		return nil, err
	}
	return env.Read(ctx, c)
}

// message is one line of the provider protocol of Docker Compose.
type message struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// compose handles the call of Docker Compose:
// asec compose --project-name=<name> up|down <service>. Compose also calls
// asec compose metadata.
func compose(ctx context.Context, env Env, args []string) int {
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, "-") })
	if len(args) == 0 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	out := json.NewEncoder(env.Out)
	switch args[0] {
	case "up":
		secrets, err := env.secrets(ctx)
		if err != nil {
			out.Encode(message{Type: "error", Message: "asec: " + err.Error()})
			return exitFailed
		}
		for _, name := range slices.Sorted(maps.Keys(secrets)) {
			out.Encode(message{Type: "rawsetenv", Message: name + "=" + secrets[name]})
		}
		return exitOK
	case "down":
		return exitOK
	case "metadata":
		out.Encode(map[string]string{"description": "Gives the secrets of the project to the services that depend on this service."})
		return exitOK
	}
	fmt.Fprintf(env.Err, "asec compose: unknown command %q\n", args[0])
	return exitInvalid
}

func run(ctx context.Context, env Env, args []string) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	secrets, err := env.secrets(ctx)
	if err != nil {
		fmt.Fprintf(env.Err, "asec run: %v\n", err)
		return exitFailed
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = env.In, env.Out, env.Err
	cmd.Env = slices.Clone(env.Environ)
	for name, value := range secrets {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	err = cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		// The code is -1 when a signal ended the command.
		return max(exit.ExitCode(), exitFailed)
	}
	if err != nil {
		fmt.Fprintf(env.Err, "asec run: %v\n", err)
		return exitFailed
	}
	return exitOK
}

func get(ctx context.Context, env Env, args []string) int {
	if len(args) != 1 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	secrets, err := env.secrets(ctx)
	if err != nil {
		fmt.Fprintf(env.Err, "asec get: %v\n", err)
		return exitFailed
	}
	value, ok := secrets[args[0]]
	if !ok {
		fmt.Fprintf(env.Err, "asec get: the store has no secret %s\n", args[0])
		return exitFailed
	}
	fmt.Fprintln(env.Out, value)
	return exitOK
}

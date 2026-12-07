// Package cli is the asec command line.
package cli

import (
	"encoding/json"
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
  asec help

Docker Compose runs asec compose for a provider service of type asec.
`

type Env struct {
	Out, Err io.Writer
	// Environ is the environment of asec, as os.Environ gives it.
	Environ []string
	Version string
	// Exec replaces asec with a command, as syscall.Exec does.
	Exec func(path string, args, environ []string) error
	// Read returns the secrets of a store, by name.
	Read func(c store.Config) (map[string]string, error)
}

// Main runs the command in args and returns the exit code.
func Main(args []string, env Env) int {
	if len(args) == 0 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	switch args[0] {
	case "compose":
		return compose(env, args[1:])
	case "run":
		return run(env, args[1:])
	case "get":
		return get(env, args[1:])
	case "version":
		if len(args) != 1 {
			fmt.Fprint(env.Err, usage)
			return exitInvalid
		}
		fmt.Fprintf(env.Out, "asec %s %s/%s\n", env.Version, runtime.GOOS, runtime.GOARCH)
		return exitOK
	case "help", "-h", "--help":
		fmt.Fprint(env.Out, usage)
		return exitOK
	}
	fmt.Fprintf(env.Err, "asec: unknown command %q\n%s", args[0], usage)
	return exitInvalid
}

func (env Env) secrets() (map[string]string, error) {
	c, err := store.Load()
	if err != nil {
		return nil, err
	}
	return env.Read(c)
}

// message is one line of the provider protocol of Docker Compose.
type message struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// compose handles the call of Docker Compose:
// asec compose --project-name=<name> up|down <service>.
func compose(env Env, args []string) int {
	args = slices.DeleteFunc(args, func(a string) bool { return strings.HasPrefix(a, "-") })
	if len(args) == 0 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	out := json.NewEncoder(env.Out)
	switch args[0] {
	case "up":
		secrets, err := env.secrets()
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
	}
	fmt.Fprintf(env.Err, "asec compose: unknown command %q\n", args[0])
	return exitInvalid
}

func run(env Env, args []string) int {
	if len(args) < 2 || args[0] != "--" {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	args = args[1:]
	secrets, err := env.secrets()
	if err != nil {
		fmt.Fprintf(env.Err, "asec run: %v\n", err)
		return exitFailed
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		fmt.Fprintf(env.Err, "asec run: %v\n", err)
		return exitFailed
	}
	// A secret replaces a variable of asec with the same name.
	environ := slices.DeleteFunc(slices.Clone(env.Environ), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		_, ok := secrets[name]
		return ok
	})
	for _, name := range slices.Sorted(maps.Keys(secrets)) {
		environ = append(environ, name+"="+secrets[name])
	}
	if err := env.Exec(path, args, environ); err != nil {
		fmt.Fprintf(env.Err, "asec run: %v\n", err)
		return exitFailed
	}
	return exitOK
}

func get(env Env, args []string) int {
	if len(args) != 1 {
		fmt.Fprint(env.Err, usage)
		return exitInvalid
	}
	secrets, err := env.secrets()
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

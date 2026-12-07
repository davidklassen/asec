package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"

	"github.com/davidklassen/asec/internal/store"
)

type result struct {
	code     int
	out, err string
}

// project makes a directory with asec.yaml the current directory.
func project(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(store.ConfigFile, []byte("store: sops\nfile: secrets.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func asec(t *testing.T, read func(store.Config) (map[string]string, error), args ...string) result {
	t.Helper()
	project(t)
	var out, errOut bytes.Buffer
	code := Main(args, Env{Out: &out, Err: &errOut, Version: "v0.1.0", Read: read})
	return result{code, out.String(), errOut.String()}
}

func secrets(store.Config) (map[string]string, error) {
	return map[string]string{"API_KEY": "k1", "CERT": "line one\nline two"}, nil
}

func loggedOut(store.Config) (map[string]string, error) {
	return nil, errors.New("the login is not valid")
}

func TestMainCommands(t *testing.T) {
	tests := []struct {
		name string
		read func(store.Config) (map[string]string, error)
		args []string
		want result
	}{
		{
			name: "compose up",
			read: secrets,
			args: []string{"compose", "--project-name=demo", "up", "asec"},
			want: result{out: `{"type":"rawsetenv","message":"API_KEY=k1"}` + "\n" +
				`{"type":"rawsetenv","message":"CERT=line one\nline two"}` + "\n"},
		},
		{
			name: "compose up without login",
			read: loggedOut,
			args: []string{"compose", "--project-name=demo", "up", "asec"},
			want: result{code: 1, out: `{"type":"error","message":"asec: the login is not valid"}` + "\n"},
		},
		{
			name: "compose down reads no store",
			read: loggedOut,
			args: []string{"compose", "--project-name=demo", "down", "asec"},
		},
		{
			name: "run without login",
			read: loggedOut,
			args: []string{"run", "--", "sh"},
			want: result{code: 1, err: "asec run: the login is not valid\n"},
		},
		{
			name: "run without command",
			read: secrets,
			args: []string{"run", "--"},
			want: result{code: 2, err: usage},
		},
		{
			name: "run without --",
			read: secrets,
			args: []string{"run", "sh"},
			want: result{code: 2, err: usage},
		},
		{
			name: "get",
			read: secrets,
			args: []string{"get", "API_KEY"},
			want: result{out: "k1\n"},
		},
		{
			name: "get unknown name",
			read: secrets,
			args: []string{"get", "OTHER"},
			want: result{code: 1, err: "asec get: the store has no secret OTHER\n"},
		},
		{
			name: "version",
			read: loggedOut,
			args: []string{"version"},
			want: result{out: "asec v0.1.0 " + runtime.GOOS + "/" + runtime.GOARCH + "\n"},
		},
		{
			name: "version with an argument",
			read: loggedOut,
			args: []string{"version", "now"},
			want: result{code: 2, err: usage},
		},
		{
			name: "help",
			read: loggedOut,
			args: []string{"help"},
			want: result{out: usage},
		},
		{
			name: "unknown command",
			read: secrets,
			args: []string{"list"},
			want: result{code: 2, err: "asec: unknown command \"list\"\n" + usage},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := asec(t, tt.read, tt.args...)
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	project(t)
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatal(err)
	}
	var path string
	var args, environ []string
	code := Main([]string{"run", "--", "sh", "-c", "true"}, Env{
		Environ: []string{"HOME=/home/dev", "API_KEY=from the host"},
		Read:    secrets,
		Exec: func(p string, a, e []string) error {
			path, args, environ = p, a, e
			return nil
		},
	})
	wantArgs := []string{"sh", "-c", "true"}
	wantEnviron := []string{"HOME=/home/dev", "API_KEY=k1", "CERT=line one\nline two"}
	if code != 0 || path != sh || !slices.Equal(args, wantArgs) || !slices.Equal(environ, wantEnviron) {
		t.Errorf("got code %d, path %s, args %q, environ %q, want code 0, path %s, args %q, environ %q",
			code, path, args, environ, sh, wantArgs, wantEnviron)
	}
}

func TestNoConfig(t *testing.T) {
	var errOut bytes.Buffer
	t.Chdir(t.TempDir())
	code := Main([]string{"get", "API_KEY"}, Env{Out: &bytes.Buffer{}, Err: &errOut, Read: secrets})
	want := "asec get: open asec.yaml: no such file or directory\n"
	if code != 1 || errOut.String() != want {
		t.Errorf("got code %d and %q, want code 1 and %q", code, errOut.String(), want)
	}
}

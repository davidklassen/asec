package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/davidklassen/asec/internal/store"
)

// TestMain makes the test binary a command for asec run: with ASEC_TEST_PRINT
// set, it prints the value of that variable and exits with code 3.
func TestMain(m *testing.M) {
	if name := os.Getenv("ASEC_TEST_PRINT"); name != "" {
		fmt.Println(os.Getenv(name))
		os.Exit(3)
	}
	os.Exit(m.Run())
}

type result struct {
	code     int
	out, err string
}

func asec(t *testing.T, read func(context.Context, store.Config) (map[string]string, error), args ...string) result {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, store.ConfigFile), []byte("store: sops\nfile: secrets.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := Main(context.Background(), args, Env{
		Dir:     dir,
		In:      strings.NewReader(""),
		Out:     &out,
		Err:     &errOut,
		Environ: []string{"ASEC_TEST_PRINT=API_KEY", "API_KEY=from the host"},
		Version: "v0.1.0",
		Read:    read,
	})
	return result{code, out.String(), errOut.String()}
}

func secrets(context.Context, store.Config) (map[string]string, error) {
	return map[string]string{"API_KEY": "k1", "CERT": "line one\nline two"}, nil
}

func loggedOut(context.Context, store.Config) (map[string]string, error) {
	return nil, errors.New("the login is not valid")
}

func TestMainCommands(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		read func(context.Context, store.Config) (map[string]string, error)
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
			name: "run",
			read: secrets,
			args: []string{"run", "--", self},
			want: result{code: 3, out: "k1\n"},
		},
		{
			name: "run without login",
			read: loggedOut,
			args: []string{"run", "--", self},
			want: result{code: 1, err: "asec run: the login is not valid\n"},
		},
		{
			name: "run without command",
			read: secrets,
			args: []string{"run", "--"},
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

func TestNoConfig(t *testing.T) {
	var errOut bytes.Buffer
	dir := t.TempDir()
	code := Main(context.Background(), []string{"get", "API_KEY"}, Env{Dir: dir, Out: &bytes.Buffer{}, Err: &errOut, Read: secrets})
	want := "asec get: open " + filepath.Join(dir, store.ConfigFile) + ": no such file or directory\n"
	if code != 1 || errOut.String() != want {
		t.Errorf("got code %d and %q, want code 1 and %q", code, errOut.String(), want)
	}
}

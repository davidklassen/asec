package release

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The fake curl serves the release URLs from $RELEASES.
const fakeCurl = `#!/bin/sh
out= url=
while [ $# -gt 0 ]; do
	case $1 in
	-o) out=$2; shift ;;
	-*) ;;
	*) url=$1 ;;
	esac
	shift
done
cp "$RELEASES/${url#https://github.com/davidklassen/asec/releases/}" "$out"
`

const fakeUname = `#!/bin/sh
case $1 in -s) echo "$UNAME_S" ;; -m) echo "$UNAME_M" ;; esac
`

var platforms = []string{"darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"}

// archive makes a release archive whose asec is a script that prints line.
func archive(t *testing.T, line string) []byte {
	t.Helper()
	script := "#!/bin/sh\necho '" + line + "'\n"
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "asec", Mode: 0o755, Size: int64(len(script))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(script)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestInstall(t *testing.T) {
	script, err := os.ReadFile("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	fakes := filepath.Join(dir, "fakes")
	write(t, filepath.Join(fakes, "curl"), fakeCurl)
	write(t, filepath.Join(fakes, "uname"), fakeUname)

	latest := filepath.Join(dir, "releases/latest/download")
	for _, p := range platforms {
		data := archive(t, "asec v0.1.0 "+strings.Replace(p, "-", "/", 1))
		write(t, filepath.Join(latest, "asec-"+p+".tar.gz"), string(data))
	}

	tests := []struct {
		name, os, arch string
		want           string // the line that the installed asec prints
		wantErr        string
	}{
		{name: "darwin arm64", os: "Darwin", arch: "arm64", want: "asec v0.1.0 darwin/arm64"},
		{name: "darwin amd64", os: "Darwin", arch: "x86_64", want: "asec v0.1.0 darwin/amd64"},
		{name: "linux amd64", os: "Linux", arch: "x86_64", want: "asec v0.1.0 linux/amd64"},
		{name: "linux arm64", os: "Linux", arch: "aarch64", want: "asec v0.1.0 linux/arm64"},
		{name: "unknown platform", os: "FreeBSD", arch: "amd64",
			wantErr: "install.sh: asec has no build for FreeBSD amd64; it runs on macOS and Linux, on amd64 and arm64\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			bin := filepath.Join(home, ".local/bin")
			cmd := exec.Command("sh")
			cmd.Stdin = bytes.NewReader(script)
			cmd.Env = []string{"PATH=" + fakes + ":" + os.Getenv("PATH"), "HOME=" + home,
				"RELEASES=" + filepath.Join(dir, "releases"), "UNAME_S=" + tt.os, "UNAME_M=" + tt.arch}
			out, err := cmd.CombinedOutput()
			if tt.wantErr != "" {
				if err == nil || string(out) != tt.wantErr {
					t.Fatalf("got error %v and output %q, want an error and %q", err, out, tt.wantErr)
				}
				if _, err := os.Stat(filepath.Join(bin, "asec")); !os.IsNotExist(err) {
					t.Errorf("asec is installed after an error: %v", err)
				}
				return
			}
			want := "installed " + filepath.Join(bin, "asec") + "\n" + tt.want + "\n" +
				bin + " is not in PATH; add it with:\nexport PATH=\"" + bin + ":$PATH\"\n"
			if err != nil || string(out) != want {
				t.Errorf("got error %v and output %q, want %q", err, out, want)
			}
		})
	}
}

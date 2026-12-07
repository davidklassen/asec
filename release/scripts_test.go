package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

const changelog = `# Changelog

## v0.2.0

### Breaking changes

- A break.

### Added

- A module.

## v0.1.0

### Added

- The first module.
`

func TestNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(path, []byte(changelog), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct{ tag, want, wantErr string }{
		{tag: "v0.2.0", want: "### Breaking changes\n\n- A break.\n\n### Added\n\n- A module.\n"},
		{tag: "v0.1.0", want: "### Added\n\n- The first module.\n"},
		{tag: "v0.3.0", wantErr: "notes.sh: " + path + " has no section ## v0.3.0\n"},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			out, err := exec.Command("sh", "notes.sh", tt.tag, path).CombinedOutput()
			check(t, out, err, tt.want, tt.wantErr)
		})
	}
}

func TestCask(t *testing.T) {
	want, err := os.ReadFile("testdata/asec.rb")
	if err != nil {
		t.Fatal(err)
	}
	sums := filepath.Join(t.TempDir(), "checksums.txt")
	tests := []struct{ name, sums, want, wantErr string }{
		{
			name: "release",
			sums: "1111111111111111111111111111111111111111111111111111111111111111  asec-darwin-amd64.tar.gz\n" +
				"2222222222222222222222222222222222222222222222222222222222222222  asec-darwin-arm64.tar.gz\n" +
				"3333333333333333333333333333333333333333333333333333333333333333  asec-linux-amd64.tar.gz\n" +
				"4444444444444444444444444444444444444444444444444444444444444444  asec-linux-arm64.tar.gz\n",
			want: string(want),
		},
		{
			name:    "missing archive",
			sums:    "1111111111111111111111111111111111111111111111111111111111111111  asec-darwin-amd64.tar.gz\n",
			wantErr: "cask.sh: " + sums + " has no line for asec-darwin-arm64.tar.gz\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(sums, []byte(tt.sums), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("sh", "cask.sh", "v0.1.0", sums).CombinedOutput()
			check(t, out, err, tt.want, tt.wantErr)
		})
	}
}

// check compares the output of a script with want, or with wantErr when the
// script must fail.
func check(t *testing.T, out []byte, err error, want, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || string(out) != wantErr {
			t.Fatalf("got error %v and output %q, want an error and %q", err, out, wantErr)
		}
		return
	}
	if err != nil || string(out) != want {
		t.Errorf("got error %v and output %q, want %q", err, out, want)
	}
}

func TestChangelog(t *testing.T) {
	data, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	headings := regexp.MustCompile(`(?m)^## (.*)$`).FindAllStringSubmatch(string(data), -1)
	if len(headings) == 0 {
		t.Fatal("CHANGELOG.md has no section")
	}
	for _, h := range headings {
		if !regexp.MustCompile(`^v\d+\.\d+\.\d+$`).MatchString(h[1]) {
			t.Errorf("got section %q, want ## vX.Y.Z", h[0])
			continue
		}
		if out, err := exec.Command("sh", "notes.sh", h[1], "../CHANGELOG.md").CombinedOutput(); err != nil {
			t.Errorf("notes.sh %s: %v\n%s", h[1], err, out)
		}
	}
}

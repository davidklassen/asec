package store

import (
	"encoding/json"
	"maps"
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name, config string
		want         Config
		err          string
	}{
		{
			name:   "aws",
			config: "store: aws-secrets-manager\nsecret: demo/dev\nregion: us-east-1\n",
			want:   Config{Store: "aws-secrets-manager", Secret: "demo/dev", Region: "us-east-1"},
		},
		{
			name:   "sops",
			config: "store: sops\nfile: secrets.dev.yaml\n",
			want:   Config{Store: "sops", File: "secrets.dev.yaml"},
		},
		{
			name:   "aws without region",
			config: "store: aws-secrets-manager\nsecret: demo/dev\n",
			err:    "asec.yaml: store aws-secrets-manager needs secret and region",
		},
		{
			name:   "sops without file",
			config: "store: sops\n",
			err:    "asec.yaml: store sops needs file",
		},
		{
			name:   "no store",
			config: "region: us-east-1\n",
			err:    "asec.yaml: store is missing",
		},
		{
			name:   "empty",
			config: "# no content\n",
			err:    "asec.yaml: store is missing",
		},
		{
			name:   "unknown store",
			config: "store: vault\n",
			err:    `asec.yaml: unknown store "vault"`,
		},
		{
			name:   "unknown field",
			config: "store: sops\nfile: a.yaml\nprofile: dev\n",
			err:    "asec.yaml: yaml: unmarshal errors:\n  line 3: field profile not found in type store.Config",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.WriteFile(ConfigFile, []byte(tt.config), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := Load()
			if tt.err != "" {
				if err == nil || err.Error() != tt.err {
					t.Fatalf("got error %v, want %s", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseAWS(t *testing.T) {
	tests := []struct {
		name, value string
		want        map[string]string
		err         string
	}{
		{name: "text", value: `{"A": "one", "B": "two\nlines"}`, want: map[string]string{"A": "one", "B": "two\nlines"}},
		{name: "number and bool", value: `{"PORT": 8080, "DEBUG": true}`, want: map[string]string{"PORT": "8080", "DEBUG": "true"}},
		{name: "list", value: `{"A": ["x"]}`, err: "A: the value is not text"},
		{name: "nested map", value: `{"A": {"B": "x"}}`, err: "A: the value is not text"},
		{name: "null", value: `{"A": null}`, err: "A: the value is not text"},
		{name: "not an object", value: `plain`, err: "the value is not a JSON object"},
		{name: "empty", value: `null`, err: "the value is not a JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := json.Marshal(map[string]string{"Name": "demo/dev", "SecretString": tt.value})
			if err != nil {
				t.Fatal(err)
			}
			got, err := parseAWS(out)
			check(t, got, err, tt.want, tt.err)
		})
	}
}

func TestParseAWSBinary(t *testing.T) {
	_, err := parseAWS([]byte(`{"Name": "demo/dev", "SecretBinary": "AAEC"}`))
	check(t, nil, err, nil, "the value is binary")
}

func TestParseSops(t *testing.T) {
	tests := []struct {
		name, data string
		want       map[string]string
		err        string
	}{
		{name: "text", data: "A: one\nB: |\n  two\n  lines\n", want: map[string]string{"A": "one", "B": "two\nlines\n"}},
		{name: "number and bool", data: "PORT: 8080\nDEBUG: true\n", want: map[string]string{"PORT": "8080", "DEBUG": "true"}},
		{name: "list", data: "A: [x]\n", err: "A: the value is not text"},
		{name: "nested map", data: "A:\n  B: x\n", err: "A: the value is not text"},
		{name: "null", data: "A:\n", err: "A: the value is not text"},
		{name: "not a map", data: "plain\n", err: "the file is not a YAML map"},
		{name: "empty", data: "", err: "the file is not a YAML map"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSops([]byte(tt.data))
			check(t, got, err, tt.want, tt.err)
		})
	}
}

func TestOutput(t *testing.T) {
	tests := []struct {
		name, script string
		want, err    string
	}{
		{name: "output", script: "echo out", want: "out\n"},
		{name: "error text", script: "echo 'not logged in' >&2; exit 3", err: "not logged in"},
		{name: "no error text", script: "exit 3", err: "exit status 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := output("sh", "-c", tt.script)
			if tt.err != "" {
				if err == nil || err.Error() != tt.err {
					t.Fatalf("got error %v, want %s", err, tt.err)
				}
				return
			}
			if err != nil || string(got) != tt.want {
				t.Errorf("got %q and error %v, want %q", got, err, tt.want)
			}
		})
	}
}

func check(t *testing.T, got map[string]string, err error, want map[string]string, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || err.Error() != wantErr {
			t.Fatalf("got error %v, want %s", err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

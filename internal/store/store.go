// Package store reads the secrets of a project from its store.
package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

const ConfigFile = "asec.yaml"

const (
	awsSecretsManager = "aws-secrets-manager"
	sops              = "sops"
)

type Config struct {
	Store string `yaml:"store"`
	// Secret and Region name the AWS secret.
	Secret string `yaml:"secret"`
	Region string `yaml:"region"`
	// File is the path of the sops file.
	File string `yaml:"file"`
}

// Load reads asec.yaml in dir.
func Load(dir string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, ConfigFile))
	if err != nil {
		return Config{}, err
	}
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	switch c.Store {
	case awsSecretsManager:
		if c.Secret == "" || c.Region == "" {
			return Config{}, fmt.Errorf("%s: store %s needs secret and region", ConfigFile, c.Store)
		}
	case sops:
		if c.File == "" {
			return Config{}, fmt.Errorf("%s: store %s needs file", ConfigFile, c.Store)
		}
		c.File = filepath.Join(dir, c.File)
	case "":
		return Config{}, fmt.Errorf("%s: store is missing", ConfigFile)
	default:
		return Config{}, fmt.Errorf("%s: unknown store %q", ConfigFile, c.Store)
	}
	return c, nil
}

// Read returns the secrets of the store of c, by name.
func Read(ctx context.Context, c Config) (map[string]string, error) {
	var (
		what    string
		secrets map[string]string
		err     error
	)
	switch c.Store {
	case awsSecretsManager:
		what = "AWS secret " + c.Secret
		secrets, err = readAWS(ctx, c)
	case sops:
		what = "sops file " + c.File
		secrets, err = readSops(ctx, c)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return secrets, nil
}

// output runs the command of a store and returns its standard output. The
// error holds what the command writes to standard error.
func output(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if _, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, errors.New(string(bytes.TrimSpace(stderr.Bytes())))
	}
	return out, err
}

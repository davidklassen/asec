// Package store reads the secrets of a project from its store.
package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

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

// Load reads asec.yaml in the current directory.
func Load() (Config, error) {
	data, err := os.ReadFile(ConfigFile)
	if err != nil {
		return Config{}, err
	}
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	// Decode returns io.EOF for a file with no content.
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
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
	case "":
		return Config{}, fmt.Errorf("%s: store is missing", ConfigFile)
	default:
		return Config{}, fmt.Errorf("%s: unknown store %q", ConfigFile, c.Store)
	}
	return c, nil
}

// Read returns the secrets of the store of c, by name.
func Read(c Config) (map[string]string, error) {
	switch c.Store {
	case awsSecretsManager:
		secrets, err := readAWS(c)
		if err != nil {
			return nil, fmt.Errorf("AWS secret %s: %w", c.Secret, err)
		}
		return secrets, nil
	case sops:
		secrets, err := readSops(c)
		if err != nil {
			return nil, fmt.Errorf("sops file %s: %w", c.File, err)
		}
		return secrets, nil
	}
	return nil, fmt.Errorf("unknown store %q", c.Store)
}

// output runs the command of a store and returns its standard output. The
// error holds what the command writes to standard error.
func output(name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		if text := bytes.TrimSpace(exit.Stderr); len(text) > 0 {
			return nil, errors.New(string(text))
		}
	}
	return out, err
}

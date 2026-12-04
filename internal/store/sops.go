package store

import (
	"context"
	"fmt"

	"go.yaml.in/yaml/v3"
)

func readSops(ctx context.Context, c Config) (map[string]string, error) {
	out, err := output(ctx, "sops", "decrypt", c.File)
	if err != nil {
		return nil, err
	}
	return parseSops(out)
}

func parseSops(data []byte) (map[string]string, error) {
	var raw map[string]yaml.Node
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("the file is not a YAML map: %w", err)
	}
	secrets := make(map[string]string, len(raw))
	for name, v := range raw {
		if v.Kind != yaml.ScalarNode || v.Tag == "!!null" {
			return nil, fmt.Errorf("%s: the value is not text", name)
		}
		secrets[name] = v.Value
	}
	return secrets, nil
}

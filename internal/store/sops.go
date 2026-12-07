package store

import (
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

func readSops(c Config) (map[string]string, error) {
	out, err := output("sops", "decrypt", c.File)
	if err != nil {
		return nil, err
	}
	return parseSops(out)
}

func parseSops(data []byte) (map[string]string, error) {
	var raw map[string]yaml.Node
	if err := yaml.Unmarshal(data, &raw); err != nil || raw == nil {
		return nil, errors.New("the file is not a YAML map")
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

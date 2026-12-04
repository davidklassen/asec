package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

func readAWS(ctx context.Context, c Config) (map[string]string, error) {
	out, err := output(ctx, "aws", "secretsmanager", "get-secret-value", "--secret-id", c.Secret, "--region", c.Region, "--output", "json")
	if err != nil {
		return nil, err
	}
	return parseAWS(out)
}

// parseAWS reads the output of aws secretsmanager get-secret-value.
func parseAWS(out []byte) (map[string]string, error) {
	var secret struct {
		SecretString *string
	}
	if err := json.Unmarshal(out, &secret); err != nil {
		return nil, err
	}
	if secret.SecretString == nil {
		return nil, errors.New("the value is binary")
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(*secret.SecretString), &raw); err != nil {
		return nil, errors.New("the value is not a JSON object")
	}
	secrets := make(map[string]string, len(raw))
	for name, v := range raw {
		switch v[0] {
		case '"':
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			secrets[name] = s
		case '{', '[', 'n':
			return nil, fmt.Errorf("%s: the value is not text", name)
		default:
			secrets[name] = string(v)
		}
	}
	return secrets, nil
}

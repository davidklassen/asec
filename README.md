# asec

asec (Agent SECurity) gives secrets to local development processes. No
plaintext secret stays in a file or in the shell environment of the
host, so a coding agent does not find one by accident.

## Install

With Homebrew, on macOS:

```sh
brew install davidklassen/tap/asec
```

With the install script, on macOS and Linux:

```sh
curl -fsSL https://github.com/davidklassen/asec/releases/latest/download/install.sh | sh
```

The script installs asec to `~/.local/bin`.

## Config

`asec.yaml` names the store of the project. asec reads it from the
current directory. A store holds a map: each key is the name of an
environment variable, and each value is text.

```yaml
store: aws-secrets-manager
secret: myapp/dev
region: us-east-1
```

The AWS secret holds the map as a JSON object.

```yaml
store: sops
file: secrets.dev.yaml
```

The sops file holds the map as YAML.

## Use

Run a command with the secrets in its environment:

```sh
asec run -- go test ./...
```

Print one secret:

```sh
asec get OPENAI_API_KEY
```

Give the secrets to Docker Compose services. Compose runs asec on
`docker compose up`.

```yaml
services:
  asec:
    provider:
      type: asec

  app:
    build: .
    depends_on: [asec]
```

A secret replaces a variable of the same name: one in the environment
of `asec run`, and one under `environment:` of a Compose service.

Print the version:

```sh
asec version
```

## Requirements

- The command of the store: `aws` for `aws-secrets-manager`, `sops` 3.9
  or later for `sops`.
- Docker Compose 5.2 or later, for the provider service.

## Development

```sh
make build
make tidy lint test
```

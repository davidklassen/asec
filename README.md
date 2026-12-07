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
current directory.

```yaml
store: aws-secrets-manager
secret: myapp/dev
region: us-east-1
```

The AWS secret holds a JSON object. Each key is the name of an
environment variable.

```yaml
store: sops
file: secrets.dev.yaml
```

The sops file is a YAML map. Each key is the name of an environment
variable.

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

## Requirements

- The command of the store: `aws` for `aws-secrets-manager`, `sops` for
  `sops`.
- Docker Compose 5.2 or later, for the provider service.

## Development

```sh
make build
make tidy lint test
```

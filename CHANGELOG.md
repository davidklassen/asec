# Changelog

## v0.1.0

### Added

- `asec run -- <command>` runs a command with the secrets of the
  project in its environment.
- `asec get <name>` prints one secret.
- `asec compose` is a Docker Compose provider. It gives the secrets to
  the services that depend on the provider service.
- `asec version` prints the version.
- The stores `aws-secrets-manager` and `sops`.

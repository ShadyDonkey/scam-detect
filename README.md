# Scam Detect for Discord

[![Release](https://img.shields.io/github/v/release/ShadyDonkey/scam-detect)](https://github.com/ShadyDonkey/scam-detect/releases)
[![License](https://img.shields.io/github/license/ShadyDonkey/scam-detect)](./LICENSE)
[![Website](https://img.shields.io/badge/website-scamdetect.dev-f0a83c)](https://scamdetect.dev)

**[scamdetect.dev](https://scamdetect.dev)** · [Documentation](https://scamdetect.dev/docs) · [Releases](https://github.com/ShadyDonkey/scam-detect/releases)

Self-hosted Discord bot for detecting and handling compromised accounts spamming image scams using photo fingerprinting techniques.

## About
Built on top of [PDQ](https://github.com/MatthewSH/pdq) your instance of scam-detect will watch for all images posted to your community. As it finds similar images will act based on your configured settings.

## Features
- **Single executable** - no need to worry about setting up services; just download, configure, run.
- **TOML configuration** - human-editable, hot-reloaded on change
- **All in Discord** - no separate dashboard, web server, etc. Everything can be managed via commands and context menu actions
- **Configurable actions** - log only, delete, timeout, ban. Whatever you want, you can set.
- **Audit log** - every action taken by the bot is logged in its database

## Getting started
TODO 

## License

AGPL-3.0-or-later. See [LICENSE](./LICENSE) for details.

This means: if you modify this code and run a public-facing version of it (including as a hosted service for others), you must make your modified source available under the same license unless prior arrangements are made. Private, unmodified, or personal use has no such obligation.

Attributions in the bot's source code and documentation must be preserved.

## Contributing
### Pre-Requisites
```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```
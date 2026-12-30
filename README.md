# Riochat

[![CI](https://github.com/abhiishek340/Riochat/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/abhiishek340/Riochat/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Riochat is a self-hosted AI chat platform for teams and individuals. It connects
to OpenAI, Anthropic, Google Gemini and OpenAI-compatible providers, and adds
accounts, knowledge bases, tool servers, billing and an admin console.

A single Go server provides the API, runs the background workers and serves the
web client. It runs on SQLite alone, or on PostgreSQL and Redis.

## Features

- **Chat:** streaming replies, branching, edit and regenerate, projects, labels,
  search, export and public share links.
- **Models:** several providers behind one routing layer, plus providers that
  users add for themselves.
- **Knowledge and tools:** file uploads, retrieval-augmented answers and MCP tool
  servers.
- **Accounts:** password, email code, two-factor and external identity providers,
  with roles and permission groups.
- **Administration:** users, models, billing, redemption codes, moderation, audit
  logs and usage statistics.
- **Interface:** configurable branding, in English and Simplified Chinese.

## Quick start

You need Docker with Compose. This runs Riochat with SQLite and an in-memory cache.

```sh
git clone https://github.com/abhiishek340/Riochat.git
cd Riochat
docker build -t riochat:local .
cp deploy/config.sqlite.example.yaml deploy/config.yaml
RIOCHAT_CHAT_IMAGE=riochat:local docker compose -f deploy/docker-compose.sqlite.yml up -d
```

On first start the server creates an `admin` account and logs its password once:

```sh
docker logs riochat-app 2>&1 | grep bootstrap_admin_created
```

Open <http://127.0.0.1:8080>, sign in, then add a provider and a model under
`/admin`.

The sample configuration contains demo secrets and is for local use only. See
[Production](#production) before exposing the server.

## Architecture

```
  Browser / desktop shell
            |
            |  static files, /api/v1 (JSON, NDJSON and SSE streams)
            v
  Riochat server (Go)  ------>  model providers, MCP servers
            |
            +-- PostgreSQL or SQLite
            +-- Redis or in-process cache
            +-- local disk or S3
```

| Path | Contents |
|---|---|
| [`backend/`](backend/) | Go server: platform layer and independent feature areas |
| [`web/`](web/) | Next.js client, exported as static files |
| [`desktop/`](desktop/) | Tauri 2 desktop shell; can bundle the server for local use |
| [`deploy/`](deploy/) | Compose profiles, configuration templates, Windows policies |
| [`docs/`](docs/) | Reference documentation |
| [`scripts/`](scripts/) | Build and versioning tools |

## Configuration

Settings are read from environment variables first, then the YAML file, then the
built-in defaults. Models, sign-up rules, billing and moderation are stored in the
database and edited in the admin console.

| Variable | Purpose |
|---|---|
| `APP_ENV` | Use `prod` for deployments; it rejects placeholder secrets |
| `JWT_SECRET` | Signs sessions; use 32 or more random characters |
| `DATA_ENCRYPTION_KEY` | Encrypts stored provider keys; use 32 or more random characters |
| `DATABASE_DRIVER` | `postgres` (with `POSTGRES_DSN`) or `sqlite` (with `SQLITE_PATH`) |
| `CACHE_DRIVER` | `redis` (with `REDIS_ADDR`), or `memory` for a single process |
| `STORAGE_BACKEND` | `local` or `s3` |

See the [configuration reference](docs/configuration.md) for every setting.

## Production

1. Set `APP_ENV=prod` and generate new values for both secrets with
   `openssl rand -hex 32`.
2. Use PostgreSQL and Redis, and replace the demo passwords.
3. Terminate HTTPS at a reverse proxy and list it in `TRUSTED_PROXIES`.
4. Set `PUBLIC_API_BASE_URL` and `PUBLIC_WEB_BASE_URL` to your https URLs, and
   limit `CORS_ALLOW_ORIGIN` to your own origin.
5. Set `SSRF_PROTECTION_ENABLED=true`.
6. Set `GEOIP_PROVIDER=none` unless you accept sending client IP addresses to the
   default external lookup service.
7. Back up the database and the file storage.

The [deployment guide](deploy/README.md) covers the Compose profiles, health
checks and key rotation.

## Development

You need Go 1.26 or newer with a C compiler, Node.js 20.9 or newer, and pnpm.

```sh
make setup
cp deploy/config.example.yaml deploy/config.yaml
make dev
```

To run without PostgreSQL and Redis, set `database.driver: sqlite` and
`cache.driver: memory` in `deploy/config.yaml`. The web client runs on
<http://localhost:3000> and proxies API calls to the server on port 8080.

| Command | Purpose |
|---|---|
| `make check` | Lint and type-check |
| `make test` | Run all tests |
| `make verify` | Check, test and build |
| `make help` | List every target |

## Known limitations

- Vector search runs inside the server process, so large knowledge bases are slow.
- PostgreSQL support has had less testing than SQLite. Validate it in your
  environment before relying on it.
- Rotating the encryption key does not re-encrypt existing data. Keep the old key
  in `DATA_ENCRYPTION_KEYS_PREVIOUS`.
- The desktop shell has no published release; build it from source.

## Documentation

- [Architecture](docs/architecture.md)
- [Configuration](docs/configuration.md)
- [HTTP API](docs/api.md)
- [Deployment](deploy/README.md)
- [Branding](docs/branding.md)
- [Desktop shell](desktop/README.md) and [Windows rollout](docs/windows-deployment.md)

## Contributing and security

Read the [contributing guide](.github/CONTRIBUTING.md) before opening a pull
request. Report vulnerabilities privately, as described in the
[security policy](.github/SECURITY.md).

## License

Riochat is available under the [MIT License](LICENSE).

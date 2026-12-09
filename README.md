# Speedtest Tracker+

[![Latest release](https://img.shields.io/github/v/release/bikemeardsley/Speedtest-Tracker-Plus?logo=github&color=181717)](https://github.com/bikemeardsley/Speedtest-Tracker-Plus/releases/latest)
[![Container image on GHCR](https://img.shields.io/badge/image-ghcr.io-181717?logo=docker&logoColor=white)](https://github.com/bikemeardsley/Speedtest-Tracker-Plus/pkgs/container/speedtest-tracker-plus)
[![CI tests](https://img.shields.io/github/actions/workflow/status/bikemeardsley/Speedtest-Tracker-Plus/test.yaml?branch=main&logo=github&label=CI%20tests)](https://github.com/bikemeardsley/Speedtest-Tracker-Plus/actions/workflows/test.yaml)
[![Built with Go](https://img.shields.io/badge/built_with-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Built with Nuxt](https://img.shields.io/badge/built_with-Nuxt-00DC82?logo=nuxt&logoColor=white)](https://nuxt.com)
[![Runs on Docker](https://img.shields.io/badge/runs_on-Docker-2496ED?logo=docker&logoColor=white)](https://www.docker.com)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Fork of henrywhitaker3/Speedtest-Tracker](https://img.shields.io/badge/fork_of-henrywhitaker3%2FSpeedtest--Tracker-181717?logo=github)](https://github.com/henrywhitaker3/Speedtest-Tracker)

A fork of [Henry Whitaker's Speedtest Tracker](https://github.com/henrywhitaker3/Speedtest-Tracker) that tests your connection with more than Ookla. Alongside Ookla's Speedtest CLI it runs [Cloudflare's speed test](https://speed.cloudflare.com), [LibreSpeed](https://librespeed.org) and [iperf3](https://github.com/esnet/iperf), each on its own schedule, and charts them side by side, so one provider's bad hour is not mistaken for a slow line.

Everything else is upstream's: the Go service, the Nuxt UI, the API, notifications, weather and authentication. This fork stays close to upstream and merges its releases.

> Ookla's EULA and privacy agreement must be accepted before the application will start.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/dashboard-light.png">
  <img alt="The Speedtest Tracker+ dashboard: latest result, averages by provider against the plan speed, and ping and bandwidth charts with a line per provider" src="docs/screenshots/dashboard-light.png">
</picture>

## What this fork adds

| Provider | Measures against | Needs |
| --- | --- | --- |
| Ookla | the nearest Speedtest.net server (upstream's only provider) | nothing |
| Cloudflare | the nearest Cloudflare data centre, via the speed.cloudflare.com endpoints | nothing |
| LibreSpeed | LibreSpeed's public servers, via the official [librespeed-cli](https://github.com/librespeed/speedtest-cli) | nothing |
| iperf3 | a machine of yours running `iperf3 -s` | an iperf3 server on your LAN or a VPS |

- Every result records its provider. Results from before the upgrade are labelled Ookla.
- Each provider has its own cron schedule, or runs on demand only. Tests run one at a time, so two never split the line between them.
- The Speedtest button runs one provider or all of them in turn.
- An averages table compares the providers over the chosen period: average download, upload and ping, the slowest download, and each as a percentage of what your internet plan promises. Set the plan on the Settings page; the bandwidth chart draws it as a dashed goal line.
- The charts show one provider or all of them, each in its own colour. The results table and the latest-result cards name the provider.
- The run, list and timeseries API endpoints take a `provider`; `all` runs every enabled provider.
- iperf3 against a LAN machine shows what this host's own network link can carry, which tells a slow host or cable apart from a slow internet line.

Settings are in the [configuration reference](docs/CONFIGURATION.md#other-speedtest-providers).

## Features

- Scheduled speed tests using a cron expression, plus on-demand runs from the UI or API.
- A static Nuxt web UI served by the Go application.
- SQLite and PostgresSQL database support
- Paginated results, latest-result, and time-series API endpoints.
- Generated OpenAPI schema and Swagger UI.
- Prometheus metrics, including a native histogram of Speedtest duration.
- OpenTelemetry tracing support.
- Optional OpenID Connect (OIDC) authentication.
- Optional current weather for speedtest results, with historical backfill and chart overlays.

## Quick start with Docker Compose

For a simple deployment, use SQLite with a persistent Docker volume. Create an empty directory and add this `compose.yaml` file:

```yaml
services:
  app:
    image: ghcr.io/bikemeardsley/speedtest-tracker-plus:latest
    # a fixed hostname keeps the runtime's peer address valid when the container is recreated
    hostname: speedtest-tracker
    restart: unless-stopped
    ports:
      - "8080:8080"
    env_file: .env
    environment:
      APP_URL: "https://speedtest.example.org"
      ACCEPT_EULA: "true"
      DB_DRIVER: sqlite
      DB_URL: /data/speedtest-tracker.db
      TEST_SCHEDULE: "0 * * * *"
      CLOUDFLARE_ENABLED: "true"
      CLOUDFLARE_SCHEDULE: "20 * * * *"
      LIBRESPEED_ENABLED: "true"
      LIBRESPEED_SCHEDULE: "40 * * * *"
      # iperf3 needs a server of yours running `iperf3 -s`
      # IPERF3_ENABLED: "true"
      # IPERF3_HOST: "192.168.1.20"
      # IPERF3_SCHEDULE: "50 */6 * * *"
    volumes:
      - speedtest-tracker:/data

volumes:
  speedtest-tracker:
```

Create a `.env` file beside it with a private runtime key:

```dotenv
RUNTIME_PSK=replace-with-the-output-of-openssl-rand-hex-32
```

For example:

```sh
openssl rand -hex 32
```

Then start the application:

```sh
docker compose up -d
```

Open <http://localhost:8080>. The SQLite database is stored in the `speedtest-tracker` Docker volume and survives container recreation.

To stop the stack without removing its data:

```sh
docker compose down
```

The repository's `docker-compose.yaml` starts PostgreSQL and Jaeger too; it is intended for local development.

## Configuration

Configuration is read from environment variables (and a local `.env` file when running the binary directly). See the full [configuration reference](docs/CONFIGURATION.md), including [weather setup and historical backfill](docs/CONFIGURATION.md#weather), result retention, scheduled tests, notifications, and observability.

For optional OpenID Connect authentication setup, see [Authentication](docs/AUTH.md).

To import results from a Speedtest Tracker v1 JSON backup, see [Restore a v1 backup](docs/RESTORE.md).

## Local development

The project uses [mise](https://mise.jdx.dev/) to provision the backend tooling. The frontend has its own `frontend/mise.toml` for Node.js and pnpm.

```sh
mise install

cd frontend
mise install
mise exec -- pnpm install --frozen-lockfile
cd ..

mise run build-ui
```

Create a local `.env` file:

```dotenv
ACCEPT_EULA=true
RUNTIME_PSK=replace-with-a-random-value
APP_UI_DIR=frontend/.output/public
DB_DRIVER=sqlite
DB_URL=speedtest-tracker.db
```

Start the application and its development dependencies:

```sh
mise run serve
```

For iterative frontend development, run the Nuxt development server separately:

```sh
cd frontend
mise run ui
```

The frontend API base URL defaults to `http://localhost:8080`. Generate its TypeScript client from the running service with:

```sh
cd frontend
mise run client
```

Run backend tests with:

```sh
mise run test
```

## Building the container image

The Dockerfile builds the Nuxt UI first, copies its static output to `/ui`, then builds the Go binary into a small non-root runtime image.

```sh
docker build -t speedtest-tracker:local .
```

The image expects a database and the configuration described above. Use the supplied Compose stack when you need a ready-to-run PostgreSQL deployment.

## Versions

Speedtest Tracker+ numbers its own releases, starting at v1.0.0 on top of upstream v2.10.1. The v1 and v2 below are upstream's application versions, not this fork's.

Upstream v2 is a new implementation. The v1 Laravel/React configuration, authentication, notification, and external-service integration instructions do not apply to v2. v1 JSON result backups can be imported using the [restore process](docs/RESTORE.md).

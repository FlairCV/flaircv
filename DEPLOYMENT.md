<!--
  Copyright 2026 FlairCV Contributors
  SPDX-License-Identifier: AGPL-3.0-or-later
-->

# FlairCV Deployment Guide (Docker Compose)

- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Image inventory](#image-inventory)
- [Building release images](#building-release-images)
- [Deploying](#deploying)
- [Environment variables](#environment-variables)
- [Post-deployment verification](#post-deployment-verification)
- [Upgrading](#upgrading)
- [Backup and restore](#backup-and-restore)

## Architecture

```
                 +-----------------+
                 |   web (nginx)   |  :3000
                 |   SPA + proxy   |
                 +-------+---------+
                         |
                         | /api, /webhooks, /healthz, /readyz
                         v
+-----------+     +-------------------+     +------------------+
| postgres  | <-- |   backend (Go)    | --> |   doctools (Go)  |
| :5432     | SQL |   :8080           | HTTP|   :9090          |
+-----------+     +-------------------+     +------------------+
                                            pdftotext, antiword,
                                            headless Chromium
```

Four services: `postgres`, `doctools`, `backend`, `web`. The backend runs
database migrations automatically on startup; there is no separate migration
step. User uploads and generated files live on a named volume mounted at
`/data/storage` in the backend container.

## Prerequisites

- Docker Engine 24+ with Docker Compose v2
- Docker Buildx plugin if you build multi-arch images
- About 4 GB of RAM for the full stack; doctools with Chromium is the heaviest
  service
- Git, if you build from source: the release script reads the current commit
  SHA

## Image inventory

| Image | Dockerfile | Description |
|-------|-----------|-------------|
| `backend-oss` | `Dockerfile` | Go API server (`EDITION=oss`) |
| `web-oss` | `apps/web/Dockerfile.oss` | Vite-built SPA served by nginx, reverse-proxies `/api` to the backend |
| `doctools-oss` | `tools/doctools/Dockerfile` | Document processing sidecar (pdftotext, antiword, Chromium) |
| `postgres:18-alpine` | official | PostgreSQL database |

## Building release images

### Release script

```bash
# Build the images (backend, web, doctools) and load them locally
./scripts/release-build.sh --version 1.0.0 --oss

# Build and push to a registry
./scripts/release-build.sh --version 1.0.0 --oss \
    --registry ghcr.io --repo flaircv/flaircv \
    --platform linux/amd64,linux/arm64 --push
```

Flags: `--version` (required), `--oss`, `--registry`, `--repo`, `--push`,
`--platform`, `-h/--help`. Unknown flags are an error. Several platforms can only
be built with `--push`.

`--registry` defaults to `ghcr.io` and `--repo` to `flaircv/flaircv`.
Each image gets a single tag of the form
`<registry>/<repo>/<app>-oss:<VERSION>`, for example
`ghcr.io/flaircv/flaircv/backend-oss:1.0.0`. No `MAJOR.MINOR` or `MAJOR` tags
are created. The release workflow also points `latest` at every release that is
not a pre-release; the script itself does not.

### Make target

```bash
make release-oss VERSION=1.0.0
```

### GitHub Releases

Publishing a GitHub Release whose tag starts with `v` runs
`.github/workflows/release.yml`, which builds the three images and pushes
them for amd64 and arm64 to `ghcr.io/<owner>/<repo>`. The tag must match the
version `docker-compose.oss.yml` defaults to.

## Deploying

### 1. Create the environment file

Create `.env` in the project root. The compose file provides local-testing
defaults for everything, so only the secrets are strictly required:

```env
# --- Required secrets (change these) ---
FLAIRCV_JWT_SECRET=your-random-secret-at-least-32-characters-long
FLAIRCV_ENCRYPTION_MASTER_KEY=exactly-32-characters-for-aes256
POSTGRES_PASSWORD=a-strong-db-password

# --- Initial admin account ---
FLAIRCV_INITIAL_ADMIN_EMAIL=admin@yourcompany.com
FLAIRCV_INITIAL_ADMIN_PASSWORD=a-strong-password-here

# --- URLs (adjust to your domain) ---
FLAIRCV_FRONTEND_URL=https://cv.yourcompany.com
FLAIRCV_CORS_ALLOWED_ORIGIN=https://cv.yourcompany.com

# --- AI providers (optional; users can also set their own key in the app) ---
FLAIRCV_ANTHROPIC_API_KEY=
FLAIRCV_OPENAI_API_KEY=

# --- Port (optional, default 3000) ---
FLAIRCV_PORT=3000
```

### 2. Build and start

```bash
docker compose -f docker-compose.oss.yml up -d
```

This pulls the release images the compose file names, for amd64 or arm64. Set
`FLAIRCV_VERSION` in `.env` to run another release, or add `--build` to build
from your checkout.

Startup order: Postgres becomes healthy, doctools becomes healthy, the backend
starts and runs migrations, then nginx starts.

### 3. Verify

```bash
docker compose -f docker-compose.oss.yml ps
curl -sf http://localhost:3000/healthz && echo OK
```

Then open <http://localhost:3000> and log in with the admin credentials.

### 4. Stop

```bash
docker compose -f docker-compose.oss.yml down       # preserves volumes
docker compose -f docker-compose.oss.yml down -v    # deletes all data
```

### TLS

The `web` container serves plain HTTP on port 3000. Put a reverse proxy with
TLS termination (Caddy, Traefik, nginx) in front of it and set
`FLAIRCV_FRONTEND_URL` and `FLAIRCV_CORS_ALLOWED_ORIGIN` to the public
`https://` origin.

## Environment variables

Variables read by `docker-compose.oss.yml`. The backend itself reads every
`FLAIRCV_*` variable from its environment; the compose file sets the
service-to-service ones (`FLAIRCV_DATABASE_URL`, `FLAIRCV_TOOLS_URL`,
`FLAIRCV_STORAGE_BASE_PATH`) for you.

### Required for production

| Variable | Description |
|----------|-------------|
| `FLAIRCV_JWT_SECRET` | JWT signing secret. Long and random. |
| `FLAIRCV_ENCRYPTION_MASTER_KEY` | AES-256 key for encrypting personal data and stored API keys. Exactly 32 characters. Changing it after data exists makes that data unreadable. |
| `POSTGRES_PASSWORD` | Database password shared by the `postgres` and `backend` services. |
| `FLAIRCV_INITIAL_ADMIN_EMAIL` | Email of the admin account created on first boot. |
| `FLAIRCV_INITIAL_ADMIN_PASSWORD` | Password of that account. |

### URLs and CORS

| Variable | Default | Description |
|----------|---------|-------------|
| `FLAIRCV_FRONTEND_URL` | `http://localhost:3000` | Public URL of the web app. |
| `FLAIRCV_CORS_ALLOWED_ORIGIN` | `http://localhost:3000` | Allowed CORS origin for the API. |
| `FLAIRCV_PORT` | `3000` | Host port published by the `web` service. |

### AI providers

| Variable | Description |
|----------|-------------|
| `FLAIRCV_ANTHROPIC_API_KEY` | Anthropic key used when a user has not set their own. |
| `FLAIRCV_OPENAI_API_KEY` | OpenAI key used when a user has not set their own. |

Users can set an Anthropic, OpenAI or OpenAI-compatible endpoint and key for
themselves under Settings; keys are encrypted at rest with the master key.

Without either variable, the app asks you to connect a model after your first
login. For Ollama on the Docker host, use the endpoint
`http://host.docker.internal:11434/v1` and any text as the key. Ollama must
listen on more than loopback (for example `OLLAMA_HOST=0.0.0.0`).

### CV templates

| Variable | Default | Description |
|----------|---------|-------------|
| `FLAIRCV_TEMPLATES_REPO_URL` | `https://github.com/FlairCV/flaircv-templates-oss.git` | Git repository the backend clones for CV templates. |
| `FLAIRCV_TEMPLATES_REPO_BRANCH` | `main` | Branch to check out. |

Set in the compose file; override there if you host your own template repo.

### Optional: SMTP

Not needed for a single-user install. If set, the backend sends mail (for
example password reset messages) through this server; otherwise it logs them.

| Variable | Description |
|----------|-------------|
| `FLAIRCV_SMTP_ENABLED` | `true` to send mail. |
| `FLAIRCV_SMTP_HOST`, `FLAIRCV_SMTP_PORT` | Server and port (587 for STARTTLS). |
| `FLAIRCV_SMTP_USER`, `FLAIRCV_SMTP_PASSWORD` | Credentials. |
| `FLAIRCV_SMTP_FROM`, `FLAIRCV_SMTP_FROM_NAME` | Sender address and display name. |
| `FLAIRCV_SMTP_ENCRYPTION` | `tls`, `starttls` or `none`. |

## Post-deployment verification

```bash
# 1. All four containers running and healthy?
docker compose -f docker-compose.oss.yml ps

# 2. Backend healthy through nginx?
curl -sf http://localhost:3000/healthz && echo OK || echo FAIL

# 3. Doctools healthy?
docker compose -f docker-compose.oss.yml exec doctools \
    wget -qO- http://127.0.0.1:9090/healthz

# 4. Migrations ran? (look for the migration log lines)
docker compose -f docker-compose.oss.yml logs backend | head -30

# 5. Log in at http://localhost:3000 with the admin credentials.
```

## Upgrading

### From source

```bash
git fetch --tags
git checkout v1.1.0
docker compose -f docker-compose.oss.yml up --build -d
docker compose -f docker-compose.oss.yml ps
curl -sf http://localhost:3000/healthz
```

Migrations run on backend startup. Take a backup first (next section).

### With pre-built images

Take a backup, get the new compose file, which names the new version, then:

```bash
git pull
docker compose -f docker-compose.oss.yml pull
docker compose -f docker-compose.oss.yml up -d
```

If `.env` sets `FLAIRCV_VERSION`, change or remove it first.

## Backup and restore

Two things hold state: the Postgres database and the storage volume with
uploaded and generated files.

### Backup

```bash
# Database
docker compose -f docker-compose.oss.yml exec postgres \
    pg_dump -U cvsaasapp flaircv > backup-db-$(date +%Y%m%d).sql

# Storage volume
docker compose -f docker-compose.oss.yml exec backend \
    tar czf - /data/storage > backup-storage-$(date +%Y%m%d).tar.gz
```

Also keep a copy of your `.env`: without `FLAIRCV_ENCRYPTION_MASTER_KEY` the
encrypted fields in the backup cannot be read.

### Restore

```bash
# Database (into an empty database)
cat backup-db-20260301.sql | docker compose -f docker-compose.oss.yml \
    exec -T postgres psql -U cvsaasapp flaircv

# Storage (stop the backend first)
docker compose -f docker-compose.oss.yml stop backend
cat backup-storage-20260301.tar.gz | docker compose -f docker-compose.oss.yml \
    exec -T backend tar xzf - -C /
docker compose -f docker-compose.oss.yml start backend
```

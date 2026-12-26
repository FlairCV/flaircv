<!--
  Copyright 2026 FlairCV Contributors
  SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Contributing to FlairCV

Thank you for your interest in contributing to FlairCV! This guide explains how
to set up the project, make a change and get it accepted.

## What you can contribute

- Bug fixes
- Performance improvements
- UI/UX improvements to existing features
- New features (open an issue first for anything large)
- Documentation improvements
- Test coverage

## How changes are accepted

1. Open a pull request against `main`. CI builds and tests it.
2. A maintainer reviews it.
3. Accepted changes are applied by a maintainer and appear on `main` with the
   next update; the pull request is then closed with a reference to that
   commit rather than merged with the GitHub button.

## Development setup

### Prerequisites

- Go 1.25+
- Node.js 22.19+
- pnpm 9+
- Docker & Docker Compose
- PostgreSQL 17 (or use Docker)

### Getting started

The dev containers run as your user (via `user: "${UID}:${GID}"` in
`docker-compose.dev.yml`) so files they write into the bind-mounted repo
(`node_modules`, Vite caches, `.pnpm-store`, …) stay owned by you instead of
root. `UID` and `GID` are shell built-ins that are **not exported to child
processes by default**, so export them before running compose — or persist
them in a `.env` file, which compose reads automatically:

```bash
# One-off (bash — UID exists but GID does not; zsh users can just `export UID GID`)
export UID; export GID="$(id -g)"

# Or persist them (recommended)
printf 'UID=%s\nGID=%s\n' "$(id -u)" "$(id -g)" >> .env
```

`.env.example` lists every variable the dev compose file reads; copy it to
`.env` and fill in only what you need (an AI key, SMTP if you want real mail).
Every value has a default.

If they are unset, compose falls back to `1000:1000`, which matches the first
user on most Linux systems. If you previously ran the stack as root and have
root-owned files in the repo, fix them once with
`sudo chown -R "$(id -u):$(id -g)" .` (and recreate the old root-owned cache
volumes with `docker compose down -v` if the backend fails to write its Go
caches — note this also deletes the dev database volumes).

The usual symptom of a leftover root-owned cache is pnpm failing at startup:

```
EACCES: permission denied, open '/app/.pnpm-store/v3/server/server.json'
```

pnpm keeps its store inside the repo (`.pnpm-store/`) because `HOME` points at
`/tmp` in the container, a different filesystem — and the store must share a
filesystem with `node_modules` for hardlinking to work. If that directory was
created by an older root-running container, the fix is `sudo rm -rf .pnpm-store`;
it is only a cache and is regenerated on the next install.

```bash
# Clone the repo
git clone https://github.com/FlairCV/flaircv.git
cd flaircv

# Start the full dev environment (postgres, doctools, backend, web)
docker compose -f docker-compose.dev.yml up

# Or run services individually. Generate the API code once first (needs Go and
# pnpm), and again whenever api/openapi.yaml changes:
pnpm install
make generate-api

# Terminal 1: Start the database
docker compose -f docker-compose.dev.yml up postgres

# Terminal 2: Start backend
cd backend && go run ./cmd/server

# Terminal 3: Start frontend
pnpm --filter @flaircv/web dev
```

### Running tests

```bash
# Go tests
make test

# Frontend tests
make test-frontend

# Full lint
make lint

# License headers on every file
make check-headers
```

### Building

```bash
# Build the Go binary
make build-oss

# Build the Docker image
make docker-build-oss
```

## Pull request guidelines

1. **One concern per PR.** Keep PRs focused on a single bug fix or feature.
2. **Write tests.** If you're fixing a bug, add a test that reproduces it. If you're adding a feature, add tests for the happy path and error cases.
3. **Follow existing patterns.** Look at how similar code is structured in the codebase and match the conventions.
4. **License headers.** Every text file in the repository carries an SPDX
   header, and `make check-headers` (also run in CI) fails on any file
   without one. The two lines are:

   ```
   Copyright 2026 FlairCV Contributors
   SPDX-License-Identifier: AGPL-3.0-or-later
   ```

   placed at the top of the file (after a `#!` shebang or `<!doctype>` line if
   there is one) in the comment syntax of the file type:

   | File types | Syntax |
   |------------|--------|
   | `.go .ts .tsx .js` | `// ...` on each line |
   | `.sh .yml .yaml Dockerfile Makefile .conf .env.example` | `# ...` on each line |
   | `.md .html` | one `<!-- ... -->` block |
   | `.css` | one `/* ... */` block |
   | `.sql` | `-- ...` on each line |

   Files that cannot hold a comment (`package.json`, lockfiles, images) and
   generated files (sqlc output, `*.gen.go`, `schema.d.ts`) are exempt.
5. **Don't modify generated files.** Files in `backend/internal/api/` (OpenAPI codegen) and `packages/api-client/src/schema.d.ts` are auto-generated. If you need to change the API, modify `api/openapi.yaml` and run `make generate-api`.

## Code style

- **Go**: Standard `gofmt` formatting, `go vet` clean
- **TypeScript**: `pnpm turbo typecheck` clean, formatted like the surrounding code
- **CSS**: Tailwind CSS utility classes
- **Commits**: Descriptive messages in imperative mood ("add feature" not "added feature")

## Questions?

Open an issue with the `question` label.

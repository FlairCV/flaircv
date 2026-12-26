<!--
  Copyright 2026 FlairCV Contributors
  SPDX-License-Identifier: AGPL-3.0-or-later
-->

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/flaircv-logo-white-text.svg">
  <img src="brand/flaircv-logo.svg" alt="FlairCV" width="300">
</picture>

# FlairCV

A tailored CV for every job. FlairCV is a self-hosted web application that keeps
your whole career history in one place and generates a CV and cover letter
matched to each job you apply for.

You build a career database once: experience, accomplishments, skills, education
and custom sections. You can start from scratch or import an existing PDF or
Word CV, which the AI parses into structured records. For each application you
paste a job description or a link to the posting; the AI extracts what the role
asks for, picks the best-matching bullets from your history, assembles a CV from
an HTML template and writes a cover letter to match. You preview the result,
pick a template and download a print-ready PDF.

The AI never invents content. It selects, orders and tightens your own words, and
every prompt it uses is editable in the app.

## Features

- Career database: experience with per-role detail bullets, accomplishments,
  skills, education and custom sections, stored once and reused for every
  application.
- CV import: upload a PDF, `.doc` or `.docx` CV and have it parsed into
  structured records, then fill in what the old CV left out.
- CV and cover letter per job: paste a listing, get a CV plus a matching cover
  letter, and keep every application and its documents in one list.
- AI suggestions and polish: proposed accomplishments you may have overlooked,
  bullet tightening and grammar checks on request. You decide what stays.
- Bring your own AI key: Anthropic, OpenAI, or any OpenAI-compatible endpoint
  such as Ollama. Every prompt in the pipeline is editable.
- PDF templates: three HTML templates ship with this edition (`clean`,
  `modern`, `executive`). You can import your own.
- Your data stays yours: name, phone and address are encrypted at rest, and
  everything exports as a JSON and CSV archive.
- Single-user install with Docker Compose, no per-document charges.

## Screenshots

| | |
|---|---|
| ![Dashboard](.github/screenshots/dashboard-light.png) | ![Dashboard, dark](.github/screenshots/dashboard-dark.png) |
| ![Experience](.github/screenshots/experience-light.png) | ![Experience, dark](.github/screenshots/experience-dark.png) |
| ![Profile](.github/screenshots/profile-light.png) | ![Profile, dark](.github/screenshots/profile-dark.png) |

## Quick start

Requirements: Docker Engine 24+ with Docker Compose v2, about 4 GB of RAM for
the full stack (the document tools sidecar runs headless Chromium).

1. Clone the repository.

   ```bash
   git clone https://github.com/FlairCV/flaircv.git
   cd flaircv
   ```

2. Create a `.env` file in the project root. Every variable has a default for
   local testing, but change the secrets before exposing the app to anyone:

   ```env
   # Secrets (change these)
   FLAIRCV_JWT_SECRET=a-random-secret-at-least-32-characters-long
   FLAIRCV_ENCRYPTION_MASTER_KEY=exactly-32-characters-for-aes256
   POSTGRES_PASSWORD=a-strong-db-password

   # Initial admin account
   FLAIRCV_INITIAL_ADMIN_EMAIL=you@example.com
   FLAIRCV_INITIAL_ADMIN_PASSWORD=a-strong-password

   # URLs (adjust to your domain)
   FLAIRCV_FRONTEND_URL=http://localhost:3000
   FLAIRCV_CORS_ALLOWED_ORIGIN=http://localhost:3000

   # AI provider (optional). Without one, FlairCV asks you to connect a model
   # after your first login, including a local one such as Ollama.
   FLAIRCV_ANTHROPIC_API_KEY=
   FLAIRCV_OPENAI_API_KEY=

   # Port (optional, default 3000)
   FLAIRCV_PORT=3000
   ```

3. Start.

   ```bash
   docker compose -f docker-compose.oss.yml up -d
   ```

   This downloads the published images (amd64 and arm64). Add `--build` to
   build them from your checkout instead. It runs four services: `postgres`, `doctools` (PDF text extraction,
   `.doc` conversion and PDF rendering), `backend` (Go API, runs migrations on
   first boot) and `web` (nginx serving the app and proxying `/api`).

4. Open <http://localhost:3000> and log in with the admin credentials from
   your `.env`.

To stop:

```bash
docker compose -f docker-compose.oss.yml down       # keep data
docker compose -f docker-compose.oss.yml down -v    # delete data
```

See [DEPLOYMENT.md](DEPLOYMENT.md) for pre-built images, environment variable
reference, upgrades and backups.

## Development

The development stack runs Postgres, the document tools sidecar, the Go backend
and the Vite dev server for the web app with the repository bind-mounted:

```bash
cp .env.example .env     # optional, every value has a default
docker compose -f docker-compose.dev.yml up
```

Read [CONTRIBUTING.md](CONTRIBUTING.md) for the toolchain, how to run the
services individually, tests, the license header rule and how community pull
requests are handled.

## Hosted version

This repository is the self-hosted Community edition. A hosted version of
FlairCV is offered separately.

## Use of AI in development

Parts of this application were created using AI.

## License

AGPL-3.0-or-later. See [LICENSE](LICENSE).

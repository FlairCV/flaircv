<!--
  Copyright 2026 FlairCV Contributors
  SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Security Policy

## Supported versions

Security fixes are made against the latest release on the `main` branch.
Older releases do not receive backported fixes; upgrade to the latest release
to pick them up.

## Reporting a vulnerability

Please do not open a public issue or pull request for a security problem.

Email **security@flaircv.com** with:

- a description of the issue and its impact,
- the affected version or commit,
- steps or a proof of concept to reproduce it,
- whether you want to be credited in the release notes.

You will receive an acknowledgement within 3 business days. We will keep you
informed while we confirm the issue, prepare a fix and publish a release, and
we ask that you give us a reasonable window to do so before any public
disclosure.

## Scope

This policy covers the Community edition in this repository: the Go backend,
the web app, the document tools sidecar, the Docker images and the Compose
files. It is a self-hosted application; the operator is responsible for the
host, TLS termination, database access and the secrets in `.env`.

Issues in third-party dependencies should be reported upstream first. If a
dependency issue affects FlairCV in a way that needs a change here, report it
to us as well.

## Hardening notes for operators

- Set `FLAIRCV_JWT_SECRET`, `FLAIRCV_ENCRYPTION_MASTER_KEY` and
  `POSTGRES_PASSWORD` to long random values before exposing the app.
- Run the `web` service behind a reverse proxy that terminates TLS, and set
  `FLAIRCV_FRONTEND_URL` and `FLAIRCV_CORS_ALLOWED_ORIGIN` to the public
  `https://` origin.
- Do not publish the `postgres`, `backend` or `doctools` ports; only `web`
  needs to be reachable.
- Keep a copy of the master key with your backups; encrypted data cannot be
  recovered without it.

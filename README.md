# MediMinder

Keep a trusted family medication list current with gentle patient check-ins, caregiver edit access, and clinician-ready PDF export.

This repository is an MVP scaffold:

- **Go API** with session auth, CSRF on cookie form posts, and parameterized Postgres queries
- **HTMX web UI** for bulk setup, caregiver invites, medication edit, and PDF export
- **Kotlin Android app** (Pixel-oriented) for 1–2 daily single-question check-ins with snooze/skip
- **Docker Compose** for local Postgres + API

## Quick start (local)

### 1. Configure env

```bash
cp .env.example .env
```

### 2. Start with Docker Compose

```bash
docker compose up --build
```

Open http://localhost:8080 and sign in with the bootstrap credentials from `.env` (defaults in `.env.example`).

### 3. Or run API on the host

Requires a running Postgres matching `DATABASE_URL`.

```bash
cp .env.example .env
# start Postgres (Compose db only):
docker compose up -d db
go run ./cmd/server
```

## What is scaffolded

| Area | Path | Notes |
| --- | --- | --- |
| API entrypoint | `cmd/server` | Graceful shutdown, migrations on boot |
| Domain/DB | `internal/db`, `migrations` | Households, users, meds, invites, check-ins |
| Auth / CSRF | `internal/auth`, `internal/csrf`, `internal/middleware` | bcrypt passwords, hashed session tokens, CSRF on forms |
| Web UI | `web/templates`, `web/static` | Login, med list/form, caregivers, PDF link |
| PDF export | `internal/pdf` | Drug name + refill/currency (+ purpose) |
| Android | `android/` | Login + single-question check-in UI talking to `/api/*` |

## Roles

- **Primary** patient: day-to-day check-ins; can also use web
- **Secondary** caregivers: full edit (invite flow stub returns a one-time link)

## Android

Open `android/` in Android Studio. Emulator API base URL defaults to `http://10.0.2.2:8080` (host machine). Use the same bootstrap user as the web app.

## Security basics in this skeleton

- Passwords hashed with bcrypt
- Session tokens stored only as SHA-256 hashes
- CSRF validation on browser form mutating requests
- Parameterized SQL via pgx (`$1`, `$2`, …)
- Security headers (CSP, frame deny, nosniff)
- Secrets loaded from `.env` (never committed)

## API sketch (Android)

- `POST /api/login` → `{ token }`
- `GET /api/check-ins/next` (Bearer) → one prompt or null
- `POST /api/check-ins` (Bearer) → `answered` / `snoozed` / `skipped`
- `GET /api/medications` (Bearer)

## Requirements source

Product draft: Project doc `mediminder-requirements.md`.

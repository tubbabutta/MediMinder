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
| Android | `android/` | Login, gentle notifications, single-question check-in UI |
| Check-in helpers | `internal/checkin` | Daily cap (2), question rotation, snooze/skip delays |

## Roles

- **Primary** patient: day-to-day check-ins; can also use web
- **Secondary** caregivers: full edit (invite flow stub returns a one-time link)

## Android daily check-ins

Patient flow on Pixel / emulator:

- After sign-in, the app schedules **two soft local reminders** (about 10:00 and 16:00 device time).
- Each notification opens **one** question: still taking / when / how much for a single medication.
- **Remind me later** (snooze) and **Skip for now** are always available; there is no hard block.
- The API rotates medications on a **~monthly** cadence after an answer, and advances question types so the same field is not re-asked next.
- Soft daily cap: at most **two** answered/skipped prompts per UTC day (snoozes do not burn the allowance).

### Run on emulator

1. Start the API: `docker compose up --build` (or `go run ./cmd/server` with Postgres).
2. Add at least one medication in the web UI (http://localhost:8080).
3. Open `android/` in Android Studio, run on an API 29+ emulator.
4. Default API base URL is `http://10.0.2.2:8080` (host loopback from the emulator).
5. Sign in with bootstrap credentials from `.env` / `.env.example`.
6. Allow notifications when prompted.
7. Answer with **Yes/No** or the text field; try **Remind me later** and **Skip for now**.
8. Debug builds show **Send test reminder** to post a notification immediately without waiting for 10:00/16:00.

### Run on a Pixel (USB)

1. Enable USB debugging; connect the Pixel.
2. Forward the host API port: `adb reverse tcp:8080 tcp:8080`
3. In `android/app/build.gradle.kts`, set `API_BASE_URL` to `"http://127.0.0.1:8080"`, sync, and run on the device.
4. Sign in, allow notifications, use **Send test reminder** (debug) or wait for the scheduled slots.

### API tests (host)

```bash
go test ./internal/checkin/...
```

## Security basics in this skeleton

- Passwords hashed with bcrypt
- Session tokens stored only as SHA-256 hashes
- CSRF validation on browser form mutating requests
- Parameterized SQL via pgx (`$1`, `$2`, …)
- Security headers (CSP, frame deny, nosniff)
- Secrets loaded from `.env` (never committed)

## API sketch (Android)

- `POST /api/login` → `{ token }`
- `GET /api/check-ins/next` (Bearer) → `{ prompt, remaining_today }` (`prompt` may be `null`)
- `POST /api/check-ins` (Bearer) → body `{ medication_id, question_type, response, status }` where `status` is `answered` / `snoozed` / `skipped`
- `GET /api/medications` (Bearer)

## Requirements source

Product draft: Project doc `mediminder-requirements.md`.

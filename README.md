# MediMinder

Keep a trusted family medication list current with patient check-ins, caregiver edit access, and clinician-ready PDF export.

This repository is an MVP scaffold:

- **Go API** with session auth, CSRF on cookie form posts, login/invite rate limits, and parameterized Postgres queries
- **Web UI** for bulk setup, caregiver invites (accept link), medication edit, and PDF export
- **Kotlin Android app** (Pixel-oriented) for 1–2 daily single-question check-ins with a calm **Not now** exit, plus on-device label OCR (Material 3)
- **Docker Compose** for local Postgres + API (Postgres is not published to the host by default)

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

Requires a running Postgres matching `DATABASE_URL`. Compose does not publish `5432` by default; temporarily add `ports: ["5432:5432"]` under `db` for host access, or run the API inside Compose.

```bash
cp .env.example .env
docker compose up -d db
# if DATABASE_URL points at localhost, publish 5432 first
go run ./cmd/server
```

## What is scaffolded

| Area | Path | Notes |
| --- | --- | --- |
| API entrypoint | `cmd/server` | Graceful shutdown, migrations on boot |
| Domain/DB | `internal/db`, `migrations` | Households, users, meds, invites, check-ins |
| Auth / CSRF | `internal/auth`, `internal/csrf`, `internal/middleware` | bcrypt, hashed sessions, CSRF age check, rate limits |
| Web UI | `web/templates`, `web/static` | Login, med list search/filter, caregivers, invite accept, PDF |
| PDF export | `internal/pdf` | Drug name + refill or last checked (+ purpose) |
| Android | `android/` | Material 3 check-in hub, notifications, encrypted session, label import; debug skips login UI |
| Check-in helpers | `internal/checkin` | Daily cap (2), question rotation, snooze/skip delays |

## Roles

- **Primary** patient: day-to-day check-ins; can also use web
- **Caregivers**: full edit after accepting a one-time invite link (`/invite/{token}`)

## Android daily check-ins

Patient flow on Pixel / emulator:

- **Debug builds** open straight to check-in (silent bootstrap session; no email/password screen). **Release** still uses sign-in.
- The app schedules **two soft local reminders** (about 10:00 and 16:00 device time).
- Each notification opens **one** question: still taking / when / how much for a single medication.
- Primary answers stay large; the only soft exit is **Not now** (asks again later).
- When caught up, the hub offers **Add a medicine from a bottle** (label scan) and **Sign out**.
- The API rotates medications on a **~monthly** cadence after an answer.
- Soft daily cap: at most **two** answered/skipped prompts per UTC day (enforced on submit; snoozes do not burn the allowance).

## Prescription label camera import

1. When check-in is caught up, tap **Add a medicine from a bottle** (or open the scan flow from that secondary entry).
2. **Take photo** or **Choose from gallery**.
3. **ML Kit Text Recognition** runs on-device; fields are extracted locally.
4. If the on-device parse is weak, the app may call optional **`POST /api/medications/parse-assist`** with OCR text only (no image upload; not stored). This still does **not** save anything.
5. Review and edit on **Confirm details** (date picker for last refill; OCR text hidden unless you ask).
6. Tap **Save**. The screen states whether this will add a new medicine or update an existing one. Nothing is written until Save.

### Run on emulator

1. Start the API: `docker compose up --build`.
2. Open `android/` in Android Studio, run a **debug** build on an API 29+ emulator (`http://10.0.2.2:8080`).
3. The app opens check-in with no login form (uses local bootstrap credentials from BuildConfig only). Allow notifications when prompted.
4. Release builds show sign-in, require HTTPS, and disallow cleartext.

### Run on a Pixel (USB)

1. `adb reverse tcp:8080 tcp:8080`
2. In a debug build, set `API_BASE_URL` to `"http://127.0.0.1:8080"` if needed, sync, and run.
3. Sign out revokes the server session and clears the encrypted local token.

### API tests (host)

```bash
go test ./internal/checkin/... ./internal/labelparse/... ./internal/csrf/... ./internal/config/... ./internal/validate/... ./internal/ratelimit/...
```

## Security basics

- Passwords hashed with bcrypt; login rate-limited
- Session tokens stored only as SHA-256 hashes; Android uses EncryptedSharedPreferences + `POST /api/logout`
- CSRF validation with HMAC + 12h age check on browser form posts
- Parameterized SQL via pgx; medication field length bounds
- Parse-assist may receive health text; bodies are not logged; nothing persists until confirm-save
- Weak secrets / bootstrap passwords / `COOKIE_SECURE=false` rejected outside development
- See `docs/security.md`

## API sketch (Android)

- `POST /api/login` → `{ token }`
- `POST /api/logout` (Bearer) → revokes session
- `GET /api/check-ins/next` (Bearer) → `{ prompt, remaining_today }` (`prompt` may be `null`)
- `POST /api/check-ins` (Bearer) → `{ medication_id, question_type, response, status }`
- `GET /api/medications` (Bearer)
- `POST /api/medications` / `PUT /api/medications/{id}` (Bearer) after confirm
- `POST /api/medications/parse-assist` (Bearer) → OCR-text assist only (never saves)

## Requirements source

Product draft: Project doc `mediminder-requirements.md`.

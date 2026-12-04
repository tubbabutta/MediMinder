# Security notes (MVP)

- Secrets live in `.env` (see `.env.example`). Do not commit real values.
- Outside `development`, the server refuses weak/default `SESSION_SECRET`, `CSRF_SECRET`, and bootstrap passwords, and requires `COOKIE_SECURE=true`.
- Web mutating forms require CSRF (`csrf_token` field matching `mm_csrf` cookie). Tokens are HMAC-signed and expire after 12 hours.
- Login and invite accept/create are rate-limited in memory (per IP + account/token).
- Passwords: bcrypt. Session cookies: HttpOnly; raw token never stored (SHA-256 hash only). Android can revoke via `POST /api/logout`.
- SQL: parameterized queries only (`pgx` placeholders).
- Medication text fields are length-bounded (name/dose/schedule/purpose).
- Android API auth: `Authorization: Bearer <session token>` (same session table as web).
- Label import: OCR runs on-device (ML Kit). Optional parse-assist accepts OCR **text only** (no image upload), never persists medications, and may receive health data (patient name, Rx numbers). Bodies are not written to access logs; create/update require an explicit confirmed API write.
- Docker Compose does not publish Postgres to the host by default (internal network only).
- TLS and `COOKIE_SECURE=true` are required outside local development. Release Android builds must use HTTPS (no cleartext).

# Security notes (MVP skeleton)

- Secrets live in `.env` (see `.env.example`). Do not commit real values.
- Web mutating forms require CSRF (`csrf_token` field matching `mm_csrf` cookie).
- Passwords: bcrypt. Session cookies: HttpOnly; raw token never stored (SHA-256 hash only).
- SQL: parameterized queries only (`pgx` placeholders).
- Android API auth: `Authorization: Bearer <session token>` (same session table as web).
- Label import: OCR runs on-device (ML Kit). Optional parse-assist accepts OCR text only (no image upload) and never persists medications; create/update require an explicit confirmed API write.
- TLS and `COOKIE_SECURE=true` are required outside local development.

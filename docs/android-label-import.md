# Prescription label camera import

Android flow for MediMinder (Pixel-first).

## What it does

- Capture or pick a prescription label photo
- Run **on-device** OCR with ML Kit Text Recognition (Latin)
- Extract name, dose, schedule, and other clear fields with local heuristics
- Optionally call a **light server assist** (`POST /api/medications/parse-assist`) with OCR text only when the local parse is weak
- Always show an editable **confirm** screen
- Create or update a medication only after the user confirms (never auto-save)

## Manual test: emulator

1. `docker compose up --build` (API on host port 8080).
2. Open `android/` in Android Studio; run on API 29+ emulator (`API_BASE_URL` defaults to `http://10.0.2.2:8080`).
3. Sign in with bootstrap credentials from `.env.example`.
4. Tap **Scan prescription label**.
5. Prefer **Choose from gallery**: push a sample image first, e.g. `adb push sample-label.jpg /sdcard/Download/` then pick it.
6. Or enable the emulator camera and use **Take photo**.
7. Confirm the parsed fields; fix anything wrong; tap **Create medication**.
8. Open http://localhost:8080/medications and confirm the new entry.

## Manual test: Pixel (USB)

1. `adb reverse tcp:8080 tcp:8080`
2. Set `API_BASE_URL` to `"http://127.0.0.1:8080"` in `android/app/build.gradle.kts`, sync, install.
3. Sign in; tap **Scan prescription label**; photograph a real label in bright, even light.
4. Confirm fields; if the name matches an existing med, the button becomes **Update medication**.
5. Confirm in the web UI or PDF export that values match what you confirmed (not raw OCR alone).

## Privacy notes

- Images stay on device for OCR; assist endpoint accepts text only.
- No medication row is written until confirm create/update.

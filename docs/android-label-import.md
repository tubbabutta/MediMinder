# Prescription label camera import

Android flow for MediMinder (Pixel-first).

## What it does

- Capture or pick a prescription label photo
- Run **on-device** OCR with ML Kit Text Recognition (Latin)
- Extract name, dose, schedule, and other clear fields with local heuristics
- Optionally call a **light server assist** (`POST /api/medications/parse-assist`) with OCR text only when the local parse is weak
- Always show an editable **confirm** screen (OCR text hidden by default; system date picker for last refill)
- Create or update a medication only after the user taps **Save** (never auto-save). The confirm screen states whether Save will add a new medicine or update an existing one.

## Manual test: emulator

1. `docker compose up --build` (API on host port 8080).
2. Open `android/` in Android Studio; run a **debug** build on API 29+ emulator (`API_BASE_URL` defaults to `http://10.0.2.2:8080`).
3. Debug builds open check-in without a login form (silent bootstrap).
4. Answer or choose **Not now** until **caught up**, then tap **Add a medicine from a bottle**.
5. Prefer **Choose from gallery**: push a sample image first, e.g. `adb push sample-label.jpg /sdcard/Download/` then pick it.
6. Or enable the emulator camera and use **Take photo**.
7. Confirm the parsed fields; fix anything wrong; tap **Save**.
8. Open http://localhost:8080/medications and confirm the new entry.

## Manual test: Pixel (USB)

1. `adb reverse tcp:8080 tcp:8080`
2. Debug build: set `API_BASE_URL` to `"http://127.0.0.1:8080"` in the debug `buildTypes` block if needed, sync, install.
3. When caught up, tap **Add a medicine from a bottle**; photograph a real label in bright, even light.
4. Confirm fields; if the name matches an existing med, the hint says it will update that medicine; tap **Save**.
5. Confirm in the web UI or PDF export that values match what you confirmed (not raw OCR alone).

## Privacy notes

- Images stay on device for OCR; assist endpoint accepts text only and may include health data; bodies are not logged; nothing is stored from assist.
- No medication row is written until confirm Save.
- Release builds require HTTPS (cleartext disabled).

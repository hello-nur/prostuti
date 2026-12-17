# Prostuti — SSC / HSC / Admission exam prep (Android)

Offline MCQ practice, board-style mock tests, AI-made questions, creative questions (CQ) and an AI tutor
for Bangladeshi SSC, HSC and university/medical/engineering admission students. Bangla + English.

## What's inside
- `web/` — the whole app (HTML/CSS/JS). Runs offline. Same files power the APK.
  - `catalog.js` — exams, groups, admission units, subjects and chapters
  - `questions.js` — built-in question bank (append new rows at the END so saved progress stays correct)
  - `ai.js` — Google Gemini free-API client (auto-detects a working model)
  - `config.js` — optional shared Gemini key for all students (leave empty = each student adds their own)
  - `app.js` — screens and logic
- `app/` — Android wrapper (WebView + native bridge for AI calls). No extra libraries.
- `.github/workflows/build-apk.yml` — builds the APK on GitHub for free.

## Get the APK (no Android Studio needed)
1. Create a new repository on github.com and upload everything in this folder (keep the folder structure,
   including the hidden `.github` folder).
2. Open the repo's **Actions** tab → "Build Android APK" runs automatically (about 4–6 minutes).
3. Open **Releases** (right side of the repo page) → download `Prostuti.apk` on your phone and install it
   (allow "Install unknown apps" when Android asks).

## Or build on a computer
Open this folder in Android Studio → wait for Gradle sync → Build → Build APK(s).
Output: `app/build/outputs/apk/`.

## The Prostuti server
The app works fully offline. When it can reach the Prostuti website (`server/`) it also:
- downloads each subject's published questions as a pack, again only when the pack changes (checked every 6 hours, or on **Sync now**);
- lets students sign in with a texted code, then syncs their practice answers and bookmarks to their account;
- shows notices with an unread badge, runs live and model exams in the app, and shows exam and weekly ranks.

The APK talks only to the address it was built with: `https://prostuti.com` unless the repository variable
`PROSTUTI_SERVER` (Settings → Secrets and variables → Actions → Variables) says otherwise. It must be https.
To try the app in a browser against a local server, serve `web/` (`python -m http.server 5500 --directory web`),
open it, and enter the server address under Settings → Prostuti account (or set `server` in `web/config.js`).
`server/tests/browser/app_sync.py` runs this whole flow in a browser.

## Publishing on Google Play
- Each build also makes `Prostuti.aab` (the Actions artifact "Prostuti-Play-bundle"): Play takes this, not the APK.
- It is signed with the permanent Prostuti key from the repository secrets. Keep that key and its password safe:
  every update must be signed with it. Turn on Play App Signing when you create the app.
- Raise `versionCode` (and `versionName`) in `app/build.gradle` for every upload; Play refuses a repeated code.
- `applicationId` is `com.prostuti.app` and cannot change after the first upload.
- Privacy policy URL for the store listing: `https://YOUR-DOMAIN/privacy` (terms at `/terms`).
- Data safety form: the app collects a phone number (sign-in) and study activity (answers, bookmarks, exam scores),
  sent over https to your server and not shared; AI requests go straight to Groq/Google with the student's own key.
- Play requires a recent target SDK; raise `targetSdk`/`compileSdk` when Google asks.
- Push notifications need a Firebase project (google-services.json). Until then the app shows new notices with a
  badge each time it opens.

## AI notes
Each student can add a free key from https://aistudio.google.com/apikey in Settings.
A key placed in `web/config.js` is shared by all users (shared free limits, and it can be extracted from the APK),
so for a public release prefer per-student keys or put your own server in front of Gemini.

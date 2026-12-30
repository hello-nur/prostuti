# Prostuti

Free exam-preparation platform for Bangladeshi students, from Class 1 to university admission and job exams (BCS, bank, primary teacher, NTRCA).

## Repository

- `server/` — the website, admin panel and app API (Laravel for Go, Inertia + React + TypeScript + Tailwind, PostgreSQL). Its own instructions are in `server/AGENTS.md`; read them before changing anything in `server/`.
- `web/` — the Android app's screens (plain HTML, CSS and JavaScript in a WebView), loaded from `app/`. Works offline and syncs with the server through `/api/v1`.
- `app/` — the Android shell (Java). The signed APK is built by `.github/workflows/build-apk.yml`; the signing key lives only in GitHub secrets.
- `docs/plan/` — the build plan, one brief per phase. Start with `docs/plan/README.md`.
- `docs/writing-lessons.md` — how to write or fix a book chapter that students read. Follow it for every chapter.

## Working on the plan

When asked to build a phase task, read `docs/plan/README.md` and that phase's file, build only the task asked for, and meet the "Definition of done" in `docs/plan/README.md`. Tick the task's box in the phase file in the same pull request.

## Never

- Commit API keys, passwords, `.env` files or the signing keystore.
- Change an existing `/api/v1` response in a way that breaks older app versions.
- Edit an existing database migration; add a new one instead.

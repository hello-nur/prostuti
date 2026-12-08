# Prostuti server

The website, admin panel and API for Prostuti, built with [Laravel Go](https://laravel.com/go) (v0.2.0 beta), PostgreSQL and React (Inertia).

- **Students** (`/`): sign in with Google, choose SSC / HSC / admission group, practise chapters with instant answers, take timed mock tests with negative marking, see results and history, report wrong questions.
- **Admin panel** (`/admin`): review queue, question editor, student reports, AI question writer (a second AI checks every answer), CSV import, syllabus and users.
- **App API** (`/api/v1`): `GET /catalog`, `GET /questions?subject=ssc_phy&chapter=2&count=20`, `POST /reports`.

## Roles

| Role | Can do |
| --- | --- |
| student | Use the website |
| teacher | Write questions; they wait for review |
| reviewer | Publish or reject questions, handle reports, AI questions, CSV import |
| admin | Everything, plus syllabus and users |

Emails in `ADMIN_EMAILS` become admins the first time they sign in. After that, give other people roles from **Admin → Users**.

## Put it online (one server, about 1,000–2,000 taka a month)

You need: a VPS with Ubuntu 24.04 (2 CPU, 4 GB RAM), a domain, and a Google account.

1. **Point the domain at the server.** In your domain's DNS, add an `A` record for `@` (and `www` if you like) with the server's IP address.
2. **Create Google sign-in keys.** Go to console.cloud.google.com → APIs & Services → Credentials → Create credentials → OAuth client ID → Web application. Add the redirect URI `https://YOUR-DOMAIN/auth/google/callback`. Copy the client ID and secret.
3. **Install Docker on the server:**
   ```sh
   curl -fsSL https://get.docker.com | sh
   ```
4. **Get the code:**
   ```sh
   git clone https://github.com/hello-nur/prostuti.git && cd prostuti/server/deploy
   cp .env.example .env
   nano .env
   ```
   Fill in `DOMAIN`, `APP_URL`, a long `DB_PASSWORD`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, your email in `ADMIN_EMAILS`, and your `GROQ_API_KEY` / `GEMINI_API_KEY`.
5. **Create the app key** and paste it into `APP_KEY` in `.env`:
   ```sh
   docker compose run --rm --no-deps app /app/prostuti key:generate --show
   ```
6. **Start everything:**
   ```sh
   docker compose up -d --build
   ```
   This starts the database, runs migrations, imports the syllabus and the 436 built-in questions (first time only), and starts the website, the background worker (AI questions), the scheduler, nightly database backups (kept 30 days in `deploy/backups`) and HTTPS (Caddy gets the certificate automatically).
7. Open `https://YOUR-DOMAIN`, sign in with Google, and open `/admin`.

**Update to a new version:** `cd prostuti && git pull && cd server/deploy && docker compose up -d --build`. Migrations run on every start; the syllabus seeder only adds missing rows and never overwrites your edits.

**Cloudflare (optional, free):** add the domain to Cloudflare, keep the `A` record proxied, and set SSL mode to *Full (strict)*.

## Work on it on your computer

Needs Go 1.27+, Node 22+, PostgreSQL.

```sh
cp .env.example .env              # set DATABASE_URL; for local sign-in without Google set APP_ENV=local and DEV_LOGIN=true
go run . key:generate
go run . migrate:fresh --seed
npm ci && npm run build
go run . serve                    # http://localhost:8000
go run . queue:work               # in a second terminal, for AI questions
```

Checks (also run on GitHub for every change): `npm run check`, `go vet ./...`, `go test ./...`.

`scripts/export-bank.mjs` copies the Android app's syllabus and questions (`web/catalog.js`, `web/questions.js`) into `database/seeders/data/`.

## CSV import format

Columns: `subject, chapter, question, option_a, option_b, option_c, option_d, answer, explanation, difficulty`.
`subject` is the subject code (`ssc_phy`, `hsc_bio`, …), `chapter` its number, `answer` is A–D. Save from Excel as **CSV UTF-8** so Bangla text survives. A file with any bad row imports nothing and lists the rows to fix.

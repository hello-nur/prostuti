# Prostuti server

The website, admin panel and API for Prostuti, built with [Laravel Go](https://laravel.com/go) (v0.2.0 beta), PostgreSQL and React (Inertia).

- **Students** (`/`): sign in with Google or a code texted to their phone, choose a level and group (SSC, HSC, admission, or any level staff add, such as BCS), take practice sets and timed mock tests (by chapter, topic, difficulty, board and year), browse past board questions and creative questions (CQ) with model answers, save questions with notes and print them, see progress by subject and weak chapters, practise with fresh AI-written questions, and ask the AI tutor.
- **Admin panel** (`/admin`, staff sign in at `/staff/login`): review queue, MCQ and CQ editor (topics, past-exam sources, pictures, math with `$…$`), student reports, questions flagged by answer rates, AI question writer (a second AI checks every answer), Excel or CSV import, the full syllabus (levels, groups, subjects, chapters, topics), students, staff and roles, **settings**, and an audit log.
- **App API** (`/api/v1`): see [App API](#app-api).

## Roles

| Role | Can do |
| --- | --- |
| student | Use the website |
| teacher | Write questions; they wait for review |
| exam manager | Same as a teacher for now; exam tools come in phase 2 |
| reviewer | Publish or reject questions, handle reports, AI questions |
| content manager | Everything a reviewer can, plus the syllabus and imports |
| admin | Everything, plus users, settings and the audit log |

Every change in the admin panel is recorded in **Admin → Audit log**, as are staff sign-ins and failed password tries.

## Accounts

Everyone who signs in has one row in `users`: name, email and/or phone, password (staff only), Google link, role, two-factor and blocked status. A student's study details (level, group, class, target exam, school, district, guardian's mobile) are in `students`, one row per student, created when they first save their profile.

| Who | Signs in with |
| --- | --- |
| Students (website and app) | Google, or a code texted to their phone |
| Staff | Email and password at `/staff/login`, or Google; then two-factor if it is on |

- **First admin:** `go run . admin:create` (on the server: `docker compose run --rm app /app/prostuti admin:create`). It asks for an email, name and password. Run it again with an existing email to make that account an admin and set a new password. Emails in `ADMIN_EMAILS` also become admins when they sign in with Google.
- **Add staff:** **Admin → Staff → Add staff** with a temporary password. They must choose their own the first time they sign in. To make an existing student staff, change their role in **Admin → Students**.
- **Forgotten password:** an admin sets a new temporary password from **Admin → Staff**. **Lost authenticator:** **Reset 2FA** there.
- Staff without a study profile go straight to `/admin`; they can pick a group in their profile to try the student pages.

## Settings (Admin → Settings)

Most switches live in the admin panel, not in `.env`, and apply within a minute:

- **Sign-in:** Google on or off, Android app client IDs, phone sign-in on or off.
- **SMS and codes:** the SMS gateway (log only, or your BD provider's HTTP API with `{phone}`, `{phone_local}`, `{message}`, `{api_key}`, `{sender_id}` placeholders), the code message, how long a code works, and how many codes a number may get per day. Use **Send a test SMS** after saving. Phone sign-in starts **off**: turn it on once the gateway works.
- **AI (Admin → AI services):** Groq, Gemini and Claude, each on or off, marked free or paid, with your own steps for getting a key. A service that takes students' own keys is shown on their profile with those steps. For the site's own key of each service you choose who may use it (all students, all teachers and staff, or people you pick by name) and how many requests each may send in 24 hours. Groq and Gemini share a monthly token budget; Claude has a monthly limit in US dollars, checked before each request, so set a limit in the Claude Console too. Keys saved there are used instead of the `.env` keys. Claude starts **off**, works with an API key only, and does the site's automatic work only where you choose it. Each service has an age rule, shown on the page: read it before you turn the service on for students. “Only students who are 18 or older” on a service asks students for their birth date before they may use it. Any other service that is “OpenAI compatible”, such as ChatGPT or DeepSeek, can be added on the same page without code. A free one can have up to 4 more models, asked in turn when the first fails, and can work without a key, as Kilo’s free models do; Kilo then counts the whole site as one user, by the server’s address. Under “Which AI does which part” you choose a service, and another for when it cannot answer, for each part of the site: the tutor, practice sets, photo questions, marking, writing and checking questions, Fix wrong answers, explanations, lessons and more. The lists also offer ChatGPT, DeepSeek, OpenRouter and Kilo before they are added: choosing one adds its card, and one Save keeps both. A part left on Automatic works as before. Claude and added services do the site’s own work only where you choose them there.
- **Email:** a [Resend](https://resend.com) key and a sender address on your own domain, with a test email. **Reset forgotten passwords by email** then lets students add and confirm an email in their profile and reset a forgotten password with a link. A mailer named in `.env` (`MAIL_MAILER`) is used instead when there is one.
- **Security:** set the default two-factor policy for staff. Super admins can override it per person in **Admin → Users → Actions** (`Inherit`, `Required` or `Optional`); staff can turn their own authenticator on or off from **Two-factor** in the account menu when their policy is optional. Turning off the default does not disable authenticators already enrolled.
- **Site:** a notice shown to every student, the support form (for signed-in people), the public contact form (for people who cannot sign in), and a support email and phone. The email and phone stay hidden, and only receive error alerts, until **Show the support email / phone on the website** is on.
- **Privacy policy and terms (Settings → Privacy policy and terms):** the words of `/privacy` and `/terms`, in English and Bangla. Every saved version is kept. Until the first save the pages show `legal/privacy.md` and `legal/terms.md`, and their Bangla in `legal/privacy.bn.md` and `legal/terms.bn.md`; after it, changes to those files no longer show.

Keys are stored encrypted with `APP_KEY` and never shown again. Google's client ID and secret must stay in `.env` because Google sign-in reads them only at start-up.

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
   Fill in `DOMAIN`, `APP_URL`, a long `DB_PASSWORD`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, and your `GROQ_API_KEY` / `GEMINI_API_KEY`.
5. **Create the app key** and paste it into `APP_KEY` in `.env`:
   ```sh
   docker compose run --rm --no-deps app /app/prostuti key:generate --show
   ```
6. **Start everything:**
   ```sh
   docker compose up -d --build
   ```
   This starts the database, runs migrations, imports the syllabus and the 436 built-in questions (first time only), and starts the website, the background worker (AI questions), the scheduler, nightly backups of the database and question pictures (kept 30 days in `deploy/backups`) and HTTPS (Caddy gets the certificate automatically).
7. **Create your admin account:**
   ```sh
   docker compose run --rm app /app/prostuti admin:create
   ```
8. Open `https://YOUR-DOMAIN/staff/login` and sign in. Go to **Admin → Settings** to set up the SMS gateway and phone sign-in, **Set up two-factor** for your own account, and add your team in **Admin → Staff**.

**Update to a new version:** `cd prostuti && git pull && cd server/deploy && docker compose up -d --build`. Migrations run on every start; the syllabus seeder only adds missing rows and never overwrites your edits.

**Without Docker:** the live site runs from `/opt/prostuti/server` with systemd. [`deploy/README.md`](deploy/README.md) covers first install, one-command deploy and rollback, nightly backups, restoring a backup, error alerts and an uptime monitor.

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

## Import format (Excel or CSV)

Columns: `subject, chapter, question, option_a, option_b, option_c, option_d, answer, explanation, difficulty, exam, board, year`.
`subject` is the subject code (`ssc_phy`, `hsc_bio`, …), `chapter` its number, `answer` is A–D. The last three are optional and mark a past exam question (for example `SSC, Dhaka, 2023`), which puts it in the board question bank. Upload an `.xlsx` file (first sheet) or a CSV saved as **CSV UTF-8** so Bangla text survives. A file with any bad row imports nothing and lists the rows to fix. **Admin → Import → Download template** gives a sample.

## App API

All under `/api/v1`, JSON in and out. Sign-in returns a token; send it as `Authorization: Bearer <token>`.

| Method and path | What it does |
| --- | --- |
| `GET /catalog`, `GET /questions?subject=ssc_phy&chapter=2&count=20` | Syllabus and random MCQs with answers, for offline use (no sign-in) |
| `POST /reports` | Report a question (`question_id`, `reason`, `note`); names the student when signed in |
| `POST /auth/google` | `{id_token, device}` from Google Sign-In on Android → `{token, user}` |
| `POST /auth/otp`, `POST /auth/otp/verify` | `{phone}` texts a code; `{phone, code, device}` → `{token, user}` |
| `DELETE /auth/token` | Sign out this device |
| `GET /me`, `PUT /me` | `{user, needs_profile}`, with the study details in `user.student`; `PUT` takes `name, track, class_no, target_exam, institution, district, guardian_phone` |
| `GET /attempts`, `POST /attempts` | Past tests; start one (same fields as the website's test builder) |
| `GET /attempts/{id}`, `PUT /attempts/{id}/answers/{question}`, `POST /attempts/{id}/submission` | The answer sheet; answer with `{option_id}`; submit |
| `GET /board-questions`, `GET /creative-questions` | Past board MCQs and CQs, filtered by `subject`, `chapter`, `board`, `year` |
| `GET/POST /bookmarks`, `PUT/DELETE /bookmarks/{id}` | Saved questions and notes |
| `POST /ai/questions` | `{chapter_id, count, difficulty, language}` starts an AI practice set; poll `GET /attempts/{id}` until `ai_status` is `ready` |
| `GET /ai/tutor`, `POST /ai/tutor` | Tutor chat history; ask with `{message}` |
| `GET /progress` | Accuracy per subject, weak chapters, mock test scores |

Study endpoints answer `409` with `code: profile_required` until the student has picked a group, and `429` when an AI daily limit is reached.

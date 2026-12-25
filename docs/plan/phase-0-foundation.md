# Phase 0 — Foundation (month 1)

**Goal:** make Prostuti safe to grow: reliable deploys, backups and alerts, real roles and permissions, staff security, content tags, a help desk, and fair live exams. Every later phase depends on this.

**Exit gate (Gate 1):** deploys, backups and roles work; every staff account uses two-factor sign-in.

Read `README.md` in this folder first: its rules and definition of done apply to every task.

## What already exists (do not rebuild)

- Server: Laravel for Go in `server/`, Inertia + React pages in `server/resources/js/pages/`, admin routes in `server/routes/admin.go`, student routes in `server/routes/web.go`, app API in `server/routes/api.go` (`/api/v1`).
- Health check at `/up` (`server/bootstrap/app.go`).
- Users have one `role` column with 6 roles: `student`, `teacher`, `reviewer`, `exam_manager`, `content_manager`, `admin` (`server/models/user.go`). Access is checked by middleware in `server/gate/gate.go` (`Staff`, `Reviewers`, `ContentManagers`, `ExamManagers`, `Admins`, `TwoFactor`) and helpers such as `User.CanReview()`.
- Staff two-factor exists, and the setting `staff_two_factor` can make it required (`server/settings/settings.go`).
- Audit log table `audit_logs` and helper in `server/actions/audit.go`.
- Questions: `type`, `difficulty`, `language`, `status`, `origin`, answer counts; past-paper data in `question_sources` (exam, board, year, institution, unit); creative-question parts in `cq_parts`.
- Live exams: one sitting per student (`server/actions/exams.go`, `StartExam`), questions in a fixed order, hidden answers until the exam ends.
- Mocks: `server/actions/attempts.go` (`StartAttempt`) picks random published MCQs.
- Production runs without Docker at `/opt/prostuti/server` with systemd services `prostuti-web`, `prostuti-worker` and timer `prostuti-scheduler`.

## Tasks

### 0.1 Deploy script, backups and alerts

- [x] Done

**Why:** updates have needed manual steps, and a missed restart broke the live site's styles.

**Build:**
- `server/deploy/deploy.sh` for the non-Docker server: `git pull`, `npm ci`, `npm run build`, `go build -o prostuti .`, `./prostuti migrate --force`, `./prostuti db:seed --force`, restart `prostuti-web` and `prostuti-worker`, then call `/up` and fail loudly if it does not answer. Stop at the first failing step.
- `server/deploy/rollback.sh`: keep the previous binary and `public/build` as `prostuti.prev` and `public/build.prev`; restore and restart.
- `server/deploy/backup.sh` plus a systemd timer example: nightly `pg_dump` compressed, keep 14 days, write the time of the last backup where the admin dashboard already reads it.
- Error alerts: a scheduled job every 5 minutes that counts failed jobs and server errors since the last run and, above a threshold set in admin settings, sends an SMS or email to the support contact in settings.
- `server/deploy/README.md`: first install, deploy, rollback, restore from backup, and adding an external uptime monitor on `/up`.

**Admin:** Settings gets "Alert threshold" and "Alert contact"; the dashboard shows last deploy time, last backup time and errors in the last 24 hours.

**Tests:** the alert job (threshold reached and not reached); the dashboard shows the three values.

**Done when:** one command deploys, one command rolls back, a backup can be restored on a test database.

### 0.2 Roles and permissions

- [x] Done

**Why:** the owner must manage every account (students, teachers, staff) and decide exactly what each role can do, limited to chosen tracks, subjects, schools or districts.

**Build:**
- A `permissions` list defined in code (for example `server/permissions/permissions.go`): key, group, Bangla and English label. Start with: `dashboard.view`, `questions.view`, `questions.edit`, `questions.publish`, `questions.import`, `reports.handle`, `ai.drafts`, `syllabus.edit`, `exams.manage`, `notices.manage`, `results.manage`, `students.view`, `students.edit`, `students.block`, `staff.manage`, `roles.manage`, `settings.edit`, `ai.settings`, `audit.view`, `help.manage`, `support.handle`, `analytics.view`. Later phases add their own keys.
- Tables (forward-only migration):
  - `roles`: id, slug, name_en, name_bn, is_system, timestamps.
  - `role_permissions`: role_id, permission.
  - `user_roles`: user_id, role_id, scope (JSONB: `levels`, `tracks`, `subjects`, `districts`, `schools`; empty means everywhere), timestamps.
- Seed default roles that match today's behaviour: Super admin (every permission), Admin (everything except `roles.manage`, `ai.settings` and managing Super admins), Content manager, Reviewer, Exam manager, Teacher (no admin permissions yet), Support, Analyst, Student.
- Migrate each existing user's `role` into `user_roles`. Owner emails in `ADMIN_EMAILS` always hold Super admin. Keep the `role` column for now (read-only) so old code paths and the API keep working.
- `User.Can(ctx, permission, target)` where target can carry a track, subject, district or school for scope checks. Replace the role-based middleware in `server/gate/gate.go` with a `gate.Can("permission")` middleware, and filter admin lists by scope (a reviewer scoped to SSC Physics sees only those questions).
- Safety rules: only a Super admin edits roles or grants Super admin; the last Super admin cannot be removed or blocked; every role or scope change is audited with before and after.

**Admin:**
- Roles screen: list, create, rename, delete (not system roles), permission tick boxes grouped by area.
- Users screen: one list for students, teachers and staff with filters (role, level, track, district, blocked), assign roles with scope, block and unblock, temporary password. The current Staff and Students pages link to it or are merged into it.

**Tests:** each default role reaches exactly the routes it should; scope filtering; last Super admin protection; non-Super admin cannot edit roles; audit entries written; existing admin tests still pass.

**Done when:** the owner can create a new role from the admin panel, give it to a user for one subject, and that user sees only that subject.

### 0.3 Staff security

- [x] Done

**Build:** turn the existing staff two-factor requirement on by default for new installs; staff sessions expire after a period set in settings; record staff sign-ins and failed attempts in the audit log; show "last sign-in" on the Users screen.

**Tests:** staff without two-factor are sent to set it up when required; session expiry; audit rows.

### 0.4 Curriculum tags and content coverage

- [x] Done

**Why:** NCTB revises textbooks for 2027 and plans a bigger change in 2028; questions must say which curriculum they follow. The team must see which chapters lack questions.

**Build:**
- Add `curriculum` (string, default `2012`) to `subjects` and `chapters`; allowed values are managed in admin settings (`2012`, `2027`, `2028`).
- Question list filters: board, year, exam source, difficulty, origin, curriculum.
- Content coverage page: for each level → track → subject → chapter, the number of published and in-review questions, coloured against a target per chapter set in settings (default 30).
- Coming soon subjects page: every subject of an open group that students see as "Coming soon", counted for each version, with what it needs next.

**Admin:** curriculum on the subject and chapter forms; the coverage page under Syllabus. Permission: `questions.view`.

**Tests:** filters return the right questions; coverage counts match.

### 0.5 Help centre and support tickets

- [x] Done

**Build:**
- `help_articles`: slug, category, title_en, title_bn, body_en, body_bn, published, sort.
- `support_tickets`: user_id, category, message, page or screen, app version, status (`open`, `waiting`, `closed`), assigned_to; `support_ticket_messages` for replies.
- Student side: a Help page listing articles; a "Report a problem" button on every page (web) and in Settings (app) that opens a short form; students see their tickets and replies.
- API: `POST /api/v1/support` and `GET /api/v1/support` for the Android app.

**Admin:** Help articles editor (`help.manage`); Tickets inbox with filters, assign, reply, close (`support.handle`); new-ticket count on the dashboard.

**Tests:** ticket create, reply, close; students see only their own tickets; permissions.

### 0.6 Fair live exams

- [x] Done

**Build:** per-exam settings: shuffle question order per student, shuffle options per student, entry window (minutes after start a student may still join), one active device per sitting (a new device must confirm and ends the old session), and a count of times the student left the exam screen (sent by the web page and the app). Merit list stays hidden until an exam manager publishes it; publishing freezes it.

**Admin:** the settings on the exam form; exits per student on the results page; Publish merit list button. Permission: `exams.manage`.

**Tests:** two students get different orders but are marked correctly; late join refused after the window; second device handling; merit list hidden until published.

### 0.7 Mock templates (BCS 50th weights first)

- [x] Done

**Why:** students trust a mock that matches the real paper. The 50th BCS preliminary is 200 marks: Bangla 30, English 30, Bangladesh affairs 25, International affairs 25, Geography and disaster management 10, General science 15, Computer and ICT 15, Mathematical reasoning 20, Mental ability 15, Ethics and good governance 15; 2 hours; −0.5 per wrong answer.

**Build:** `mock_templates`: track_id, name_en, name_bn, duration_minutes, negative_mark, distribution (JSONB: subject id → count), active. `StartAttempt` can start from a template and picks questions per subject in those counts. Seed the BCS template. Expose templates in the catalog API so the Android app shows them as presets (keep the app's built-in presets as an offline fallback).

**Admin:** Mock templates screen under Syllabus (`syllabus.edit`).

**Tests:** a BCS mock has exactly the weighted counts; template edits apply to new mocks only.

## Work for the owner and content lead (not code)

- [ ] Turn on "require two-factor for staff" in Admin → Settings after task 0.3.
- [ ] Add an uptime monitor on `https://prostuti.tech/up`.
- [ ] Import past BUET, DU and GST admission papers before the February–March 2027 tests, with board, year and unit filled in.
- [ ] Write the first 10 help articles: sign-in, forgot password, offline app, how mocks are marked, negative marking, reporting a wrong question, privacy, deleting an account, contact, app update.
- [ ] Recruit a content lead and 5 volunteer reviewers; give each a Reviewer role scoped to their subjects.

## Out of scope for phase 0

Streaks, XP, leagues, new tracks, new question types, push notifications. They come in phases 1 and 2.

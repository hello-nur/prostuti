# Phase 1 — Complete the basics (months 2–5)

**Goal:** give every live track enough good content, and give students a reason to come back every day: Daily Dose, streak and XP shared by app and web, spaced review, a mastery map, a placement test, proper maths notation, public pages Google can find, and the app on Google Play.

**Opens when:** Gate 1 is met (see `README.md`).

**Exit gate (Gate 2):** SSC and HSC chapters have 30 reviewed questions each; 25% of new students come back on day 7.

Read `README.md` and `phase-0-foundation.md` first. Use the permissions system from task 0.2 for every new screen.

## Tasks

### 1.1 Content tools for reviewers

- [x] Done

**Build:**
- Paste-in past-paper import: paste text or upload a text-based PDF of a board, admission or BCS paper; the parser splits questions and options, shows a preview to fix, then saves them as `review` with `question_sources` filled (exam, board, year, institution, unit). The CSV import stays.
- Duplicate finder: when a question is saved or imported, show close matches in the same chapter (normalised text similarity) and let the reviewer merge or keep.
- Reviewer queue: questions in `review`, filtered to the reviewer's scope, oldest first, with approve, edit and reject in one screen; keyboard shortcuts.
- Reviewer credit: who approved each question, shown to students as "Checked by <name>" when the reviewer allows it.
- Quality sampling: each month, 5% of published questions per track go back to a second reviewer; disagreements are listed.

**Admin and permissions:** `questions.import`, `questions.publish`; the sampling size is a setting.

**Tests:** import preview and save; duplicates detected; queue respects scope; credit stored.

### 1.2 Concept cards

- [x] Done

**Build:** each topic (table `topics` exists) gets a short concept card: body in Bangla and English, an optional image, and a key formula. The card opens before the topic's first practice question and from a "Revise" button. Cards are included in the Android app's offline packs (`/api/v1/packs/{subject}`).

**Admin:** card editor on the Syllabus screen (`syllabus.edit`), with preview.

**Tests:** card shown before first practice; included in packs.

### 1.3 Maths and science notation

- [x] Done

**Build:** support LaTeX between `$…$` (inline) and `$$…$$` (display) in question stems, options, explanations, CQ parts and concept cards, rendered with KaTeX on the website and in the Android app (`web/`, bundled locally so it works offline). The admin editor shows a live preview. Chemical formulas use the KaTeX `mhchem` extension.

**Tests:** rendering in the browser tests; invalid LaTeX shows the raw text instead of breaking the page.

### 1.4 Daily Dose, XP and streak (one for app and web)

- [x] Done

**Why:** the Android app has a local daily goal and streak; the website has none, and they are not shared.

**Build:**
- Tables: `xp_events` (user_id, kind, points, ref, created_at), `streaks` (user_id, current, best, last_active_on, freezes), `daily_sessions` (user_id, day, question ids, finished_at).
- Daily Dose: N questions a day (default 10): due review items first (task 1.5), then the next unmastered chapter, then a mixed question. Page `/today` on the web; `GET /api/v1/daily` and `POST /api/v1/daily/{day}/answers` for the app. The app caches tomorrow's set for offline use and sends answers through `/api/v1/sync` when it is back online.
- XP rules: points per correct answer, per review, per finished Daily Dose, per finished mock. Streak grows on any day with a finished Daily Dose. One freeze a week, earned by a 7-day run, used automatically on a missed day. Days follow Bangladesh time (UTC+6).
- The Android app shows the server streak and XP when signed in; offline it keeps counting locally and merges on sync (the higher value wins for the same day).

**Admin:** Daily Dose and XP settings (`settings.edit`): questions per session, share of review items, points per action, freeze rules. A student's streak and XP on the Users screen; Support can restore a lost streak (`students.edit`), audited.

**Tests:** session composition; XP per action; streak rules including freeze and time zone; app sync merge.

### 1.5 Spaced review

- [x] Done

**Build:** `review_items` (user_id, question_id, step, due_on). A wrong answer in any mode (practice, Daily Dose, mock, exam after it ends) adds or resets the item at step 1. Steps are 1, 3, 7 and 21 days; a correct review moves to the next step; after step 4 the item is done. The mistakes page shows what is due today.

**Admin:** the step gaps are a setting (default 1, 3, 7, 21).

**Tests:** scheduling and advancing; items from mocks and exams; due list.

### 1.6 Mastery map

- [x] Done

**Build:** `mastery` (user_id, chapter_id, topic_id nullable, score, level, updated_at). Levels: Started, Practised, Strong, Mastered. Mastered needs 80% or more correct across at least 2 sessions on different days; scores fall slowly when a chapter is not practised for weeks. The subject page shows chapters as a map with their level; finishing a level gives XP. The Progress page shows mastered chapters per subject.

**Admin:** thresholds are settings.

**Tests:** level changes; decay; map data in web and API.

### 1.7 Placement test

- [x] Done

**Build:** an optional 10-minute test after sign-up for the chosen track, spread across chapters, using published questions with known difficulty. The result sets initial mastery and the first Daily Dose chapters. Students can retake it from Progress.

**Admin:** placement test size and time per track (`syllabus.edit`).

**Tests:** result sets mastery; skippable.

### 1.8 Exam routines, countdown and current affairs

- [x] Done

**Build:** `exam_routines` (track_id, paper_name_en, paper_name_bn, starts_at, link): the dashboard and app show a countdown to the next paper and the full routine. Current affairs: a monthly topic under the job-exam subjects, filled by the content team, with its own 100-question practice set.

Each paper can name where its date was collected from, which students see with the official link. Published routines are in `server/database/seeders/data/routines.json`; `db:seed` adds each one once per group and never brings back what staff changed or removed.

**Admin:** routines under Exams (`exams.manage`).

**Tests:** next paper shown per track; past papers hidden.

### 1.9 Public pages for Google

- [x] Done

**Why:** today a search engine sees only the title "Prostuti"; students search Google for chapter MCQs.

**Build:** server-rendered public pages (Inertia SSR, `npm run build:ssr`): `/learn` → level → track → subject → chapter, each with the syllabus, 10 sample published questions with answers and explanations, and a clear "Practise free" button. Exam routine pages per track. `sitemap.xml` and `robots.txt`. Proper titles, descriptions and Bangla `lang` attributes.

**Admin:** turn each public section on or off; edit page title and description (`settings.edit`).

**Tests:** pages render without JavaScript; sitemap lists published chapters; unpublished content never appears.

### 1.10 Installable website

- [x] Done

**Build:** a web app manifest and service worker so the website can be installed on iPhone and computers and keeps the student's downloaded subjects available offline (reusing `/api/v1/packs/{subject}`).

**Tests:** browser test with the network turned off.

### 1.11 Android app on Google Play

- [x] Done

**Build:** build an Android App Bundle in `.github/workflows/build-apk.yml` alongside the APK, with the same signing key from GitHub secrets; store listing text in Bangla and English in `app/play/`; a privacy policy link to `/privacy`. Use `GET /api/v1/version` (exists) to show "update available" and, when admins set a minimum version, block very old versions with a friendly update screen. Send app crashes and JavaScript errors to `POST /api/v1/client-errors` and show them in admin.

**Admin:** latest and minimum app version, client error list (`settings.edit`).

**Tests:** version endpoint values; client error stored.

### 1.12 Success dashboard

- [x] Done

**Build:** the admin dashboard shows weekly: new students, day-7 return rate, share of weekly students with a 7-day streak, questions answered per active student per day, chapters moved to Strong or Mastered, reports per 1,000 answers, AI calls and estimated cost per weekly active student. Computed by a nightly job into a small `metrics_daily` table.

**Permission:** `analytics.view`.

**Tests:** each measure on seeded data.

### 1.13 Account controls

- [x] Done

**Build:** students can download their data (profile, attempts, answers, XP) as a file and delete their account (with a 7-day undo period); staff accounts cannot self-delete. Linked to the privacy policy.

**Tests:** export contents; deletion after the undo period; undo works.

## Work for the owner and content team (not code)

- [ ] SSC and HSC: 30 reviewed questions per chapter, starting with the 10 most-taken subjects, plus the last 5 years of board MCQs with board and year.
- [ ] BCS: past preliminary papers, 50 questions per topic, and the monthly current affairs set.
- [ ] Write concept cards for every SSC and HSC chapter.
- [ ] Publish the app on Google Play (developer account, store listing, screenshots).
- [ ] Grow the reviewer team to 30, each scoped to their subjects.

## Out of scope for phase 1

Leagues, quests, friend and school battles, teachers' classes, push notifications, new tracks (madrasah, English, IELTS, agriculture, IBA), new question types. They come in phase 2.

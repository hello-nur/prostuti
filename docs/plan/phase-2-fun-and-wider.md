# Phase 2 — Make it fun, go wider (months 6–9)

**Goal:** the full fun layer (leagues, quests, badges, friend and school battles), teachers with their own classes, reminders, written-answer marking, circular alerts, and new tracks: madrasah, English skills, IELTS, agriculture cluster and IBA admission, with new question types.

**Opens when:** Gate 2 is met (see `README.md`).

**Exit gate (Gate 3):** 35% of new students come back on day 7; 20% of weekly students keep a 7-day streak.

Read `README.md`, `phase-0-foundation.md` and `phase-1-basics.md` first. XP, streaks, mastery and the Daily Dose from phase 1 are the base for everything here.

## Guardrails for every fun feature

Exam pressure is severe in Bangladesh; at least 20 students died by suicide after the 2026 SSC and HSC results. So:

- Show rank as a percentile and a personal best; never list the bottom of a ranking publicly.
- Demotion in leagues is quiet; no "you lost" screens.
- Reminders never use guilt and stop during quiet hours (default 10 pm to 7 am).
- After a poor score, show encouragement and the next small step, not only the number.
- Class 1–5 students never appear on public leaderboards.

## Tasks

### 2.1 Weekly leagues

- [x] Done

**Build:** `leagues` (tier, week_start), `league_members` (league_id, user_id, xp_week, rank). Each Saturday a scheduled job closes the week, moves the top 7 of each league up a tier and the bottom 5 down, and builds new leagues of about 30 students with the same level and track. The league is the default leaderboard view; the existing weekly leaderboard (`server/actions/exams.go`, `WeeklyRanks`) stays as the "national" view. API for the app.

**Admin:** league size, promotion and demotion counts, tier names (`settings.edit`).

**Tests:** grouping, promotion, demotion, students who were inactive all week.

### 2.2 Quests, badges and share cards

- [x] Done

**Build:** a quest builder in admin: a goal made from tracked events (answer N questions in a chapter, finish N mocks, reach Mastered in a chapter, keep a streak of N days), a period (day, week, season), the reward in XP and an optional badge. Badges show on the profile. Share cards: the server draws a PNG ("30-day streak", "Physics mastered", a badge) with the Prostuti mark for students to share on Facebook and WhatsApp.

**Admin:** quests and badges (`quests.manage`, new permission).

**Tests:** quest progress and completion from events; badge awarded once; card image generated.

### 2.3 Friends and challenges

- [x] Done

**Build:** add friends by a friend code or phone contact match (with consent); challenge a friend to the same 10 questions; each answers in their own time and both see the result. Study groups of up to 20 with a shared weekly goal.

**Admin:** challenge limits per day; report and remove groups (`students.edit`).

**Tests:** both players get identical questions; results only after both finish; privacy (no phone numbers shown).

### 2.4 Schools and school battles

- [x] Done

**Build:** `schools` (name_en, name_bn, EIIN optional, type, district, upazila). Students pick their school from a search list (the free-text `institution` column on `students` stays for old data). Weekly school ranking by average XP per active student, not total, so small schools can win; class battles inside a school.

**Admin:** schools list, import, and merge duplicates (`schools.manage`, new permission).

**Tests:** averages, merge moves students, ranking excludes Class 1–5 from public view.

### 2.5 Teachers and classes

- [x] Done

**Build:** teacher sign-up with school and subject; an admin approves the account (role Teacher from task 0.2, scoped to their school). Teachers create classes with an invite code, assign practice sets, mocks or chapters with due dates, see each student's progress and mastery, and write questions that go to the normal review queue. Students see assignments in the app and on the web.

**Teacher panel:** teachers work at `/teacher`, apart from the admin panel: classes, homework, each student's marks and the questions the class got wrong, student questions and written answers. `/for-teachers` is the public page that leads there. Someone who only teaches lands on it after signing in.

**Question papers:** at `/teacher/papers` a teacher chooses a class, subject and chapters, and gets a paper from the question bank with the school's name on it, in Bangla or English. They swap, take out or add questions, then print the paper, an answer sheet with circles, and the right answers on A4 from the browser.

**Admin:** teacher approvals and class overview (`teachers.approve`, new permission).

**Tests:** approval flow; teachers see only their classes; assignment due dates and completion.

### 2.6 Notifications

- [x] Done

**Build:** push for the Android app through Firebase Cloud Messaging and web push for the site, an in-app inbox, and email where the student gave one. Students choose a daily reminder time and which messages they get. Quiet hours respected. Admin campaigns target level, track, district or school and can be scheduled.

**Admin:** campaigns, reminder wording in both languages, quiet hours (`notices.manage`).

**Tests:** targeting, quiet hours, preferences, unsubscribed students skipped.

### 2.7 Written answer marking for creative questions

- [x] Done

**Build:** for questions with `cq_parts`, the student types an answer or photographs a handwritten one for each part. The AI reads the photo, marks each part out of its marks against the model answer and a rubric (knowledge, comprehension, application, higher ability), explains what was missing, and shows the model answer. A teacher of the student's class can change the mark. Daily limits per student, from settings.

**Admin:** rubric wording per subject, daily limits, budget (`ai.settings`).

**Tests:** marks never exceed a part's marks; limits enforced; teacher override saved; AI calls faked in tests.

### 2.8 Snap a question

- [x] Done

**Build:** a student photographs a question from any book; the AI explains it step by step in Bangla or English and offers 3 similar questions, from the bank when it finds matching ones (same topic), otherwise AI-made and marked as unreviewed. Daily limits from settings.

**Tests:** limits; bank questions preferred; unreviewed label.

### 2.9 Circular alerts

- [x] Done

**Build:** `circulars` (kind: admission or job, title, organisation, apply_from, deadline, link, tracks). Students see circulars for their track and get a reminder 3 days before each deadline (task 2.6). Public pages for each circular (task 1.9).

**Admin:** circulars editor (`circulars.manage`, new permission).

**Tests:** filtering by track; reminder timing.

### 2.10 New question types

- [x] Done

**Build:** editors in admin and renderers on the web and in the Android app for `picture` (image options), `match` (pair two lists), `fill` (type the missing word, with accepted answers), `truefalse`, `order` (put steps in order) and `listening` (audio clip plus MCQ). Audio and images are compressed and served from a CDN. All types work offline in the app and are marked on the server. Extend the `type` column values and the import template.

**Tests:** marking for each type; offline pack includes media links; old app versions skip types they do not know.

### 2.11 New tracks

- [x] Done

**Build (catalog rows plus content, using `subject_track` to share subjects):**
- Madrasah: Ebtedayi, Dakhil and Alim levels; new subjects Arabic, Quran and Tajwid, Hadith, Aqaid and Fiqh; general subjects shared with SSC and HSC.
- English skills: grammar, vocabulary, reading and spoken-English drills for every level, using the new question types.
- IELTS: Reading and Listening practice tests with timing; Writing Task 1 and Task 2 scored by AI against the four public band criteria with feedback in Bangla and English.
- Admission: Agriculture cluster and IBA tracks with their own mock templates (task 0.7).

**Admin:** tracks switched on only when their content target is met (task 0.4 coverage page).

**Tests:** catalog API includes the new tracks; IELTS writing scoring limited and faked in tests.

### 2.12 Shared phones, formula sheets, moderation, experiments

- [x] Done

**Build:**
- Several profiles in one Android app, each with its own progress, switched with a 4-digit PIN.
- One-page formula and summary sheets per chapter, downloadable as PDF.
- Moderation: name and group-name filter, "report a user", warnings and blocks from admin (`students.block`).
- Simple A/B switches: a feature can be shown to a percentage of students, and the success dashboard (task 1.12) compares the two groups.

**Tests:** profile isolation; PDF generated; filtered names refused; experiment split is stable per student.

### 2.13 Cost dashboard and sponsors

- [x] Done

**Build:** the admin dashboard shows daily cost by line: AI calls per feature (tokens × price set in settings), SMS sent (count × price), and a monthly server cost entered by the owner; cost per weekly active student. Sponsor credit: a track page can show "Supported by <sponsor>" (logo and link), never inside practice screens and never on Class 1–5 pages.

**Admin:** prices and sponsors (`settings.edit`).

**Tests:** cost sums; sponsor credit hidden where not allowed.

## Work for the owner and content team (not code)

- [ ] Madrasah, English skills, IELTS, agriculture and IBA content to the coverage targets before each track is switched on.
- [ ] Recruit teachers for the first 20 schools as ambassadors.
- [ ] Apply for education grants and approach CSR sponsors.

## Out of scope for phase 2

Technical tracks, O and A Level, AI speaking partner, adaptive difficulty, parent view, ask-a-teacher board, video explainers. They come in phase 3.

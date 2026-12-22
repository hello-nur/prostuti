# Phase 3 — Extras (month 10 onward)

**Goal:** reach the remaining students (technical and English medium), add the expensive or data-hungry features (speaking practice, adaptive difficulty), bring in parents, and move to the 2028 curriculum.

**Opens when:** Gate 3 is met (see `README.md`).

Read `README.md` and the earlier phase files first.

## Tasks

### 3.1 Technical tracks

- [x] Done

**Build:** levels and tracks for SSC (Vocational), HSC (Vocational) and HSC (Business Management) under the Bangladesh Technical Education Board, and the 4-year Diploma in Engineering. Start with the shared general subjects (maths, physics, chemistry, English), then the biggest trades. Switch each track on only when the coverage target is met.

### 3.2 O and A Level

- [x] Done

**Build:** English-medium tracks for Cambridge and Pearson Edexcel O Level (IGCSE) and A Level: Maths, Physics, Chemistry, Biology, English, in English and in past-paper style, with marks per part. Add an admission track for the DU Science unit's separate paper for English-medium students.

### 3.3 AI speaking partner (IELTS)

- [x] Done

**Build:** IELTS Speaking practice in three parts like the real test: the student records answers, a speech-to-text model (for example Whisper on Groq) transcribes them, and the AI gives band estimates for fluency, vocabulary, grammar and pronunciation with feedback in Bangla and English. Strict daily limits per student from settings; recordings deleted after scoring unless the student saves them.

**Tests:** limits; deletion; AI and speech-to-text faked in tests.

### 3.4 Adaptive difficulty

- [x] Done

**Build:** questions already store `answered_count`, `correct_count`, `difficulty` and `stats_flag`. A nightly job estimates each question's difficulty and how well it separates strong from weak students; questions nearly everyone gets right or wrong, or that strong students get wrong, are flagged to reviewers. Each student gets an ability estimate per subject; the Daily Dose picks questions just above it.

**Admin:** flagged-question list; turn adaptive picking on per track.

**Tests:** estimates on seeded answer data; flagging; Daily Dose selection.

### 3.5 Parents and analysts

- [x] Done

**Build:** parents link to a child with the child's code (the `guardian_phone` column on `students` exists); they get a read-only weekly summary (streak, chapters mastered, mocks) by SMS or a link, and never see other students. Analyst role (task 0.2) gets CSV exports of the success measures without personal data.

**Tests:** linking needs the child's code; parents see only linked children; exports contain no names or phone numbers.

### 3.6 Ask a teacher and video explainers

- [x] Done

**Build:** a moderated question board per subject where approved teachers answer students' questions; answers can be turned into concept cards. Each topic can link a short video explainer (YouTube link or uploaded), shown under the concept card.

**AI answers:** the AI tutor answers each new question and a second AI reading checks it; only a checked answer is shown, marked as AI. Unsure answers wait for staff as hidden drafts. Teachers can still answer, and correct or confirm an AI answer. Admins switch AI answers off on the same page.

**Admin:** moderation queue (`support.handle`); video links on the Syllabus screen.

### 3.7 Move to the 2028 curriculum

- [x] Done

**Build:** add the 2028 curriculum as a parallel catalog version (task 0.4), map existing chapters and questions that still apply, and move each class to the new version in the year its students start it. Students only ever see their own version.

## Work for the owner (not code)

- [ ] Partnerships with polytechnic institutes and English-medium schools for content.
- [ ] Yearly review of the whole plan against the success measures.

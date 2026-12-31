# Product

<!-- impeccable:product-schema 1 -->

> Written from the repository and the owner's brief without an interview: the owner asked to finish without more questions. Facts marked *(inferred)* need the owner's confirmation.

## Platform

web

## Users

- **Students in Bangladesh** preparing for school and board exams: Class 1–8 class tests and annual exams, SSC (Class 9–10), HSC (Class 11–12), and university, medical and engineering admission tests. Most study on a phone, in Bangla and English. *(Device and language mix inferred from the Android app and the bilingual copy.)*
- **Parents and guardians** who check whether the site is trustworthy and free before their child signs up. *(inferred from the owner's brief: "everyone should like it")*
- **Teachers and reviewers** who write and check questions in the admin panel (staff accounts).

## Product Purpose

Prostuti is a free exam-preparation platform, with two optional paid plans that only add to it: chapter-by-chapter MCQ practice with the answer and explanation after each choice, timed mock tests with optional negative marking, creative questions (CQ), live and model exams with ranks, board results, notices, bookmarks, progress, and an AI tutor and AI-made practice. It runs on the web and as an Android app that works offline and syncs to the same account.

Success: a student who lands on the site understands within seconds that it is free, that it covers their class or exam, and signs up with their mobile number.

## Positioning

- Free to study for every student. Prostuti Plus (students from Class 6 up) and Teacher Pro add extras and take nothing free away; Class 1–5 students are never sold anything.
- Questions show where they come from: a label marks the AI-written ones. Students see no "not checked" badge, because it cost their trust; staff see each question's review status in the admin panel. Most are not teacher-checked yet, so never claim they are. Students can report a mistake in one tap.
- One account across the web and an offline Android app.
- Covers Class 1 through HSC and admission in one place, in Bangla and English.

## Operating Context

Students sign up with a mobile number and password (default), or with Google or an SMS code when admins turn those on. Admins control registration, SMS verification and email verification from Admin → Settings. The question bank is seeded from the Android app's built-in bank (about 880 published questions at the time of writing) and grows through the admin panel.

## Capabilities and Constraints

- Stack: Go (Laravel for Go) with Inertia v3, React 19, TypeScript and Tailwind v4. Pages live in `resources/js/pages/`.
- Fonts load from fonts.bunny.net: Inter and Hind Siliguri (Bangla).
- Live numbers on the marketing page must come from the database (subjects, chapters, published questions), never invented.
- Each section of the front page has a realistic, live 3D scene of its own (`resources/js/world/`, three.js): a study desk whose pencil fills the answer sheet as the visitor answers, a chemistry bench, a museum hall with an object for each class, a chess table, an open book under a magnifying glass, and the Earth. Never cartoon-like: scanned objects and light calculated in Blender (`scripts/scenes/`). A scene loads when its section comes near and is freed when it is far. A slow phone gets fewer pixels, not a picture; a picture of the scene stands only until it runs, without a graphics chip, or on a data saver until the visitor asks for 3D. Lamp, scans and Earth need the credit line at the end of the page.
- Visitors can practise on the front page without an account: by default 3 rounds a day of 5 questions, or 10 against a 60-second clock, set in Admin → Public pages. Their answers move into the account they make. It uses no AI, because the site's AI key has a small limit that everyone shares.

## Brand Commitments

- Name: **Prostuti / প্রস্তুতি**; logo mark is the Bangla letters "প্র" in a rounded square.
- Bilingual voice: plain, warm and encouraging; Bangla and English side by side.
- Existing app palette: deep green primary with light and dark themes (see `resources/css/app.css`).

## Evidence on Hand

- Real: subject, chapter and question counts in the database; the feature list above; the free model, and the plan prices an admin set.
- Absent: testimonials, results statistics, named teachers, press, partner schools. Do not invent any of them. Photos of people on the marketing page are illustrative, not real Prostuti students or teachers, until the owner supplies real ones.

## Product Principles

1. Free and honest: no fake numbers, reviews or urgency.
2. Phone first: everything works on a small screen with a slow connection.
3. Bangla and English are equals.
4. Practice is the product: show real questions, not slogans.

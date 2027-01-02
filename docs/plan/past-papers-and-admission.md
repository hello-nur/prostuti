# Past papers and admission

Step 2 of the website upgrade. Website only: the Android app follows once the web is finished. Build one part at a time and wait for the owner's go-ahead before the next.

## Tasks

### P.1 Exam calendar

- [x] Done

**Build:** circulars carry the admit card, exam and result dates, the exam time and a "may change" mark. Students see the exams for their group at `/exam-calendar` in date order, press "I will sit this", and Home counts down to the nearest one. Followers are reminded on the admit card day, some days before the exam, the day before, and on the result day, and are told when an exam date is announced, moved or withdrawn.

**Admin:** Circulars (dates, followers, copy for another unit), Notifications (days before the exam; 0 turns all exam reminders off), Student portal (show or hide the page).

**Tests:** groups and order, following, date order errors, one reminder each to followers only, messages after a date change, the menu.

### P.2 Whole past papers

- [x] Done

**Build:** at `/papers`, choose an exam, a board or university and a year, then read the paper, practise it, or sit it with a timer. Questions keep the paper's own order. Only papers that staff published, with an approved question, show. Nothing is published by itself. A paper belongs to one subject, or to a group when it covers several subjects (a university unit, BCS, bank).

**Admin:** Past papers (details, time, negative marks, rights, questions and their places, publish or hide) and Past paper import from the paper's page, with a chapter for each question. Student portal shows or hides the menu page.

**Prepared papers:** a paper that was typed up and solved elsewhere goes up as one `.json` file with "Upload a prepared paper" on Past papers (`POST /admin/paper-drafts`). The file is checked whole, and the paper is made with its rights pending. Only staff can read its questions until somebody publishes the paper. A question whose answer is in doubt carries a note, stays out when the paper is published, and is approved one by one.

**Publishing:** staff who approve questions press Publish beside a paper in the list or on its own page (`PublishPaper`). This puts its waiting questions on it and approves them, except the doubtful ones and a pack's unchecked ones. A paper with no permission on record gets the rights status `no_permission`, so the record never claims more than we have, and its public page names the source. Hide takes the paper down (`TakeDownPaper`), and without permission its questions leave practice too. A paper whose owner refused (`denied`) cannot be published. Uploading the same `source_key` again replaces the questions that still wait. `server/actions/paperdrafts.go` names the fields. Never commit such a file: this repository is public and the questions belong to whoever set the paper.

**Tests:** choices, order, timed sitting and score, going back to an unfinished test, hiding, papers across subjects, import, places, merging, and prepared papers in `server/tests/feature/paper_drafts_test.go`.

### P.3 Public past-paper pages

- [x] Done

**Build:** a page for each approved paper that search engines can find, with every answer free and no sign-in.

### P.4 NCTB book links

- [ ] Done

**Build:** each class page links to the official NCTB books. Links are managed from the admin panel.

### P.5 Board notices, routines and question papers

- [x] Done

**Build:** at `/official`, students see what the education boards publish: notices, exam routines, and question papers with any official sample answers. The server reads the boards' own pages every three hours and keeps only titles and links; files open on the official site. A student sees their own class's items and can show every class. Sites that programs cannot read are listed as links. Marking guides written for examiners are hidden unless staff show them for that source. Past SSC and HSC board papers on other study sites are listed by year and subject for the student's group, each naming its source and the boards it has. The checked list is `server/database/seeders/data/paper_links.json`; `db:seed` adds what is missing and never changes a row that staff edited or hid.

**Admin:** Board notices (which pages are read, check one now, why a page failed, hide an item or move it to another tab; add, correct or hide past papers on other sites). Only `.gov.bd` pages can be collected from.

**Tests:** reading the boards' layouts, what is kept or left out, classes, sites that refuse, the admin's changes and permission.

### P.6 Admission section for HSC students

- [x] Done

**Build:** at `/admission`, HSC and admission students prepare for university in Bangla only. They see the units, those that test their own group's subjects first, and search by university or unit. A unit's page has practice by subject and chapter, past questions by session, and a mock test where the student ticks subjects and sets the number of questions, chapters, time and marks cut. The calendar shows each test's dates with a search and filters, and its status is worked out from the dates. "এই পরীক্ষা দেব" puts a test on the student's list, which turns on the Home countdown and reminders.

**Arts groups:** sets from the question bank for the groups `du-b` and `gst-arts`, and for units open to them, leave out AI-written questions, and new questions from real exams come first. The question counts leave them out too. Add a group to `bankOnlyTracks` in `server/models/user.go` once its subjects have enough other questions.

**Past exam badge:** a question that came in a real exam shows a badge such as "RU-2021 · A unit" or "SSC · Dhaka Board 2023" on the website and in the app. It shows only for exams on record: ones staff set under "Asked in past exams" in the question editor, whole papers, and spreadsheet imports. Nothing guesses it, questions the AI wrote never have one, and a running test shows it after it is handed in.

**Past years and likely questions:** students never leave the site for past questions. `server/database/seeders/data/admission_patterns.json` holds, for a past paper's address, how many questions it asked from each chapter number of each subject (0 is the whole subject). The page shows each counted year as a test in that year's proportions, and "সম্ভাব্য" lists the chapters asked most, recent years weighing more. The questions are Prostuti's own and the page says they are not the original paper. A chapter with too few questions is filled from the same subject. Arts units still leave out AI-written questions. A year nobody has counted is not shown. To add one, add its counts to the file; a deploy fills in only papers that have none. Whole original papers show above these when staff publish one.

**Sources:** exam dates are only those read on the universities' own admission sites, and each links to the site. Prostuti keeps a past paper's address, session, source name and chapter counts, never its questions, except those of a whole paper that staff published. The counts are close, not exact. The addresses are for staff only. A university whose dates could not be confirmed is left out.

**Admin:** Admission units (subjects, groups, mock test settings, official site, past question links and which are counted, show or hide) and Circulars (choose the unit a date is for). Student portal shows or hides the page.

**Tests:** every seeded unit and link, deploys that keep staff changes, practice and mock tests in Bangla for English version students, limits, the menu by group, admin permission, and a browser run on phone and computer (`tests/browser/admission.py`).

The medical and dental unit has more, in P.9.

### P.7 Board papers in three taps

- [x] Done. Website only.

**Build:** `/papers` starts with SSC or HSC, then the subject, then the year, and opens the real paper on the site that has it, naming the site. It uses the same links as `/official`, now from 2020 to 2026, and starts with the student's own exam and group. Whole papers on Prostuti show below once there are any. The menu shows the page when the group has either.

**Admin:** Board notices, as in P.5. "Boards not noted yet" is for a page whose boards nobody has listed.

**Tests:** own exam and group, the other exam, hidden links and the menu in `server/tests/feature/past_papers_test.go`; the three taps on phone and computer in `server/tests/browser/board_papers.py`.

### P.8 Job circulars

- [x] Done

**Build:** `/jobs` lists the job circulars by category, in tabs for open, opening soon, closed and all, with a search over posts and organisations. The one closing soonest is first, and its color shows how little time is left. A circular's page has the vacancies, pay, qualification, age limit and fee, every date, the list of posts, how to apply, the official notice and the free practice for that exam. It is for visitors and students, in Bangla and English. The app's Circulars screen shows the vacancies and opens `/jobs`. A job circular that names no group is shown and reminded only to students who prepare for jobs.

**Admin:** Circulars, with Job for its kind, has the job fields and the categories (`circulars.manage`). Public pages turns `/jobs` off together with `/circulars`. Its search words are under Search and AI.

**Tests:** categories, tabs, search, both languages, who is reminded, permission and audit in `server/tests/feature/jobs_test.go`; posting and finding one on phone and computer in `server/tests/browser/jobs.cjs`.

### P.9 Medical and dental admission

- [x] Done. Website only, apart from the ready-made test and the new subject, which the app gets through the API.

**Build:** the unit `medical` at `/admission/medical` covers MBBS and BDS, which have had one test since 2025-26. HSC Science and medical admission students have it in the menu as "Medical and dental". Besides what every unit has, it offers:

- **The real test in one tap:** 100 questions in 75 minutes with 0.25 cut, and as many from each subject as the circular gives (`split` on `admission_units`). The likely questions follow the same split. Any unit whose circular gives a split can have this: staff type it in Admission units.
- **Real past questions:** 505 Biology questions of MBBS, BDS and Armed Forces Medical College tests, by test and session. Other units get the same list as soon as they have questions with the unit's institution, unit and year on record.
- **Information:** marks, who can apply, a merit score calculator and the seats of the 40 medical colleges and 9 dental institutions. These are in `server/resources/js/components/MedicalAdmission.tsx`.
- **A new subject, `med_hum`:** the circular's part on professional aptitude and human qualities, with 60 questions written by Claude.
- **A public guide** at `/guides/medical`.

**Each year:** when the Directorate General of Medical Education publishes the new circular, compare the unit's questions, minutes and split, `MedicalAdmission.tsx`, the guide, the ready-made test and the exam date with it. The circular gives general knowledge, aptitude and human qualities 15 marks together. Dividing them 6, 4 and 5 is our guess from the 2026-27 paper.

**Sources:** the facts are from the circular of 25 November 2026. The past questions are from BanglaMedQA (CC BY-SA 4.0), see `question-pools.md`. No openly licensed Chemistry, Physics, English or general knowledge questions of these tests were found, so the page says it has Biology only.

**Tests:** `server/tests/feature/medical_admission_test.go`, and the medical part of `server/tests/browser/admission.py`.

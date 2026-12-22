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

**Build:** at `/papers`, choose an exam, a board or university and a year, then read the paper, practise it, or sit it with a timer. Questions keep the paper's own order. Only papers with authorized reuse rights, a published switch and an approved question show. A paper belongs to one subject, or to a group when it covers several subjects (a university unit, BCS, bank).

**Admin:** Past papers (details, time, negative marks, rights, questions and their places, publish or hide) and Past paper import from the paper's page, with a chapter for each question. Student portal shows or hides the menu page.

**Tests:** choices, order, timed sitting and score, going back to an unfinished test, hiding, papers across subjects, import, places and merging.

### P.3 Public past-paper pages

- [ ] Done

**Build:** a page for each approved paper that search engines can find, with every answer free and no sign-in.

### P.4 NCTB book links

- [ ] Done

**Build:** each class page links to the official NCTB books. Links are managed from the admin panel.

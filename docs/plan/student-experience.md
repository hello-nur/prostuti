# Student experience — make the student portal friendly and consistent

**Goal:** a student who has never used Prostuti signs up, knows what to do next on every screen, and comes back the next day. Every student screen looks and behaves like the same app, on a phone first.

**Runs alongside:** phases 1–3. These tasks come before new features: Gate 2 and Gate 3 are both day-7 return rates, and those depend on the first week feeling easy.

Read `README.md` first. Every rule there applies (admin first, two languages, app and web together, tests, Definition of done).

## What the audit found (21 December 2026)

The site was run locally with the seeded question bank. A new student was signed up and every student page was opened at phone size (390 × 844) and on a laptop (1366 × 850).

**Fixed in the same pull request as this plan:**

- My tests listed an opened but unanswered Daily Dose as "0/0 correct". It now says "Not started".
- Home and Progress counted every opened set as a test taken, so a student who answered nothing saw "2 tests taken". Only sets with an answer, or submitted ones, count now.
- Home said "Your Daily Dose is ready · Start" after the student had already started it. It now says "Finish your Daily Dose · Continue".
- AI practice, the AI tutor and the AI tools on Home showed a working form when AI had no key or had spent its monthly budget, so students filled it in and got an error. They now show "turned off" whenever AI cannot answer.
- The weekly league read "1 students … until Saturday, 00." and "Top 100%" with 0 XP. It now reads "1 student … until Saturday 12:00 am" and shows "–" until the student earns XP.
- On a running test the title was cut to "Moc…" on phones. The title now has its own line.
- On Your profile, the school picker sat above the page heading, and pressing Enter in its search box saved the whole profile form. The heading is first now, and Enter only searches.
- The public Learn and Circulars pages wrapped the logo and the "My home" button onto two lines on phones.

**Still open (the tasks below):**

| # | What a student sees | Where |
| --- | --- | --- |
| 1 | Two different home pages: Home (`/dashboard`) and Daily Dose (`/today`) both show the streak, and Home's "Study" list repeats the menu. | Home, Daily Dose |
| 2 | Text is doubled on most pages ("Inbox · ইনবক্স", "Save · সংরক্ষণ"), but some pages are English only (Exams, Board questions, CQ, AI practice, Saved questions, Home). Bangla subtitles are often 11–12 px and hard to read. | Everywhere |
| 3 | During a timed mock test the tab bar and header stay active, so one tap leaves the test, and the tab bar highlights "More" instead of "Mock test". Submit uses the browser's confirm box. | Running test |
| 4 | Signed-in students on Learn, Circulars and the 404 page get the public website header, not the app header and tab bar. | `/learn`, `/circulars`, errors |
| 5 | Empty pages give no next step: "No tests yet", "No creative questions here yet", "No help articles yet", Exams says it has no exams twice. | Many |
| 6 | Onboarding: the "I am preparing for" tabs scroll sideways and cut "BCS and jobs" off; seven "soon" groups are mixed in with the open ones; the tab bar shows four items here and five everywhere else. | First visit |
| 7 | Progress reads "★ 0 · 0 strong · of 11" per subject; the week strip shows dots with no meaning. | Progress, Daily Dose |
| 8 | Help has no articles at all, so new students cannot find out how streaks, XP, freezes or negative marking work. | Help |
| 9 | The league shows a one-person table to the first students of a group. | Leaderboard |
| 10 | Fonts load from fonts.bunny.net; where that host is slow or blocked, Bangla falls back to the system font. | Every page |

## Tasks

Do them in this order. S.1 to S.5 should be done before inviting students at scale.

### S.1 First-run journey

- [x] Done. The checklist's texts and switch are in Admin → Student portal. The menu waits until a group is picked, so onboarding shows one thing to do.

**Build:** one guided path from sign-up to the first right answer. Onboarding shows the open groups as a grid that fits a phone (no sideways tabs) and puts groups that are not open yet under one "Coming soon" line. After saving, a "Getting started" card on Home lists four steps with ticks: choose your group, take the placement test (or skip), finish your first Daily Dose, pick your school. The card goes away when all are done or the student closes it. The tab bar is the same on every page, onboarding included.

**Admin:** switch the card on or off and edit its step texts (Bangla and English) in Admin → Study settings.

**Tests:** a new student sees the card; each step ticks itself; closing it is remembered. Browser check of onboarding at 360 px wide.

### S.2 Focus mode for tests

- [x] Done

**Build:** while a mock test, exam or placement test runs, hide the tab bar and the header menus, keep only the title, the timer, answered count and Submit. Add a question grid (tap a number to jump, answered ones filled). Leaving the page asks first. Replace `window.confirm` with an in-page dialog that says how many are unanswered and what negative marking will cost. Practice and the Daily Dose keep the normal layout. The tab bar highlights Mock test for a running mock.

**Tests:** browser check that the tab bar is hidden during a mock and back after submitting; the dialog shows the right count.

### S.3 One app header everywhere

- [x] Done. Signed-in students on Learn and Circulars get the app's bottom menu in their language, with Study or Exams lit; error pages already used the app layout. Every student page lights its menu place, including the book reader, a practice set, a mock and an exam.

**Build:** a signed-in student who opens `/learn`, `/circulars` or an error page gets the app header and tab bar, so they never seem to leave the app. Signed-out visitors keep the public pages unchanged (they are for search engines). Fix the tab bar's active tab for Daily Dose, My tests and a running test.

**Tests:** signed-in and signed-out requests to `/learn` render the right header.

### S.4 A shared page kit

- [ ] Done. Started: `EmptyState` is on every student page that can be empty; the other shared parts remain.

**Build:** small shared components in `resources/js/components/`: `PageHeader` (title, one-line help, main action), `EmptyState` (icon, sentence, one button to the next step), `StatTile`, `Section`. Move every student page onto them, so headings, spacing and empty states match. Every empty state gets an action, for example "No tests yet" → "Start a mock test", "No saved questions" → "Practise a chapter". Remove the duplicate empty message on Exams.

**Tests:** existing feature tests pass; browser check screenshots of all student pages at 390 px.

### S.5 Hide what students cannot use

- [x] Done. Admin → Student portal has a switch for each menu page (automatic, always show, always hide) and the smallest league to show.

**Build:** a feature that is switched off, has no content for the student's group, or needs more people is hidden from menus instead of showing an empty page: AI tools when AI is off (the menu entries too, not only Home), Current affairs for school groups, the league until it has at least 5 students (show the national board instead), quests when none run. Admin keeps the switches; the thresholds live in settings.

**Tests:** menus and pages for each case.

### S.6 One language at a time

- [x] Done for the website. The app's screens follow in S.11. The English sentence in a page is its key, so `en.ts` is not needed; `resources/js/lang/bn.ts` holds the Bangla and `server/lang` the messages.

**Build:** students choose Bangla or English once (onboarding, profile and a switch in the account menu). Store it on the user, send it with `/api/v1/me` as a new field, and show student pages in that language only, instead of "English · বাংলা" side by side. Keep subject and chapter names in both where the board uses both. Move student text into one dictionary per language (`resources/js/lang/bn.ts`, `en.ts`) so nothing is translated twice. Bangla body text at least 15 px.

**Admin:** default language for new students in settings.

**Tests:** the preference saves and is returned by the API (older apps ignore the new field); a browser check of three pages in each language.

### S.6b Bangla version and English version

- [x] Done

**Build:** each student studies in the Bangla or the English version of the curriculum, Bangla by default, chosen on the first screen, the profile or the subject page. It is separate from the menu language. A question keeps one answer key and has its text in both versions; chapters have a name for each. Practice, tests, Daily Dose, the bank, saved questions and mistakes come in the student's version, and new questions without that version wait until staff add it. Subjects such as Bangla, English and the job exams are the same in both.

**Who has it:** only Class 1 to 12 (primary, junior, SSC and HSC) can choose the English version. Every other group, such as job exams, BCS and admission, studies in Bangla and sees no switch. NCTB's English textbooks have the same chapters in the same order as its Bangla ones, but their own wording and page numbers. So English text is taken from or checked against NCTB's English book, never only translated from ours. Bangla comes first.

**Admin:** the question editor has an "other version" part with an AI draft button, the question list finds questions that lack a version, and the syllabus page sets chapter names and the "same in both versions" tick.

**Tests:** the default, switching, the filter, results, marking and the editor.

### S.6c Read a chapter like the book

- [x] Read opens a chapter's own pages of the NCTB textbook.
- [x] A subject without page numbers opens its full book, marked as the full book.
- [x] Page numbers of every NCTB textbook we link, in both versions: 62 subjects, from Class 1 to HSC, with Bangla and English of SSC and HSC.
- [x] A row of subjects on every book and subject page, to switch without going back.
- [x] Our own copy of a book, when its file is on the server, so that reading does not depend on Google Drive's limits.
- [x] Our copies cut into single pages, so that Read loads only the pages a student opens.

**Build:** Read shows the chapter's pages of NCTB's own PDF inside the site, from its first to its last page, counted from 1. It never downloads the whole book: a page needs a few hundred kilobytes, fetched in small parts straight from NCTB's Google Drive, or through our server when a browser cannot. When the book's file is in `storage/app/private/books`, for example `ssc_bio-bn.pdf`, everything comes from that copy instead and Google Drive is not asked. The worker cuts each copy into one small PDF per page (`storage/app/private/book-pages`), and Read then loads one such file for each page, and the next page ahead: about a quarter of the time of reading parts of the whole file. Pages rather than chapters, because the pages of a chapter together are as large as a chapter file, the first page shows sooner, and staff can change a chapter's page numbers without anything being cut again. Until a copy is cut, and when it cannot be, the whole file is read in parts. When Google Drive holds a book back because too many people opened it, Read says so and offers to try again. It always opens at the chapter's first page, offers "Continue from page" for the last page read, and follows the student's version, or opens the other version's book when only that one is known. A chapter with a published text of our own opens as that text, lesson by lesson, and a button changes to the textbook's pages; the pages come first only when the text is not in the student's version. Otherwise its button says "Full book" and opens the subject's whole textbook in Google Drive's viewer, and the subject page says that reading by chapter is coming. The Books menu is a bookshelf with each textbook's cover. A book opens at its contents: the chapters, and the lessons of each chapter that has a text. A lesson is a `## ` section of the text in Admin → Reading. The whole PDF is a link beside the cover. Admin → Reading has the AI write lessons for one chapter or for every chapter of a subject that has no text (`server/jobs/write_lessons.go`, one chapter at a time): it reads the chapter's pages when nobody did yet, writes from its notes and saves a draft. Students see it only after a person has checked and published it, and questions are not written from it before that. It counts in the pools' monthly token limit. One lesson is one page, with the list of lessons beside it, and the browser keeps which ones a student has read. A text can hold activities beside the idea they explain, written as data between ```` ``` ```` lines (`server/resources/js/lib/bookText.ts`): `steps` has a tab for each step of a process, `try` shows what comes of each choice, `slider` changes a picture with a value, and `tap` has places to tap on a picture. Every chapter of SSC Chemistry has such activities, as drafts for staff to check. Drawings open as pictures, so a script in one never runs. The AI writes only `steps` so far.

**On a phone:** a page always fits the width of the screen, also after the phone is turned. The first step of + takes the margins off, so the text fills the screen. A swipe turns the page, unless a zoomed page has more to show on that side, and pinching draws the page again so it stays sharp. The page starts within the top quarter or so of the screen: the row of subjects names the book, the versions are called only Bangla and English, and the header scrolls away when the phone is held sideways.

**Chapters:** a subject's chapters follow the contents page of its book, in number and name. Bangla and English have one book for both versions, so their chapters have one name. In SSC and HSC each of their books is a subject of its own, as the exam papers are: 1st Paper and Sohopath for the level, and one 2nd Paper (Grammar) subject that SSC, HSC, admission and the technical groups share, with NCTB's class 9 and 10 grammar books. A subject added to the syllabus joins the groups that already exist when the seeder adds it, in the syllabus's order, or last in a group whose subjects staff changed. NCTB publishes only Bangla, English and ICT for HSC; private publishers write and sell the other HSC books, so those subjects have no textbook here without a publisher's permission. `chapters.book_bn_from`, `book_bn_to`, `book_en_from` and `book_en_to` count from the first page of the PDF, not as printed. They were checked against the pages themselves, because a contents page can be wrong. A starter chapter that the book does not have keeps its questions and comes last. The Android app keeps the numbers it was released with, in `chapters.app_number`.

**Rights:** the books are NCTB's. Every page of a book names NCTB as its source and links to its original file. Whether to keep copies is the owner's decision, made book by book in Admin → Textbook files. Our own chapter texts are in our own words with our own drawings or free ones.

**Admin:** Reading shows which chapters have pages; Textbook pages sets a whole subject at once, with a preview. Textbook files lists every book with its link and file name, 20 on a page, with a search and filters over all of them, shows which ones this server keeps and which are cut into pages, and uploads or removes a copy. A new textbook address clears that book's page numbers and removes its copy. Starter pages live in `server/database/seeders/data/book_chapters.json` and never replace what staff set. Starter texts live in `server/database/seeders/data/reading/<subject>/<chapter>.<version>.md`; only the ones in `checkedReadings` are published. `docs/writing-lessons.md` says how to write one, and `npm run lessons` checks them. A later version of a file replaces the text on the site, also when it is published, until staff write in it in Admin → Reading; the page then offers the file's text.

**Tests:** the pages, versions, own texts, chapter numbers for the website and the app, the seeder, the admin page and permissions.

### S.7 Merge Home and Daily Dose

- [x] Done. The XP rules open under the Daily Dose on Home until the Help articles (S.9) exist.

**Build:** Home becomes the one place to start: the Daily Dose card (start, continue or done, with the streak), mistakes due today, the next live exam or board exam countdown, "continue where you left off" for an unfinished test, then subjects. `/today` keeps working but points to Home; the XP rules move to a Help article. Drop the "Study" list that repeats the menu.

**Tests:** the Home props for a new, a started and a finished day; `/today` redirects.

### S.8 Progress students can read

- [x] Done. Progress shows each subject as "3 of 11 chapters mastered" with one bar, explains Strong and Mastered with the numbers set in Admin → Study settings, and lists the weakest chapters with a Practise button. Home's week shows ❄ on a day a streak freeze saved.

**Build:** per subject, "3 of 11 chapters mastered" with one bar, then weak chapters with a "Practise" button. The week strip shows a tick for done days and a snowflake for a freeze day. Explain "Strong" and "Mastered" once, under the heading.

**Tests:** progress props with seeded answers.

### S.9 Starter Help articles

- [x] Done. `database/seeders/help.go` adds ten articles to an empty help centre; Help has search and opens an article from `/help#slug`. "?" links sit on Mock test, the league and Saved questions, and "More in Help" under the streak rules on Home.

**Build:** a seeder with ten short articles in both languages: what Prostuti is, choosing your group, Daily Dose and streaks, streak freezes, XP and leagues, mock tests and negative marking, saving and printing questions, reporting a wrong question, using the app offline, changing your group or password. Each student page links its article with a small "?" next to the heading.

**Admin:** articles stay editable in Admin → Help.

**Tests:** seeder runs twice without duplicates; links resolve.

### S.10 Phone polish and fonts

- [x] Done. Fonts come from the site itself (`@fontsource`), buttons and fields are at least 44 px on touch screens with 16 px text in fields, and a page that takes longer than 0.4 s to open shows a grey outline of the page instead of the old one standing still.

**Build:** serve Inter and Hind Siliguri from the site itself instead of fonts.bunny.net; tap targets at least 44 px; check muted text contrast in light and dark themes; loading skeletons on pages that wait for data on slow connections.

**Tests:** a browser check with the network throttled to "Slow 3G".

### S.11 Same changes in the Android app

- [ ] Done

**Build:** bring S.1, S.2, S.6 and S.8 to the `web/` screens through `/api/v1`, using the same language preference and texts.

**Tests:** open `web/index.html` at phone size, offline, as in the Definition of done.

### S.12 Watch real students

- [ ] Done

**Build:** before inviting students at scale, sit with five students (two school, two SSC/HSC, one admission or job) and ask each to sign up and finish a Daily Dose without help. Write down where each one stops. Add the sign-up funnel to Admin → Success: signed up → saved profile → first answer → came back on day 2 → day 7.

**Tests:** funnel counts on seeded users.

### S.13 A look young students like, and a profile they can change

- [x] Done. Website only; the Android app keeps its look until S.11.

**Build:** Home opens with one green card for today (Daily Dose, streak and the week as answer bubbles), then picture buttons, subjects, what is left to do today, and the week's top three of the student's league. The five menu groups stand at the side on a computer and at the bottom on a phone, and open pages as picture cards. A button in the header switches light and dark; the choice is saved with the account, or in a cookie before sign-in. The profile is split into short parts: details with a drawn picture, class and group, theme and language, parents, password and number, AI key, and data. A new mobile number is saved after its SMS code when the site sends codes, and with the password when it does not. Class and group keep their yearly limit and approval.

**Admin:** Student portal has the theme a new visitor sees first.

**Tests:** theme, picture, password, number with and without codes, and the top three in `server/tests/feature/look_test.go`; the profile parts, picture and dark theme in the browser check.

### S.14 Question screens that look like an answer sheet

- [x] Done. Website only; the Android app keeps its screens until S.11.

**Build:** an MCQ sits on an answer-sheet card with OMR bubbles for its options, and a creative question shows its marks and opens its model answers one part at a time. Practice, the Daily Dose and creative questions show one question at a time, with previous and next buttons and the arrow keys. A running test and a finished set stay one long page. Every set has a question list, beside the question on a computer and over the page elsewhere: each row has its number, right, wrong or answered, a preview with its formulas drawn, and a bookmark. The list can show only what is left, wrong or saved. A creative question in it shows the marks the student's last answer got.

**Tests:** marks in the creative list in `server/tests/feature/cq_marking_test.go`; moving between questions and the list in the browser check.

### S.15 Live battle

- [x] Done, on the website and in the app.

**Build:** a student picks a subject, invites players and starts; everyone answers the same questions at the same time and sees one result. The host invites friends or other students of the same group from a list. The result names the top three and the student's own place, never the bottom. Staff set the switch, the number of questions, the seconds for each, the players and the daily limit under Admin → Study groups.

**Tests:** `server/tests/feature/battles_test.go`; a website student and an app student playing one battle in `server/tests/browser/battle.py`.

### S.16 Find other students

- [x] Done, on the website and in the app.

**Build:** Friends lists other students with "Add friend", those online first, and searches by name, school or college. A request can be cancelled until it is answered. The same list and search invite players to a battle. It shows a name, class, school and who is online, never a phone number, email or picture. Class 1–5 students neither see it nor are in it, a student can hide, a report hides the two from each other, and staff can turn the list off. The friend code stays for finding one exact person.

**Tests:** `server/tests/feature/people_test.go`; the search on the website and in the app in `server/tests/browser/battle.py`.

### S.17 Important chapters

- [x] Done. Website only.

**Build:** staff mark a chapter "Important" or "Most important" in Admin → Syllabus. Students see the label on the subject page and practise those chapters with one button. SSC Physics, Chemistry, Biology, ICT and Higher Mathematics start with labels counted from 15 board papers each, SSC Mathematics from 14, and SSC Bangladesh and Global Studies from 8. The subject page and the creative questions say that these are practice questions, not real board questions, and link to the real papers.

**Tests:** `server/tests/feature/chapter_importance_test.go`.

### S.18 Study groups

- [x] Done, on the website and in the app. Typed posts start switched off.

**Build:** each group has its own page. The leader lets in everyone who uses the code, invites friends, removes a member, hands over, stops a member's posts for 7 days or closes the group. Members do a group practice (the same questions, each in their own time; the top three and the student's own place, never the bottom), open a battle with the group listed first, tick the chapters of the weekly plan, see the days to the exam and the chapters the group finds hard (no names), earn a badge for the weekly goal and get a summary on Friday. They send ready-made messages, and from Class 6 up they can post, comment, react, mark the best answer, share a chapter or a question and send a question to the Ask a question board. Phone numbers, emails, links and rude words are refused. Class 1–5 students join only groups of their friends, never with older students, and never type. A removed student cannot come back with the code.

**Admin:** Community has the switch, typed posts on or off, all limits, the ready-made messages, the words that may mean a student needs help and the help text. It lists the posts to check: reported ones, and those about self-harm, which are hidden at once and reach staff at any hour. Staff see each group's members, find groups that mix ages, remove a member, and close reports so that a paused group can take new members. Permission: `students.edit`. Every decision is in the audit log.

**Tests:** `server/tests/feature/groups_test.go`; a leader on the website and a member in the app in `server/tests/browser/groups.cjs`.

### S.19 Private chats

- [x] Done, on the website and in the app. Typing, photos and files start switched off for students.

**Build:** two friends of about the same age, a teacher and the students of their classes, teachers and staff with admins, admins with any student, and staff with each other can write in private. An admin (permission `chats.answer`) finds a student by name and starts the chat; the student can answer but not start one, sees "Prostuti team" under the name, and staff who check chats can read it. Class 1–5 students write only among themselves and only ready-made messages. Phone numbers, emails, links and rude words are refused in student chats. A message about self-harm shows the writer where to get help and calls staff at any hour. Anyone can mute or stop a chat; a report hides the message, stops the chat and reaches staff. A message shows at once while it is being sent, and can be sent again when the network fails.

**Look:** the chat works like the messaging apps people know. A round button floats in the bottom corner of every page, with how many chats have something new, and opens them. A page with its own bar of buttons at the bottom marks it with `data-bottom-bar`, and the button stands above it. On a phone it covers the whole screen, and on a computer the list and the open chat sit side by side. Messages of one writer stand together under the day, with the time and a tick inside: one for sent, two for seen. A friend who shows themselves to other students has a dot while they are online, and "typing…" shows while the other person writes (`POST /chats/{chat}/typing`, kept in the cache for 7 seconds). A tap on a message offers copy, delete or report; a tap on a photo shows it over the whole screen.

**Online and privacy:** every chat, and each line of the list, shows Online, when the person was last here, or that they hide it. `users.last_seen_at` is noted for everyone, staff too. The gear in Messages opens "My chat privacy": show when I am online, show when I have read a message, and let friends (for teachers: the students of their classes) chat with me. An admin with `chats.answer` always sees the first two. A ready-made message stays in the language its writer sent it in.

**Photos and files:** students send photos and PDFs, teachers and staff also Office files and text. A photo is drawn again, so it does not carry the place it was taken. Everything is on the private disk, outside the backups, and only the two people can open it. After 24 hours nobody can open it, and a job that runs every five minutes deletes it. A reported file stays until staff check it, for 7 more days at most, and only they can open it.

**Admin:** Settings → Chat has a switch for each kind of chat, for typing, for files and for keeping reported files, and separate limits for free students, premium students, and teachers and staff: messages and files a day, largest file, and how long files and messages stay (messages stay for good at first). `users.premium_until` decides who has premium; there is no way to buy or give it yet. Staff who check chats read reported messages and all other chats that say so, and every look is in the audit log. Permissions: `chats.check`, `chats.answer`.

**Changing a message:** the writer can change a message until the other person has seen it; it then says "edited", passes the same checks as a new one, and staff who check chats still see its first words. Nothing sent to someone who hides what they read can be changed, except by an admin, because a refused change would give it away. Times show AM or PM. On a phone the round chat button is not shown while answering questions one by one.

**Who sends files:** Chat settings has tabs: who can chat, photos and files, chosen people, limits, safety and ready-made messages. Admins (`chats.answer`) have their own switch and limits (`admin` in the chat rules), and whoever they write to can open what they send, even with files off for that person. For one student or teacher an admin sets "can send" or "cannot send", with limits of their own (`chat_allowances`); that comes before the rules for everyone, and "can send" also lets them type. The kinds of files are set for students and for staff. Class 1–5 students never type or send files; a switch, off at first, lets admins type and send files to them.

**Admins read every chat:** staff with `chats.check` read all chats under Chat checks, and every look is in the audit log. Settings → Chat has the switch "Admins can read every chat" (on at first). Each chat says so to its people. A message is opened to staff (`chat_messages.staff_open`) only when its writer was told: the website always tells, the app sends `told`, and messages from before this, or from an older app, stay private unless reported. The chat page links staff to the settings and to this list.

**Tests:** `server/tests/feature/chats_test.go`; a student on the website, a friend in the app, a teacher and an admin in `server/tests/browser/chats.cjs`.

### S.20 Leaderboard with a podium, and the week's race on Home

- [x] Done. Website only; the Android app keeps its own league and ranks screens.

**Build:** the leaderboard opens with a green board: the time left in the week, the student's own place, how many more right answers (or XP) pass the place above, and the top three on a podium. Below are everyone else, a race between districts and last week's top three. A week with no scores shows three open places and links to the pages that earn right answers. Home has a race card in place of the old top three: a lane for each of the top three and for the student, linked to the leaderboard. It shows the student's league once that is large enough, and the national board before that. The place above is given by number, never by name. Class 1–5 students see no names and no race card.

**Admin:** Student portal hides the leaderboard from the menu, and the race card with it. The smallest league to show stays there too.

**Tests:** `server/tests/feature/look_test.go`, `exams_test.go` and `leagues_test.go`; the race card's link in `server/tests/browser/smoke.py`.

### S.21 Study groups that feel like a social group

- [x] Done, on the website, in the admin panel and in the app. Photos and files start switched off.

**Build:** each group has a cover, a picture and a key of eight characters that no other group has; the cover shows the key as filled bubbles of an answer sheet, so two groups with one name look different. A private group is found by nobody and the leader lets each student in. A public group is listed under Study groups, and students of about the leader's age join at once; the posts show only to members. The leader writes the rules, and members agree to them before they post, again after each change. Posts can wait for approval, which starts on in a new group. The leader can name moderators, who approve posts, let students in, pin and delete posts, stop a member's posts for 7 days and remove a member. Members put photos and PDFs on their posts; a photo is drawn again, so it does not carry the place it was taken. Files in a public group always wait for approval. Class 1–5 students never see public groups or files.

**Admin:** Community has switches for public groups and for photos and files, files a day and the largest file for free and premium students, the most files on a post, and the days before a file is deleted. Each group in the list can follow that switch, always have files or never have them. Staff search groups by name or key, and ban a group with a reason its members see, or lift the ban. Permission: `students.edit`. Every decision is in the audit log.

**Language:** a typed post or comment shows to everyone exactly as it was written. A ready-made message stays in the language its writer sent it in.

**Tests:** `server/tests/feature/open_groups_test.go` and `groups_test.go`; a leader, a member and staff in `server/tests/browser/groups.cjs`.

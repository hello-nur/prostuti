# Question pools: new questions for every chapter

**Goal:** a student who practises or tests a chapter gets different questions each time, without an AI call for each set.

## Where a set comes from

The student chooses on the subject page.

**Chosen for you** (the default, no AI call), in `server/actions/sets.go`:

1. Practice: up to 3 in 10 are earlier mistakes that spaced review brings back today. A test has none.
2. The rest are questions the student has never met. Practice takes twice as many from chapters that are not strong yet.
3. Difficulty in practice follows the student's level in the chapter, from 40% easy and 10% hard for a new chapter to 10% easy and 50% hard for a mastered one, easy ones first. A test is 30% easy, 50% standard and 20% hard.
4. When no new question is left, earlier mistakes come first, then the ones met longest ago.

**Waiting.** Everything a student asks the AI for (sets, photos, marking, IELTS scores, tutor answers) is in one list, `server/actions/aiqueue.go`. Every page shows it with the place in the queue and the time left, so the student can leave. When a request is done or has failed they get a notification, which counts as read once they open the page. The clock of an AI test starts when they open it.

**Made by AI** (`server/jobs/write_set.go`), up to 10 questions from the AI practice page and 30 from the test page, on the student's own Groq key (`server/actions/aiaccess.go`). Without one nothing is sent to AI, and the page shows how to get a free key. There is no daily limit on an own key. An admin can share the site's key with students in Settings → AI for students; it is off to begin with, and the daily limits there count only for it.

1. AI-checked questions of the same chapter, difficulty and language that the student has not met go in at once.
2. The AI writes the rest in batches of 3 to 5, up to three side by side. A second call solves each question without its key and says how hard it is. A wrong key or a clear miss in difficulty is dropped.
3. A practice opens with its first questions while the rest are written. A test shows its progress first.
4. After 4 minutes the set goes out with what it has, filled up from the question bank at the same difficulty. The page says so when it is short.
5. The new questions also go to the review queue.

Photos are only copied into text by the photo model, one at a time, because Groq's free plan refuses photo calls that could write over 1,000 tokens. A text model then explains or marks.

## How a chapter stays stocked

Admin → Question pools (`ai.settings`) switches subjects on. Every ten minutes the scheduler orders questions for the chapters that are short of their goal, first those that have students and fewer than 10 questions (`server/actions/pools.go`), and the queue writes them (`server/jobs/fill_pool.go`):

1. The AI writes multiple-choice or creative questions in Bangla from the chapter's saved text, published or draft, or else from the AI's notes on its textbook pages (below). English is off (`poolsInBothVersions` in the same file) until it is written from NCTB's English books, not translated from the Bangla. A chapter with neither is not filled. Each multiple-choice question comes with the sentence that proves its answer.
2. Code drops incomplete ones, ones whose proof is not in the text, ones that point at a text or figure, English words in Bangla letters, and near-duplicates.
3. A second AI call answers each without seeing the key. Only questions where both agree are saved.
4. They wait in the review queue, or go straight to students when "Show to students after the AI check" is on.

A chapter's goal grows when a student of the last 14 days has fewer unseen questions than "Keep ahead". The monthly token limit stops everything.

Pools use only Groq when it has a key, because Gemini Flash costs about ten times as much. Groq's free plan allows 200,000 tokens a day, about 45 questions, and students share it only while the site's key is shared with them. So pools stop for the day at "Daily token limit" (100,000 to begin with), order at most two chapters at a time, and wait while a student's set is being made.

The server needs both `queue:work` and `schedule:work` running. A plain `queue:work` runs six jobs at once and takes students' jobs first (`server/main.go`).

## Reading the textbook

The same mechanism works for every subject whose book is on Google Drive and whose chapters have their first and last page set (Admin → Reading → pages). When a subject is switched on and a chapter has no saved text, `server/jobs/read_book.go` does this once for the chapter:

1. The server cuts the chapter's pages out of our own copy of the book (Admin → Textbook files), or downloads the book from Google Drive when there is no copy (`server/books/books.go`). A downloaded file is deleted after two days.
2. Gemini reads six pages at a time and notes down the facts in its own words. Exercises are left out.
3. The notes are kept in `chapter_notes`. Neither students nor staff see them, and the book's own text is never saved, because NCTB owns it.

One chapter is read at a time. A reading that was cut off goes on from the last page read, and one that failed is tried again after six hours: Google Drive refuses a book for a day when it was opened too often. "Read now" and "Read again" in Admin → Question pools read a chapter by hand. New page numbers for a chapter remove its notes, so it is read again. The page shows by itself how many pages are read and questions written, and the result or the error, without a refresh.

Reading needs a Gemini key. `GEMINI_READING_MODELS` in `.env` picks the model, apart from the one students use, and `BOOKS_DIR` where the book is kept meanwhile. Its tokens count in the pools' monthly limit.

Trial with the real AI: run **Server tests** by hand in GitHub Actions with `ai_test` set to `TestRealAIWritesFromTheBook`, or `TestRealAIReadsTheBook` to try only the reading.

## Questions written by Claude

SSC Biology chapters 1 to 14 start with questions Claude wrote, 1 to 7 from the chapter texts and 8 to 14 checked against the NCTB book, about 36 multiple-choice and 5 creative ones each. Chapters 8 to 14 are in Bangla only, so students of the English version do not see them yet. SSC Chemistry chapters 1 to 12 have 433 multiple-choice and 60 creative ones in Bangla, checked against the book in the same way, and SSC Physics chapters 1 to 13 have 430 multiple-choice and 65 creative ones. SSC Maths chapters 1 to 9 have 269 multiple-choice and 45 creative ones, in three parts of 2, 4 and 4 marks as on the board's paper; chapters 10 to 17 have none yet. They are text files in `server/database/seeders/data/questions/<subject>/<chapter>.txt`; the format is described in `server/database/seeders/writtenquestions.go`. Merging the pull request is the review: `db:seed`, which every deploy runs, publishes the ones the database never had, so an edit made in the admin panel stays. To change one after it is live, edit it in the admin panel: rewording a question in the file adds a second one.

SSC Biology, Chemistry and Physics also have 1,210 multiple-choice questions from [SSC-BanglaTutor](https://doi.org/10.17632/krn9bzypsn.2) (CC BY 4.0), in `server/database/seeders/data/bangla_tutor/` in the same format. The dataset has 11,257 readable entries, but many have a wrong answer, broken options or a topic outside the SSC book. The likely ones were read one by one; wrong answers, options and wording were repaired where possible, repeats left out, and each kept one has an explanation. All the likely ones in the three subjects have been read. The terms page credits the authors. Each one's source note starts with "SSC-BanglaTutor" and its origin is "import", so they can be found or hidden together.

## Next

- [ ] Creative questions for maths from the pools: three parts of 2, 4 and 4 marks with typeset formulas. Until then pools write only multiple-choice ones for maths.
- [x] Write from the pages of the official book for chapters without a saved text, once each chapter's first and last page are set.
- [ ] Set the first and last page of every chapter in the subjects that do not have them yet.
- [ ] English questions for Class 1 to 12, read from NCTB's English books.

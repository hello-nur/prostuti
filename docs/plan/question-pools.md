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

**Made by AI** (`server/jobs/write_set.go`), up to 30 questions, on the student's own Groq key (`server/actions/aiaccess.go`). Without one nothing is sent to AI, and the page shows how to get a free key. There is no daily limit on an own key. An admin can share the site's key with students in Settings → AI for students; it is off to begin with, and the daily limits there count only for it.

1. Real past exam questions that the site holds, with a board or institution and year on record, fill up to half. Then AI-checked questions of the same chapter, difficulty and language go in, the topics that boards asked most first. The student has met none of them, and no two in a set are nearly the same.
2. The AI writes the rest in batches of 3 to 5, up to three side by side, on the topics that boards asked most (below) and have the fewest questions. A second call solves each question without its key, compares it with the most similar ones the chapter has, and says how hard it is and whether it is on its topic. A wrong key, a doubtful fact, a repeat or a clear miss in difficulty is dropped. Just before saving, it is compared with every question of the chapter once more.
3. A practice opens with its first questions while the rest are written. A test shows its progress first.
4. After 6 minutes the set goes out with what it has, filled up from the question bank at the same difficulty. The page says so when it is short.
5. The new questions also go to the review queue.

Photos are only copied into text by the photo model, one at a time, because Groq's free plan refuses photo calls that could write over 1,000 tokens. A text model then explains or marks.

## What boards asked

The AI looks up real SSC and HSC board papers on the web, one paper once for everyone (`server/jobs/read_paper.go`, `server/ai/papers.go`), with the site's Groq key and Groq's browser search:

1. After a student's set needed new questions, the next paper of that subject is looked for: the newest year first, nine boards, four years back. "Papers a day" on the admin page limits it (3 to begin with, 0 is off). It counts in the "Daily token limit" of question pools, so the tutor and sets keep their share.
2. Only a page that the AI opened and whose title names this exam, board and year, and no other, counts. Some sites put board names on made-up questions, so a tag inside a page does not. When the AI opens the right page and says it has no questions, it is sent there once more. Some pages show a visitor only a few of the questions; then those count.
3. Only the topics are saved, a few words each, with the page's address. The paper's own questions are never saved, because their wording belongs to others.
4. New questions are written on those topics, and the question shows "Topic asked: Dhaka Board 2024" with a link. A running timed test does not show it.

Admin → What boards asked lists the papers and topics (`questions.publish`), where staff open the links and hide wrong ones. Looking for a paper now and the daily number need `ai.settings`. A paper that was not found is looked for again after 30 days, and one whose search failed after a day.

Trial with the real AI: `ai_test` set to `TestRealAIReadsBoardPapers`.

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
3. The notes are kept in `chapter_notes`. Lesson drafts are written from them too (see student-experience.md, Read). Neither students nor staff see them, and the book's own text is never saved, because NCTB owns it.

One chapter is read at a time. A reading that was cut off goes on from the last page read, and one that failed is tried again after six hours: Google Drive refuses a book for a day when it was opened too often. "Read now" and "Read again" in Admin → Question pools read a chapter by hand. New page numbers for a chapter remove its notes, so it is read again. The page shows by itself how many pages are read and questions written, and the result or the error, without a refresh.

Reading needs a Gemini key. `GEMINI_READING_MODELS` in `.env` picks the model, apart from the one students use, and `BOOKS_DIR` where the book is kept meanwhile. Its tokens count in the pools' monthly limit.

Trial with the real AI: run **Server tests** by hand in GitHub Actions with `ai_test` set to `TestRealAIWritesFromTheBook`, or `TestRealAIReadsTheBook` to try only the reading.

## Questions written by Claude

SSC Biology chapters 1 to 14 start with questions Claude wrote, 1 to 7 from the chapter texts and 8 to 14 checked against the NCTB book, about 36 multiple-choice and 5 creative ones each. Chapters 8 to 14 are in Bangla only, so students of the English version do not see them yet. SSC Chemistry chapters 1 to 12 have 433 multiple-choice and 60 creative ones in Bangla, checked against the book in the same way, and SSC Physics chapters 1 to 13 have 430 multiple-choice and 65 creative ones. SSC Maths chapters 1 to 9 have 269 multiple-choice and 45 creative ones, in three parts of 2, 4 and 4 marks as on the board's paper; chapters 10 to 17 have none yet. They are text files in `server/database/seeders/data/questions/<subject>/<chapter>.txt`; the format is described in `server/database/seeders/writtenquestions.go`. Merging the pull request is the review: `db:seed`, which every deploy runs, publishes the ones the database never had, so an edit made in the admin panel stays. To change one after it is live, edit it in the admin panel: rewording a question in the file adds a second one.

SSC Biology, Chemistry and Physics also have 1,210 multiple-choice questions from [SSC-BanglaTutor](https://doi.org/10.17632/krn9bzypsn.2) (CC BY 4.0), in `server/database/seeders/data/bangla_tutor/` in the same format. The dataset has 11,257 readable entries, but many have a wrong answer, broken options or a topic outside the SSC book. The likely ones were read one by one; wrong answers, options and wording were repaired where possible, repeats left out, and each kept one has an explanation. All the likely ones in the three subjects have been read. The terms page credits the authors. Each one's source note starts with "SSC-BanglaTutor" and its origin is "import", so they can be found or hidden together.

HSC Biology has 505 past questions of the MBBS, BDS and Armed Forces Medical College admission tests from [BanglaMedQA](https://huggingface.co/datasets/ajwad-abrar/BanglaMedQA) (CC BY-SA 4.0), in `server/database/seeders/data/medical_admission/`. A line that starts with "@" names the tests and the first year of each session, which become the question's past-exam badges. The dataset has 994 entries, about 676 without repeats. Wrong answers were corrected, unclear questions left out, and every explanation written anew, because the dataset's read like a coaching book's. When the bank already has a question in the same words with the same answer, `db:seed` adds the exams to that one instead of a copy. Each one's source note has a line that starts with "BanglaMedQA" and its origin is "import".

## Question packs

A pack is a large collection of questions that others made and we may use. Its file is not in this repository, because a source can share it with us without letting us pass on the file. Admin → Question packs (`questions.import`, and the right to publish in every subject) takes a `.jsonl.gz` file: the first line gives the pack, title, credit and url, and each other line one question (`server/actions/questionpacks.go`). `server/jobs/import_pack.go` then saves the questions, and the page shows how far it is:

1. A question that repeats one the subject has, whatever its status, is left out (`server/ai/asked.go`). Its place in the pack is kept in the source note, so uploading the same pack again adds only what is new.
2. A question marked `check` waits as a draft that students and the review queue do not see. Every ten minutes the AI solves some of them without their answers, chapters with the fewest questions first (`server/jobs/check_packs.go`). When it agrees, students get the question; when not, it goes to the review queue with the AI's answer. This uses at most half of the pools' daily tokens while pools are on for a subject, else all of it.
3. "Hide all from students" hides every published question of the pack, and "Show to students" gives back exactly those.
4. A later file of the same pack can bring what the first one lacked (`ExplainPackQuestion`). An explanation (`e`) is added where the question has none and its text and answer are unchanged. A `doubt` says why the answer looks wrong, and sends the question to the review queue. A corrected question (`CorrectPackQuestion`) carries its earlier text, options and answer as `was`: where the site still has exactly those and no reviewer has approved it, it gets the new ones in place, and loses its explanation when the answer changed. The page says how many were corrected.
5. Every ten minutes the AI also explains questions that students got wrong and that explain nothing, most missed first (`server/jobs/explain_packs.go`). It solves them without the key: where it agrees, its reason is saved, and otherwise the question goes to the review queue. This uses at most a quarter of the pools' daily tokens.
6. Admin → Fix wrong answers (`server/actions/answerchecks.go`, `server/jobs/check_answers.go`) sends 50 or 100 pack questions to the AI: those in the review queue, those students missed, or those nobody checked. The AI solves them without the key. Where it finds another answer, or the question is in the review queue, a different AI solves them again (`ai.SecondOpinion`). That is Gemini or OpenAI's model at Groq, and when it is busy Qwen at Groq: AIs count as different by who made the model, not by the service that runs it. Only two different ones that agree change an answer or bring a question from the review queue to students: one that is asked twice repeats its own mistakes. While the other AI cannot answer, the question waits and its first answer is kept. In the Bangla subjects only a person changes an answer. A published question whose key one of them confirms stays, and any other goes to the review queue. The page lists each change, and staff can put the old answer back. It keeps within the pools' daily tokens, of which their own work leaves it the last quarter while questions wait, and goes on by itself the next time they allow. The page says whether the AI is running, waiting or stopped, why, and when it tries again (`server/actions/answerqueue.go`), and Try now starts it at once. While they wait, for up to a day, the automatic pack checks stand back. When Groq refuses because its own limit for the day is used up, all the pools' own work stops for an hour, so what frees up goes to students.
7. Admin → All questions → Publish all (`server/actions/questionpublishes.go`, `server/jobs/publish_questions.go`) publishes every draft or question in review that matches the filters, 200 at a time in the background, and can undo it. It notes no reviewer, so Fix wrong answers can still check those of packs.
8. A question can carry the exams it came in (`x`: exam, institution, year and its place, such as "40th BCS", 2019, "MCQ 12"), which students see as its past exam badge. The first line can list those exams as `papers`. The import prepares each as a past paper whose reuse rights are still to be decided (`PreparePackPapers`), so students do not see it. When staff authorize a paper, the questions that came in it are put on it in their places (`FillPaper`), and staff can publish it. Until then the past papers list shows how many questions wait for each paper. A question that the site already had gets the exam and its place too, when its answer is the same (`NotePackExams`).

Students see no badge on imported questions that no reviewer has approved. Staff find them in the admin panel by where they came from.

The first pack is [BnMMLU](https://huggingface.co/datasets/samanjoy2/BnMMLU) by Saman Sarker Joy and Swakkhar Shatabda (CC BY-SA 4.0, credited on the terms page). Of its 134,382 questions the pack holds 56,767. Left out are subjects the site does not have (agriculture, religion, psychology, social work, statistics), higher maths, where about a quarter of the answers in our sample were wrong, repeats, questions whose copies disagree, outdated facts, and ones that need a figure or passage. We read about 830 of the rest. Commerce, civics, ICT, logic and Bangla literature had about 2 to 4% wrong answers and general science 3 to 5%, so they are shown at once. Physics, chemistry, biology, Bangla grammar and general knowledge had about 6 to 12%, so there only questions that the set itself confirms with a second, similar one are shown at once and the rest wait for the AI.

The second pack is [BEnQA](https://github.com/sheikhshafayat/BEnQA) by Sheikh Shafayat and others (CC BY-SA 4.0 by its [paper](https://arxiv.org/abs/2403.10900), credited on the terms page): SSC and HSC science and maths and Class 8 science and maths, most of it in Bangla and English. In a pack, `t` holds the question's other version (`q` and its options `o`, in the same order); one that does not fit is left out and the question comes in one language. We read 176 of its questions: about 3% had a wrong or unclear answer, so all are shown at once.

The BCS pack is [a collection by azminetoushikwasi](https://huggingface.co/datasets/azminetoushikwasi/bcs-10-40th-GK-ICT-DM-NMS) (Apache 2.0 as stated by the uploader, credited on the terms page): general knowledge, geography, computer and ethics questions of 25 BCS preliminary exams from the 10th to the 40th. We read all 920 and kept 704, corrected 15 answers and many spellings, joined 83 that came in more than one BCS, and left out outdated and broken ones. The set renumbers many papers, so a question's place is its order among those we kept, and each paper's name says it holds selected questions. It prepares 24 papers. Their rights are not authorized: the uploader's licence may not cover the exam questions themselves.

The BCS and job exam Bangla pack is [a second collection by the same uploader](https://huggingface.co/datasets/azminetoushikwasi/bangla-bcs-qs), with the same licence and credit: 3,938 Bangla language and literature questions. They are ordinary practice questions of the job Bangla subject, with no exam badge, because the collection does not say which exam each came from. We left out 1,415 that repeat each other or another pack, and read the other 2,523: 2,162 were kept and 361 left out as broken, disputed or repeated. We corrected 74 answers and many spellings.

## Next

- [ ] Creative questions for maths from the pools: three parts of 2, 4 and 4 marks with typeset formulas. Until then pools write only multiple-choice ones for maths.
- [x] Write from the pages of the official book for chapters without a saved text, once each chapter's first and last page are set.
- [ ] Set the first and last page of every chapter in the subjects that do not have them yet.
- [ ] English questions for Class 1 to 12, read from NCTB's English books.

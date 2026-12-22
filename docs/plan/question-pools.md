# Question pools: new questions for every chapter

**Goal:** a student who practises or tests a chapter gets different questions each time, without an AI call for each set.

## Where a set comes from

The student chooses on the subject page.

**Chosen for you** (the default, no AI call), in `server/actions/sets.go`:

1. Practice: up to 3 in 10 are earlier mistakes that spaced review brings back today. A test has none.
2. The rest are questions the student has never met. Practice takes twice as many from chapters that are not strong yet.
3. Difficulty in practice follows the student's level in the chapter, from 40% easy and 10% hard for a new chapter to 10% easy and 50% hard for a mastered one, easy ones first. A test is 30% easy, 50% standard and 20% hard.
4. When no new question is left, earlier mistakes come first, then the ones met longest ago.

**Made by AI**: the AI writes up to 10 questions for the student, inside the daily AI practice limit in Settings. A test's clock starts when they are ready. The questions also go to the review queue.

## How a chapter stays stocked

Admin → Question pools (`ai.settings`) switches subjects on. Every ten minutes the scheduler orders questions for the chapters that are short of their goal (`server/actions/pools.go`), and the queue writes them (`server/jobs/fill_pool.go`):

1. The AI writes multiple-choice or creative questions in Bangla and English, from the chapter's saved text when it has one.
2. Code drops incomplete ones, ones that point at a text or figure, and near-duplicates.
3. A second AI answers each without seeing the key. Only questions where both agree are saved.
4. They wait in the review queue, or go straight to students when "Show to students after the AI check" is on.

A chapter's goal grows when a student of the last 14 days has fewer unseen questions than "Keep ahead". The monthly token limit stops everything.

The server needs both `queue:work` and `schedule:work` running.

## Next

- [ ] Write from the pages of the official book for chapters without a saved text, once each chapter's first and last page are set.

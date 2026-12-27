package jobs

import (
	"context"
	"errors"
	"strings"
	"sync"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/models"
)

// setBatch is the most questions one call writes: small enough for a free AI plan's limit on tokens a minute, and
// quick enough that a waiting student sees the count go up. A small set is split over its writers instead, since a call
// takes about as long as the questions it writes; leastBatch keeps the instructions from costing more than the questions.
const (
	setBatch   = 5
	leastBatch = 3
)

// SetWriters is how many calls write one set side by side. Tests use one, because they share a database transaction.
var SetWriters = 3

// setChapter is one chapter's share of a set.
type setChapter struct {
	chapter  models.Chapter
	level    string
	facts    []string
	topics   *topicList
	existing []string
	want     int
	got      int
	// writing are the questions being written now, and calls the number of rounds started.
	writing int
	calls   int
}

type setWriter struct {
	client *ai.Client
	// batch is how many questions one call writes for this set.
	batch      int
	attempt    *models.Attempt
	difficulty int
	language   string

	mu       sync.Mutex
	chapters []*setChapter
	// stems are the questions in the set, none of which may come twice in other words.
	stems []string
	// misses counts calls in a row that brought nothing; after a few, more will not help.
	misses int
	err    error
	closed bool
}

// prepareSet fills the attempt. It reports whether the AI had to write, and an error only
// when that is why the set may be short.
func prepareSet(ctx context.Context, attempt *models.Attempt) (wrote bool, err error) {
	if err := model.Update(ctx, attempt, db.Values{"ai_started_at": date.Now(ctx)}); err != nil {
		return false, err
	}
	s := attempt.Settings.V
	w := &setWriter{attempt: attempt, difficulty: s.Difficulty, language: s.Language}
	for i, id := range s.ChapterIDs {
		want := s.Count / len(s.ChapterIDs)
		if i < s.Count%len(s.ChapterIDs) {
			want++
		}
		if want > 0 {
			w.chapters = append(w.chapters, &setChapter{chapter: models.Chapter{ID: id}, want: want})
		}
	}

	if err := w.past(ctx); err != nil {
		return false, err
	}
	if err := w.reuse(ctx, true); err != nil {
		return false, err
	}
	if w.missing() == 0 {
		return false, nil
	}
	if err := w.write(ctx); err != nil {
		w.err = err
	}
	if w.missing() == 0 {
		return true, nil
	}
	// The AI fell short: questions of the bank keep the number the student asked for.
	if err := w.reuse(ctx, false); err != nil {
		return true, err
	}

	return true, w.err
}

// past puts real past exam questions first, for up to half of each chapter's share, so a set still brings new ones.
func (w *setWriter) past(ctx context.Context) error {
	for _, c := range w.chapters {
		half := (c.want + 1) / 2
		found, err := actions.PastForSet(ctx, w.attempt.UserID, c.chapter.ID, spare*half, w.difficulty, w.language)
		if err != nil {
			return err
		}
		if err := w.take(ctx, c, found, half); err != nil {
			return err
		}
	}

	return nil
}

// reuse adds saved questions the student has not met: checked AI ones, or with fromAI false any published one.
func (w *setWriter) reuse(ctx context.Context, fromAI bool) error {
	for _, c := range w.chapters {
		found, err := actions.SavedForSet(ctx, w.attempt.UserID, c.chapter.ID, spare*(c.want-c.got), w.difficulty, w.language, fromAI)
		if err != nil {
			return err
		}
		if err := w.take(ctx, c, found, c.want-c.got); err != nil {
			return err
		}
	}

	return nil
}

// spare is how many times the questions needed are looked at, since some repeat one in the set.
const spare = 3

// take adds up to most of the questions found, leaving out any that is nearly the same as one in the set.
func (w *setWriter) take(ctx context.Context, c *setChapter, found []actions.SavedQuestion, most int) error {
	for _, q := range found {
		if most == 0 {
			break
		}
		if ai.TooSimilar(q.Stem, w.stems) {
			continue
		}
		if err := w.add(ctx, c, q.ID, q.Stem); err != nil {
			return err
		}
		most--
	}

	return nil
}

func (w *setWriter) missing() int {
	n := 0
	for _, c := range w.chapters {
		n += c.want - c.got
	}

	return n
}

func (w *setWriter) add(ctx context.Context, c *setChapter, questionID int64, stem string) error {
	open, err := actions.AddToAISet(ctx, w.attempt.ID, questionID)
	if err != nil {
		return err
	}
	if !open {
		w.closed = true
		return nil
	}
	c.got++
	w.stems = append(w.stems, stem)

	return nil
}

func (w *setWriter) write(ctx context.Context) error {
	access, _, err := actions.StudentAI(ctx, w.attempt.UserID)
	if err != nil {
		return err
	}
	w.client = access.Client
	for _, c := range w.chapters {
		if c.got == c.want {
			continue
		}
		if err := c.load(ctx); err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(ctx, actions.SetWriting)
	defer cancel()
	w.batch = min(setBatch, max(leastBatch, (w.missing()+SetWriters-1)/SetWriters))
	var writers sync.WaitGroup
	for range min(SetWriters, (w.missing()+w.batch-1)/w.batch) {
		writers.Go(func() {
			for {
				c, n, part := w.next()
				if c == nil || ctx.Err() != nil {
					return
				}
				w.round(ctx, c, n, part)
			}
		})
	}
	writers.Wait()

	return w.err
}

func (c *setChapter) load(ctx context.Context) error {
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, c.chapter.ID)
	if err != nil {
		return err
	}
	c.chapter = chapter
	if c.level, err = LevelName(ctx, chapter.SubjectID); err != nil {
		return err
	}
	if c.facts, err = chapterFacts(ctx, chapter.ID); err != nil {
		return err
	}
	if c.topics, err = loadTopics(ctx, chapter.ID); err != nil {
		return err
	}
	c.existing, err = chapterStems(ctx, chapter.ID)

	return err
}

// next takes the chapter with the most still to write, and reserves a batch of it.
func (w *setWriter) next() (*setChapter, int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.misses >= 3 {
		return nil, 0, 0
	}
	var pick *setChapter
	most := 0
	for _, c := range w.chapters {
		left := c.want - c.got - c.writing
		if left > most && c.calls < 3*(c.want/w.batch+1) {
			pick, most = c, left
		}
	}
	if pick == nil {
		return nil, 0, 0
	}
	n := min(w.batch, most)
	pick.writing += n
	pick.calls++

	return pick, n, pick.calls - 1
}

// round writes one batch, has it checked and puts what passed in the set.
func (w *setWriter) round(ctx context.Context, c *setChapter, n, part int) {
	w.mu.Lock()
	brief := ai.Brief{
		Subject: c.chapter.Subject.NameEn, Level: c.level, Chapter: c.chapter.BothNames(models.EnglishVersion),
		// One more than needed, because the check usually turns one down.
		Count: n + 1, Difficulty: w.level(part), Language: w.language, AnyLanguage: c.chapter.Subject.OneVersion,
		Part: part, Seen: recent(c.existing, 12), UserID: &w.attempt.UserID, Careful: true,
	}
	asked := c.topics.next(brief.Count)
	brief.Topics = asked.names()
	if len(brief.Topics) > 0 {
		brief.Seen = recent(ai.About(strings.Join(brief.Topics, " "), c.existing), 12)
	}
	if len(c.facts) > 0 {
		brief.Facts = c.facts[(len(c.existing)/setBatch+part)%len(c.facts)]
	}
	w.mu.Unlock()

	drafts, err := w.client.Write(ctx, brief)
	if err == nil {
		w.mu.Lock()
		drafts = c.fresh(drafts)
		brief.Seen = alike(drafts, c.existing)
		w.mu.Unlock()
		drafts, err = w.client.Examine(ctx, brief, drafts)
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	c.writing -= n
	if err != nil {
		w.err = err
		w.misses++
		if errors.Is(err, ai.ErrBudget) || errors.Is(err, ai.ErrDailyLimit) {
			w.closed = true
		}
		return
	}
	if len(drafts) == 0 {
		w.misses++
		return
	}
	w.misses = 0
	// The time for writing may just have run out, but these are ready.
	save := context.WithoutCancel(ctx)
	for _, d := range drafts {
		if c.got == c.want || w.closed {
			return
		}
		q, err := saveDraft(save, c.chapter, d, brief.Difficulty, asked.id(d), &w.attempt.UserID, nil)
		if errors.Is(err, errRepeated) {
			continue
		}
		if err == nil {
			err = w.add(save, c, q.ID, q.Stem)
		}
		if err != nil {
			w.err = err
		}
	}
}

// level is the difficulty of one batch: the one the student picked, or for "Any" a mix like a board paper's.
func (w *setWriter) level(part int) int {
	if w.difficulty > 0 {
		return w.difficulty
	}

	return []int{3, 2, 4}[part%3]
}

// fresh drops near-duplicates of the chapter's questions, and remembers the rest.
func (c *setChapter) fresh(drafts []ai.Draft) []ai.Draft {
	var out []ai.Draft
	for _, d := range drafts {
		if !ai.TooSimilar(d.Question, c.existing) {
			out = append(out, d)
			c.existing = append([]string{d.Question}, c.existing...)
		}
	}

	return out
}

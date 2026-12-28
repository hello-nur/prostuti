package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
)

// GenerateDrafts writes AI questions for one chapter and puts the ones a second AI agrees with in the review queue.
type GenerateDrafts struct {
	ChapterID  int64
	Count      int
	Difficulty int
	Language   string
	Focus      Focus
	UserID     *int64
	BatchID    *int64
}

// Focus is the kind of questions staff asked for, one of the ai.Focus names, and the exam years to follow, nil for any.
type Focus struct {
	Kind             string
	YearFrom, YearTo *int
}

func (f Focus) set() bool { return f.Kind != "" && f.Kind != ai.FocusMixed }

func (GenerateDrafts) JobName() string { return "questions.generate-drafts" }

func (GenerateDrafts) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 15 * time.Minute}
}

func (j GenerateDrafts) Handle(ctx context.Context) error {
	if err := j.mark(ctx, db.Values{"status": models.BatchRunning, "started_at": date.Now(ctx)}); err != nil {
		return err
	}

	saved, err := j.Run(ctx)
	if err != nil && saved == 0 {
		return err
	}
	values := db.Values{"status": models.BatchDone, "saved": saved, "finished_at": date.Now(ctx)}
	if err != nil {
		values["error"] = err.Error()
	}

	// The questions are saved even when the job's time ran out, so the request must not stay open.
	return j.mark(context.WithoutCancel(ctx), values)
}

// Failed records the error on the batch, keeping count of the questions saved before it failed.
func (j GenerateDrafts) Failed(ctx context.Context, err error) error {
	if j.BatchID == nil {
		return nil
	}

	saved, countErr := model.Query[models.Question]().WhereEq("ai_batch_id", *j.BatchID).Count(ctx)
	if countErr != nil {
		return countErr
	}

	return j.mark(ctx, db.Values{"status": models.BatchFailed, "saved": saved, "error": err.Error(), "finished_at": date.Now(ctx)})
}

// Run returns how many drafts it saved, with an error when something kept it from saving all of them.
func (j GenerateDrafts) Run(ctx context.Context) (int, error) {
	saved, err := writeChecked(ctx, order{j.ChapterID, j.Count, j.Difficulty, j.Language, j.Focus, j.UserID, j.BatchID})

	return len(saved), err
}

func (j GenerateDrafts) mark(ctx context.Context, values db.Values) error {
	return markBatch(ctx, j.BatchID, values)
}

func markBatch(ctx context.Context, id *int64, values db.Values) error {
	if id == nil {
		return nil
	}

	_, err := model.Query[models.AIBatch]().WhereEq("id", *id).Update(ctx, values)

	return err
}

// An order asks for count checked questions about one chapter.
type order struct {
	chapterID  int64
	count      int
	difficulty int
	language   string
	focus      Focus
	userID     *int64
	batchID    *int64
}

// writeChecked has the AI write questions, drops near-duplicates, has a second AI solve them, and saves the confirmed ones for review.
func writeChecked(ctx context.Context, o order) ([]*models.Question, error) {
	client, err := actions.StaffAI(ctx, o.userID)
	if err != nil {
		return nil, err
	}
	if !client.Can(ai.PartSets) {
		return nil, ai.ErrNotConfigured
	}

	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, o.chapterID)
	if err != nil {
		return nil, err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return nil, err
	}
	facts, err := chapterFacts(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}

	existing, err := chapterStems(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}
	topics, err := focusTopics(ctx, chapter.ID, o.focus)
	if err != nil {
		return nil, err
	}

	var saved []*models.Question
	var lastErr error
	// rounds counts answers that came back and misses counts calls that failed on every model, so a flaky model can't use up the rounds...
	for rounds, misses := 0, 0; rounds < o.count/8+4 && misses < 4 && len(saved) < o.count && ctx.Err() == nil; {
		brief := ai.Brief{
			Subject:     chapter.Subject.NameEn,
			Level:       level,
			Chapter:     chapter.BothNames(models.EnglishVersion),
			Count:       min(8, o.count-len(saved)+2),
			Difficulty:  o.difficulty,
			Language:    o.language,
			AnyLanguage: chapter.Subject.OneVersion,
			Part:        rounds,
			Seen:        recent(existing, 20),
			UserID:      o.userID,
			BatchID:     o.batchID,
		}
		if o.focus.set() {
			brief.Focus = o.focus.Kind
			if o.focus.YearFrom != nil && o.focus.YearTo != nil {
				brief.YearFrom, brief.YearTo = *o.focus.YearFrom, *o.focus.YearTo
			}
		}
		if len(facts) > 0 {
			brief.Facts = facts[(len(existing)/8+rounds)%len(facts)]
		}
		asked := topics.next(brief.Count)
		brief.Topics = asked.names()
		if len(brief.Topics) > 0 {
			brief.Seen = recent(ai.About(strings.Join(brief.Topics, " "), existing), 20)
		}
		drafts, err := client.Write(ctx, brief)
		if errors.Is(err, ai.ErrBudget) || errors.Is(err, ai.ErrDailyLimit) {
			return saved, err
		}
		if err != nil {
			lastErr = err
			misses++
			continue
		}
		rounds++

		var fresh []ai.Draft
		for _, d := range drafts {
			if !ai.TooSimilar(d.Question, existing) {
				fresh = append(fresh, d)
				existing = append(existing, d.Question)
			}
		}

		brief.Seen = alike(fresh, existing)
		checked, err := client.Examine(ctx, brief, fresh)
		if err != nil {
			lastErr = err
			misses++
			continue
		}

		for _, d := range checked {
			if len(saved) >= o.count {
				break
			}
			q, err := saveDraft(ctx, chapter, d, o.difficulty, asked.id(d), o.userID, o.batchID)
			if err != nil {
				lastErr = err
				continue
			}
			saved = append(saved, q)
			// Staff follow the count while the AI writes.
			if err := markBatch(ctx, o.batchID, db.Values{"saved": len(saved)}); err != nil {
				return saved, err
			}
		}
	}

	switch {
	case len(saved) >= o.count:
		return saved, nil
	case ctx.Err() != nil:
		return saved, errOutOfTime
	case lastErr != nil && ai.DayLimited(lastErr):
		return saved, errDayLimit
	case lastErr != nil && ai.Problem(lastErr.Error()) == ai.ProblemLimit:
		return saved, errBusy
	case len(saved) == 0 && lastErr != nil:
		return nil, fmt.Errorf("no questions saved: %w", lastErr)
	case len(saved) == 0:
		return nil, errors.New("the AI wrote no questions that passed the checks")
	}

	return saved, nil
}

// Why a request ended early, in words for the staff who asked. The providers' own messages are with the request's AI calls.
var (
	errOutOfTime = errors.New("The AI was too slow, so the request was stopped. Ask for fewer questions at a time.")
	errDayLimit  = errors.New("Today's free AI limit is used up. Try again in a few hours.")
	errBusy      = errors.New("The AI refused because too much was asked of it in a short time. Try again in a few minutes.")
)

// chapterStems are the chapter's newest questions, which new ones must not repeat.
func chapterStems(ctx context.Context, chapterID int64) ([]string, error) {
	return model.Query[models.Question]().WhereEq("chapter_id", chapterID).WhereNe("status", models.Rejected).
		Latest("created_at").Limit(2000).Pluck[string](ctx, "stem")
}

// errRepeated turns down a question that another job saved in the meantime.
var errRepeated = errors.New("the chapter already has this question")

// saveDraft keeps a question both AIs agree on, for a teacher to review. Sets and pools can be written at the same time, so
// one question of a chapter is saved after another, each compared with all that are there.
func saveDraft(ctx context.Context, chapter models.Chapter, d ai.Draft, difficulty int, topicID, by, batchID *int64) (*models.Question, error) {
	var q *models.Question
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext('chapter-questions'), ?::integer)`, chapter.ID); err != nil {
			return err
		}
		stems, err := chapterStems(ctx, chapter.ID)
		if err != nil {
			return err
		}
		if ai.TooSimilar(d.Question, stems) {
			return errRepeated
		}
		q, err = actions.CreateQuestion(ctx, draftInput(chapter, d, difficulty, topicID, by, batchID))

		return err
	})
	if err != nil {
		return nil, err
	}

	return q, nil
}

func draftInput(chapter models.Chapter, d ai.Draft, difficulty int, topicID, by, batchID *int64) actions.QuestionInput {
	return actions.QuestionInput{
		SubjectID:    chapter.SubjectID,
		ChapterID:    chapter.ID,
		Stem:         d.Question,
		Options:      d.Options,
		Correct:      d.Answer,
		Explanation:  d.Explanation,
		Difficulty:   difficulty,
		Status:       models.InReview,
		Origin:       models.FromAI,
		ExaminerNote: "A second AI solved it independently and agreed with the answer.",
		CreatedBy:    by,
		AIBatchID:    batchID,
		AskedTopicID: topicID,
	}
}

// knownLevels describe the launch levels the way board question setters do...
var knownLevels = map[string]string{
	"ssc":       "SSC (Class 9-10)",
	"hsc":       "HSC (Class 11-12)",
	"admission": "university admission test",
}

// LevelName describes who studies a subject, from the levels whose groups include it.
func LevelName(ctx context.Context, subjectID int64) (string, error) {
	levels, err := model.Query[models.Level]().
		WhereIn("id", model.Query[models.Track]().
			Join("subject_track", "subject_track.track_id", "=", "tracks.id").
			WhereEq("subject_track.subject_id", subjectID).
			Select("tracks.level_id")).
		OrderBy("sort").
		Get(ctx)
	if err != nil {
		return "", err
	}

	names := make([]string, 0, len(levels))
	for _, l := range levels {
		if known, ok := knownLevels[l.Slug]; ok {
			names = append(names, known)
		} else {
			names = append(names, l.NameEn)
		}
	}
	if len(names) == 0 {
		return "Bangladeshi school", nil
	}

	return strings.Join(names, " and "), nil
}

func recent(stems []string, n int) []string {
	out := make([]string, 0, n)
	for _, s := range stems[:min(n, len(stems))] {
		if r := []rune(s); len(r) > 90 {
			s = string(r[:90]) + "…"
		}
		out = append(out, s)
	}

	return out
}

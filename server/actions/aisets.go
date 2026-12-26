package actions

import (
	"context"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SetLongest is how long an AI set may take, its wait in the queue included, before its page stops waiting.
const SetLongest = 15 * time.Minute

// SavedQuestion is a question that can go in a set.
type SavedQuestion struct {
	ID   int64
	Stem string
}

func saved(ctx context.Context, q *model.Builder[models.Question]) ([]SavedQuestion, error) {
	questions, err := q.Get(ctx)
	out := make([]SavedQuestion, len(questions))
	for i, found := range questions {
		out[i] = SavedQuestion{found.ID, found.Stem}
	}

	return out, err
}

// mostAskedFirst takes one question of each topic before a second of any, the topics that most board papers asked first.
const mostAskedFirst = `case when asked_topic_id is null then 2 else row_number() over (partition by asked_topic_id order by random()) end,
	(select count(*) from asked_paper_topics pt join asked_papers p on p.id = pt.asked_paper_id and not p.hidden
		join asked_topics t on t.id = pt.asked_topic_id and not t.hidden where pt.asked_topic_id = questions.asked_topic_id) desc, random()`

// PastForSet picks published multiple-choice questions of a chapter that came in a real board or admission exam, ones the
// student has never met. Only questions whose board or institution and year are on record count, and those from a paper
// only while its reuse rights are authorized. Difficulty 0 takes every difficulty; otherwise one level off still fits.
func PastForSet(ctx context.Context, userID, chapterID int64, count, difficulty int, language string) ([]SavedQuestion, error) {
	if count <= 0 {
		return nil, nil
	}
	q := unmet(userID, chapterID).WhereEq("status", models.Published).WhereNe("origin", models.FromAI).
		WhereIn("id", db.Table("question_sources").WhereRaw(models.ShownSourceSQL).Select("question_id"))
	if difficulty > 0 {
		q = q.WhereBetween("difficulty", difficulty-1, difficulty+1)
	}

	return saved(ctx, models.InVersion(q, language).InRandomOrder().Limit(count))
}

// unmet are the multiple-choice questions of a chapter that the student has never been given.
func unmet(userID, chapterID int64) *model.Builder[models.Question] {
	met := db.Table("attempt_answers").Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", userID).Select("attempt_answers.question_id")

	return model.Query[models.Question]().WhereEq("chapter_id", chapterID).WhereEq("type", models.MCQ).
		WhereNull("merged_into").WhereNotIn("id", met)
}

// SavedForSet picks saved multiple-choice questions of a chapter for an AI set, ones the student has never met. With
// fromAI it takes questions the AI wrote and a second AI agreed with, published or still waiting for a teacher but with no
// open report; without, any published question. Difficulty 0 takes every difficulty. Questions on what board papers asked most
// come first, each on another topic.
func SavedForSet(ctx context.Context, userID, chapterID int64, count, difficulty int, language string, fromAI bool) ([]SavedQuestion, error) {
	if count <= 0 {
		return nil, nil
	}
	q := unmet(userID, chapterID).WhereEq("language", language)
	if difficulty > 0 {
		q = q.WhereEq("difficulty", difficulty)
	}
	if fromAI {
		q = q.WhereEq("origin", models.FromAI).
			WhereRaw("(status = ? or (status = ? and examiner_note is not null))", models.Published, models.InReview).
			WhereNotIn("id", db.Table("reports").WhereEq("status", models.ReportOpen).Select("question_id"))
	} else {
		q = q.WhereEq("status", models.Published)
	}

	return saved(ctx, q.OrderByRaw(mostAskedFirst).Limit(count))
}

// AddToAISet puts a question at the end of a set that is being made. It reports false once the set takes no more,
// because the student finished it or its time ran out.
func AddToAISet(ctx context.Context, attemptID, questionID int64) (bool, error) {
	open := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The update holds the row, so nothing is added to a set that is being finished.
		n, err := db.Table("attempts").WhereEq("id", attemptID).WhereEq("ai_status", models.AIPending).WhereNull("submitted_at").
			Update(ctx, db.Values{"total": db.Raw("total + 1")})
		if err != nil || n == 0 {
			return err
		}
		open = true
		position, err := db.Table("attempt_answers").WhereEq("attempt_id", attemptID).Count(ctx)
		if err != nil {
			return err
		}

		return db.Table("attempt_answers").Insert(ctx, db.Values{"attempt_id": attemptID, "question_id": questionID, "position": position})
	})

	return open, err
}

// CloseAISet ends the making of a set: it is ready with the questions it has. A set without any has failed, for the reason
// given. The student is told, since they may be on another page; a test's clock starts when they open it.
func CloseAISet(ctx context.Context, attemptID int64, reason error) error {
	attempt, err := model.Find[models.Attempt](ctx, attemptID)
	if err != nil || !attempt.IsPreparing() {
		return err
	}
	values := db.Values{"ai_status": models.AIReady, "ai_ready_at": date.Now(ctx)}
	if reason != nil {
		message := []rune(reason.Error())
		values["ai_error"] = string(message[:min(len(message), 480)])
	}
	if attempt.Total == 0 {
		values["ai_status"] = models.AIFailed
	}
	n, err := db.Table("attempts").WhereEq("id", attemptID).WhereEq("ai_status", models.AIPending).Update(ctx, values)
	if err == nil && n > 0 && attempt.SubmittedAt == nil {
		tellAIDone(ctx, attempt.UserID, AISet, attempt.ID, aiURL(AISet, attempt.ID), attempt.Title, attempt.Total == 0)
	}

	return err
}

// OpenAISet is called when a student opens a set that is no longer being made: its notification counts as read, and the
// clock of a test starts now.
func OpenAISet(ctx context.Context, attempt *models.Attempt) error {
	if attempt.AIStatus == nil || attempt.IsPreparing() {
		return nil
	}
	if *attempt.AIStatus == models.AIReady && attempt.DurationSeconds != nil && attempt.DeadlineAt == nil && !attempt.IsFinished() {
		now := date.Now(ctx)
		deadline := now.Add(time.Duration(*attempt.DurationSeconds) * time.Second)
		// Only the first of two tabs starts the clock.
		n, err := db.Table("attempts").WhereEq("id", attempt.ID).WhereNull("deadline_at").
			Update(ctx, db.Values{"started_at": now, "deadline_at": deadline})
		if err != nil {
			return err
		}
		if n > 0 {
			attempt.StartedAt, attempt.DeadlineAt = now, &deadline
		} else if err := model.Refresh(ctx, attempt); err != nil {
			return err
		}
	}

	return ReadMessagesFor(ctx, attempt.UserID, aiURL(AISet, attempt.ID))
}

// CloseStaleAISet closes a set nothing works on any more, such as after a restart of the server, and reports whether it did.
func CloseStaleAISet(ctx context.Context, attempt *models.Attempt) (bool, error) {
	if !attempt.IsPreparing() || date.Now(ctx).Sub(attempt.CreatedAt) < SetLongest {
		return false, nil
	}

	return true, CloseAISet(ctx, attempt.ID, context.DeadlineExceeded)
}

// SetProgress is what the student sees while the AI makes their set.
type SetProgress struct {
	Ready int `json:"ready"`
	Count int `json:"count"`
	// Started is false while the set waits for its turn.
	Started bool `json:"started"`
	// Ahead is how many requests, of any student, start before this one.
	Ahead int `json:"ahead"`
	// SecondsLeft is worked out from how fast this set goes, or from the latest sets before it has begun to come in.
	SecondsLeft int `json:"seconds_left"`
	// Chapters names what this set is about, so two sets being made side by side can be told apart.
	Chapters []string `json:"chapters"`
}

// SetWriting is the longest the AI writes one set before it goes out with what it has.
const SetWriting = 6 * time.Minute

// usualPace is the seconds a question takes when no set was made lately.
const usualPace = 3.0

func ProgressOf(ctx context.Context, attempt *models.Attempt) (*SetProgress, error) {
	s := attempt.Settings.V
	p := &SetProgress{Ready: attempt.Total, Count: s.Count, Started: attempt.AIStartedAt != nil}
	chapters, err := model.Query[models.Chapter]().WhereIn("id", s.ChapterIDs).OrderBy("subject_id").OrderBy("number").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range models.ChaptersIn(models.StudyVersion(ctx), chapters) {
		p.Chapters = append(p.Chapters, c.Name)
	}

	pace, err := db.Select[float64](ctx, `select cast(coalesce(percentile_cont(0.6) within group (order by took), ?) as double precision) from (
			select extract(epoch from ai_ready_at - ai_started_at) / greatest(cast(settings->>'count' as integer), 1) as took from attempts
			where ai_status = ? and total > 0 and ai_ready_at - ai_started_at > interval '3 seconds'
			order by id desc limit 30) t`, usualPace, models.AIReady)
	if err != nil {
		return nil, err
	}
	each, elapsed := pace[0], 0.0
	if p.Started {
		elapsed = date.Now(ctx).Sub(*attempt.AIStartedAt).Seconds()
	}
	left := float64(p.Count-p.Ready) * each
	if p.Ready > 0 && elapsed > 5 {
		// Half from this set's own pace, which says more than the average but jumps with every batch.
		left = (left + elapsed/float64(p.Ready)*float64(p.Count-p.Ready)) / 2
	} else {
		left -= elapsed
	}
	if !p.Started {
		if p.Ahead, err = aheadOf(ctx, attempt.CreatedAt); err != nil {
			return nil, err
		}
	}
	// The AI stops at SetWriting, and writing and checking a batch never takes less than a few seconds.
	p.SecondsLeft = int(math.Ceil(max(min(left, SetWriting.Seconds()-elapsed), 5) + queueWait(p.Ahead)))

	return p, nil
}

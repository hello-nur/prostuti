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

// SavedForSet picks saved multiple-choice questions of a chapter for an AI set, ones the student has never met. With
// fromAI it takes questions the AI wrote and a second AI agreed with, published or still waiting for a teacher but with no
// open report; without, any published question. Difficulty 0 takes every difficulty.
func SavedForSet(ctx context.Context, userID, chapterID int64, count, difficulty int, language string, fromAI bool) ([]int64, error) {
	if count <= 0 {
		return nil, nil
	}
	met := db.Table("attempt_answers").Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", userID).Select("attempt_answers.question_id")
	q := model.Query[models.Question]().WhereEq("chapter_id", chapterID).WhereEq("type", models.MCQ).WhereEq("language", language).
		WhereNull("merged_into").WhereNotIn("id", met)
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

	return q.InRandomOrder().Limit(count).Pluck[int64](ctx, "id")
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

// CloseAISet ends the making of a set: it is ready with the questions it has, and a test's clock starts now. A set
// without any has failed, for the reason given.
func CloseAISet(ctx context.Context, attemptID int64, reason error) error {
	attempt, err := model.Find[models.Attempt](ctx, attemptID)
	if err != nil || !attempt.IsPreparing() {
		return err
	}
	now := date.Now(ctx)
	values := db.Values{"ai_status": models.AIReady, "ai_ready_at": now}
	if reason != nil {
		message := []rune(reason.Error())
		values["ai_error"] = string(message[:min(len(message), 480)])
	}
	switch {
	case attempt.Total == 0:
		values["ai_status"] = models.AIFailed
	case attempt.DurationSeconds != nil:
		values["started_at"] = now
		values["deadline_at"] = now.Add(time.Duration(*attempt.DurationSeconds) * time.Second)
	}
	_, err = db.Table("attempts").WhereEq("id", attemptID).WhereEq("ai_status", models.AIPending).Update(ctx, values)

	return err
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
	// SecondsLeft is worked out from how fast this set goes, or from the latest sets before it has begun to come in.
	SecondsLeft int `json:"seconds_left"`
	// Chapters names what this set is about, so two sets being made side by side can be told apart.
	Chapters []string `json:"chapters"`
}

// SetWriting is the longest the AI writes one set before it goes out with what it has.
const SetWriting = 4 * time.Minute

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
	// The AI stops at SetWriting, and writing and checking a batch never takes less than a few seconds.
	p.SecondsLeft = int(math.Ceil(max(min(left, SetWriting.Seconds()-elapsed), 5)))

	return p, nil
}

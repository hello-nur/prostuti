package actions

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/settings"
)

// DuplicateAt is how alike two question texts must be, from 0 to 1, before a reviewer is asked whether they are the same.
const DuplicateAt = 0.6

// Duplicate is an existing question that reads like the one being saved or imported.
type Duplicate struct {
	ID     int64                 `json:"id"`
	Stem   string                `json:"stem"`
	Status models.QuestionStatus `json:"status"`
	Score  float64               `json:"score"`
}

// Duplicates lists the questions in the chapter whose text is close to text, closest first, leaving out except and the
// pairs a reviewer already decided to keep apart.
func Duplicates(ctx context.Context, chapterID int64, text string, except int64) ([]Duplicate, error) {
	rows, err := db.Select[Duplicate](ctx, `select id, stem, status from questions
		where chapter_id = ? and id <> ? and merged_into is null and status <> ?
		and id not in (select other_id from duplicate_dismissals where question_id = ?)
		and id not in (select question_id from duplicate_dismissals where other_id = ?)`,
		chapterID, except, models.Rejected, except, except)
	if err != nil {
		return nil, fmt.Errorf("load chapter questions: %w", err)
	}

	return closest(text, rows), nil
}

// DuplicatesOf is Duplicates for a page of saved questions at once, by question id. It reads each chapter only once.
func DuplicatesOf(ctx context.Context, questions []models.Question) (map[int64][]Duplicate, error) {
	ids, chapters := make([]int64, len(questions)), make([]int64, len(questions))
	for i, q := range questions {
		ids[i], chapters[i] = q.ID, q.ChapterID
	}
	rows, err := db.Select[struct {
		Duplicate
		ChapterID int64 `db:"chapter_id"`
	}](ctx, `select id, stem, status, chapter_id from questions
		where chapter_id = any(?) and merged_into is null and status <> ?`, chapters, models.Rejected)
	if err != nil {
		return nil, fmt.Errorf("load chapter questions: %w", err)
	}
	apart, err := db.Select[struct {
		QuestionID int64 `db:"question_id"`
		OtherID    int64 `db:"other_id"`
	}](ctx, "select question_id, other_id from duplicate_dismissals where question_id = any(?) or other_id = any(?)", ids, ids)
	if err != nil {
		return nil, fmt.Errorf("load kept pairs: %w", err)
	}
	kept := map[[2]int64]bool{}
	for _, a := range apart {
		kept[[2]int64{a.QuestionID, a.OtherID}], kept[[2]int64{a.OtherID, a.QuestionID}] = true, true
	}
	inChapter := map[int64][]Duplicate{}
	for _, row := range rows {
		inChapter[row.ChapterID] = append(inChapter[row.ChapterID], row.Duplicate)
	}

	out := make(map[int64][]Duplicate, len(questions))
	for _, q := range questions {
		others := make([]Duplicate, 0, len(inChapter[q.ChapterID]))
		for _, o := range inChapter[q.ChapterID] {
			if o.ID != q.ID && !kept[[2]int64{q.ID, o.ID}] {
				others = append(others, o)
			}
		}
		out[q.ID] = closest(q.Stem, others)
	}

	return out, nil
}

// closest keeps the five questions most like text, the closest first.
func closest(text string, questions []Duplicate) []Duplicate {
	out := []Duplicate{}
	for _, q := range questions {
		if score := ai.Similarity(text, q.Stem); score >= DuplicateAt {
			q.Score = math.Round(score*100) / 100
			out = append(out, q)
		}
	}
	slices.SortFunc(out, func(a, b Duplicate) int { return cmp.Compare(b.Score, a.Score) })

	return out[:min(len(out), 5)]
}

// KeepApart records that two alike questions are both wanted, so neither is shown as the other's duplicate again.
func KeepApart(ctx context.Context, a, b int64, by *models.User) error {
	a, b = min(a, b), max(a, b)
	values := db.Values{"question_id": a, "other_id": b, "created_at": date.Now(ctx), "updated_at": date.Now(ctx)}
	if by != nil {
		values["user_id"] = by.ID
	}

	_, err := db.Table("duplicate_dismissals").InsertOrIgnore(ctx, values)

	return err
}

// Merge folds a duplicate into the question that stays: its past-paper sources and bookmarks move over, and it is rejected
// with a pointer to the one kept. Students' past answers keep pointing at the old question, so their history stays whole.
func Merge(ctx context.Context, duplicate, into *models.Question) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `insert into question_sources (question_id, exam, board, year, institution, unit, paper_id, paper_item)
			select ?, s.exam, s.board, s.year, s.institution, s.unit, s.paper_id, s.paper_item from question_sources s
			where s.question_id = ? and s.paper_item is null and not exists (
				select 1 from question_sources k where k.question_id = ? and k.exam = s.exam
				and k.board is not distinct from s.board and k.year is not distinct from s.year
				and k.institution is not distinct from s.institution and k.unit is not distinct from s.unit
				and k.paper_id is not distinct from s.paper_id)`,
			into.ID, duplicate.ID, into.ID)
		if err != nil {
			return fmt.Errorf("copy sources: %w", err)
		}
		// A place on a paper belongs to one question, so it moves instead of being copied.
		if _, err = db.Table("question_sources").WhereEq("question_id", duplicate.ID).WhereNotNull("paper_item").
			Update(ctx, db.Values{"question_id": into.ID}); err != nil {
			return fmt.Errorf("move paper places: %w", err)
		}
		_, err = db.Exec(ctx, `update bookmarks set question_id = ? where question_id = ?
			and user_id not in (select user_id from bookmarks where question_id = ?)`, into.ID, duplicate.ID, into.ID)
		if err != nil {
			return fmt.Errorf("move bookmarks: %w", err)
		}

		return model.Update(ctx, duplicate, db.Values{"status": models.Rejected, "merged_into": into.ID})
	})
}

// Sample verdicts.
const (
	SamplePending  = "pending"
	SampleAgree    = "agree"
	SampleDisagree = "disagree"
)

// DrawQualitySample sends a share of each group's published questions back to a second reviewer once a month. A question
// is sampled once a month even when several groups study it.
func DrawQualitySample(ctx context.Context) (int, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return 0, err
	}
	if cfg.QualitySamplePercent <= 0 {
		return 0, nil
	}
	now := date.Now(ctx).In(Dhaka)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	tracks, err := db.Select[int64](ctx, "select id from tracks order by sort, id")
	if err != nil {
		return 0, err
	}

	drawn := 0
	for _, track := range tracks {
		total, err := db.Select[int](ctx, `select cast(count(*) as integer) from questions
			where status = ? and subject_id in (select subject_id from subject_track where track_id = ?)`, models.Published, track)
		if err != nil {
			return drawn, err
		}
		size := int(math.Ceil(float64(total[0]) * float64(cfg.QualitySamplePercent) / 100))
		if size == 0 {
			continue
		}
		taken, err := db.Select[int](ctx, "select cast(count(*) as integer) from quality_samples where track_id = ? and month = ?", track, month)
		if err != nil {
			return drawn, err
		}
		if taken[0] >= size {
			continue
		}
		res, err := db.Exec(ctx, `insert into quality_samples (question_id, track_id, month, first_reviewer_id, verdict, created_at, updated_at)
			select id, ?, ?, reviewed_by, ?, now(), now() from questions
			where status = ? and subject_id in (select subject_id from subject_track where track_id = ?)
			and id not in (select question_id from quality_samples where month = ?)
			order by random() limit ?`, track, month, SamplePending, models.Published, track, month, size-taken[0])
		if err != nil {
			return drawn, fmt.Errorf("draw quality sample: %w", err)
		}
		n, _ := res.RowsAffected()
		drawn += int(n)
	}

	return drawn, nil
}

// DrawQualitySampleTask is the scheduled form of DrawQualitySample.
func DrawQualitySampleTask(ctx context.Context) error {
	_, err := DrawQualitySample(ctx)

	return err
}

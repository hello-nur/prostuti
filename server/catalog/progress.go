package catalog

import (
	"context"
	"math"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type SubjectScore struct {
	SubjectID int64   `json:"subject_id"`
	NameEn    string  `json:"name_en"`
	NameBn    string  `json:"name_bn"`
	Answered  int     `json:"answered"`
	Correct   int     `json:"correct"`
	Accuracy  float64 `json:"accuracy"`
}

type ChapterScore struct {
	ChapterID int64   `json:"chapter_id"`
	SubjectID int64   `json:"subject_id"`
	Subject   string  `json:"subject"`
	SubjectBn string  `json:"subject_bn"`
	Number    int     `json:"number"`
	Name      string  `json:"name"`
	Answered  int     `json:"answered"`
	Correct   int     `json:"correct"`
	Accuracy  float64 `json:"accuracy"`
}

type TestScore struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Percent     float64   `json:"percent"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type Progress struct {
	Stats    Stats          `json:"stats"`
	Subjects []SubjectScore `json:"subjects"`
	Weak     []ChapterScore `json:"weak"`
	Tests    []TestScore    `json:"tests"`
}

// WeakAfter is how many answers a chapter needs before it can count as weak...
const WeakAfter = 5

// StudentProgress shows accuracy per subject, the weakest chapters and recent mock test scores.
func StudentProgress(ctx context.Context, userID int64) (Progress, error) {
	var p Progress
	var err error

	if p.Stats, err = StudentStats(ctx, userID); err != nil {
		return p, err
	}

	answered := func() *db.Query {
		return db.Table("attempt_answers").
			Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
			Join("questions", "questions.id", "=", "attempt_answers.question_id").
			WhereEq("attempts.user_id", userID).
			WhereNotNull("attempt_answers.is_correct")
	}
	tally := "count(*) as answered, sum(case when attempt_answers.is_correct then 1 else 0 end) as correct"

	err = answered().
		Join("subjects", "subjects.id", "=", "questions.subject_id").
		Select("subjects.id as subject_id", "subjects.name_en", "subjects.name_bn").
		SelectRaw(tally).
		GroupBy("subjects.id", "subjects.name_en", "subjects.name_bn").
		OrderBy("subjects.name_en").
		GetInto(ctx, &p.Subjects)
	if err != nil {
		return p, err
	}
	for i := range p.Subjects {
		p.Subjects[i].Accuracy = percent(p.Subjects[i].Correct, p.Subjects[i].Answered)
	}

	err = answered().
		Join("chapters", "chapters.id", "=", "questions.chapter_id").
		Join("subjects", "subjects.id", "=", "chapters.subject_id").
		Select("chapters.id as chapter_id", "subjects.id as subject_id", "subjects.name_en as subject", "subjects.name_bn as subject_bn", "chapters.number").
		SelectRaw(models.ChapterNameSQL(models.StudyVersion(ctx), "chapters")+" as name").
		SelectRaw(tally).
		GroupBy("chapters.id", "subjects.id", "subjects.name_en", "subjects.name_bn", "chapters.number").
		HavingRaw("count(*) >= ?", WeakAfter).
		OrderByRaw("sum(case when attempt_answers.is_correct then 1 else 0 end)::float / count(*)").
		Limit(6).
		GetInto(ctx, &p.Weak)
	if err != nil {
		return p, err
	}
	for i := range p.Weak {
		p.Weak[i].Accuracy = percent(p.Weak[i].Correct, p.Weak[i].Answered)
	}

	mocks, err := model.Query[models.Attempt]().
		WhereEq("user_id", userID).
		WhereEq("mode", models.Mock).
		WhereNotNull("submitted_at").
		OrderByDesc("submitted_at").
		Limit(15).
		Get(ctx)
	if err != nil {
		return p, err
	}
	for i := len(mocks) - 1; i >= 0; i-- {
		m := mocks[i]
		score := 0.0
		if m.Total > 0 {
			score = math.Round(max(m.Score, 0)/float64(m.Total)*1000) / 10
		}
		p.Tests = append(p.Tests, TestScore{ID: m.ID, Title: m.Title, Percent: score, SubmittedAt: *m.SubmittedAt})
	}

	return p, nil
}

func percent(correct, answered int) float64 {
	if answered == 0 {
		return 0
	}

	return math.Round(float64(correct)*1000/float64(answered)) / 10
}

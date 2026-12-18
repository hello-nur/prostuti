package catalog

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// BankFilters narrows the board question bank and the creative question list.
type BankFilters struct {
	Subject string `json:"subject"`
	Chapter int    `json:"chapter"`
	Board   string `json:"board"`
	Year    int    `json:"year"`
}

// BankQuestions are the published past board and admission questions of the given subjects.
func BankQuestions(subjectIDs []int64, f BankFilters) *model.Builder[models.Question] {
	sources := db.Table("question_sources").Select("question_id")
	if f.Board != "" {
		sources = sources.WhereEq("board", f.Board)
	}
	if f.Year != 0 {
		sources = sources.WhereEq("year", f.Year)
	}

	q := model.Query[models.Question]().
		WhereEq("status", models.Published).
		WhereIn("subject_id", subjectIDs).
		WhereIn("id", sources)

	return withChapter(q, f.Chapter)
}

// CreativeQuestions are the published written questions of the given subjects: creative questions (CQ) and
// past-paper style structured questions.
func CreativeQuestions(subjectIDs []int64, f BankFilters) *model.Builder[models.Question] {
	q := model.Query[models.Question]().
		WhereEq("status", models.Published).
		WhereIn("type", models.WrittenTypes).
		WhereIn("subject_id", subjectIDs)

	return withChapter(q, f.Chapter)
}

// LoadBody eager-loads what a student sees of a question: options or parts, sources and chapter.
func LoadBody(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return q.
		WithQuery("options", byPosition).
		WithQuery("parts", func(q *model.Builder[models.CQPart]) *model.Builder[models.CQPart] { return q.OrderBy("part") }).
		With("sources", "chapter", "subject")
}

// BankYears lists the years the bank has questions from for the given subjects, newest first.
func BankYears(ctx context.Context, subjectIDs []int64) ([]int, error) {
	return db.Table("question_sources").
		Join("questions", "questions.id", "=", "question_sources.question_id").
		WhereIn("questions.subject_id", subjectIDs).
		WhereEq("questions.status", models.Published).
		WhereNotNull("question_sources.year").
		Distinct().
		OrderByDesc("question_sources.year").
		Pluck[int](ctx, "question_sources.year")
}

func withChapter(q *model.Builder[models.Question], chapter int) *model.Builder[models.Question] {
	if chapter == 0 {
		return q
	}

	return q.WhereIn("chapter_id", db.Table("chapters").Select("id").WhereEq("number", chapter))
}

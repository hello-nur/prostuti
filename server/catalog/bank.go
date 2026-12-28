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

// BankQuestions are the published past board and admission questions of the given subjects in a version.
func BankQuestions(version string, subjectIDs []int64, f BankFilters) *model.Builder[models.Question] {
	sources := db.Table("question_sources").
		Join("question_papers", "question_papers.id", "=", "question_sources.paper_id").
		WhereEq("question_papers.rights_status", models.PaperRightsAuthorized).
		Select("question_sources.question_id")
	if f.Board != "" {
		sources = sources.WhereEq("question_sources.board", f.Board)
	}
	if f.Year != 0 {
		sources = sources.WhereEq("question_sources.year", f.Year)
	}

	q := model.Query[models.Question]().
		WhereEq("status", models.Published).
		WhereEq("origin", models.FromBoard).
		WhereIn("subject_id", subjectIDs).
		WhereIn("id", sources)

	return withChapter(models.InVersion(q, version), f.Chapter)
}

// CreativeQuestions are the published written questions of the given subjects: creative questions (CQ) and
// past-paper style structured questions.
func CreativeQuestions(version string, subjectIDs []int64, f BankFilters) *model.Builder[models.Question] {
	q := model.Query[models.Question]().
		WhereEq("status", models.Published).
		WhereIn("type", models.WrittenTypes).
		WhereIn("subject_id", subjectIDs)

	return withChapter(models.InVersion(q, version), f.Chapter)
}

// CreativeCounts are how many written questions of the subject the reader can answer, by chapter.
func CreativeCounts(ctx context.Context, subjectID int64) (map[int64]int, error) {
	rows, err := db.Select[struct {
		ChapterID int64 `db:"chapter_id"`
		N         int   `db:"n"`
	}](ctx, `select q.chapter_id, cast(count(*) as integer) as n from questions q
		where q.subject_id = ? and q.status = ? and q.type = any(cast(? as text[])) and `+models.VersionSQL("q")+` group by q.chapter_id`,
		subjectID, models.Published, models.WrittenTypes, models.StudyVersion(ctx))
	out := map[int64]int{}
	for _, r := range rows {
		out[r.ChapterID] = r.N
	}

	return out, err
}

// WrittenResult is a student's latest answer to a written question, with its marks once it is marked.
type WrittenResult struct {
	QuestionID int64  `json:"-" db:"question_id"`
	AnswerID   int64  `json:"answer_id" db:"answer_id"`
	Status     string `json:"status" db:"status"`
	Marks      int    `json:"marks" db:"marks"`
	OutOf      int    `json:"out_of" db:"out_of"`
}

// WrittenResults maps each of the questions the user has answered to their latest answer. An answer that could not be
// marked does not count.
func WrittenResults(ctx context.Context, userID int64, questionIDs []int64) (map[int64]WrittenResult, error) {
	out := map[int64]WrittenResult{}
	if len(questionIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[WrittenResult](ctx, `select distinct on (a.question_id) a.question_id, a.id as answer_id, a.status,
		cast((select coalesce(sum(coalesce(p.teacher_marks, p.ai_marks)), 0) from cq_answer_parts p where p.cq_answer_id = a.id) as integer) as marks,
		cast((select coalesce(sum(p.marks), 0) from cq_parts p where p.question_id = a.question_id) as integer) as out_of
		from cq_answers a where a.user_id = ? and a.question_id = any(?) and a.status <> ?
		order by a.question_id, a.id desc`, userID, questionIDs, models.CQFailed)
	for _, row := range rows {
		out[row.QuestionID] = row
	}

	return out, err
}

// LoadBody eager-loads what a student sees of a question: options or parts, sources and chapter.
func LoadBody(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return q.
		WithQuery("options", byPosition).
		WithQuery("parts", func(q *model.Builder[models.CQPart]) *model.Builder[models.CQPart] { return q.OrderBy("part") }).
		WithQuery("sources", models.ShownSources).
		With("chapter", "subject", "translation")
}

// BankYears lists the years the bank has questions from for the given subjects, newest first.
func BankYears(ctx context.Context, subjectIDs []int64, board string) ([]int, error) {
	q := db.Table("question_sources").
		Join("questions", "questions.id", "=", "question_sources.question_id").
		Join("question_papers", "question_papers.id", "=", "question_sources.paper_id").
		WhereIn("questions.subject_id", subjectIDs).
		WhereEq("questions.status", models.Published).
		WhereEq("questions.origin", models.FromBoard).
		WhereEq("question_papers.rights_status", models.PaperRightsAuthorized).
		WhereNotNull("question_sources.year").
		WhereRaw(models.VersionSQL("questions"), models.StudyVersion(ctx)).
		Distinct()
	if board != "" {
		q = q.WhereEq("question_sources.board", board)
	}

	return q.OrderByDesc("question_sources.year").Pluck[int](ctx, "question_sources.year")
}

func withChapter(q *model.Builder[models.Question], chapter int) *model.Builder[models.Question] {
	if chapter == 0 {
		return q
	}

	return q.WhereIn("chapter_id", db.Table("chapters").Select("id").WhereEq("number", chapter))
}

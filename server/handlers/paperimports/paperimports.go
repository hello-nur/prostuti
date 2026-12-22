// Package paperimports saves a checked past paper: every question goes to the review queue with where it appeared.
package paperimports

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

func Create(r *web.Request) *web.Response {
	subjects, err := model.Query[models.Subject]().OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := model.Query[models.Chapter]().OrderBy("subject_id").OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/PaperImport", inertia.Props{
		"subjects": subjects,
		"chapters": chapters,
		"boards":   models.Boards,
		"exams":    models.SourceExams,
	})
}

type Item struct {
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	// MergeInto names an existing question that is the same: the paper is added to its sources instead of a new question.
	MergeInto int64 `json:"merge_into"`
}

// Source is the paper the questions came from, such as SSC Dhaka 2023 or Admission DU A unit 2022.
type Source struct {
	Exam        string `json:"exam"`
	Board       string `json:"board"`
	Year        int    `json:"year"`
	Institution string `json:"institution"`
	Unit        string `json:"unit"`
}

func (s *Source) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Exam, rule.Required, rule.In(models.SourceExams...)),
		rule.Field(&s.Board, rule.When(s.Board != "", rule.In(models.Boards...))),
		rule.Field(&s.Year, rule.When(s.Year != 0, rule.Between(1990, 2100))),
		rule.Field(&s.Institution, rule.Max(100)),
		rule.Field(&s.Unit, rule.Max(50)),
	)
}

type Import struct {
	ChapterID int64  `json:"chapter_id"`
	Source    Source `json:"source"`
	Items     []Item `json:"items"`
}

func (f *Import) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Items, rule.Required, rule.Max(300)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Import]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	chapter, err := model.Find[models.Chapter](r, form.ChapterID)
	if err != nil {
		return web.Fail(err)
	}
	target, err := models.SubjectTarget(r, chapter.SubjectID)
	if err != nil {
		return web.Fail(err)
	}
	if !user.Can(r, permissions.QuestionsImport, target) {
		return web.Invalid("chapter_id", "You cannot import questions for this subject.")
	}

	source := actions.SourceInput{
		Exam: form.Source.Exam, Board: form.Source.Board, Year: form.Source.Year,
		Institution: form.Source.Institution, Unit: form.Source.Unit,
	}
	var create []actions.QuestionInput
	var merges []int64
	for i, item := range form.Items {
		if item.MergeInto != 0 {
			merges = append(merges, item.MergeInto)
			continue
		}
		in := actions.QuestionInput{
			Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: item.Stem,
			Options: item.Options, Correct: item.Correct, Explanation: item.Explanation, Difficulty: 3,
			Sources: []actions.SourceInput{source}, Status: models.InReview, Origin: models.FromBoard, CreatedBy: &user.ID,
		}
		if err := in.Check(); err != nil {
			return web.Invalid(fmt.Sprintf("items.%d", i), fmt.Sprintf("Question %d: %s", i+1, err.Error()))
		}
		create = append(create, in)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, in := range create {
			if _, err := actions.CreateQuestion(ctx, in); err != nil {
				return err
			}
		}
		for _, id := range merges {
			if err := addSource(ctx, id, chapter.ID, source); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	err = actions.Audit(r, "questions.paper_imported", "chapter", chapter.ID, map[string]any{
		"created": len(create), "merged": len(merges), "exam": form.Source.Exam, "board": form.Source.Board, "year": form.Source.Year,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%d questions sent to the review queue, %d added to existing questions.", len(create), len(merges)))

	return web.RedirectRoute("admin.review.index")
}

// addSource notes that an existing question of the chapter also appeared in this paper.
func addSource(ctx context.Context, questionID, chapterID int64, s actions.SourceInput) error {
	exists, err := model.Query[models.Question]().WhereEq("id", questionID).WhereEq("chapter_id", chapterID).Exists(ctx)
	if err != nil || !exists {
		return err
	}
	values := db.Values{"question_id": questionID, "exam": s.Exam}
	for col, v := range map[string]string{"board": s.Board, "institution": s.Institution, "unit": s.Unit} {
		if v = strings.TrimSpace(v); v != "" {
			values[col] = v
		}
	}
	if s.Year != 0 {
		values["year"] = s.Year
	}

	return db.Table("question_sources").Insert(ctx, values)
}

// Package paperimports saves a checked past paper: every question goes to the review queue with where it appeared.
package paperimports

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/adminquestionpapers"
	"app/links"
	"app/models"
	"app/permissions"
)

func Create(r *web.Request) *web.Response {
	subjects, err := catalog.SubjectChoices(r)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := catalog.ChapterChoices(r)
	if err != nil {
		return web.Fail(err)
	}

	paper, err := linkedPaper(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/PaperImport", inertia.Props{
		"paper":    paper,
		"subjects": subjects,
		"chapters": chapters,
		"boards":   models.Boards,
		"exams":    models.SourceExams,
	})
}

// paperInfo is the paper the questions go on, when staff came from its page.
type paperInfo struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SubjectID *int64 `json:"subject_id"`
}

func linkedPaper(r *web.Request) (*paperInfo, error) {
	id := links.Number(r, "QuestionPaper", r.URL.Query().Get("paper_id"))
	if id == 0 {
		return nil, nil
	}
	paper, err := adminquestionpapers.Mine(r, id)
	if err != nil {
		return nil, err
	}
	if paper.RightsStatus != models.PaperRightsAuthorized {
		return nil, auth.DenyAsNotFound()
	}
	name, _ := actions.PaperName(paper)

	return &paperInfo{ID: paper.ID, Name: name, SubjectID: paper.SubjectID}, nil
}

type Item struct {
	// Number is the question's number on the paper, and ChapterID its chapter when it differs from the import's.
	Number      int      `json:"number"`
	ChapterID   int64    `json:"chapter_id"`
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
	ChapterID int64 `json:"chapter_id"`
	// PaperID puts the questions on a recorded paper, whose details then replace Source.
	PaperID int64  `json:"paper_id"`
	Source  Source `json:"source"`
	Items   []Item `json:"items"`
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
	source := actions.SourceInput{
		Exam: form.Source.Exam, Board: form.Source.Board, Year: form.Source.Year,
		Institution: form.Source.Institution, Unit: form.Source.Unit,
	}
	var paper *models.QuestionPaper
	if form.PaperID != 0 {
		p, err := adminquestionpapers.Mine(r, form.PaperID)
		if err != nil {
			return web.Fail(err)
		}
		if p.RightsStatus != models.PaperRightsAuthorized {
			return web.Invalid("paper_id", "Authorize the paper's reuse rights before adding questions.")
		}
		paper, source = &p, actions.PaperSource(p, "")
	}

	chapters, invalid := importChapters(r, user, form)
	if invalid != nil {
		return invalid
	}
	var create []actions.QuestionInput
	type merge struct {
		id, chapter, subject int64
		source               actions.SourceInput
	}
	var merges []merge
	for i, item := range form.Items {
		chapter := chapters[cmp.Or(item.ChapterID, form.ChapterID)]
		from := source
		if paper != nil {
			from.PaperItem = fmt.Sprintf("MCQ %d", cmp.Or(item.Number, i+1))
		}
		if item.MergeInto != 0 {
			merges = append(merges, merge{item.MergeInto, chapter.ID, chapter.SubjectID, from})
			continue
		}
		in := actions.QuestionInput{
			Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: item.Stem,
			Options: item.Options, Correct: item.Correct, Explanation: item.Explanation, Difficulty: 3,
			Sources: []actions.SourceInput{from}, Status: models.InReview, Origin: models.FromBoard, CreatedBy: &user.ID,
		}
		if err := in.Check(); err != nil {
			return web.Invalid(fmt.Sprintf("items.%d", i), fmt.Sprintf("Question %d: %s", cmp.Or(item.Number, i+1), err.Error()))
		}
		create = append(create, in)
	}

	// On a paper, a taken number or a chapter of another subject stops the whole import, so half a paper is never saved.
	var problem string
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, in := range create {
			if _, err := actions.CreateQuestion(ctx, in); err != nil {
				problem = in.Sources[0].PaperItem + ": " + err.Error()
				return err
			}
		}
		for _, m := range merges {
			if paper == nil {
				if err := addSource(ctx, m.id, m.chapter, m.source); err != nil {
					return err
				}
				continue
			}
			question, err := model.Query[models.Question]().WhereEq("subject_id", m.subject).Find(ctx, m.id)
			if err == nil {
				err = actions.AddToPaper(ctx, question, *paper, m.source.PaperItem)
			}
			if err != nil {
				problem = m.source.PaperItem + ": " + err.Error()
				return err
			}
		}
		return nil
	})
	if err != nil && paper != nil && problem != "" {
		return web.Invalid("items", problem+". Nothing was saved.")
	}
	if err != nil {
		return web.Fail(err)
	}

	err = actions.Audit(r, "questions.paper_imported", "chapter", form.ChapterID, map[string]any{
		"created": len(create), "merged": len(merges), "exam": source.Exam, "board": source.Board, "year": source.Year, "paper_id": form.PaperID,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%d questions sent to the review queue, %d added to existing questions.", len(create), len(merges)))
	if paper != nil {
		return web.RedirectRoute("admin.question-papers.show", "question_paper", paper.ID)
	}

	return web.RedirectRoute("admin.review.index")
}

// importChapters loads every chapter the questions go to, once the user may import into each one's subject.
func importChapters(r *web.Request, user *models.User, form Import) (map[int64]models.Chapter, *web.Response) {
	ids := []int64{form.ChapterID}
	for _, item := range form.Items {
		if item.ChapterID != 0 && !slices.Contains(ids, item.ChapterID) {
			ids = append(ids, item.ChapterID)
		}
	}
	list, err := model.Query[models.Chapter]().WhereIn("id", ids).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	if len(list) != len(ids) {
		return nil, web.Invalid("chapter_id", "Choose a chapter for every question.")
	}
	chapters, checked := map[int64]models.Chapter{}, map[int64]bool{}
	for _, c := range list {
		chapters[c.ID] = c
		if checked[c.SubjectID] {
			continue
		}
		checked[c.SubjectID] = true
		target, err := models.SubjectTarget(r, c.SubjectID)
		if err != nil {
			return nil, web.Fail(err)
		}
		if !user.Can(r, permissions.QuestionsImport, target) {
			return nil, web.Invalid("chapter_id", "You cannot import questions for this subject.")
		}
	}

	return chapters, nil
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

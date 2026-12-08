package adminquestions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Status    string `json:"status"`
	SubjectID int64  `json:"subject_id"`
	ChapterID int64  `json:"chapter_id"`
	Origin    string `json:"origin"`
	Search    string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Question]().
		WithQuery("options", byPosition).
		With("subject", "chapter", "creator")
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.SubjectID != 0 {
		q = q.WhereEq("subject_id", filters.SubjectID)
	}
	if filters.ChapterID != 0 {
		q = q.WhereEq("chapter_id", filters.ChapterID)
	}
	if filters.Origin != "" {
		q = q.WhereEq("origin", filters.Origin)
	}
	if filters.Search != "" {
		q = q.WhereLike("stem", "%"+filters.Search+"%", false)
	}
	if user := models.CurrentUser(r); !user.CanReview() {
		q = q.WhereEq("created_by", user.ID)
	}

	questions, err := q.OrderByDesc("updated_at").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	subjects, chapters, err := syllabus(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/Index", inertia.Props{
		"questions": questions,
		"filters":   filters,
		"subjects":  subjects,
		"chapters":  chapters,
		"statuses":  models.QuestionStatuses,
	})
}

func Create(r *web.Request) *web.Response {
	subjects, chapters, err := syllabus(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/Edit", inertia.Props{
		"question": nil,
		"subjects": subjects,
		"chapters": chapters,
		"statuses": allowedStatuses(models.CurrentUser(r)),
	})
}

type QuestionForm struct {
	SubjectID   int64    `json:"subject_id"`
	ChapterID   int64    `json:"chapter_id"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation *string  `json:"explanation"`
	Difficulty  int      `json:"difficulty"`
	Status      string   `json:"status"`
	SourceNote  *string  `json:"source_note"`
}

func (f *QuestionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Stem, rule.Required, rule.Max(3000)),
		rule.Field(&f.Options, rule.Required, rule.Size(4), rule.Each(rule.Required, rule.Max(500))),
		rule.Field(&f.Correct, rule.Between(0, 3)),
		rule.Field(&f.Explanation, rule.Max(2000)),
		rule.Field(&f.Difficulty, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "review", "published", "hidden", "rejected")),
		rule.Field(&f.SourceNote, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	in, resp := input(r, form, user)
	if resp != nil {
		return resp
	}
	in.Origin = models.FromManual
	in.CreatedBy = &user.ID

	q, err := actions.CreateQuestion(r, in)
	if err != nil {
		return web.Invalid("stem", err.Error())
	}

	inertia.Flash(r, "toast", "Question saved.")

	return web.RedirectRoute("admin.questions.edit", "question", q.ID)
}

func Edit(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().WithQuery("options", byPosition).With("creator").FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	subjects, chapters, err := syllabus(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := model.Query[models.Report]().With("user").WhereEq("question_id", question.ID).Latest("created_at").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/Edit", inertia.Props{
		"question": question,
		"reports":  reports,
		"subjects": subjects,
		"chapters": chapters,
		"statuses": allowedStatuses(models.CurrentUser(r)),
	})
}

func Update(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().WithQuery("options", byPosition).FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}

	in, resp := input(r, form, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	if err := actions.UpdateQuestion(r, &question, in); err != nil {
		return web.Invalid("stem", err.Error())
	}

	inertia.Flash(r, "toast", "Question updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &question); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Question deleted.")

	return web.RedirectRoute("admin.questions.index")
}

// input checks the chapter belongs to the subject and keeps teachers from publishing their own questions.
func input(r *web.Request, form QuestionForm, user *models.User) (actions.QuestionInput, *web.Response) {
	chapter, err := model.Find[models.Chapter](r, form.ChapterID)
	if err != nil {
		return actions.QuestionInput{}, web.Fail(err)
	}
	if chapter.SubjectID != form.SubjectID {
		return actions.QuestionInput{}, web.Invalid("chapter_id", "This chapter is not in the chosen subject.")
	}

	status := models.QuestionStatus(form.Status)
	var reviewer *int64
	if user.CanReview() {
		if status == models.Published {
			reviewer = &user.ID
		}
	} else if status != models.Draft {
		status = models.InReview
	}

	return actions.QuestionInput{
		SubjectID:   form.SubjectID,
		ChapterID:   form.ChapterID,
		Stem:        form.Stem,
		Options:     form.Options,
		Correct:     form.Correct,
		Explanation: deref(form.Explanation),
		Difficulty:  form.Difficulty,
		Status:      status,
		SourceNote:  deref(form.SourceNote),
		ReviewedBy:  reviewer,
	}, nil
}

func allowedStatuses(user *models.User) []models.QuestionStatus {
	if user.CanReview() {
		return models.QuestionStatuses
	}

	return []models.QuestionStatus{models.Draft, models.InReview}
}

func syllabus(r *web.Request) ([]models.Subject, []models.Chapter, error) {
	subjects, err := model.Query[models.Subject]().OrderBy("sort").Get(r)
	if err != nil {
		return nil, nil, err
	}
	chapters, err := model.Query[models.Chapter]().OrderBy("subject_id").OrderBy("number").Get(r)

	return subjects, chapters, err
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

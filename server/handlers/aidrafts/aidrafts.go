// Package aidrafts lets reviewers ask the AI for new questions, which land in the review queue.
package aidrafts

import (
	"cmp"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/catalog"
	"app/jobs"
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
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.AIDrafts)
	batches, err := actions.InSubjectScope(model.Query[models.AIBatch](), "(select c.subject_id from chapters c where c.id = chapter_id)", scopes, everywhere).
		With("chapter.subject").
		WithQuery("requests", func(q *model.Builder[models.AIRequest]) *model.Builder[models.AIRequest] { return q.OrderBy("id") }).
		OrderByDesc("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	client, err := actions.StaffAI(r, &models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := catalog.ClassChoices(r)
	if err != nil {
		return web.Fail(err)
	}
	asked, err := actions.AskedYears(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/AI/Create", inertia.Props{
		"classes":    classes,
		"subjects":   subjects,
		"chapters":   chapters,
		"batches":    batches,
		"asked":      asked,
		"year":       date.Now(r).Year(),
		"configured": client.Can(ai.PartSets),
	})
}

type DraftRequest struct {
	ChapterID  int64  `json:"chapter_id"`
	Count      int    `json:"count"`
	Difficulty int    `json:"difficulty"`
	Language   string `json:"language"`
	// Focus and the years are left out by pages opened before they were added.
	Focus    string `json:"focus"`
	YearFrom int    `json:"year_from"`
	YearTo   int    `json:"year_to"`
}

// firstYear is the oldest exam year to follow: older papers were written for another curriculum.
const firstYear = 2010

func (f *DraftRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Count, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.Difficulty, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Language, rule.Required, rule.In("bn", "en")),
		rule.Field(&f.Focus, rule.In(ai.FocusMixed, ai.FocusPast, ai.FocusImportant, ai.FocusMost)),
	)
}

func Store(r *web.Request) *web.Response {
	client, err := actions.StaffAI(r, &models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if !client.Can(ai.PartSets) {
		return web.Invalid("chapter_id", "Add a Groq or Gemini key in Admin → AI services first.")
	}

	form, err := r.Validate[DraftRequest]()
	if err != nil {
		return web.Fail(err)
	}

	focus := jobs.Focus{Kind: cmp.Or(form.Focus, ai.FocusMixed)}
	if focus.Kind != ai.FocusMixed && (form.YearFrom != 0 || form.YearTo != 0) {
		if form.YearFrom < firstYear || form.YearTo > date.Now(r).Year() || form.YearFrom > form.YearTo {
			return web.Invalid("year_from", "Choose the years again.")
		}
		focus.YearFrom, focus.YearTo = &form.YearFrom, &form.YearTo
	}

	user := models.CurrentUser(r)
	batch := models.AIBatch{
		UserID:     &user.ID,
		ChapterID:  form.ChapterID,
		Count:      form.Count,
		Difficulty: form.Difficulty,
		Language:   form.Language,
		Focus:      focus.Kind,
		YearFrom:   focus.YearFrom,
		YearTo:     focus.YearTo,
		Status:     models.BatchQueued,
	}
	if err := model.Create(r, &batch); err != nil {
		return web.Fail(err)
	}

	_, err = queue.Dispatch(r, jobs.GenerateDrafts{
		ChapterID:  form.ChapterID,
		Count:      form.Count,
		Difficulty: form.Difficulty,
		Language:   form.Language,
		Focus:      focus,
		UserID:     &user.ID,
		BatchID:    &batch.ID,
	})
	if err != nil {
		message := err.Error()
		_ = model.Update(r, &batch, db.Values{"status": models.BatchFailed, "error": &message, "finished_at": date.Now(r)})
		return web.Fail(err)
	}

	if err := actions.Audit(r, "ai.drafts_requested", "chapter", form.ChapterID, map[string]any{"count": form.Count, "difficulty": form.Difficulty, "batch": batch.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "The AI is writing the questions. The bell will tell you when they are ready.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	batch, err := model.FromRoute[models.AIBatch](r, "batch")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &batch, "chapter.subject"); err != nil {
		return web.Fail(err)
	}

	calls, err := model.Query[models.AIRequest]().WhereEq("ai_batch_id", batch.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	questions, err := catalog.LoadBody(model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID)).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	ids := make([]int64, len(questions))
	for i, q := range questions {
		ids[i] = q.ID
	}
	saved, err := catalog.Bookmarked(r, user.ID, ids)
	if err != nil {
		return web.Fail(err)
	}
	cards := make([]catalog.StudyCard, len(questions))
	for i, q := range questions {
		cards[i] = catalog.Card(r, q, saved)
	}

	if err := markSeen(r, &batch, user); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/AI/Show", inertia.Props{
		"batch":     batch,
		"calls":     calls,
		"questions": cards,
	})
}

// markSeen clears the bell's notice once the reviewer who asked opens a finished batch.
func markSeen(r *web.Request, batch *models.AIBatch, user *models.User) error {
	if !batch.Finished() || batch.SeenAt != nil || batch.UserID == nil || *batch.UserID != user.ID {
		return nil
	}

	return model.Update(r, batch, db.Values{"seen_at": date.Now(r)})
}

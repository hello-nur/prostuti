// Package aidrafts lets reviewers ask the AI for new questions, which land in the review queue.
package aidrafts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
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
	recent, err := model.Query[models.AIRequest]().OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/AI/Create", inertia.Props{
		"subjects":   subjects,
		"chapters":   chapters,
		"recent":     recent,
		"configured": client.Configured(),
	})
}

type DraftRequest struct {
	ChapterID  int64  `json:"chapter_id"`
	Count      int    `json:"count"`
	Difficulty int    `json:"difficulty"`
	Language   string `json:"language"`
}

func (f *DraftRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Count, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.Difficulty, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Language, rule.Required, rule.In("bn", "en")),
	)
}

func Store(r *web.Request) *web.Response {
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.Configured() {
		return web.Invalid("chapter_id", "Add a Groq or Gemini key in Admin → Settings first.")
	}

	form, err := r.Validate[DraftRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, err = queue.Dispatch(r, jobs.GenerateDrafts{
		ChapterID:  form.ChapterID,
		Count:      form.Count,
		Difficulty: form.Difficulty,
		Language:   form.Language,
		UserID:     &user.ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Audit(r, "ai.drafts_requested", "chapter", form.ChapterID, map[string]any{"count": form.Count, "difficulty": form.Difficulty}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "The AI is writing the questions. They will appear in the review queue in a minute or two.")

	return web.Back()
}

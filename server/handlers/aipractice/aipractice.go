// Package aipractice lets a student ask the AI for a fresh practice set on one chapter.
package aipractice

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/jobs"
	"app/lang"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	track, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := model.Query[models.Chapter]().WhereIn("subject_id", subjectIDs(subjects)).OrderBy("subject_id").OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	access, err := actions.SetAccess(r, user)
	enabled := err == nil
	if err != nil && !errors.Is(err, actions.ErrStudyAIOff) {
		return web.Fail(err)
	}
	used, err := actions.AIPracticeUsed(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("AIPractice/Create", inertia.Props{
		"track":    track,
		"subjects": subjects,
		"chapters": models.ChaptersIn(user.Version(), chapters),
		"enabled":  enabled,
		"limit":    access.Limit,
		"used":     used,
		"ownKey":   access.OwnKey,
	})
}

// MostQuestions is the largest set the AI writes at once. More would take many minutes on a free AI plan.
const MostQuestions = 30

type Request struct {
	ChapterID  int64  `json:"chapter_id"`
	Count      int    `json:"count"`
	Difficulty int    `json:"difficulty"`
	Language   string `json:"language"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.Count, rule.Required, rule.Between(3, MostQuestions)),
		rule.Field(&f.Difficulty, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Language, rule.Required, rule.In("bn", "en")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := Start(r, models.CurrentUser(r), []int64{form.ChapterID}, form.Count, form.Difficulty, form.Language, 0)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.Invalid("chapter_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

// Start creates the practice set, or a timed test when minutes is not 0, and queues the AI to write it.
func Start(r *web.Request, user *models.User, chapterIDs []int64, count, difficulty int, language string, minutes int) (*models.Attempt, error) {
	attempt, err := actions.StartAIPractice(r, user, actions.AIPracticeRequest{
		ChapterIDs: chapterIDs, Count: count, Difficulty: difficulty, Language: language, Minutes: minutes,
		BanglaTitle: lang.BanglaPage(r),
	})
	if err != nil {
		return nil, err
	}

	if _, err := queue.Dispatch(r, jobs.PrepareAIPractice{AttemptID: attempt.ID}); err != nil {
		return nil, err
	}

	return attempt, nil
}

func subjectIDs(subjects []models.Subject) []int64 {
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}

	return ids
}

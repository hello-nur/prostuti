// Package adminquestionpools shows how well stocked each chapter is with questions, and sets which subjects the AI keeps
// stocked, how far, and what it may cost.
package adminquestionpools

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
	"app/services"
	"app/settings"
)

type subjectPool struct {
	Slug     string `json:"slug"`
	NameEn   string `json:"name_en"`
	NameBn   string `json:"name_bn"`
	On       bool   `json:"on"`
	Chapters int    `json:"chapters"`
	Students int    `json:"students"`
	// Ready tells whether the AI has something to write from: a chapter text or known textbook pages.
	Ready bool `json:"ready"`
	// MissingMCQ and MissingCQ are what filling the subject to its goals still takes.
	MissingMCQ int `json:"missing_mcq"`
	MissingCQ  int `json:"missing_cq"`
	Waiting    int `json:"waiting"`
}

type Filters struct {
	// Subject is the slug of the subject whose chapters are open on the page.
	Subject string `json:"subject"`
}

// Index loads each part only when it is asked for: the page asks for work and batches every few seconds.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPools", inertia.Props{
		"pool": cfg.Pool, "taka_per_million": cfg.AITakaPerMillion, "configured": client.Can(ai.PartPoolWrite, ai.PartPoolCheck), "reads_books": client.ReadsBooks(),
		"subjects": inertia.Lazy(func(ctx context.Context) ([]subjectPool, error) { return subjectPools(ctx, cfg.Pool) }),
		"chapters": inertia.Lazy(func(ctx context.Context) ([]actions.PoolChapter, error) {
			if filters.Subject == "" {
				return []actions.PoolChapter{}, nil
			}

			return actions.PoolChapters(ctx, []string{filters.Subject}, cfg.Pool)
		}),
		"opened":      filters.Subject,
		"cost":        inertia.Lazy(actions.MeasurePoolCost),
		"tokens_used": inertia.Lazy(actions.PoolMonthTokens),
		"work":        inertia.Lazy(actions.PoolWorkToday),
		"batches": inertia.Lazy(func(ctx context.Context) ([]models.AIBatch, error) {
			return model.Query[models.AIBatch]().With("chapter.subject").WhereNull("user_id").OrderByDesc("id").Limit(8).Get(ctx)
		}),
	})
}

// subjectPools is the stock of every subject that has chapters.
func subjectPools(ctx context.Context, pool settings.Pool) ([]subjectPool, error) {
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	slugs := make([]string, len(subjects))
	for i, s := range subjects {
		slugs[i] = s.Slug
	}
	chapters, err := actions.PoolChapters(ctx, slugs, pool)
	if err != nil {
		return nil, err
	}
	bySubject := map[string][]actions.PoolChapter{}
	for _, c := range chapters {
		bySubject[c.Subject] = append(bySubject[c.Subject], c)
	}
	list := []subjectPool{}
	for _, s := range subjects {
		if len(bySubject[s.Slug]) == 0 {
			continue
		}
		p := subjectPool{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, On: slices.Contains(pool.Subjects, s.Slug), Chapters: len(bySubject[s.Slug])}
		for _, c := range bySubject[s.Slug] {
			p.Students = c.Students
			p.Ready = p.Ready || c.Text || c.Pages
			p.MissingMCQ += c.MissingMCQ()
			p.MissingCQ += c.MissingCQ()
			p.Waiting += c.MCQWaiting + c.CQWaiting
		}
		list = append(list, p)
	}

	return list, nil
}

type Form struct {
	settings.Pool `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subjects, rule.Max(500)),
		rule.Field(&f.MCQ, rule.Between(0, 500)),
		rule.Field(&f.CQ, rule.Between(0, 100)),
		rule.Field(&f.Ahead, rule.Between(0, 200)),
		rule.Field(&f.Most, rule.Between(0, 2000)),
		rule.Field(&f.MonthlyTokens, rule.Between(0, 1_000_000_000)),
		rule.Field(&f.DailyTokens, rule.Between(0, 100_000_000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	known, err := model.Query[models.Subject]().WhereIn("slug", append([]string{""}, form.Subjects...)).Pluck[string](r, "slug")
	if err != nil {
		return web.Fail(err)
	}
	form.Subjects = known
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Pool
	cfg.Pool = form.Pool
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.question_pools_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Pool}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Question pools saved.")

	return web.Back()
}

type Order struct {
	Type string `json:"type"`
}

func (f *Order) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.Required, rule.In("mcq", "cq")))
}

// Store writes questions for one chapter now, whether or not its subject is switched on.
func Store(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Order]()
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.Can(ai.PartPoolWrite, ai.PartPoolCheck) {
		return web.Invalid("type", "Add a Groq or Gemini key in Admin → AI services first.")
	}
	order := actions.PoolOrder{ChapterID: chapter.ID, Type: models.QuestionType(form.Type), Count: 12}
	if order.Type == models.CQ {
		order.Count = 2
	}
	if err := jobs.QueuePool(r, order, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "ai.pool_requested", "chapter", chapter.ID, map[string]any{"type": form.Type, "count": order.Count}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("The AI is writing %d questions. This page shows how far it is.", order.Count))

	return web.Back()
}

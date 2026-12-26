// Package adminaskedtopics shows staff the topics that the AI found in real board papers on the web, with the page each came
// from. Wrong ones can be hidden, and a new search started.
package adminaskedtopics

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
	"app/permissions"
	"app/services"
	"app/settings"
)

// subject is a choice in the page's list, with how many papers were read for it.
type subject struct {
	ID     int64  `json:"id" db:"id"`
	Slug   string `json:"slug" db:"slug"`
	NameEn string `json:"name_en" db:"name_en"`
	NameBn string `json:"name_bn" db:"name_bn"`
	Papers int    `json:"papers" db:"papers"`
}

type topic struct {
	ID        int64            `json:"id" db:"id"`
	Number    int              `json:"number" db:"number"`
	Chapter   string           `json:"chapter" db:"chapter"`
	Name      string           `json:"name" db:"name"`
	Hidden    bool             `json:"hidden" db:"hidden"`
	Questions int              `json:"questions" db:"questions"`
	PaperIDs  db.JSON[[]int64] `json:"paper_ids" db:"paper_ids"`
}

func Index(r *web.Request) *web.Response {
	subjects, err := db.Select[subject](r, `select s.id, s.slug, s.name_en, s.name_bn,
			(select cast(count(*) as integer) from asked_papers p where p.subject_id = s.id and p.status = 'done') as papers
		from subjects s where exists (select 1 from subject_track st join tracks t on t.id = st.track_id
			join levels l on l.id = t.level_id where st.subject_id = s.id and l.slug in ('ssc', 'hsc'))
		order by papers desc, s.name_en, s.id`)
	if err != nil {
		return web.Fail(err)
	}
	picked := 0
	if slug := r.URL.Query().Get("subject"); slug != "" {
		picked = max(0, slices.IndexFunc(subjects, func(s subject) bool { return s.Slug == slug }))
	}
	papers, topics := []models.AskedPaper{}, []topic{}
	current := ""
	if len(subjects) > 0 {
		s := subjects[picked]
		current = s.Slug
		if papers, err = model.Query[models.AskedPaper]().WhereEq("subject_id", s.ID).OrderByDesc("year").OrderBy("board").Get(r); err != nil {
			return web.Fail(err)
		}
		if topics, err = topicsOf(r, s.ID); err != nil {
			return web.Fail(err)
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	today, err := actions.AskedPapersToday(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/AskedTopics", inertia.Props{
		"subjects": subjects, "current": current, "papers": papers, "topics": topics,
		"per_day": cfg.AskedPapersPerDay, "today": today, "browses": client.Browses(),
	})
}

func topicsOf(ctx context.Context, subjectID int64) ([]topic, error) {
	return db.Select[topic](ctx, `select t.id, c.number, c.name_bn as chapter, t.name, t.hidden,
			(select cast(count(*) as integer) from questions q where q.asked_topic_id = t.id) as questions,
			coalesce(json_agg(p.id order by p.year desc, p.board) filter (where p.id is not null), '[]') as paper_ids
		from asked_topics t join chapters c on c.id = t.chapter_id
		left join asked_paper_topics pt on pt.asked_topic_id = t.id
		left join asked_papers p on p.id = pt.asked_paper_id and p.status = 'done' and not p.hidden
		where c.subject_id = ? group by t.id, c.number, c.name_bn, c.id order by c.number, c.id, count(p.id) desc, t.id`, subjectID)
}

type Limit struct {
	PerDay int `json:"per_day"`
}

func (f *Limit) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PerDay, rule.Between(0, 100)))
}

// Update sets how many papers the AI looks up by itself in a day.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Limit]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.AskedPapersPerDay
	cfg.AskedPapersPerDay = form.PerDay
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.asked_papers_updated", "settings", 0, map[string]any{"from": old, "to": form.PerDay}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}

// Store has the AI look for the subject's next board paper now, over the daily number if need be.
func Store(r *web.Request) *web.Response {
	s, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.Browses() {
		return web.Invalid("search", ai.ErrNoBrowser.Error())
	}
	started, err := jobs.QueuePaper(r, s.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !started {
		return web.Invalid("search", "Every board paper of the last four years was looked for. Ones that were not found are tried again later.")
	}
	if err := actions.Audit(r, "asked_paper.requested", "subject", s.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The AI is looking for the next board paper. This takes a minute or two.")

	return web.Back()
}

type Hide struct {
	Hidden bool `json:"hidden"`
}

func (f *Hide) Rules() validation.Rules { return validation.For(f, rule.Field(&f.Hidden)) }

func UpdatePaper(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.AskedPaper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	return hide(r, &paper, "asked_paper", paper.ID, paper.SubjectID)
}

func UpdateTopic(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.AskedTopic](r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	chapter, err := model.Find[models.Chapter](r, t.ChapterID)
	if err != nil {
		return web.Fail(err)
	}

	return hide(r, &t, "asked_topic", t.ID, chapter.SubjectID)
}

// hide hides a paper or a topic, or shows it again, when the staff member may publish the subject's questions.
func hide[T any](r *web.Request, item *T, kind string, id, subjectID int64) *web.Response {
	form, err := r.Validate[Hide]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := models.SubjectTarget(r, subjectID)
	if err != nil {
		return web.Fail(err)
	}
	if !models.CurrentUser(r).Can(r, permissions.QuestionsPublish, target) {
		return web.Fail(auth.Allow(false))
	}
	if err := model.Update(r, item, db.Values{"hidden": form.Hidden}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, kind+".updated", kind, id, map[string]any{"hidden": form.Hidden}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}

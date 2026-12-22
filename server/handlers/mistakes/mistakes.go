// Package mistakes is the student's spaced review: questions they got wrong, due again after 1, 3, 7 and 21 days.
package mistakes

import (
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/models"
	"app/settings"
)

type dueCard struct {
	catalog.StudyCard
	Step int `json:"step"`
}

type upcoming struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

// Index shows what is due for review today and how many come back on each of the next days.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	today := actions.Today(r)

	items, err := model.Query[models.ReviewItem]().WhereEq("user_id", user.ID).WhereNull("done_at").Where("due_on", "<=", today).
		WithQuery("question", catalog.LoadBody).OrderBy("due_on").OrderBy("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	due := make([]dueCard, 0, len(items))
	for _, it := range items {
		if it.Question == nil || it.Question.Status != models.Published {
			continue
		}
		due = append(due, dueCard{StudyCard: catalog.Card(r, *it.Question, nil), Step: it.Step})
	}

	later, err := db.Select[upcoming](r, `select to_char(due_on, 'YYYY-MM-DD') as day, cast(count(*) as integer) as count
		from review_items where user_id = ? and done_at is null and due_on > ? and due_on <= ?
		group by due_on order by due_on`, user.ID, today, today.AddDate(0, 0, 7))
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[struct {
		Active int `json:"active"`
		Done   int `json:"done"`
	}](r, `select cast(count(*) filter (where done_at is null) as integer) as active,
		cast(count(*) filter (where done_at is not null) as integer) as done from review_items where user_id = ?`, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Mistakes", inertia.Props{
		"due":      due,
		"upcoming": later,
		"active":   counts[0].Active,
		"done":     counts[0].Done,
		"steps":    cfg.Study.Steps(),
		"today":    today.Format(time.DateOnly),
	})
}

// Store starts a practice set of today's due questions.
func Store(r *web.Request) *web.Response {
	attempt, err := actions.StartReview(r, models.CurrentUser(r), 20)
	if errors.Is(err, actions.ErrNoQuestions) {
		lang.Flash(r, "toast", "Nothing is due today. · আজ কিছু রিভিউ বাকি নেই।")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

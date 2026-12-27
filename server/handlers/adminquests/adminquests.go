// Package adminquests is the quest builder: a goal made from tracked study events, a period, and the XP and badge it pays.
package adminquests

import (
	"go.laravel.com/date"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	quests, err := model.Query[models.Quest]().With("badge", "chapter", "subject").OrderByDesc("active").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	badges, err := model.Query[models.Badge]().OrderBy("name_en").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := catalog.SubjectChoices(r)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := catalog.ChapterChoices(r)
	if err != nil {
		return web.Fail(err)
	}
	type done struct {
		QuestID int64 `json:"quest_id"`
		Count   int   `json:"count"`
	}
	finished, err := db.Select[done](r, `select quest_id, cast(count(*) as integer) as count from quest_progress
		where completed_at is not null group by quest_id`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Quests", inertia.Props{
		"quests": quests, "badges": badges, "subjects": subjects, "chapters": chapters, "finished": finished,
		"goals": models.QuestGoals, "periods": models.QuestPeriods,
	})
}

type Form struct {
	TitleEn   string `json:"title_en"`
	TitleBn   string `json:"title_bn"`
	Goal      string `json:"goal"`
	Target    int    `json:"target"`
	SubjectID *int64 `json:"subject_id"`
	ChapterID *int64 `json:"chapter_id"`
	Period    string `json:"period"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	XP        int    `json:"xp"`
	BadgeID   *int64 `json:"badge_id"`
	Active    bool   `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TitleEn, rule.Required, rule.Max(150)),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(200)),
		rule.Field(&f.Goal, rule.Required, rule.In(models.QuestGoals...)),
		rule.Field(&f.Target, rule.Required, rule.Between(1, 100000)),
		rule.Field(&f.SubjectID, rule.When(f.SubjectID != nil, model.Exists[models.Subject]())),
		rule.Field(&f.ChapterID, rule.When(f.ChapterID != nil, model.Exists[models.Chapter]())),
		rule.Field(&f.Period, rule.Required, rule.In(models.QuestPeriods...)),
		rule.Field(&f.StartsOn, rule.When(f.StartsOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.EndsOn, rule.When(f.EndsOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.XP, rule.Between(0, 10000)),
		rule.Field(&f.BadgeID, rule.When(f.BadgeID != nil, model.Exists[models.Badge]())),
	)
}

func (f *Form) values() (db.Values, *web.Response) {
	day := func(s string) *time.Time {
		if s == "" {
			return nil
		}
		t, _ := time.Parse(time.DateOnly, s)
		return &t
	}
	starts, ends := day(f.StartsOn), day(f.EndsOn)
	if f.Period != models.PeriodSeason {
		starts, ends = nil, nil
	}
	if starts != nil && ends != nil && ends.Before(*starts) {
		return nil, web.Invalid("ends_on", "The season must end after it starts.")
	}
	if f.Goal == models.GoalStreak || f.Goal == models.GoalMocks {
		f.SubjectID, f.ChapterID = nil, nil
	}

	return db.Values{
		"title_en": f.TitleEn, "title_bn": f.TitleBn, "goal": f.Goal, "target": f.Target, "subject_id": f.SubjectID,
		"chapter_id": f.ChapterID, "period": f.Period, "starts_on": starts, "ends_on": ends, "xp": f.XP, "badge_id": f.BadgeID,
		"active": f.Active,
	}, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	v := values
	v["created_at"], v["updated_at"] = date.Now(r), date.Now(r)
	newID, err := db.Table("quests").InsertGetID(r, v)
	if err != nil {
		return web.Fail(err)
	}
	quest := models.Quest{ID: newID}
	if err := actions.Audit(r, "quest.created", "quest", quest.ID, map[string]any(values)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Quest created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	quest, err := model.FromRoute[models.Quest](r, "quest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	before := quest
	if err := model.Update(r, &quest, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "quest.updated", "quest", quest.ID, map[string]any{"from": before, "to": values}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Quest saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	quest, err := model.FromRoute[models.Quest](r, "quest")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &quest); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "quest.deleted", "quest", quest.ID, map[string]any{"title": quest.TitleEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Quest deleted.")

	return web.Back()
}

// Package admincampaigns sends news to students' inboxes, phones and browsers, now or at a set time, to everyone or to
// some levels, tracks, districts or schools.
package admincampaigns

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminroutines"
	"app/handlers/profile"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	campaigns, err := model.Query[models.Campaign]().With("creator").OrderByDesc("send_at").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).
		OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	schools, err := model.Query[models.School]().
		WhereIn("id", db.Table("students").WhereNotNull("school_id").Select("school_id")).OrderBy("name_en").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Campaigns", inertia.Props{
		"campaigns": campaigns, "levels": levels, "districts": profile.Districts, "schools": schools,
	})
}

type Form struct {
	TitleEn  string          `json:"title_en"`
	TitleBn  string          `json:"title_bn"`
	BodyEn   string          `json:"body_en"`
	BodyBn   string          `json:"body_bn"`
	URL      string          `json:"url"`
	Audience models.Audience `json:"audience"`
	// SendAt is a Bangladesh time; empty sends at once.
	SendAt string `json:"send_at"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TitleEn, rule.Required, rule.Max(120)),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(200)),
		rule.Field(&f.BodyEn, rule.Required, rule.Max(1000)),
		rule.Field(&f.BodyBn, rule.Required, rule.Max(2000)),
		rule.Field(&f.URL, rule.Max(300)),
		rule.Field(&f.Audience.Levels, rule.Max(20), rule.Each(model.Exists[models.Level]("slug"))),
		rule.Field(&f.Audience.Tracks, rule.Max(50), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.Audience.Districts, rule.Max(64), rule.Each(rule.In(profile.Districts...))),
		rule.Field(&f.Audience.Schools, rule.Max(100), rule.Each(model.Exists[models.School]())),
		rule.Field(&f.SendAt, rule.When(f.SendAt != "", rule.DateFormat(adminroutines.LocalTime))),
	)
}

// Audience counts the students a campaign would reach, so the admin sees it before sending.
func Audience(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	n, err := actions.AudienceSize(r, form.Audience)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"students": n})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	url := strings.TrimSpace(form.URL)
	if url != "" && !strings.HasPrefix(url, "/") && !strings.HasPrefix(url, "https://") {
		return web.Invalid("url", "Use a page on this site, such as /exams, or a full https:// link.")
	}
	sendAt := date.Now(r)
	if form.SendAt != "" {
		at, _ := time.ParseInLocation(adminroutines.LocalTime, form.SendAt, actions.Dhaka)
		if at.Before(sendAt.Add(-time.Minute)) {
			return web.Invalid("send_at", "Pick a time from now on, or leave it empty to send at once.")
		}
		sendAt = at.UTC()
	}
	c := models.Campaign{TitleEn: form.TitleEn, TitleBn: form.TitleBn, BodyEn: form.BodyEn, BodyBn: form.BodyBn,
		Audience: db.JSON[models.Audience]{V: form.Audience}, SendAt: sendAt, CreatedBy: &models.CurrentUser(r).ID}
	if url != "" {
		c.URL = &url
	}
	if err := model.Create(r, &c); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "campaign.created", "campaign", c.ID, map[string]any{"title": c.TitleEn, "send_at": sendAt, "audience": form.Audience}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign saved. It goes out at its time, outside quiet hours.")

	return web.Back()
}

// Destroy cancels a campaign that has not gone out yet.
func Destroy(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if c.SentAt != nil {
		return web.Abort(http.StatusConflict)
	}
	if err := model.Delete(r, &c); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "campaign.deleted", "campaign", c.ID, map[string]any{"title": c.TitleEn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign cancelled.")

	return web.Back()
}

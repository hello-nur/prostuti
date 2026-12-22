// Package profileclasses is the student's class and study group: picked once when they join, changed later under the
// free-change rules in Settings.
package profileclasses

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/handlers/profile"
	"app/lang"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			// A group's new curriculum version is not a choice of its own: students pick the group and the move day
			// decides the version.
			return q.WhereRaw("not exists (select 1 from tracks o where o.replaced_by = tracks.id)").OrderBy("sort")
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	open, err := catalog.OpenTracks(r)
	if err != nil {
		return web.Fail(err)
	}

	type trackSubject struct {
		Track  string  `db:"track" json:"-"`
		Slug   string  `db:"slug" json:"slug"`
		Icon   *string `db:"icon" json:"icon"`
		NameEn string  `db:"name_en" json:"name_en"`
		NameBn string  `db:"name_bn" json:"name_bn"`
	}
	rows, err := db.Select[trackSubject](r, `select t.slug as track, s.slug, s.icon, s.name_en, s.name_bn
		from subject_track st join tracks t on t.id = st.track_id join subjects s on s.id = st.subject_id
		order by st.track_id, st.sort, s.id`)
	if err != nil {
		return web.Fail(err)
	}
	subjects := map[string][]trackSubject{}
	for _, row := range rows {
		subjects[row.Track] = append(subjects[row.Track], row)
	}

	user := models.CurrentUser(r)
	student := models.Student{}
	if user.Student != nil {
		student = *user.Student
	}
	// A student on a new version sees the group they picked chosen.
	picked := user.TrackSlug()
	groups, err := db.Table("tracks").WhereRaw("replaced_by = (select id from tracks where slug = ?)", picked).Pluck[string](r, "slug")
	if err != nil {
		return web.Fail(err)
	}
	if len(groups) > 0 {
		picked = groups[0]
	}
	studyChange, err := profile.LatestStudyChange(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	studyRules, err := profile.RulesFor(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile/Class", inertia.Props{
		"picked":      picked,
		"levels":      levels,
		"openTracks":  open,
		"subjects":    subjects,
		"profile":     profile.Details(student),
		"studyChange": studyChange,
		"studyRules":  studyRules,
	})
}

type UpdateClass struct {
	Track   string `json:"track"`
	ClassNo *int   `json:"class_no"`
	Reason  string `json:"reason"`
}

func (f *UpdateClass) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Track, rule.Required, model.Exists[models.Track]("slug"), profile.OpenTrack),
		rule.Field(&f.ClassNo, rule.Between(1, 12)),
		rule.Field(&f.Reason, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateClass]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	first := !user.HasProfile()
	outcome, err := profile.Apply(r, user, profile.ForStudent(user, form.Track, form.ClassNo, form.Reason))
	if err != nil {
		return profile.Failure(err)
	}
	switch outcome {
	case profile.Requested:
		lang.Flash(r, "toast", "Request sent. Your current subjects stay until an admin approves it. · অনুরোধ পাঠানো হয়েছে।")
		return web.RedirectRoute("profile.class.edit")
	case profile.Changed:
		lang.Flash(r, "toast", "Study group changed. Your subjects are updated. · পড়ার গ্রুপ বদলানো হয়েছে।")
		return web.RedirectRoute("dashboard")
	}

	lang.Flash(r, "toast", "Class saved. · ক্লাস সংরক্ষিত হয়েছে।")
	// New students are offered the placement test; they can skip it.
	if first && !user.IsStaff() {
		return web.RedirectRoute("placement.show")
	}

	return web.RedirectRoute("dashboard")
}

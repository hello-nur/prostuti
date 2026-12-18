package profile

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/parentcodes"
	"app/models"
	"app/settings"
	"app/smsgateway"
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
	// A student on a new version sees the group they picked chosen.
	picked, err := db.Table("tracks").WhereRaw("replaced_by = (select id from tracks where slug = ?)", models.CurrentUser(r).TrackSlug()).
		Pluck[string](r, "slug")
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

	account := map[string]any{"can_delete": !user.IsStaff(), "deletes_on": nil}
	if user.DeleteRequestedAt != nil {
		on, err := actions.DeletesOn(r, *user.DeleteRequestedAt)
		if err != nil {
			return web.Fail(err)
		}
		account["deletes_on"] = on
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	account["undo_days"] = cfg.DeleteAfterDays
	badges, err := actions.BadgesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	var school *models.School
	if student.SchoolID != nil {
		s, err := model.Find[models.School](r, *student.SchoolID)
		if err != nil {
			return web.Fail(err)
		}
		school = &s
	}

	parents, err := parentcodes.Data(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile/Edit", inertia.Props{
		"parents":    parents,
		"picked":     slices.Concat(picked, []string{models.CurrentUser(r).TrackSlug()})[0],
		"levels":     levels,
		"openTracks": open,
		"subjects":   subjects,
		"districts":  Districts,
		"profile": map[string]any{
			"institution": student.Institution, "district": student.District, "class_no": student.ClassNo,
			"target_exam": student.TargetExam, "guardian_phone": student.GuardianPhone,
		},
		"hasPassword": user.HasPassword(),
		"account":     account,
		"badges":      badges,
		"school":      school,
	})
}

type UpdateProfile struct {
	Name          string  `json:"name"`
	Track         string  `json:"track"`
	ClassNo       *int    `json:"class_no"`
	TargetExam    *string `json:"target_exam"`
	Institution   *string `json:"institution"`
	District      *string `json:"district"`
	GuardianPhone *string `json:"guardian_phone"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), actions.NameRule),
		rule.Field(&f.Track, rule.Required, model.Exists[models.Track]("slug"), rule.Func(func(ctx context.Context, field validation.Field) error {
			open, err := catalog.OpenTracks(ctx)
			if err != nil {
				return err
			}
			if !slices.Contains(open, field.String()) {
				return field.Fail("This class opens once its questions are ready. Pick another for now.")
			}
			return nil
		})),
		rule.Field(&f.ClassNo, rule.Between(1, 12)),
		rule.Field(&f.TargetExam, rule.Max(100)),
		rule.Field(&f.Institution, rule.Max(150)),
		rule.Field(&f.District, rule.In(Districts...)),
		rule.Field(&f.GuardianPhone, rule.Max(20), rule.Func(func(_ context.Context, field validation.Field) error {
			if _, err := smsgateway.Normalize(field.String()); err != nil {
				return field.Fail("Enter an 11-digit mobile number, such as 01712345678.")
			}
			return nil
		})),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	hadProfile, err := model.Query[models.Student]().WhereEq("user_id", user.ID).WhereNotNull("track").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := Save(r, user, form); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Profile saved.")
	// New students are offered the placement test; they can skip it.
	if !hadProfile && !user.IsStaff() {
		return web.RedirectRoute("placement.show")
	}

	return web.RedirectRoute("dashboard")
}

// Save stores the user's name and their Student row, with the level of the group they picked.
func Save(ctx context.Context, user *models.User, form UpdateProfile) error {
	picked, err := model.Query[models.Track]().WhereEq("slug", form.Track).First(ctx)
	if err != nil {
		return err
	}
	// From a group's move day, new students start on its new curriculum version; students already on either stay.
	joined, err := actions.JoinTrack(ctx, picked, user.TrackSlug())
	if err != nil {
		return err
	}
	track, err := model.Query[models.Track]().With("level").Find(ctx, joined.ID)
	if err != nil {
		return err
	}

	guardian := form.GuardianPhone
	if guardian != nil {
		if phone, err := smsgateway.Normalize(*guardian); err == nil {
			guardian = &phone
		} else {
			guardian = nil
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"name": form.Name}); err != nil {
			return err
		}

		student, _, err := model.UpdateOrCreate[models.Student](ctx,
			db.Values{"user_id": user.ID},
			db.Values{
				"level":          track.Level.Slug,
				"track":          track.Slug,
				"class_no":       form.ClassNo,
				"target_exam":    form.TargetExam,
				"institution":    form.Institution,
				"district":       form.District,
				"guardian_phone": guardian,
			},
		)
		if err != nil {
			return err
		}
		user.Student = &student

		return nil
	})
}

var Districts = []string{
	"Bagerhat", "Bandarban", "Barguna", "Barishal", "Bhola", "Bogura", "Brahmanbaria", "Chandpur", "Chapai Nawabganj", "Chattogram",
	"Chuadanga", "Cox's Bazar", "Cumilla", "Dhaka", "Dinajpur", "Faridpur", "Feni", "Gaibandha", "Gazipur", "Gopalganj",
	"Habiganj", "Jamalpur", "Jashore", "Jhalokathi", "Jhenaidah", "Joypurhat", "Khagrachhari", "Khulna", "Kishoreganj", "Kurigram",
	"Kushtia", "Lakshmipur", "Lalmonirhat", "Madaripur", "Magura", "Manikganj", "Meherpur", "Moulvibazar", "Munshiganj", "Mymensingh",
	"Naogaon", "Narail", "Narayanganj", "Narsingdi", "Natore", "Netrokona", "Nilphamari", "Noakhali", "Pabna", "Panchagarh",
	"Patuakhali", "Pirojpur", "Rajbari", "Rajshahi", "Rangamati", "Rangpur", "Satkhira", "Shariatpur", "Sherpur", "Sirajganj",
	"Sunamganj", "Sylhet", "Tangail", "Thakurgaon",
}

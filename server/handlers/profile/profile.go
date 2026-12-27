package profile

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/parentcodes"
	"app/handlers/profileaikeys"
	"app/handlers/profilephones"
	"app/lang"
	"app/look"
	"app/models"
	"app/settings"
	"app/smsgateway"
)

// Edit shows the student's own details. Their class and group have their own page, which new students see first.
func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.HasProfile() && !user.IsStaff() {
		return web.RedirectRoute("profile.class.edit")
	}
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
	study, err := studySummary(r, student)
	if err != nil {
		return web.Fail(err)
	}
	aiKeys, err := profileaikeys.Status(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	aiNames, err := profileaikeys.Names(r)
	if err != nil {
		return web.Fail(err)
	}

	parents, err := parentcodes.Data(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile/Edit", inertia.Props{
		"parents":     parents,
		"districts":   Districts,
		"profile":     Details(student),
		"study":       study,
		"hasPassword": user.HasPassword(),
		"smsOn":       cfg.SMSOn(),
		"email":       map[string]any{"on": cfg.EmailOn(), "confirmed": user.EmailVerifiedAt != nil},
		"newPhone":    profilephones.Waiting(r),
		"avatars":     look.Avatars,
		"theme":       look.Theme(r),
		"account":     account,
		"badges":      badges,
		"school":      school,
		"aiKeys":      aiKeys,
		"aiNames":     aiNames,
	})
}

// Details are the student's own details, which they change on the profile page without any approval.
func Details(student models.Student) map[string]any {
	return map[string]any{
		"institution": student.Institution, "district": student.District, "class_no": student.ClassNo,
		"target_exam": student.TargetExam, "guardian_phone": student.GuardianPhone,
	}
}

// studySummary names the student's group and level for the profile page, with whether a change waits for an admin.
func studySummary(ctx context.Context, student models.Student) (map[string]any, error) {
	summary := map[string]any{"track": nil, "level": nil, "class_no": student.ClassNo, "pending": false}
	if student.Track == nil {
		return summary, nil
	}
	track, err := trackFor(ctx, *student.Track)
	if err != nil {
		if db.IsNotFound(err) {
			return summary, nil
		}
		return nil, err
	}
	summary["track"] = map[string]string{"name_en": track.NameEn, "name_bn": track.NameBn}
	if track.Level != nil {
		summary["level"] = map[string]string{"name_en": track.Level.NameEn, "name_bn": track.Level.NameBn}
	}
	pending, err := model.Query[models.StudentProfileChange]().
		WhereEq("user_id", student.UserID).
		WhereEq("status", models.StudentProfileChangePending).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	summary["pending"] = pending

	return summary, nil
}

// UpdateDetails is what the profile page saves. Class and group are saved on their own page, through Apply.
type UpdateDetails struct {
	Name          string  `json:"name"`
	TargetExam    *string `json:"target_exam"`
	Institution   *string `json:"institution"`
	District      *string `json:"district"`
	GuardianPhone *string `json:"guardian_phone"`
	// AvatarIcon is left as it is when missing, and cleared by NoAvatar.
	AvatarIcon *string `json:"avatar_icon"`
}

func (f *UpdateDetails) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), actions.NameRule),
		rule.Field(&f.TargetExam, rule.Max(100)),
		rule.Field(&f.Institution, rule.Max(150)),
		rule.Field(&f.District, rule.In(Districts...)),
		rule.Field(&f.GuardianPhone, rule.Max(20), guardianPhone),
		rule.Field(&f.AvatarIcon, rule.In(append([]string{look.NoAvatar}, look.Avatars...)...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateDetails]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		account := db.Values{"name": form.Name}
		if form.AvatarIcon != nil {
			account["avatar_icon"] = form.AvatarIcon
			if *form.AvatarIcon == look.NoAvatar {
				account["avatar_icon"] = nil
			}
		}
		if err := model.Update(ctx, user, account); err != nil {
			return err
		}
		student, _, err := model.UpdateOrCreate[models.Student](ctx,
			db.Values{"user_id": user.ID},
			db.Values{
				"target_exam":    form.TargetExam,
				"institution":    form.Institution,
				"district":       form.District,
				"guardian_phone": normalizedPhone(form.GuardianPhone),
			},
		)
		user.Student = &student
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Profile saved. · প্রোফাইল সংরক্ষিত হয়েছে।")

	return web.RedirectRoute("profile.edit")
}

type UpdateProfile struct {
	Name          string  `json:"name"`
	Track         string  `json:"track"`
	ClassNo       *int    `json:"class_no"`
	TargetExam    *string `json:"target_exam"`
	Institution   *string `json:"institution"`
	District      *string `json:"district"`
	GuardianPhone *string `json:"guardian_phone"`
	Reason        string  `json:"reason"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), actions.NameRule),
		rule.Field(&f.Track, rule.Required, model.Exists[models.Track]("slug"), OpenTrack),
		rule.Field(&f.ClassNo, rule.Between(1, 12)),
		rule.Field(&f.TargetExam, rule.Max(100)),
		rule.Field(&f.Institution, rule.Max(150)),
		rule.Field(&f.District, rule.In(Districts...)),
		rule.Field(&f.Reason, rule.Max(1000)),
		rule.Field(&f.GuardianPhone, rule.Max(20), guardianPhone),
	)
}

// OpenTrack accepts only a group whose questions are ready.
var OpenTrack = rule.Func(func(ctx context.Context, field validation.Field) error {
	open, err := catalog.OpenTracks(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(open, field.String()) {
		return field.Fail("This class opens once its questions are ready. Pick another for now.")
	}
	return nil
})

var guardianPhone = rule.Func(func(_ context.Context, field validation.Field) error {
	if _, err := smsgateway.Normalize(field.String()); err != nil {
		return field.Fail("Enter an 11-digit mobile number, such as 01712345678.")
	}
	return nil
})

// ForStudent fills the student's saved name and details around a new class and group, so Apply changes only those.
func ForStudent(user *models.User, track string, classNo *int, reason string) UpdateProfile {
	form := UpdateProfile{Name: user.Name, Track: track, ClassNo: classNo, Reason: reason}
	if s := user.Student; s != nil {
		form.TargetExam, form.Institution, form.District, form.GuardianPhone = s.TargetExam, s.Institution, s.District, s.GuardianPhone
	}

	return form
}

// Save stores the user's name and their Student row, with the level of the group they picked.
func Save(ctx context.Context, user *models.User, form UpdateProfile) error {
	track, err := joinedTrack(ctx, form.Track, user.TrackSlug())
	if err != nil {
		return err
	}

	level, slug := track.Level.Slug, track.Slug
	return db.Transaction(ctx, func(ctx context.Context) error {
		return saveProfile(ctx, user, form, &level, &slug, form.ClassNo)
	})
}

var (
	errStudyChangeReasonRequired = errors.New("a reason is required for a study profile change")
	errStudyChangePending        = errors.New("a study profile change request is already pending")
)

// What Apply did with a profile.
const (
	// Saved means the class and group did not change, or the student picked them for the first time.
	Saved = "saved"
	// Changed means the student changed their class or group themselves, using one of their free changes.
	Changed = "changed"
	// Requested means the change waits for an admin, and the current class and group stay until then.
	Requested = "requested"
)

// Apply saves a profile. Staff change straight away. A student changes their class or group themselves while they
// have free changes left (Settings); after that the change becomes a request an admin approves.
func Apply(r *web.Request, user *models.User, form UpdateProfile) (string, error) {
	if user.IsStaff() {
		return Saved, Save(r, user, form)
	}

	outcome := Saved
	err := db.Transaction(r, func(ctx context.Context) error {
		student, err := model.Query[models.Student]().
			WhereEq("user_id", user.ID).
			LockForUpdate().
			First(ctx)
		if db.IsNotFound(err) || (err == nil && student.Track == nil) {
			track, err := joinedTrack(ctx, form.Track, "")
			if err != nil {
				return err
			}
			level, slug := track.Level.Slug, track.Slug
			return saveProfile(ctx, user, form, &level, &slug, form.ClassNo)
		}
		if err != nil {
			return err
		}

		track, err := joinedTrack(ctx, form.Track, *student.Track)
		if err != nil {
			return err
		}
		sameTrack := *student.Track == track.Slug
		if sameTrack && sameClassNo(student.ClassNo, form.ClassNo) {
			return saveProfile(ctx, user, form, student.Level, student.Track, form.ClassNo)
		}

		pending, err := model.Query[models.StudentProfileChange]().
			WhereEq("user_id", user.ID).
			WhereEq("status", models.StudentProfileChangePending).
			Exists(ctx)
		if err != nil {
			return err
		}
		if pending {
			return errStudyChangePending
		}
		// Filling in a class left blank is not a change of class, so it needs no approval.
		if sameTrack && student.ClassNo == nil {
			return saveProfile(ctx, user, form, student.Level, student.Track, form.ClassNo)
		}

		rules, err := RulesFor(ctx, user)
		if err != nil {
			return err
		}
		reason := strings.TrimSpace(form.Reason)
		if rules.Left == 0 && reason == "" {
			return errStudyChangeReasonRequired
		}

		level, slug := track.Level.Slug, track.Slug
		change := models.StudentProfileChange{
			UserID:      user.ID,
			FromTrack:   *student.Track,
			FromClassNo: student.ClassNo,
			ToTrack:     slug,
			ToClassNo:   form.ClassNo,
			Reason:      reason,
			Status:      models.StudentProfileChangePending,
		}
		action := "student.profile_change_requested"
		outcome = Requested
		if rules.Left > 0 {
			change.Status, action, outcome = models.StudentProfileChangeApplied, "student.profile_changed", Changed
			if err := saveProfile(ctx, user, form, &level, &slug, form.ClassNo); err != nil {
				return err
			}
		} else if err := saveProfile(ctx, user, form, student.Level, student.Track, student.ClassNo); err != nil {
			return err
		}
		if err := model.Create(ctx, &change); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, action, "student_profile_change", change.ID, map[string]any{
			"from_track": change.FromTrack, "from_class_no": change.FromClassNo,
			"to_level": level, "to_track": slug, "to_class_no": change.ToClassNo, "reason": change.Reason,
			"free_changes_left": max(rules.Left-1, 0),
		})
	})

	return outcome, err
}

// StudyRules says how many class or group changes a student may still make without an admin.
type StudyRules struct {
	FreeLimit  int  `json:"free_limit"`
	WindowDays int  `json:"window_days"`
	Used       int  `json:"used"`
	Left       int  `json:"left"`
	Staff      bool `json:"staff"`
}

func RulesFor(ctx context.Context, user *models.User) (StudyRules, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return StudyRules{}, err
	}
	rules := StudyRules{FreeLimit: cfg.StudyChangeFreeLimit, WindowDays: cfg.StudyChangeWindowDays, Staff: user.IsStaff()}
	used := model.Query[models.StudentProfileChange]().
		WhereEq("user_id", user.ID).
		WhereEq("status", models.StudentProfileChangeApplied)
	if rules.WindowDays > 0 {
		used = used.WhereGt("created_at", date.Now(ctx).AddDate(0, 0, -rules.WindowDays))
	}
	n, err := used.Count(ctx)
	if err != nil {
		return StudyRules{}, err
	}
	rules.Used = int(n)
	rules.Left = max(rules.FreeLimit-rules.Used, 0)

	return rules, nil
}

func Failure(err error) *web.Response {
	switch {
	case errors.Is(err, errStudyChangeReasonRequired):
		return web.Invalid("reason", "You have used your free changes. Tell the admin why you need this change.")
	case errors.Is(err, errStudyChangePending):
		return web.Invalid("track", "You already have a request waiting for an admin. Cancel it first to ask for a different change.")
	default:
		return web.Fail(err)
	}
}

// AppFailure is Failure for the app, which has no reason field and reads only the track error.
func AppFailure(err error) *web.Response {
	if errors.Is(err, errStudyChangeReasonRequired) {
		return web.Invalid("track", "Changing your class or study group needs admin approval. Request it with a reason from your profile on the Prostuti website.")
	}

	return Failure(err)
}

// LatestStudyChange is the student's newest request: waiting, approved or rejected. Changes students made on their
// own and requests they cancelled are left out, so the app (which knows only those three states) never sees them.
func LatestStudyChange(ctx context.Context, userID int64) (*models.StudentProfileChange, error) {
	change, err := model.Query[models.StudentProfileChange]().
		WhereEq("user_id", userID).
		WhereIn("status", []string{models.StudentProfileChangePending, models.StudentProfileChangeApproved, models.StudentProfileChangeRejected}).
		Latest("created_at").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &change, nil
}

// joinedTrack is the group a student who picks slug studies, with its level. From a group's move day, new students
// start on its new curriculum version; students already on either version stay.
func joinedTrack(ctx context.Context, slug, current string) (models.Track, error) {
	picked, err := trackFor(ctx, slug)
	if err != nil {
		return picked, err
	}
	joined, err := actions.JoinTrack(ctx, picked, current)
	if err != nil {
		return joined, err
	}

	return trackFor(ctx, joined.Slug)
}

func trackFor(ctx context.Context, slug string) (models.Track, error) {
	return model.Query[models.Track]().With("level").WhereEq("slug", slug).First(ctx)
}

func sameClassNo(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func saveProfile(ctx context.Context, user *models.User, form UpdateProfile, level, track *string, classNo *int) error {
	if err := model.Update(ctx, user, db.Values{"name": form.Name}); err != nil {
		return err
	}

	student, _, err := model.UpdateOrCreate[models.Student](ctx,
		db.Values{"user_id": user.ID},
		db.Values{
			"level":          level,
			"track":          track,
			"class_no":       classNo,
			"target_exam":    form.TargetExam,
			"institution":    form.Institution,
			"district":       form.District,
			"guardian_phone": normalizedPhone(form.GuardianPhone),
		},
	)
	if err != nil {
		return err
	}
	user.Student = &student

	return nil
}

// normalizedPhone stores a guardian's number in +880 form, or nothing when it is not a Bangladeshi mobile number.
func normalizedPhone(phone *string) *string {
	if phone == nil {
		return nil
	}
	normal, err := smsgateway.Normalize(*phone)
	if err != nil {
		return nil
	}

	return &normal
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

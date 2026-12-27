package adminstudentprofilechanges

import (
	"context"
	"errors"
	"fmt"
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
	"app/models"
	"app/permissions"
	"app/settings"
)

var (
	errAlreadyReviewed = errors.New("study change request has already been reviewed")
	errProfileChanged  = errors.New("student profile no longer matches the request")
)

type Filters struct {
	// Status is one of models.StudentProfileChangeStatuses or "all"; empty means pending.
	Status string `json:"status"`
	Search string `json:"search"`
	// Track is the requested group's slug.
	Track string `json:"track"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.StudentProfileChangeStatuses, filters.Status) {
		filters.Status = "all"
	}

	// Self-made changes and withdrawn requests are not for review, so "all" means the requests sent to admins.
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.StudentsEdit)
	q := actions.InStudentScope(model.Query[models.StudentProfileChange]().With("user", "reviewer"), "user_id", scopes, everywhere)
	if filters.Status == "all" {
		q = q.WhereIn("status", []string{models.StudentProfileChangePending, models.StudentProfileChangeApproved, models.StudentProfileChangeRejected})
	} else {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Track != "" {
		q = q.WhereEq("to_track", filters.Track)
	}
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereRaw("user_id in (select id from users where name ilike ? or email ilike ? or phone ilike ?)", like, like, like)
	}
	// Pending requests come first as a queue, oldest first; reviewed ones follow, newest first, and stay listed.
	switch filters.Status {
	case "all":
		q = q.OrderByRaw("case when status = ? then 0 else 1 end", models.StudentProfileChangePending).
			OrderByRaw("case when status = ? then created_at end asc", models.StudentProfileChangePending).
			OrderByDesc("created_at").OrderByDesc("id")
	case models.StudentProfileChangePending:
		q = q.OrderBy("created_at").OrderBy("id")
	default:
		q = q.OrderByDesc("created_at").OrderByDesc("id")
	}
	requests, err := q.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	pending, err := actions.InStudentScope(model.Query[models.StudentProfileChange](), "user_id", scopes, everywhere).
		WhereEq("status", models.StudentProfileChangePending).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] { return q.OrderBy("sort") }).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/StudentProfileChanges", inertia.Props{
		"requests":   requests.WithQueryString(),
		"filters":    filters,
		"statuses":   models.StudentProfileChangeStatuses,
		"pending":    pending,
		"levels":     levels,
		"freeLimit":  cfg.StudyChangeFreeLimit,
		"windowDays": cfg.StudyChangeWindowDays,
	})
}

type Decision struct {
	Status     string  `json:"status"`
	ReviewNote *string `json:"review_note"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.StudentProfileChangeApproved, models.StudentProfileChangeRejected)),
		rule.Field(&f.ReviewNote, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	change, err := model.FromRoute[models.StudentProfileChange](r, "change")
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, change.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MayActOn(r, &user, permissions.StudentsEdit); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	note := ""
	if form.ReviewNote != nil {
		note = strings.TrimSpace(*form.ReviewNote)
	}
	if form.Status == models.StudentProfileChangeRejected && note == "" {
		return web.Invalid("review_note", "Add a note explaining why this request was rejected.")
	}

	reviewer := models.CurrentUser(r)
	reviewNote := (*string)(nil)
	if note != "" {
		reviewNote = &note
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.StudentProfileChange]().
			WhereEq("id", change.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.StudentProfileChangePending {
			return errAlreadyReviewed
		}

		if form.Status == models.StudentProfileChangeApproved {
			student, err := model.Query[models.Student]().
				WhereEq("user_id", current.UserID).
				LockForUpdate().
				First(ctx)
			if err != nil {
				return err
			}
			if student.Track == nil || *student.Track != current.FromTrack || !sameClassNo(student.ClassNo, current.FromClassNo) {
				return errProfileChanged
			}
			track, err := model.Query[models.Track]().
				With("level").
				WhereEq("slug", current.ToTrack).
				First(ctx)
			if err != nil {
				return err
			}
			level, slug := track.Level.Slug, track.Slug
			student.Level, student.Track, student.ClassNo = &level, &slug, current.ToClassNo
			if err := model.Save(ctx, &student); err != nil {
				return err
			}
		}

		current.Status = form.Status
		current.ReviewedBy = &reviewer.ID
		current.ReviewNote = reviewNote
		reviewedAt := date.Now(ctx)
		current.ReviewedAt = &reviewedAt
		if err := model.Save(ctx, &current); err != nil {
			return err
		}

		if err := notifyStudent(ctx, current); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, "student.profile_change_"+form.Status, "student_profile_change", current.ID, map[string]any{
			"user_id": current.UserID, "from_track": current.FromTrack, "from_class_no": current.FromClassNo,
			"to_track": current.ToTrack, "to_class_no": current.ToClassNo, "review_note": reviewNote,
		})
	})
	switch {
	case errors.Is(err, errAlreadyReviewed):
		return web.Invalid("status", "This study change request has already been reviewed.")
	case errors.Is(err, errProfileChanged):
		return web.Invalid("status", "The student's current study details changed. Ask them to submit a new request.")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Study change request "+form.Status+".")
	// The page sends its filters along, so the admin lands back on the same list.
	if r.URL.RawQuery != "" {
		return web.Redirect("/admin/student-profile-changes?" + r.URL.RawQuery)
	}

	return web.RedirectRoute("admin.student-profile-changes.index")
}

// notifyStudent tells the student, in their inbox and by push, what the admin decided.
func notifyStudent(ctx context.Context, change models.StudentProfileChange) error {
	to := change.ToTrack
	if track, err := model.Query[models.Track]().With("level").WhereEq("slug", change.ToTrack).First(ctx); err == nil {
		to = track.Level.NameEn + " " + track.NameEn
	}
	note := actions.Note{
		Kind: models.NoteAccount, URL: "/profile/class", Dedupe: fmt.Sprintf("study-change:%d", change.ID),
		TitleEn: "Study change approved", TitleBn: "পড়ার গ্রুপ পরিবর্তন অনুমোদিত",
		BodyEn: "You now study " + to + ". Your subjects and mock tests are updated.",
		BodyBn: "তোমার নতুন গ্রুপ: " + to + "। বিষয় ও মডেল টেস্ট হালনাগাদ হয়েছে।",
	}
	if change.Status == models.StudentProfileChangeRejected {
		note.TitleEn, note.TitleBn = "Study change not approved", "পড়ার গ্রুপ পরিবর্তন অনুমোদিত হয়নি"
		note.BodyEn = "Your subjects stay the same. Admin note: " + ptr(change.ReviewNote)
		note.BodyBn = "তোমার বিষয় আগের মতোই থাকবে। অ্যাডমিনের নোট: " + ptr(change.ReviewNote)
	}

	return actions.Notify(ctx, []int64{change.UserID}, note)
}

func ptr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func sameClassNo(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

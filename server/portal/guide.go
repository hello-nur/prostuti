package portal

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// Step is one line of the new student's checklist.
type Step struct {
	Key  string `json:"key"`
	En   string `json:"en"`
	Bn   string `json:"bn"`
	Href string `json:"href"`
	Done bool   `json:"done"`
	// Optional steps can be skipped: the checklist goes away without them.
	Optional bool `json:"optional"`
}

// GuideOf is the checklist Home shows a new student, or nil once they finished or closed it, or an admin switched it off.
func GuideOf(ctx context.Context, user *models.User, cfg settings.Portal) ([]Step, error) {
	if !cfg.GettingStarted || user.Student == nil || user.Student.GuideClosedAt != nil {
		return nil, nil
	}
	placed, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereEq("mode", models.Placement).
		WhereNotNull("submitted_at").Exists(ctx)
	if err != nil {
		return nil, err
	}
	dosed, err := model.Query[models.DailySession]().WhereEq("user_id", user.ID).WhereNotNull("finished_at").Exists(ctx)
	if err != nil {
		return nil, err
	}

	step := func(key string, w settings.Wording, href string, done, optional bool) Step {
		return Step{Key: key, En: w.En, Bn: w.Bn, Href: href, Done: done, Optional: optional}
	}
	steps := []Step{
		step("group", cfg.StepGroup, "/profile/class", user.HasProfile(), false),
		step("placement", cfg.StepPlacement, "/placement", placed, true),
		step("dose", cfg.StepDose, "", dosed, false),
	}
	if studiesAtSchool(user.TrackSlug()) {
		steps = append(steps, step("school", cfg.StepSchool, "/profile?section=info", user.Student.SchoolID != nil, false))
	}
	for _, s := range steps {
		if !s.Done && !s.Optional {
			return steps, nil
		}
	}

	return nil, nil
}

// studiesAtSchool reports whether a group's students have a school or college to add. Job, IELTS and English learners may not.
func studiesAtSchool(track string) bool {
	for _, prefix := range []string{"job-", "ielts-", "english-"} {
		if strings.HasPrefix(track, prefix) {
			return false
		}
	}

	return true
}

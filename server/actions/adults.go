package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// adultAge is the age from which someone may use a service that is only for grown-ups.
const adultAge = 18

// OldEnough reports whether the site knows that a student is 18 or older: by the birth date they gave. A student whose class
// is at school never counts, whatever date they gave.
func OldEnough(ctx context.Context, user *models.User) bool {
	return user.BornOn != nil && !atSchool(user) && !user.BornOn.AddDate(adultAge, 0, 0).After(today(ctx))
}

func atSchool(user *models.User) bool {
	step := ageStep(user.LevelSlug(), user.TrackSlug())

	return step == ageYoung || step == ageSchool
}

func today(ctx context.Context) time.Time {
	y, m, d := date.Now(ctx).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// asksBirthDate reports whether a birth date could let this student use a service: one that all students may use from 18.
func asksBirthDate(cfg settings.Settings, user *models.User) bool {
	if !cfg.StudentAI || user.IsStaff() || user.BornOn != nil || atSchool(user) {
		return false
	}
	for _, s := range cfg.AllAI() {
		if s.On && s.Students && s.AdultsOnly {
			return true
		}
	}

	return false
}

// AsksBirthDate is asksBirthDate for the pages of a student.
func AsksBirthDate(ctx context.Context, userID int64) (bool, error) {
	cfg, err := settings.Get(ctx)
	if err != nil || !cfg.StudentAI {
		return false, err
	}
	user, err := model.Query[models.User]().With("student").Find(ctx, userID)

	return err == nil && asksBirthDate(cfg, &user), err
}

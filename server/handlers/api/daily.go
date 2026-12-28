package api

import (
	"errors"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type doseSet struct {
	Day       string        `json:"day"`
	Finished  bool          `json:"finished"`
	Questions []apiQuestion `json:"questions"`
}

// Daily returns today's and tomorrow's Daily Dose with answers, so the app can practise tomorrow's set offline, and the
// student's streak and XP.
func Daily(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	today := actions.Today(r)

	sets := make([]doseSet, 0, 2)
	for _, day := range []time.Time{today, today.AddDate(0, 0, 1)} {
		session, err := actions.Dose(r, user, day)
		if errors.Is(err, actions.ErrNoDose) {
			break
		}
		if err != nil {
			return web.Fail(err)
		}
		questions, err := doseQuestions(r, session.QuestionIDs.V)
		if err != nil {
			return web.Fail(err)
		}
		sets = append(sets, doseSet{Day: day.Format(time.DateOnly), Finished: session.FinishedAt != nil, Questions: questions})
	}

	resp, err := standing(r, user)
	if err != nil {
		return web.Fail(err)
	}
	resp["day"] = today.Format(time.DateOnly)
	resp["sets"] = sets
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	resp["review_steps"] = cfg.Study.Steps()

	return web.JSON(resp)
}

type DoseAnswers struct {
	Answers []actions.DoseAnswer `json:"answers"`
}

func (f *DoseAnswers) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Answers, rule.Required, rule.Max(100)))
}

// DailyAnswers records the app's answers to one day's Daily Dose; a set answered in full finishes the day.
func DailyAnswers(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	day, err := actions.ParseDay(r.PathValue("day"))
	if err != nil || day.After(actions.Today(r)) || day.Before(actions.Today(r).AddDate(0, 0, -7)) {
		return web.JSON(map[string]string{"message": "That day's Daily Dose cannot take answers."}).WithStatus(422)
	}
	form, err := r.Validate[DoseAnswers]()
	if err != nil {
		return web.Fail(err)
	}

	session, err := actions.RecordDoseAnswers(r, user, day, form.Answers)
	if err != nil {
		return web.Fail(err)
	}
	resp, err := standing(r, user)
	if err != nil {
		return web.Fail(err)
	}
	resp["finished"] = session.FinishedAt != nil

	return web.JSON(resp)
}

// standing is the student's streak and XP as the app shows them.
func standing(r *web.Request, user *models.User) (map[string]any, error) {
	streak, err := actions.StreakOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	xp, err := actions.XPOf(r, user.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"streak": streak, "xp": xp}, nil
}

func doseQuestions(r *web.Request, ids []int64) ([]apiQuestion, error) {
	questions, err := actions.PublishedMCQs().WhereIn("id", ids).With("chapter", "subject", "translation").
		WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).Get(r)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Question{}
	for _, q := range questions {
		byID[q.ID] = q.In(models.StudyVersion(r))
	}

	out := make([]apiQuestion, 0, len(ids))
	for _, id := range ids {
		q, ok := byID[id]
		if !ok {
			continue
		}
		answer := -1
		options := make([]string, len(q.Options))
		for i, o := range q.Options {
			options[i] = o.Text
			if o.IsCorrect {
				answer = i
			}
		}
		item := apiQuestion{ID: q.ID, Question: q.Stem, Options: options, Answer: answer, Explanation: q.Explanation, Difficulty: q.Difficulty, TopicID: q.TopicID, Sources: q.PastExams()}
		if q.Subject != nil {
			item.Subject = q.Subject.Slug
		}
		if q.Chapter != nil {
			item.Chapter = q.Chapter.ForApp()
		}
		out = append(out, item)
	}

	return out, nil
}

// Package qualitysamples is the monthly quality check: a second reviewer agrees or disagrees with published questions.
package qualitysamples

import (
	"fmt"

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
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsPublish)
	inScope := func() *model.Builder[models.QualitySample] {
		q := model.Query[models.QualitySample]().
			WithQuery("question.options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
				return q.OrderBy("position")
			}).
			With("question.subject", "question.chapter", "track", "first_reviewer", "second_reviewer")
		if !everywhere {
			q = actions.InQuestionScope(q, "question_id", scopes, everywhere)
		}
		return q
	}

	pending, err := inScope().WhereEq("verdict", actions.SamplePending).
		WhereRaw("(first_reviewer_id is null or first_reviewer_id <> ?)", user.ID).
		OrderBy("month").OrderBy("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	disagreements, err := inScope().WhereEq("verdict", actions.SampleDisagree).Latest("checked_at").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[struct {
		Verdict string `json:"verdict" db:"verdict"`
		N       int    `json:"n" db:"n"`
	}](r, "select verdict, cast(count(*) as integer) as n from quality_samples where month = date_trunc('month', now() at time zone 'Asia/Dhaka')::date group by verdict")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Quality", inertia.Props{
		"pending":       pending,
		"disagreements": disagreements,
		"counts":        counts,
		"canDraw":       user.Can(r, permissions.SettingsEdit, models.Anywhere),
	})
}

// Store draws this month's sample now instead of waiting for the first night of the month.
func Store(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Can(r, permissions.SettingsEdit, models.Anywhere) {
		return web.Abort(403)
	}
	n, err := actions.DrawQualitySample(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "quality.sample_drawn", "", 0, map[string]any{"drawn": n}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%d questions added to this month's quality check.", n))

	return web.Back()
}

type Verdict struct {
	Verdict string  `json:"verdict"`
	Note    *string `json:"note"`
}

func (f *Verdict) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Verdict, rule.Required, rule.In(actions.SampleAgree, actions.SampleDisagree)),
		rule.Field(&f.Note, rule.When(f.Verdict == actions.SampleDisagree, rule.Required), rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	sample, err := model.Query[models.QualitySample]().With("question").FromRoute(r, "sample")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	target, err := models.SubjectTarget(r, sample.Question.SubjectID)
	if err != nil {
		return web.Fail(err)
	}
	if !user.Can(r, permissions.QuestionsPublish, target) {
		return web.Abort(403)
	}
	if sample.FirstReviewerID != nil && *sample.FirstReviewerID == user.ID {
		return web.Invalid("verdict", "You approved this question, so another reviewer must check it.")
	}
	form, err := r.Validate[Verdict]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &sample, db.Values{"verdict": form.Verdict, "note": form.Note, "second_reviewer_id": user.ID, "checked_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "quality.checked", "question", sample.QuestionID, map[string]any{"verdict": form.Verdict}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Thanks, your check is saved.")

	return web.Back()
}

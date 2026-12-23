package api

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/handlers/cqanswers"
	"app/models"
)

type CQForm struct {
	Parts []struct {
		Part   int    `json:"part"`
		Answer string `json:"answer"`
		// Image is a photo as a data: URL or base64.
		Image string `json:"image"`
	} `json:"parts"`
}

func (f *CQForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Parts, rule.Required, rule.Max(len(models.StructuredPartLabels))))
}

// StartCQAnswer sends a student's answers to a creative question for marking and returns the answer to poll.
func StartCQAnswer(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().With("parts").WhereEq("status", models.Published).WhereIn("type", models.WrittenTypes).FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CQForm]()
	if err != nil {
		return web.Fail(err)
	}
	answers, images := map[int]string{}, map[int]*ai.Image{}
	for i, p := range form.Parts {
		if len(p.Answer) > 5000 {
			return web.Invalid(fmt.Sprintf("parts.%d.answer", i), "Keep each answer under 5000 characters.")
		}
		img, err := cqanswers.DecodeImage(p.Image)
		if err != nil {
			return web.Invalid(fmt.Sprintf("parts.%d.image", i), err.Error())
		}
		answers[p.Part], images[p.Part] = p.Answer, img
	}
	answer, resp := cqanswers.Start(r, question, answers, images)
	if resp != nil {
		return resp
	}
	fresh, err := model.Find[models.CQAnswer](r, answer.ID)
	if err != nil {
		return web.Fail(err)
	}
	data, err := cqanswers.Data(r, fresh)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data).WithStatus(201)
}

// CQAnswer is one of the student's marked (or pending) answers.
func CQAnswer(r *web.Request) *web.Response {
	answer, err := model.Query[models.CQAnswer]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	data, err := cqanswers.Data(r, answer)
	if err != nil {
		return web.Fail(err)
	}

	data["wait"], data["problem"], err = actions.AIPage(r, actions.AIMarking, answer.ID, answer.UserID, answer.Status, answer.CreatedAt,
		answer.AIStartedAt, answer.Error)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

// Package snaps is "snap a question": a student photographs a question from any book and the AI explains it step by
// step, with three similar questions to practise.
package snaps

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	recent, err := model.Query[models.Snap]().WhereEq("user_id", user.ID).OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	used, err := actions.SnapsUsed(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	limit, open := actions.SnapOpen(r, user.ID)
	closed := ""
	if open != nil {
		closed = open.Error()
	}

	return inertia.Render("Snap/Index", inertia.Props{"recent": recent, "used": used, "limit": limit, "closed": closed})
}

type Form struct {
	Photo    *web.Upload `json:"photo"`
	Language string      `json:"language"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(6144)),
		rule.Field(&f.Language, rule.Required, rule.In("bn", "en")),
	)
}

// Start keeps the photo and queues the explanation, for the website and the app.
func Start(r *web.Request, photo ai.Image, language string) (*models.Snap, *web.Response) {
	snap, err := actions.StartSnap(r, models.CurrentUser(r), photo, language)
	if errors.Is(err, actions.ErrAILimit) || errors.Is(err, actions.ErrStudyAIOff) {
		return nil, web.Invalid("photo", err.Error())
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.SolveSnap{SnapID: snap.ID}); err != nil {
		return nil, web.Fail(err)
	}

	return snap, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	data, err := os.ReadFile(form.Photo.Path())
	if err != nil {
		return web.Fail(err)
	}
	snap, resp := Start(r, ai.Image{MIME: form.Photo.ContentType(), Data: data}, form.Language)
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/snap/%d", snap.ID))
}

// Own finds the signed-in student's snap.
func Own(r *web.Request) (models.Snap, error) {
	return model.Query[models.Snap]().With("subject", "chapter").WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "snap")
}

func Show(r *web.Request) *web.Response {
	snap, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}

	if snap.Chapter != nil {
		chapter := snap.Chapter.In(models.StudyVersion(r))
		snap.Chapter = &chapter
	}

	wait, problem, err := actions.AIPage(r, actions.AISnap, snap.ID, snap.UserID, snap.Status, snap.CreatedAt, snap.AIStartedAt, snap.Error)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Snap/Show", inertia.Props{"snap": snap, "wait": wait, "problem": problem})
}

// Photo shows the student their own photo.
func Photo(r *web.Request) *web.Response {
	snap, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	img, err := actions.CQImage(r, snap.ImagePath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.Text(string(img.Data)).WithHeader("Content-Type", img.MIME).WithHeader("Cache-Control", "private, max-age=3600")
}

package api

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/cqanswers"
	"app/handlers/snaps"
)

type SnapForm struct {
	// Photo is a data: URL or base64 JPEG, PNG or WebP.
	Photo    string `json:"photo"`
	Language string `json:"language"`
}

func (f *SnapForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required),
		rule.Field(&f.Language, rule.Required, rule.In("bn", "en")),
	)
}

// StartSnap explains a photographed question; poll Snap until its status is done or failed.
func StartSnap(r *web.Request) *web.Response {
	form, err := r.Validate[SnapForm]()
	if err != nil {
		return web.Fail(err)
	}
	photo, err := cqanswers.DecodeImage(form.Photo)
	if err != nil || photo == nil {
		msg := "Add a photo of the question."
		if err != nil {
			msg = err.Error()
		}
		return web.Invalid("photo", msg)
	}
	snap, resp := snaps.Start(r, *photo, form.Language)
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"snap": snap}).WithStatus(201)
}

// Snap also tells the app how long is left, or what went wrong.
func Snap(r *web.Request) *web.Response {
	snap, err := snaps.Own(r)
	if err != nil {
		return web.Fail(err)
	}

	wait, problem, err := actions.AIPage(r, actions.AISnap, snap.ID, snap.UserID, snap.Status, snap.CreatedAt, snap.AIStartedAt, snap.Error)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"snap": snap, "wait": wait, "problem": problem})
}

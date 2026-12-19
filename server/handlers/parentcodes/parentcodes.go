// Package parentcodes lets a student see the code that links a parent to them, make a new one, and remove a parent.
package parentcodes

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Guardian struct {
	LinkID int64     `json:"link_id"`
	Name   string    `json:"name"`
	Since  time.Time `json:"since"`
}

// Data is the student's parent code and the parents who follow them.
func Data(r *web.Request) (map[string]any, error) {
	user := models.CurrentUser(r)
	code, err := actions.ParentCode(r, user.ID)
	if db.IsNotFound(err) {
		// Staff and parents without a study profile have no code to share.
		return map[string]any{"code": "", "guardians": []Guardian{}}, nil
	}
	if err != nil {
		return nil, err
	}
	links, err := model.Query[models.GuardianLink]().With("guardian").WhereEq("student_id", user.ID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	guardians := make([]Guardian, 0, len(links))
	for _, l := range links {
		g := Guardian{LinkID: l.ID, Since: l.CreatedAt}
		if l.Guardian != nil {
			g.Name = l.Guardian.Name
		}
		guardians = append(guardians, g)
	}

	return map[string]any{"code": code, "guardians": guardians}, nil
}

// Update makes a new code, so an old one that was shared too widely stops working.
func Update(r *web.Request) *web.Response {
	if _, err := actions.ResetParentCode(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		data, err := Data(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(data)
	}
	inertia.Flash(r, "toast", "New parent code made. · নতুন কোড তৈরি হয়েছে।")

	return web.Back()
}

// Destroy removes a parent who follows the student.
func Destroy(r *web.Request) *web.Response {
	link, err := model.Query[models.GuardianLink]().WhereEq("student_id", models.CurrentUser(r).ID).FromRoute(r, "link")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.NoContent()
	}

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	data, err := Data(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

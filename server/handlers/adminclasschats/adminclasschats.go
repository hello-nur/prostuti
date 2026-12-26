// Package adminclasschats lets staff read a teacher's chat with a student, to keep students safe. Every look is in the
// audit log.
package adminclasschats

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	chat, err := model.Query[models.Chat]().WhereEq("kind", models.ChatClass).FromRoute(r, "chat")
	if err != nil {
		return web.Fail(err)
	}
	low, err := model.Find[models.User](r, chat.LowID)
	if err != nil {
		return web.Fail(err)
	}
	high, err := model.Find[models.User](r, chat.HighID)
	if err != nil {
		return web.Fail(err)
	}
	lines, err := actions.ReadClassChat(r, chat.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "chat.read", "chat", chat.ID, map[string]any{"low_id": chat.LowID, "high_id": chat.HighID}); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/ClassChat", inertia.Props{"names": []string{low.Name, high.Name}, "lines": lines})
}

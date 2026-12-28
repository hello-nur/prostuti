// Package aiqueue tells the page a student is on what the AI is still doing for them, and what it has just finished.
package aiqueue

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tasks, err := actions.AIQueue(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	titles := make([]*string, len(tasks))
	for i := range tasks {
		titles[i] = &tasks[i].Title
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}
	// Anything finished lately that the student has not opened, for a message on the page they are on.
	done, err := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID).WhereEq("kind", models.NoteAI).WhereNull("read_at").
		WhereGt("created_at", date.Now(r).Add(-5*time.Minute)).OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"tasks": tasks, "done": done})
}

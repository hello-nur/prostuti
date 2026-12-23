// Package bell is what opens under the bell on the student site: the newest messages and how many notices are new.
package bell

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// newest is how many messages the bell lists before "See all".
const newest = 8

// Messages are the newest messages with how many of all of them are unread.
func Messages(r *web.Request, user *models.User) (map[string]any, error) {
	list, err := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID).OrderByDesc("id").Limit(newest).Get(r)
	if err != nil {
		return nil, err
	}
	unread, err := actions.UnreadInbox(r, user.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"messages": list, "unread": unread}, nil
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	data, err := Messages(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if data["notices"], err = actions.UnreadNotices(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

// Update marks everything behind the bell read.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := actions.ReadInbox(r, user.ID); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"notices_seen_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return Show(r)
}

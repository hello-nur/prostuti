// Package unsubscribes is the one-click link at the bottom of every email: it stops emails, nothing else.
package unsubscribes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	prefs, err := actions.PrefsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	prefs.Email = false
	if err := actions.SavePrefs(r, user.ID, prefs); err != nil {
		return web.Fail(err)
	}

	site := actions.SiteName(r)

	return web.Text(site.En("You will get no more emails from Prostuti. You can turn them back on in your inbox settings.\n") +
		site.Bn("প্রস্তুতি থেকে আর কোনো ইমেইল যাবে না। ইনবক্সের সেটিংসে আবার চালু করতে পারো।\n"))
}

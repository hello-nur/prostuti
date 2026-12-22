// Package parentaccounts turns a new account without a class into a parent's, for parents who signed up as if they
// were students.
package parentaccounts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := actions.OpenParentAccount(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("parent.index")
}

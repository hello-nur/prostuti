// Package sharecards serves a student's achievement as a picture to share. Links are signed, so they open in Facebook
// and WhatsApp without signing in, and the server checks the achievement is real before drawing it.
package sharecards

import (
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	cards "app/sharecards"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	ref, err := strconv.ParseInt(r.PathValue("ref"), 10, 64)
	if err != nil || user.BlockedAt != nil {
		return web.Abort(http.StatusNotFound)
	}
	headline, detail, ok, err := actions.ShareCardText(r, user.ID, r.PathValue("kind"), ref)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	png, err := cards.Draw(cards.Card{Headline: headline, Detail: detail, Name: user.Name, Site: actions.SiteName(r).NameEn})
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(png)).WithHeader("Content-Type", "image/png").WithHeader("Cache-Control", "public, max-age=86400")
}

// Signed fills in each card's link.
func Signed(r *web.Request, userID int64, list []actions.ShareCard) ([]actions.ShareCard, error) {
	for i, c := range list {
		link, err := urls.SignedRoute(r, "cards.show", "user", userID, "kind", c.Kind, "ref", c.Ref)
		if err != nil {
			return nil, err
		}
		list[i].URL = link
	}

	return list, nil
}

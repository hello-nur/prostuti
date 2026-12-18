package actions

import (
	"context"

	"go.laravel.com/model"

	"app/catalog"
	"app/models"
)

// SponsorsFor lists the running sponsors credited on a group's public page. Class 1–5 pages credit nobody.
func SponsorsFor(ctx context.Context, level, track string) ([]models.Sponsor, error) {
	if level == YoungLevel || track == "" {
		return nil, nil
	}
	list, err := model.Query[models.Sponsor]().WhereEq("active", true).
		WhereRaw("tracks @> to_jsonb(cast(? as text))", track).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	link := catalog.MediaLinker(ctx)
	for i := range list {
		if u := link(list[i].LogoPath); u != nil {
			list[i].Logo = *u
		}
	}

	return list, nil
}

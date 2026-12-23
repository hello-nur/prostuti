package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// PaperLinks are the pages with past board papers that students can see, the newest year first. A level and a group keep
// their own; "" keeps them all.
func PaperLinks(ctx context.Context, level, track string) ([]models.PaperLink, error) {
	q := model.Query[models.PaperLink]().WhereEq("hidden", false)
	if level != "" {
		q = q.WhereEq("level", level)
	}
	if level != "" && track != "" {
		q = q.WhereRaw("(jsonb_array_length(tracks) = 0 or tracks @> to_jsonb(cast(? as text)))", track)
	}

	return q.OrderByDesc("year").OrderByDesc("level").OrderBy("id").Get(ctx)
}

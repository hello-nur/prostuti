package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// PaperLinks are the pages with past board papers that students can see, the newest year first. A level and a group keep
// their own; "" keeps them all.
func PaperLinks(ctx context.Context, level, track string) ([]models.PaperLink, error) {
	return paperLinks(level, track).OrderByDesc("year").OrderByDesc("level").OrderBy("id").Get(ctx)
}

func paperLinks(level, track string) *model.Builder[models.PaperLink] {
	q := model.Query[models.PaperLink]().WhereEq("hidden", false)
	if level != "" {
		q = q.WhereEq("level", level)
	}
	if level != "" && track != "" {
		q = q.WhereRaw("(jsonb_array_length(tracks) = 0 or tracks @> to_jsonb(cast(? as text)))", track)
	}

	return q
}

// PaperLinksFor says whose past board papers a student opens first: an SSC or HSC student their own group's, and an
// admission student every HSC group's. Other levels have none.
func PaperLinksFor(level, track string) (string, string) {
	switch level {
	case "ssc", "hsc":
		return level, track
	case "admission":
		return "hsc", ""
	}

	return "", ""
}

// HasPaperLinks reports whether a group has past board papers on other sites.
func HasPaperLinks(ctx context.Context, track string) (bool, error) {
	levels, err := db.Select[string](ctx, `select l.slug from tracks t join levels l on l.id = t.level_id where t.slug = ?`, track)
	if err != nil || len(levels) == 0 {
		return false, err
	}
	level, track := PaperLinksFor(levels[0], track)
	if level == "" {
		return false, nil
	}

	return paperLinks(level, track).Exists(ctx)
}

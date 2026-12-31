package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/guides"
	"app/models"
)

// Guides adds the About page and the exam guides. One an admin has edited or unpublished keeps the admin's choice on
// every deploy; the others follow the files.
func Guides(ctx context.Context) error {
	builtIn, err := guides.BuiltIn()
	if err != nil {
		return err
	}
	for _, guide := range builtIn {
		row, err := model.Query[models.Guide]().WhereEq("slug", guide.Slug).First(ctx)
		if db.IsNotFound(err) {
			if err := model.Create(ctx, &guide); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if sum, err := guides.Sum(row); err != nil {
			return err
		} else if sum != row.FileSum || sum == guide.FileSum {
			continue
		}
		if err := model.Update(ctx, &row, db.Values{
			"title_bn": guide.TitleBn, "title_en": guide.TitleEn, "description_bn": guide.DescriptionBn, "description_en": guide.DescriptionEn,
			"body_bn": guide.BodyBn, "body_en": guide.BodyEn, "sources": guide.Sources, "practice": guide.Practice,
			"checked_on": guide.CheckedOn, "sort": guide.Sort, "file_sum": guide.FileSum,
		}); err != nil {
			return err
		}
	}

	return nil
}

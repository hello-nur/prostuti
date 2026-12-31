package seeders

import (
	"bytes"
	"context"
	"fmt"
	"image"

	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
	"app/seo"
	"app/settings"
)

// SearchPages gives the public pages the search titles, descriptions and opening words in seo/pages.json. A page an
// admin has edited keeps the admin's words on every deploy; the others follow the file.
func SearchPages(ctx context.Context) error {
	rows, err := model.Query[models.SearchPage]().Get(ctx)
	if err != nil {
		return err
	}
	saved := map[string]models.SearchPage{}
	for _, row := range rows {
		saved[row.Key] = row
	}
	for key, page := range seo.BuiltIn {
		if row, ok := saved[key]; ok && (seo.Sum(row) != row.FileSum || seo.Sum(row) == seo.Sum(page)) {
			continue
		}
		if err := seo.Save(ctx, page, true); err != nil {
			return err
		}
	}

	return nil
}

// SiteLogos stores a logo that was uploaded before logos were made this small again, in the size they have now. Every
// page shows the logo, so a large one slows down each of them.
func SiteLogos(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	changed := false
	for _, logo := range []*string{&cfg.Website.Logo, &cfg.Website.LogoDark} {
		if *logo == "" {
			continue
		}
		data, err := storage.Use("public").Get(ctx, *logo)
		if err != nil {
			// A logo that is not on this server's disk is not worth stopping a deploy for.
			continue
		}
		size, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || size.Height <= actions.LogoHeight && size.Width <= actions.LogoWidth {
			continue
		}
		if *logo, err = actions.StoreSiteLogo(ctx, data); err != nil {
			return fmt.Errorf("shrink the site's logo: %w", err)
		}
		changed = true
	}
	if !changed {
		return nil
	}

	return settings.Save(ctx, cfg, nil)
}

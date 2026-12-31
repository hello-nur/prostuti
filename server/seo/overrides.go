package seo

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const overridesKey = "seo:overrides"

// Overrides are the pages with words of their own or hidden from search, by their main address.
func Overrides(ctx context.Context) (map[string]models.SearchOverride, error) {
	list, err := cache.Remember(ctx, overridesKey, 10*time.Minute, func(ctx context.Context) ([]models.SearchOverride, error) {
		return model.Query[models.SearchOverride]().OrderBy("path").Get(ctx)
	})
	if err != nil {
		return nil, fmt.Errorf("load the pages with their own search words: %w", err)
	}
	pages := make(map[string]models.SearchOverride, len(list))
	for _, page := range list {
		pages[page.Path] = page
	}

	return pages, nil
}

// SaveOverride stores the words of one page in place of those it had, if any.
func SaveOverride(ctx context.Context, page models.SearchOverride) error {
	err := db.Table("search_overrides").UpdateOrInsert(ctx, db.Values{"path": page.Path}, db.Values{
		"title_bn": page.TitleBn, "title_en": page.TitleEn, "description_bn": page.DescriptionBn,
		"description_en": page.DescriptionEn, "hidden": page.Hidden, "updated_at": time.Now(),
	})
	if err != nil {
		return fmt.Errorf("save the search words of %s: %w", page.Path, err)
	}

	return ForgetOverrides(ctx)
}

func ForgetOverrides(ctx context.Context) error { return cache.Forget(ctx, overridesKey) }

// onto puts the words of one page over those of its kind.
func onto(kind models.SearchPage, own models.SearchOverride) models.SearchPage {
	kind.TitleBn, kind.TitleEn = cmp.Or(own.TitleBn, kind.TitleBn), cmp.Or(own.TitleEn, kind.TitleEn)
	kind.DescriptionBn = cmp.Or(own.DescriptionBn, kind.DescriptionBn)
	kind.DescriptionEn = cmp.Or(own.DescriptionEn, kind.DescriptionEn)

	return kind
}

// MainPath is the main address of the public page someone copied from their browser, or "" when search engines have no
// such page.
func MainPath(ctx context.Context, address string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return "", nil //nolint:nilerr // It is not an address, which is an answer and not a failure.
	}
	path := "/" + strings.Trim(parsed.Path, "/")
	parts := strings.Split(path, "/")[1:]
	switch parts[0] {
	case "learn":
		// A subject has one main address, though it opens under each group that studies it.
		if len(parts) < 4 || parts[3] == "routine" {
			break
		}
		id, err := db.Table("subjects").WhereEq("slug", parts[3]).Value[int64](ctx, "id")
		if db.IsNotFound(err) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		paths, err := SubjectPaths(ctx)
		if err != nil || paths[id] == "" {
			return "", err
		}

		return strings.Join(append([]string{paths[id]}, parts[4:]...), "/"), nil
	case "circulars":
		// Its main address starts with its number. Students see another one, which search engines do not.
		if number, _, _ := strings.Cut(parts[min(1, len(parts)-1)], "-"); len(parts) > 1 && strings.Trim(number, "0123456789") != "" {
			return "", nil
		}
	case "guides", "about":
	default:
		for _, kind := range Kinds {
			if kind.Example == path {
				return path, nil
			}
		}

		return "", nil
	}

	return path, nil
}

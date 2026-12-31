package arrivals

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"

	"app/seo"
	"app/settings"
)

const (
	indexNow = "https://api.indexnow.org/indexnow"
	// announceMost is the most pages IndexNow takes at once.
	announceMost = 10000
)

type announced struct {
	Path      string     `db:"path"`
	ChangedAt *time.Time `db:"changed_at"`
}

// AnnouncePages tells Bing, and the search engines it shares with, which public pages are new, changed or gone since the
// last time. It runs hourly, on the real site only. Pages it could not tell about are told the next hour.
func AnnouncePages(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	app := config.From(ctx).App
	home, err := url.Parse(strings.TrimRight(app.URL, "/"))
	if err != nil || home.Scheme != "https" || app.Env == "local" || !cfg.Search.Announce {
		return nil //nolint:nilerr // Without a real address there is nothing to tell.
	}
	if cfg.Search.IndexNowKey == "" {
		key := make([]byte, 16)
		if _, err := rand.Read(key); err != nil {
			return err
		}
		cfg.Search.IndexNowKey = hex.EncodeToString(key)
		if err := settings.Save(ctx, cfg, nil); err != nil {
			return err
		}
	}

	pages, err := seo.PublicPages(ctx)
	if err != nil {
		return err
	}
	rows, err := db.Select[announced](ctx, `select path, changed_at from announced_pages`)
	if err != nil {
		return err
	}
	told := make(map[string]*time.Time, len(rows))
	for _, row := range rows {
		told[row.Path] = row.ChangedAt
	}
	now := date.Now(ctx).UTC()
	addresses, values, gone := []string{}, []db.Values{}, []string{}
	for _, page := range pages {
		changed, known := told[page.Path]
		delete(told, page.Path)
		// The database keeps no parts of a microsecond.
		at := page.Changed.UTC().Truncate(time.Microsecond)
		if known && (at.IsZero() || changed != nil && !at.After(changed.UTC())) || len(values) == announceMost {
			continue
		}
		row := db.Values{"path": page.Path, "changed_at": nil, "announced_at": now}
		if !page.Changed.IsZero() {
			row["changed_at"] = at
		}
		addresses, values = append(addresses, home.String()+(&url.URL{Path: page.Path}).EscapedPath()), append(values, row)
	}
	for path := range told {
		if len(addresses) < announceMost {
			addresses, gone = append(addresses, home.String()+(&url.URL{Path: path}).EscapedPath()), append(gone, path)
		}
	}
	if len(addresses) == 0 {
		return nil
	}

	res, err := httpclient.Timeout(30*time.Second).JSON(map[string]any{
		"host": home.Host, "key": cfg.Search.IndexNowKey, "keyLocation": home.String() + "/indexnow.txt", "urlList": addresses,
	}).Post(ctx, indexNow)
	if err != nil {
		return fmt.Errorf("tell IndexNow about %d pages: %w", len(addresses), err)
	}
	if !res.Successful() {
		return fmt.Errorf("tell IndexNow about %d pages: it answered %d", len(addresses), res.Status)
	}
	for len(values) > 0 {
		part := values[:min(500, len(values))]
		values = values[len(part):]
		if _, err := db.Table("announced_pages").Upsert(ctx, part, []string{"path"}, []string{"changed_at", "announced_at"}); err != nil {
			return err
		}
	}
	if len(gone) > 0 {
		if _, err := db.Table("announced_pages").WhereIn("path", gone).Delete(ctx); err != nil {
			return err
		}
	}

	return nil
}

// Announced is how many pages the search engines know of from the site itself, and when it last told them something.
type Announced struct {
	Pages  int        `json:"pages" db:"pages"`
	LastAt *time.Time `json:"last_at" db:"last_at"`
}

func LastAnnounced(ctx context.Context) (Announced, error) {
	rows, err := db.Select[Announced](ctx, `select cast(count(*) as integer) as pages, max(announced_at) as last_at from announced_pages`)
	if err != nil || len(rows) == 0 {
		return Announced{}, err
	}

	return rows[0], nil
}

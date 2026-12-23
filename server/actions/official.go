package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/official"
)

// officialAge is how old a notice may be when it is first found. Question papers and undated items have no limit.
const officialAge = 365 * 24 * time.Hour

// officialMost is how many items one check keeps, as some boards list every notice they ever made on one page.
const officialMost = 300

// OfficialAddress reports whether an address is on a Bangladesh government site, the only ones the server reads.
func OfficialAddress(address string) bool {
	u, err := url.Parse(address)

	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Port() == "" && strings.HasSuffix(u.Hostname(), ".gov.bd")
}

// CollectOfficial reads every official source that is switched on. One site being down does not stop the others.
func CollectOfficial(ctx context.Context) error {
	sources, err := model.Query[models.OfficialSource]().WhereEq("active", true).WhereEq("collect", true).OrderBy("sort").Get(ctx)
	if err != nil {
		return err
	}
	for i := range sources {
		if _, err := CheckOfficialSource(ctx, &sources[i]); err != nil {
			return err
		}
	}

	return nil
}

// CheckOfficialSource reads one official page, keeps what is new for students, and records why when it cannot.
func CheckOfficialSource(ctx context.Context, source *models.OfficialSource) (added int, err error) {
	entries, problem := readOfficial(ctx, source.URL, source.Kind != "")
	if problem == "" {
		if added, err = keepOfficial(ctx, source, entries); err != nil {
			return 0, err
		}
	} else {
		slog.WarnContext(ctx, "official source not read", "source", source.NameEn, "problem", problem)
	}
	values := db.Values{"checked_at": date.Now(ctx), "problem": nil}
	if problem != "" {
		values["problem"] = problem
	}

	return added, model.Update(ctx, source, values)
}

func readOfficial(ctx context.Context, address string, undated bool) ([]official.Entry, string) {
	if !OfficialAddress(address) {
		return nil, "The address is not on a .gov.bd site."
	}
	res, err := httpclient.Timeout(25*time.Second).Accept("text/html").
		CheckRedirect(func(req *http.Request, via []*http.Request) error {
			if len(via) > 5 || !OfficialAddress(req.URL.String()) {
				return errors.New("redirected away from the official site")
			}

			return nil
		}).Get(ctx, address)
	if err != nil {
		return nil, "The site did not answer."
	}
	if official.Blocked(res.Body) {
		return nil, "The site only lets people in, not programs. Switch collecting off to show students a link instead."
	}
	if res.Status != http.StatusOK {
		return nil, fmt.Sprintf("The site answered with error %d.", res.Status)
	}
	entries, err := official.Parse(address, res.Body, undated)
	if err != nil || len(entries) == 0 {
		return nil, "No notices were found on the page. Its layout may have changed."
	}

	return entries, ""
}

func keepOfficial(ctx context.Context, source *models.OfficialSource, entries []official.Entry) (int, error) {
	now, today := date.Now(ctx), Today(ctx)
	rows := []db.Values{}
	for _, e := range entries {
		if len(rows) == officialMost {
			break
		}
		kind, wanted := official.KindOf(e.Title)
		if source.Kind != "" {
			kind, wanted = source.Kind, isFile(e.Link)
		}
		if !wanted {
			continue
		}
		on := e.Date
		if on != nil && on.After(today) {
			on = &today
		}
		if on != nil && kind != official.Question && now.Sub(*on) > officialAge {
			continue
		}
		levels := official.LevelsOf(e.Title)
		if len(levels) == 0 {
			// A page for one class, such as "Jashore Board, HSC", often leaves the class out of its titles.
			levels = official.LevelsOf(source.NameEn)
		}
		var year *int
		if y := official.YearOf(e.Title); y > 0 {
			year = &y
		}
		hash := sha256.Sum256([]byte(e.Link))
		rows = append(rows, db.Values{
			"source_id": source.ID, "kind": kind, "title": e.Title, "link": e.Link, "link_hash": hex.EncodeToString(hash[:]),
			"levels": db.JSON[[]string]{V: levels}, "year": year, "published_on": on, "hidden": source.HideGuides && official.IsGuide(e.Title),
			"created_at": now, "updated_at": now,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	added, err := db.Table("official_items").InsertOrIgnore(ctx, rows...)
	if err != nil {
		return 0, fmt.Errorf("keep official items: %w", err)
	}

	return int(added), nil
}

// isFile tells a paper from the menu links around it, on a page that lists nothing but files.
func isFile(link string) bool {
	link = strings.ToLower(link)
	for _, ext := range []string{".pdf", ".jpg", ".jpeg", ".png", ".zip", ".doc"} {
		if strings.Contains(link, ext) {
			return true
		}
	}

	return false
}

// OfficialItems are the items students can see. A level keeps its own and those for everyone; "" keeps them all.
func OfficialItems(level string) *model.Builder[models.OfficialItem] {
	q := model.Query[models.OfficialItem]().WhereEq("hidden", false).
		WhereRaw("source_id in (select id from official_sources where active)")
	if level == "" {
		return q
	}

	return q.WhereRaw("(jsonb_array_length(levels) = 0 or levels @> to_jsonb(cast(? as text)))", level)
}

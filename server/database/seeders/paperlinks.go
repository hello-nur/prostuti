package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

//go:embed data/paper_links.json
var paperLinksJSON []byte

// PaperLinkSeed is a source's list of board papers. Each page was opened and lists the boards that its row names.
type PaperLinkSeed struct {
	Source string              `json:"source"`
	Levels map[string]struct { // by level slug
		Page     string `json:"page"`
		Subjects []struct {
			En     string   `json:"en"`
			Bn     string   `json:"bn"`
			Slug   string   `json:"slug"`
			Tracks []string `json:"tracks"`
			// Years give the boards with multiple-choice and written papers. "all" is each of the nine general boards,
			// and "Some boards" is a page whose boards were not noted.
			Years map[string]struct {
				MCQ []string `json:"mcq"`
				CQ  []string `json:"cq"`
			} `json:"years"`
		} `json:"subjects"`
	} `json:"levels"`
}

// PaperLinks adds the pages with past board papers that the site does not list yet. It never changes one that is there,
// so staff can edit or hide them.
func PaperLinks(ctx context.Context) error {
	var seeds []PaperLinkSeed
	if err := json.Unmarshal(paperLinksJSON, &seeds); err != nil {
		return fmt.Errorf("read paper link seeds: %w", err)
	}
	now := date.Now(ctx)
	rows := []db.Values{}
	for _, seed := range seeds {
		for level, l := range seed.Levels {
			for _, s := range l.Subjects {
				for year, has := range s.Years {
					mcq, err := paperBoards(has.MCQ)
					if err != nil {
						return fmt.Errorf("%s %s %s: %w", level, s.En, year, err)
					}
					cq, err := paperBoards(has.CQ)
					if err != nil {
						return fmt.Errorf("%s %s %s: %w", level, s.En, year, err)
					}
					rows = append(rows, db.Values{
						"level": level, "tracks": db.JSON[[]string]{V: append([]string{}, s.Tracks...)},
						"subject_en": s.En, "subject_bn": s.Bn, "year": year,
						"mcq_boards": db.JSON[[]string]{V: mcq}, "cq_boards": db.JSON[[]string]{V: cq},
						"source_name": seed.Source, "link": l.Page + "?subject=" + s.Slug + "&year=" + year, "created_at": now, "updated_at": now,
					})
				}
			}
		}
	}
	if len(rows) == 0 {
		return nil
	}
	_, err := db.Table("paper_links").InsertOrIgnore(ctx, rows...)

	return err
}

// paperBoards spells out "all" and refuses a board the site does not know.
func paperBoards(list []string) ([]string, error) {
	if slices.Equal(list, []string{"all"}) {
		return models.GeneralBoards, nil
	}
	for _, b := range list {
		if b != models.AllBoards && b != models.SomeBoards && !slices.Contains(models.GeneralBoards, b) {
			return nil, fmt.Errorf("no board called %q", b)
		}
	}

	return append([]string{}, list...), nil
}

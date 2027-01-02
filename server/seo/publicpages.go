package seo

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/settings"
)

// PublicPage is a page search engines may list, by its main address. Changed is when its content last changed, and zero
// where that is not known.
type PublicPage struct {
	Path    string
	Changed time.Time
}

type routinePath struct {
	Level string `db:"level"`
	Track string `db:"track"`
}

// PublicPages are all pages search engines may list, as each section's switch and the pages hidden from search allow.
func PublicPages(ctx context.Context) ([]PublicPage, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	pages := []PublicPage{}
	own, err := Overrides(ctx)
	if err != nil {
		return nil, err
	}
	add := func(path string, changed time.Time) {
		if own[path].Hidden {
			return
		}
		pages = append(pages, PublicPage{Path: path, Changed: changed})
	}
	never := time.Time{}

	add("/", never)
	if cfg.Lab.OpenToVisitors() {
		add("/try-lab", never)
	}
	for _, path := range []string{"/for-parents", "/for-teachers", "/help"} {
		add(path, never)
	}
	if cfg.ContactForm {
		add("/contact", never)
	}
	add("/privacy", never)
	add("/terms", never)
	guides, err := model.Query[models.Guide]().WhereEq("published", true).OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	add("/guides", never)
	for _, guide := range guides {
		add(guide.Path(), guide.UpdatedAt)
	}
	units, err := model.Query[models.AdmissionUnit]().WhereEq("active", true).OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, unit := range units {
		add("/guides/admission/"+unit.Slug, unit.UpdatedAt)
	}
	if cfg.Public.Learn.On {
		if err := addLearn(ctx, cfg.Search.MinQuestions, add); err != nil {
			return nil, err
		}
		if cfg.Search.FreeLessons > 0 {
			if err := addLessons(ctx, add); err != nil {
				return nil, err
			}
		}
	}
	if cfg.Public.Papers.On {
		if err := addPapers(ctx, cfg.Search.MinQuestions, add); err != nil {
			return nil, err
		}
	}
	if cfg.Public.Routines.On {
		tracks, err := db.Select[routinePath](ctx, `select distinct l.slug as level, t.slug as track
			from exam_routines er join tracks t on t.id = er.track_id join levels l on l.id = t.level_id where t.active order by 1, 2`)
		if err != nil {
			return nil, err
		}
		for _, t := range tracks {
			add("/learn/"+t.Level+"/"+t.Track+"/routine", never)
		}
	}
	if cfg.Public.Circulars.On {
		add("/circulars", never)
		add("/jobs", never)
		list, err := model.Query[models.Circular]().WhereEq("published", true).
			WhereGt("deadline", date.Now(ctx).AddDate(0, -6, 0)).OrderByDesc("deadline").Limit(2000).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, c := range list {
			add(c.Path(), c.UpdatedAt)
		}
	}

	return pages, nil
}

// addLearn adds the syllabus: every subject once, under its main address, with the chapters that have enough questions. The
// pages above a subject are there when it is.
func addLearn(ctx context.Context, least int, add func(string, time.Time)) error {
	list, err := Chapters(ctx)
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(slices.Clone(list), func(c Chapter) bool { return c.Questions < least })
	paths, err := SubjectPaths(ctx)
	if err != nil {
		return err
	}
	groups, err := db.Select[struct {
		SubjectID int64  `db:"subject_id"`
		Level     string `db:"level"`
		Track     string `db:"track"`
	}](ctx, `select st.subject_id, l.slug as level, t.slug as track from subject_track st join tracks t on t.id = st.track_id
		join levels l on l.id = t.level_id where t.active order by l.sort, l.id, t.sort, t.id`)
	if err != nil {
		return err
	}

	add("/learn", time.Time{})
	filled, latest := map[int64]bool{}, map[int64]time.Time{}
	for _, c := range list {
		filled[c.SubjectID] = true
		if c.Changed.After(latest[c.SubjectID]) {
			latest[c.SubjectID] = c.Changed
		}
	}
	seen := map[string]bool{}
	for _, g := range groups {
		for _, path := range []string{"/learn/" + g.Level, "/learn/" + g.Level + "/" + g.Track} {
			if filled[g.SubjectID] && !seen[path] {
				seen[path] = true
				add(path, time.Time{})
			}
		}
	}
	var subject int64
	for _, c := range list {
		path := paths[c.SubjectID]
		if path == "" {
			continue // No active group studies it.
		}
		if c.SubjectID != subject {
			subject = c.SubjectID
			add(path, latest[subject])
		}
		add(fmt.Sprintf("%s/%d", path, c.Number), c.Changed)
	}

	return nil
}

// addLessons adds the first part of each chapter whose own text is published.
func addLessons(ctx context.Context, add func(string, time.Time)) error {
	paths, err := SubjectPaths(ctx)
	if err != nil {
		return err
	}
	chapters, err := db.Select[struct {
		SubjectID int64     `db:"subject_id"`
		Number    int       `db:"number"`
		Changed   time.Time `db:"changed"`
	}](ctx, `select c.subject_id, c.number, max(r.updated_at) as changed from chapter_readings r join chapters c on c.id = r.chapter_id
		where r.published group by c.id order by c.subject_id, c.number`)
	if err != nil {
		return err
	}
	for _, c := range chapters {
		if path := paths[c.SubjectID]; path != "" {
			add(fmt.Sprintf("%s/%d/lesson", path, c.Number), c.Changed)
		}
	}

	return nil
}

// addPapers adds the past papers open to students that have enough questions, and their list when there are any.
func addPapers(ctx context.Context, least int, add func(string, time.Time)) error {
	papers, err := actions.OpenPapers("").With("subject").OrderByDesc("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(papers) == 0 {
		return nil
	}
	sizes, err := actions.PaperSizes(ctx)
	if err != nil {
		return err
	}
	add("/past-papers", time.Time{})
	for _, p := range papers {
		if sizes[p.ID] >= least {
			add(actions.PaperPath(p), p.UpdatedAt)
		}
	}

	return nil
}

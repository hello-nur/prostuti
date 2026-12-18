// Package admincurriculum moves the syllabus to a new NCTB curriculum, such as 2028: content managers add a parallel
// version of a group, copy the old chapters' questions that still apply into the new chapters, and set the day
// from which students who start the group get the new version. Students only ever see their own version.
package admincurriculum

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type trackRow struct {
	ID         int64   `db:"id" json:"id"`
	Slug       string  `db:"slug" json:"slug"`
	NameEn     string  `db:"name_en" json:"name_en"`
	Level      string  `db:"level" json:"level"`
	Curriculum string  `db:"curriculum" json:"curriculum"`
	Version    *string `db:"version" json:"version"`
	MovesOn    *string `db:"moves_on" json:"moves_on"`
	Students   int     `db:"students" json:"students"`
	IsVersion  bool    `db:"is_version" json:"is_version"`
	Gaps       int     `db:"-" json:"gaps"`
}

type chapterRow struct {
	ID         int64  `db:"id" json:"id"`
	SubjectID  int64  `db:"subject_id" json:"subject_id"`
	Number     int    `db:"number" json:"number"`
	Name       string `db:"name" json:"name"`
	Published  int    `db:"published" json:"published"`
	InReview   int    `db:"in_review" json:"in_review"`
	MappedFrom []int  `db:"-" json:"mapped_from"`
}

type subjectPair struct {
	Old         models.Subject `json:"old"`
	New         models.Subject `json:"new"`
	OldChapters []chapterRow   `json:"old_chapters"`
	NewChapters []chapterRow   `json:"new_chapters"`
}

type filter struct {
	Track string `json:"track"`
}

func Index(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := db.Select[trackRow](r, `select t.id, t.slug, t.name_en, l.name_en as level, t.curriculum, v.slug as version,
		to_char(t.moves_on, 'YYYY-MM-DD') as moves_on,
		cast((select count(*) from students s where s.track = t.slug) as integer) as students,
		exists (select 1 from tracks o where o.replaced_by = t.id) as is_version
		from tracks t join levels l on l.id = t.level_id left join tracks v on v.id = t.replaced_by
		order by l.sort, t.sort, t.id`)
	if err != nil {
		return web.Fail(err)
	}
	gaps, err := actions.TrackGaps(r, cfg.CoverageTarget)
	if err != nil {
		return web.Fail(err)
	}
	for i := range tracks {
		tracks[i].Gaps = gaps[tracks[i].ID]
	}

	f, err := r.Query[filter]()
	if err != nil {
		return web.Fail(err)
	}
	var pairs []subjectPair
	var chosen *trackRow
	for i, t := range tracks {
		if t.Slug == f.Track && t.Version != nil {
			chosen = &tracks[i]
		}
	}
	if chosen != nil {
		if pairs, err = subjectPairs(r, chosen.ID, *chosen.Version); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Admin/Curriculum", inertia.Props{
		"tracks": tracks, "curricula": cfg.Curricula, "chosen": chosen, "pairs": pairs, "target": cfg.CoverageTarget,
	})
}

// subjectPairs lines up each subject of the old group with its version in the new group, with both chapter lists.
func subjectPairs(r *web.Request, oldID int64, versionSlug string) ([]subjectPair, error) {
	version, err := model.Query[models.Track]().WhereEq("slug", versionSlug).First(r)
	if err != nil {
		return nil, err
	}
	subjectsOf := func(trackID int64) ([]models.Subject, error) {
		return model.Query[models.Subject]().Join("subject_track", "subject_track.subject_id", "=", "subjects.id").
			WhereEq("subject_track.track_id", trackID).OrderBy("subject_track.sort").Get(r)
	}
	old, err := subjectsOf(oldID)
	if err != nil {
		return nil, err
	}
	next, err := subjectsOf(version.ID)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	for _, s := range slices.Concat(old, next) {
		ids = append(ids, s.ID)
	}
	chapters, err := db.Select[chapterRow](r, `select c.id, c.subject_id, c.number, c.name,
		cast(count(q.id) filter (where q.status = ?) as integer) as published,
		cast(count(q.id) filter (where q.status = ?) as integer) as in_review
		from chapters c left join questions q on q.chapter_id = c.id where c.subject_id = any(?)
		group by c.id order by c.number`, models.Published, models.InReview, ids)
	if err != nil {
		return nil, err
	}
	maps, err := model.Query[models.ChapterMap]().Get(r)
	if err != nil {
		return nil, err
	}
	for i := range chapters {
		chapters[i].MappedFrom = []int{}
		for _, m := range maps {
			if m.ToChapterID == chapters[i].ID {
				chapters[i].MappedFrom = append(chapters[i].MappedFrom, int(m.FromChapterID))
			}
		}
	}
	of := func(subjectID int64) []chapterRow {
		out := []chapterRow{}
		for _, c := range chapters {
			if c.SubjectID == subjectID {
				out = append(out, c)
			}
		}
		return out
	}

	pairs := []subjectPair{}
	for _, n := range next {
		for _, o := range old {
			if n.Slug == actions.VersionSlug(o.Slug, "_", version.Curriculum) {
				pairs = append(pairs, subjectPair{Old: o, New: n, OldChapters: of(o.ID), NewChapters: of(n.ID)})
			}
		}
	}

	return pairs, nil
}

type VersionForm struct {
	Curriculum string `json:"curriculum"`
}

func (f *VersionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Curriculum, rule.Required, rule.Max(20)))
}

// Store adds the group's version for a new curriculum.
func Store(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[VersionForm]()
	if err != nil {
		return web.Fail(err)
	}
	curriculum := strings.TrimSpace(form.Curriculum)
	if ok, err := actions.AllowedCurriculum(r, curriculum, ""); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("curriculum", "Add this curriculum in Settings first.")
	}
	version, err := actions.NewVersion(r, track, curriculum)
	if errors.Is(err, actions.ErrSameCurriculum) {
		return web.Invalid("curriculum", "This group already follows that curriculum.")
	}
	if errors.Is(err, actions.ErrHasVersion) {
		return web.Invalid("curriculum", "This group already has a version for that curriculum.")
	}
	if err != nil {
		return web.Fail(err)
	}
	// The version is linked straight away but has no move day, so no student moves until one is set.
	if err := model.Update(r, &track, db.Values{"replaced_by": version.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "curriculum.version_added", "track", track.ID, map[string]any{"track": track.Slug, "version": version.Slug}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", version.NameEn+" added. Map its chapters next.")

	return web.Redirect("/admin/curriculum?track=" + track.Slug)
}

type MoveForm struct {
	MovesOn string `json:"moves_on"`
}

func (f *MoveForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MovesOn, rule.Date))
}

// Move sets, or with an empty day cancels, the day from which students who pick the group start on its version.
func Move(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	if track.ReplacedBy == nil {
		return web.Invalid("moves_on", "Add the group's new curriculum version first.")
	}
	form, err := r.Validate[MoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	var on any
	if form.MovesOn != "" {
		day, err := actions.ParseDay(form.MovesOn)
		if err != nil {
			return web.Invalid("moves_on", "Pick a day.")
		}
		on = day
	}
	if err := model.Update(r, &track, db.Values{"moves_on": on}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "curriculum.move_scheduled", "track", track.ID, map[string]any{"track": track.Slug, "moves_on": form.MovesOn}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Move day saved.")

	return web.Back()
}

type MapForm struct {
	FromChapterID int64 `json:"from_chapter_id"`
	ToChapterID   int64 `json:"to_chapter_id"`
	Publish       bool  `json:"publish"`
}

func (f *MapForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.FromChapterID, rule.Required), rule.Field(&f.ToChapterID, rule.Required))
}

// Map copies an old chapter's questions into a new curriculum chapter.
func Map(r *web.Request) *web.Response {
	form, err := r.Validate[MapForm]()
	if err != nil {
		return web.Fail(err)
	}
	from, err := model.Query[models.Chapter]().With("subject").Find(r, form.FromChapterID)
	if err != nil {
		return web.Invalid("from_chapter_id", "Pick an old chapter.")
	}
	to, err := model.Query[models.Chapter]().With("subject").Find(r, form.ToChapterID)
	if err != nil {
		return web.Invalid("to_chapter_id", "Pick a new chapter.")
	}
	if to.Subject.Curriculum == from.Subject.Curriculum ||
		to.Subject.Slug != actions.VersionSlug(from.Subject.Slug, "_", to.Subject.Curriculum) {
		return web.Invalid("to_chapter_id", "Map a chapter into the same subject's new curriculum version.")
	}
	n, err := actions.MapChapter(r, from, to, form.Publish, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "curriculum.chapter_mapped", "chapter", to.ID, map[string]any{
		"from": from.ID, "copied": n, "published": form.Publish,
	}); err != nil {
		return web.Fail(err)
	}
	note := " They wait in the review queue."
	if form.Publish {
		note = " They are published."
	}
	inertia.Flash(r, "toast", "Copied "+strconv.Itoa(n)+" questions."+note)

	return web.Back()
}

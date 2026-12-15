// Package admintracks lets content managers add and change groups, such as Science or Class 5, and the subjects each group studies.
package admintracks

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewTrack struct {
	LevelID      int64   `json:"level_id"`
	Slug         string  `json:"slug"`
	NameEn       string  `json:"name_en"`
	NameBn       string  `json:"name_bn"`
	NegativeMark float64 `json:"negative_mark"`
	Sort         int     `json:"sort"`
	SubjectIDs   []int64 `json:"subject_ids"`
}

func (f *NewTrack) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LevelID, rule.Required, model.Exists[models.Level]()),
		rule.Field(&f.Slug, rule.Required, rule.Max(40), rule.AlphaDash, rule.Unique("tracks", "slug")),
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.NegativeMark, rule.Between(0.0, 1.0)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
		rule.Field(&f.SubjectIDs, rule.Max(40), rule.Each(model.Exists[models.Subject]())),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTrack]()
	if err != nil {
		return web.Fail(err)
	}

	track := models.Track{
		LevelID: form.LevelID, Slug: form.Slug, NameEn: form.NameEn, NameBn: form.NameBn,
		NegativeMark: form.NegativeMark, Sort: form.Sort,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &track); err != nil {
			return err
		}
		return linkSubjects(ctx, &track, form.SubjectIDs)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.group_added", "track", track.ID, map[string]any{"slug": track.Slug, "subjects": form.SubjectIDs}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Group added.")

	return web.Back()
}

type Change struct {
	NameEn       string  `json:"name_en"`
	NameBn       string  `json:"name_bn"`
	NegativeMark float64 `json:"negative_mark"`
	Sort         int     `json:"sort"`
	SubjectIDs   []int64 `json:"subject_ids"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(100)),
		rule.Field(&f.NameBn, rule.Required, rule.Max(100)),
		rule.Field(&f.NegativeMark, rule.Between(0.0, 1.0)),
		rule.Field(&f.Sort, rule.Between(0, 999)),
		rule.Field(&f.SubjectIDs, rule.Max(40), rule.Each(model.Exists[models.Subject]())),
	)
}

func Update(r *web.Request) *web.Response {
	track, err := model.FromRoute[models.Track](r, "track")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &track, db.Values{
			"name_en": form.NameEn, "name_bn": form.NameBn, "negative_mark": form.NegativeMark, "sort": form.Sort,
		})
		if err != nil {
			return err
		}
		return linkSubjects(ctx, &track, form.SubjectIDs)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.group_changed", "track", track.ID, map[string]any{"to": form}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Group saved.")

	return web.Back()
}

// linkSubjects sets the group's subjects in the order given.
func linkSubjects(ctx context.Context, track *models.Track, ids []int64) error {
	links := map[int64]db.Values{}
	for i, id := range ids {
		links[id] = db.Values{"sort": i}
	}
	_, err := model.SyncWith(ctx, track, "subjects", links)

	return err
}

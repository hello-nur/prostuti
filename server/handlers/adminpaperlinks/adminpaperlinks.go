// Package adminpaperlinks lets staff add, correct and hide the links to board question papers on other sites.
package adminpaperlinks

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/official"
)

type Form struct {
	Level      string   `json:"level"`
	Tracks     []string `json:"tracks"`
	SubjectEn  string   `json:"subject_en"`
	SubjectBn  string   `json:"subject_bn"`
	Year       int      `json:"year"`
	MCQBoards  []string `json:"mcq_boards"`
	CQBoards   []string `json:"cq_boards"`
	SourceName string   `json:"source_name"`
	Link       string   `json:"link"`
	Hidden     bool     `json:"hidden"`
}

func (f *Form) Rules() validation.Rules {
	boards := append([]string{models.AllBoards, models.SomeBoards}, models.GeneralBoards...)

	return validation.For(f,
		rule.Field(&f.Level, rule.Required, rule.In(official.SSC, official.HSC)),
		rule.Field(&f.Tracks, rule.Max(20), rule.Each(model.Exists[models.Track]("slug"))),
		rule.Field(&f.SubjectEn, rule.Required, rule.Max(150)),
		rule.Field(&f.SubjectBn, rule.Required, rule.Max(150)),
		rule.Field(&f.Year, rule.Required, rule.Between(2000, 2100)),
		rule.Field(&f.MCQBoards, rule.Max(len(boards)), rule.Each(rule.In(boards...))),
		rule.Field(&f.CQBoards, rule.Max(len(boards)), rule.Each(rule.In(boards...))),
		rule.Field(&f.SourceName, rule.Required, rule.Max(150)),
		rule.Field(&f.Link, rule.Required, rule.Max(700), rule.URLSchemes("https", "http")),
		rule.Field(&f.Hidden),
	)
}

func list(values []string) db.JSON[[]string] {
	return db.JSON[[]string]{V: append([]string{}, values...)}
}

func (f *Form) values() db.Values {
	return db.Values{
		"level": f.Level, "tracks": list(f.Tracks), "subject_en": f.SubjectEn, "subject_bn": f.SubjectBn, "year": f.Year,
		"mcq_boards": list(f.MCQBoards), "cq_boards": list(f.CQBoards), "source_name": f.SourceName, "link": f.Link, "hidden": f.Hidden,
	}
}

// refused checks what one field cannot: a paper needs a board, and is listed once.
func (f *Form) refused(r *web.Request, id int64) (*web.Response, error) {
	if len(f.MCQBoards)+len(f.CQBoards) == 0 {
		return web.Invalid("mcq_boards", "Choose the boards whose papers the page has."), nil
	}
	exists, err := model.Query[models.PaperLink]().WhereEq("link", f.Link).WhereEq("subject_en", f.SubjectEn).
		WhereRaw("id <> ?", id).Exists(r)
	if exists {
		return web.Invalid("link", "This subject and page are already in the list."), nil
	}

	return nil, err
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if res, err := form.refused(r, 0); err != nil {
		return web.Fail(err)
	} else if res != nil {
		return res
	}
	paper := models.PaperLink{
		Level: form.Level, Tracks: list(form.Tracks), SubjectEn: form.SubjectEn, SubjectBn: form.SubjectBn, Year: form.Year,
		MCQBoards: list(form.MCQBoards), CQBoards: list(form.CQBoards), SourceName: form.SourceName, Link: form.Link, Hidden: form.Hidden,
	}
	if err := model.Create(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "paper_link.created", "paper_link", paper.ID, form.values()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Papers added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.PaperLink](r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if res, err := form.refused(r, paper.ID); err != nil {
		return web.Fail(err)
	} else if res != nil {
		return res
	}
	before := paper
	if err := model.Update(r, &paper, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "paper_link.updated", "paper_link", paper.ID, map[string]any{
		"from": map[string]any{"link": before.Link, "year": before.Year, "hidden": before.Hidden}, "to": form.values(),
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}

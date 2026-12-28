// Package adminresults lets exam managers add a published exam result: its official link, date and result PDF.
package adminresults

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	sources, err := model.Query[models.ResultSource]().Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Results/Index", inertia.Props{"results": sources, "kinds": models.ResultKinds})
}

type Form struct {
	Title       string `json:"title"`
	Kind        string `json:"kind"`
	OfficialURL string `json:"official_url"`
	ResultDate  string `json:"result_date"`
	Note        string `json:"note"`
	Announce    bool   `json:"announce"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.ResultKinds...)),
		rule.Field(&f.OfficialURL, rule.Max(500), rule.When(f.OfficialURL != "", rule.URL)),
		rule.Field(&f.ResultDate, rule.When(f.ResultDate != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.Note, rule.Max(2000)),
	)
}

func (f *Form) values() db.Values {
	values := db.Values{"title": f.Title, "kind": f.Kind, "official_url": nil, "result_date": nil, "note": nil}
	if f.OfficialURL != "" {
		values["official_url"] = f.OfficialURL
	}
	if day, err := time.ParseInLocation(time.DateOnly, f.ResultDate, actions.Dhaka); err == nil {
		values["result_date"] = day
	}
	if f.Note != "" {
		values["note"] = f.Note
	}

	return values
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	source := models.ResultSource{Title: form.Title, Kind: models.ResultKind(form.Kind), Status: models.ExamDraft, CreatedBy: &user.ID}
	if err := model.Create(r, &source); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &source, form.values()); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "result.created", "result_source", source.ID, map[string]any{"title": source.Title}); err != nil {
		return web.Fail(err)
	}

	if form.Announce && source.ResultDate != nil {
		link := "/results"
		notice := models.Notice{
			Title:       source.Title + ": result date announced",
			Body:        "The result comes out on " + source.ResultDate.Format("2 January 2006") + actions.SiteName(r).En(". Prostuti will post another notice when it is out."),
			Link:        &link,
			PublishedAt: new(date.Now(r)),
			CreatedBy:   &user.ID,
		}
		if err := model.Create(r, &notice); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Result added as a draft. Upload its PDF or paste the rolls, then publish.")

	return web.RedirectRoute("admin.results.edit", "result", source.ID)
}

func Edit(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.ResultSource](r, "result")
	if err != nil {
		return web.Fail(err)
	}

	sample, err := model.Query[models.ResultRoll]().WhereEq("result_source_id", source.ID).OrderBy("id").Limit(60).Pluck[string](r, "roll")
	if err != nil {
		return web.Fail(err)
	}
	checks, err := model.Query[models.SavedResult]().WhereEq("result_source_id", source.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	resultDate := ""
	if source.ResultDate != nil {
		resultDate = source.ResultDate.Format(time.DateOnly)
	}

	return inertia.Render("Admin/Results/Edit", inertia.Props{
		"result":      source,
		"result_date": resultDate,
		"pdf_url":     catalog.ImageURL(r, source.PDFPath),
		"sample":      sample,
		"checks":      checks,
		"kinds":       models.ResultKinds,
	})
}

type Change struct {
	Form
	Status string `json:"status"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.ResultKinds...)),
		rule.Field(&f.OfficialURL, rule.Max(500), rule.When(f.OfficialURL != "", rule.URL)),
		rule.Field(&f.ResultDate, rule.When(f.ResultDate != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.Note, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(string(models.ExamDraft), string(models.ExamPublished))),
	)
}

// Update saves the result's details. Publishing it for the first time also posts a notice for students.
func Update(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.ResultSource](r, "result")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	publish := form.Status == string(models.ExamPublished) && source.Status != models.ExamPublished
	if publish && source.RollsCount == 0 && form.OfficialURL == "" {
		return web.Invalid("status", "Add the official link or the roll numbers before publishing.")
	}

	values := form.values()
	if !publish {
		values["status"] = form.Status
	}
	if err := model.Update(r, &source, values); err != nil {
		return web.Fail(err)
	}
	if publish {
		if err := actions.PublishResult(r, &source, models.CurrentUser(r).ID); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.Audit(r, "result.updated", "result_source", source.ID, map[string]any{"status": form.Status}); err != nil {
		return web.Fail(err)
	}

	message := "Result saved."
	if publish {
		message = "Result published. Students got a notice."
	}
	inertia.Flash(r, "toast", message)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.ResultSource](r, "result")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &source); err != nil {
		return web.Fail(err)
	}
	if source.PDFPath != nil {
		_ = storage.Use("public").Delete(r, *source.PDFPath)
	}
	if err := actions.Audit(r, "result.deleted", "result_source", source.ID, map[string]any{"title": source.Title}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Result deleted.")

	return web.RedirectRoute("admin.results.index")
}

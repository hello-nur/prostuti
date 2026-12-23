// Package studyversions saves the version of the curriculum, Bangla or English, that a student studies in.
package studyversions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Form struct {
	Version string `json:"version"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Required, rule.In(models.StudyVersions...)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if form.Version == models.EnglishVersion && !user.HasEnglishVersion() {
		return web.Invalid("version", "The English version is only for Class 1 to 12.")
	}
	if err := model.Update(r, user, db.Values{"study_version": form.Version}); err != nil {
		return web.Fail(err)
	}

	if form.Version == models.EnglishVersion {
		lang.Flash(r, "toast", "You now study in the English version. · এখন থেকে তুমি ইংরেজি ভার্সনে পড়বে।")
	} else {
		lang.Flash(r, "toast", "You now study in the Bangla version. · এখন থেকে তুমি বাংলা ভার্সনে পড়বে।")
	}

	return web.Back()
}

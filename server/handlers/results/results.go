// Package results shows published exam results: official links, roll search for uploaded result PDFs, the student's
// saved results, and help to check a board result on the boards' own site or by SMS.
package results

import (
	"cmp"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
	"app/settings"
)

// BoardSites are the education boards' official result pages. Prostuti never fills the captcha for students.
var BoardSites = []map[string]string{
	{"name": "Education Board Results", "url": "http://www.educationboardresults.gov.bd/"},
	{"name": "Eduboard Results (web based)", "url": "https://eduboardresults.gov.bd/"},
}

// SMSBoards are the board codes the result SMS uses.
var SMSBoards = []map[string]string{
	{"code": "DHA", "name": "Dhaka"}, {"code": "RAJ", "name": "Rajshahi"}, {"code": "COM", "name": "Cumilla"},
	{"code": "JES", "name": "Jashore"}, {"code": "CHI", "name": "Chattogram"}, {"code": "BAR", "name": "Barishal"},
	{"code": "SYL", "name": "Sylhet"}, {"code": "DIN", "name": "Dinajpur"}, {"code": "MYM", "name": "Mymensingh"},
	{"code": "MAD", "name": "Madrasah"}, {"code": "TEC", "name": "Technical"},
}

type listedSource struct {
	models.ResultSource
	PDFURL *string `json:"pdf_url"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	sources, err := model.Query[models.ResultSource]().WhereEq("status", models.ExamPublished).
		OrderByDesc("result_date").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	listed := make([]listedSource, len(sources))
	for i, s := range sources {
		listed[i] = listedSource{ResultSource: s, PDFURL: catalog.ImageURL(r, s.PDFPath)}
	}

	saved, err := model.Query[models.SavedResult]().WhereEq("user_id", user.ID).Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Results/Index", inertia.Props{
		"sources":    listed,
		"saved":      saved,
		"kinds":      models.ResultKinds,
		"sites":      BoardSites,
		"sms_boards": SMSBoards,
		"sms_number": cmp.Or(cfg.ResultSMSNumber, settings.Defaults().ResultSMSNumber),
	})
}

// Package visitorlab opens the 3D lab to visitors before they make an account: a few practices a day at the class they
// choose, counted in their session.
package visitorlab

import (
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/lab"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/settings"
)

// negative is what most admission exams take off for a wrong answer.
const negative = 0.25

type query struct {
	Stage string `json:"stage"`
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// A student has their own lab, with their own group and limits.
	if user := models.CurrentUser(r); user != nil && user.TrackSlug() != "" {
		return web.Redirect("/lab")
	}
	if !cfg.Lab.OpenToVisitors() {
		return web.Redirect("/")
	}
	q, err := r.Query[query]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.LabStages, q.Stage) {
		q.Stage = models.LabStages[0]
	}
	open, err := subjects(r, cfg.Lab, q.Stage)
	if err != nil {
		return web.Fail(err)
	}
	shown, err := lab.Subjects(r, open, q.Stage)
	if err != nil {
		return web.Fail(err)
	}
	left := max(0, cfg.Lab.VisitorsPerDay-actions.VisitorLabTries(r))
	for i := range shown {
		shown[i].Left = &left
	}

	publicpage.Describe(r, "lab", seo.About{Path: "/try-lab"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		words := publicpage.Words{
			Heading: p.T("3D science lab"),
			Lead:    p.T("Mix, measure and look around in 3D. This is a simulation: never try these at home."),
		}
		for _, s := range shown {
			block := publicpage.Block{Heading: p.Say(s.Name[0], s.Name[1])}
			for _, e := range s.Experiments {
				block.Items = append(block.Items, publicpage.Item{Text: p.Say(e.Name[0], e.Name[1])})
			}
			if len(block.Items) > 0 {
				words.Blocks = append(words.Blocks, block)
			}
		}

		return words
	})

	return inertia.Render("TryLab", inertia.Props{
		"stage": q.Stage, "subjects": shown, "negative": negative, "per_day": cfg.Lab.VisitorsPerDay, "free_per_day": cfg.Lab.FreePerDay, "readings": cfg.Lab.Readings,
	})
}

type Form struct {
	Subject string `json:"subject"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Subject, rule.Required, rule.Max(20)))
}

// Store counts a finished practice and answers with what is left today, which is the same in every subject.
func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[Form](); err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Lab.OpenToVisitors() {
		return web.Abort(http.StatusNotFound)
	}
	rest := max(0, cfg.Lab.VisitorsPerDay-actions.CountVisitorLabTry(r))
	left := map[string]int{}
	for _, s := range cfg.Lab.Subjects {
		if s.On {
			left[s.Key] = rest
		}
	}

	return web.JSON(map[string]any{"left": left})
}

// subjects lists the subjects that at least one group of a stage sees.
func subjects(r *web.Request, cfg settings.Lab, stage string) ([]settings.LabSubject, error) {
	tracks, err := model.Query[models.Track]().With("level").Get(r)
	if err != nil {
		return nil, err
	}
	out := []settings.LabSubject{}
	for _, s := range cfg.Subjects {
		if s.On && slices.ContainsFunc(tracks, func(t models.Track) bool {
			return t.Level != nil && slices.Contains(s.Tracks, t.Slug) && actions.LabStage(t.Level.Slug, t.Slug) == stage
		}) {
			out = append(out, s)
		}
	}

	return out, nil
}

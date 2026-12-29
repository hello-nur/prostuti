// Package lab is the 3D science lab: students mix, measure and look at things, as far as their group and plan go.
package lab

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Subject is a tab of the lab.
type Subject struct {
	Key  string    `json:"key"`
	Name [2]string `json:"name"`
	// Left is nil without a limit.
	Left        *int               `json:"left"`
	Experiments []actions.LabScene `json:"experiments"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	plus := actions.LabHasPlus(r, user)
	if len(cfg.Lab.For(user.TrackSlug())) > 0 && !settings.Allowed(cfg.Lab.Who, plus) {
		return inertia.Render("Lab", inertia.Props{"locked": true, "subjects": []Subject{}})
	}
	track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r)
	if err != nil {
		return web.Fail(err)
	}
	left, err := actions.LabLeft(r, cfg.Lab, user)
	if err != nil {
		return web.Fail(err)
	}
	stage := actions.LabStage(user.LevelSlug(), user.TrackSlug())
	subjects, err := Subjects(r, cfg.Lab.For(user.TrackSlug()), stage)
	if err != nil {
		return web.Fail(err)
	}
	for i := range subjects {
		subjects[i].Left = left[subjects[i].Key]
	}

	return inertia.Render("Lab", inertia.Props{
		"locked": false, "subjects": subjects, "stage": stage, "negative": track.NegativeMark, "readings": cfg.Lab.Readings,
		"more": !plus && actions.LabOffersMore(cfg),
	})
}

// Subjects gives each subject the experiments that a stage sees.
func Subjects(r *web.Request, open []settings.LabSubject, stage string) ([]Subject, error) {
	scenes, err := actions.LabScenes(r)
	if err != nil {
		return nil, err
	}
	out := make([]Subject, len(open))
	for i, s := range open {
		out[i] = Subject{Key: s.Key, Name: settings.LabNames[s.Key], Experiments: []actions.LabScene{}}
		for _, e := range scenes {
			if e.Subject == s.Key && slices.Contains(e.Stages, stage) {
				out[i].Experiments = append(out[i].Experiments, e)
			}
		}
	}

	return out, nil
}

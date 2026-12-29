package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"go.laravel.com/web"

	"app/actions"
	"app/settings"
)

type labQuery struct {
	Version string `json:"version"`
}

// Lab gives the app the 3D lab's settings, and its experiments when they are not the version the app has. It needs no
// sign-in, because the app also works without an account. While the lab is off it says nothing more.
func Lab(r *web.Request) *web.Response {
	query, err := r.Query[labQuery]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if cfg.Lab.Who == settings.ForNobody {
		return web.JSON(map[string]any{"who": cfg.Lab.Who})
	}

	type subject struct {
		settings.LabSubject `json:",inline"`
		Name                [2]string `json:"name"`
	}
	subjects := []subject{}
	for _, s := range cfg.Lab.Subjects {
		if s.On {
			subjects = append(subjects, subject{s, settings.LabNames[s.Key]})
		}
	}
	scenes, err := actions.LabScenes(r)
	if err != nil {
		return web.Fail(err)
	}
	body, err := json.Marshal(scenes)
	if err != nil {
		return web.Fail(err)
	}
	sum := sha256.Sum256(body)
	version := hex.EncodeToString(sum[:8])
	out := map[string]any{
		"who": cfg.Lab.Who, "free_per_day": cfg.Lab.FreePerDay, "plus_per_day": cfg.Lab.PlusPerDay,
		"visitors": cfg.Lab.OpenToVisitors(), "visitors_per_day": cfg.Lab.VisitorsPerDay, "readings": cfg.Lab.Readings,
		"subjects": subjects, "version": version, "more": actions.LabOffersMore(cfg),
	}
	if version != query.Version {
		out["experiments"] = scenes
	}

	return web.JSON(out)
}

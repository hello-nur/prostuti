// Package topicvideos lets content managers link each topic's short video explainer on the Syllabus screen: a
// YouTube link or an uploaded file, shown to students under the topic's concept card.
package topicvideos

import (
	"strings"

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
	"app/settings"
)

type Form struct {
	VideoURL string      `json:"video_url"`
	File     *web.Upload `json:"file"`
	maxKB    int
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VideoURL, rule.Max(300)),
		rule.Field(&f.File, rule.Mimes("video/mp4", "video/webm"), rule.Max(f.maxKB)),
	)
}

// Store links the topic's video: an uploaded file replaces any link, and a link replaces any file.
func Store(r *web.Request) *web.Response {
	topic, err := model.Query[models.Topic]().FromRoute(r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// An explainer is far larger than the usual upload limit, so this route allows up to the admin's size.
	limits := r.Limits()
	limits.Uploads = max(limits.Uploads, int64(cfg.Board.VideoMB+1)<<20)
	r.SetLimits(limits)

	form := &Form{maxKB: cfg.Board.VideoMB * 1024}
	if err := r.ValidateInto(form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"updated_at": date.Now(r)}
	link := strings.TrimSpace(form.VideoURL)
	switch {
	case form.File != nil:
		path, err := form.File.Store(r, storage.Use("public"), "videos")
		if err != nil {
			return web.Fail(err)
		}
		values["video_path"], values["video_url"] = path, nil
	case link != "":
		if _, ok := catalog.YouTubeID(link); !ok {
			return web.Invalid("video_url", "Paste a YouTube link, such as https://youtu.be/… or https://www.youtube.com/watch?v=…")
		}
		values["video_url"], values["video_path"] = link, nil
	default:
		return web.Invalid("video_url", "Paste a YouTube link or choose a video file.")
	}

	old := topic.VideoPath
	if err := model.Update(r, &topic, values); err != nil {
		return web.Fail(err)
	}
	if old != nil {
		_ = storage.Use("public").Delete(r, *old)
	}
	if err := touchCard(r, topic.ID); err != nil {
		return web.Fail(err)
	}
	kind := "youtube"
	if form.File != nil {
		kind = "file"
	}
	if err := actions.Audit(r, "syllabus.video_saved", "topic", topic.ID, map[string]any{"topic": topic.Name, "kind": kind}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Video saved.")

	return web.Back()
}

// Destroy takes the topic's video off, deleting an uploaded file.
func Destroy(r *web.Request) *web.Response {
	topic, err := model.Query[models.Topic]().FromRoute(r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	if topic.VideoURL == nil && topic.VideoPath == nil {
		return web.Back()
	}
	old := topic.VideoPath
	if err := model.Update(r, &topic, db.Values{"video_url": nil, "video_path": nil, "updated_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	if old != nil {
		_ = storage.Use("public").Delete(r, *old)
	}
	if err := touchCard(r, topic.ID); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.video_removed", "topic", topic.ID, map[string]any{"topic": topic.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Video removed.")

	return web.Back()
}

// touchCard marks the topic's card changed, so the app downloads the subject's offline pack again with the video.
func touchCard(r *web.Request, topicID int64) error {
	_, err := db.Table("concept_cards").WhereEq("topic_id", topicID).Update(r, db.Values{"updated_at": date.Now(r)})

	return err
}

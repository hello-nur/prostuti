// Package questionmedia takes the pictures of picture questions' options and the sound clips of listening questions,
// before the question is saved: pictures are shrunk, and both are served from the media CDN when one is set.
package questionmedia

import (
	"errors"
	"io"
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
)

// MaxAudioKB is the largest sound clip accepted; a minute of speech at 64 kbps is about 480 KB.
const MaxAudioKB = 3072

var audioTypes = map[string]string{"audio/mpeg": "mp3", "audio/mp4": "m4a", "audio/x-m4a": "m4a", "audio/aac": "aac", "audio/ogg": "ogg"}

type Upload struct {
	Kind string      `json:"kind"`
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	limit := 5120
	if f.Kind == "audio" {
		limit = MaxAudioKB
	}

	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("picture", "audio")),
		rule.Field(&f.File, rule.Required, rule.Max(limit)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}

	var path string
	if form.Kind == "picture" {
		small, err := actions.CompressPicture(data)
		if errors.Is(err, actions.ErrNotPicture) {
			return web.Invalid("file", "Send a JPEG, PNG or GIF picture.")
		}
		if err != nil {
			return web.Fail(err)
		}
		path, err = actions.StoreMedia(r, "questions/options", "jpg", small)
		if err != nil {
			return web.Fail(err)
		}
	} else {
		ext, ok := audioTypes[form.File.ContentType()]
		if !ok && !slices.Contains([]string{"mp3", "m4a", "aac", "ogg"}, form.File.Extension()) {
			return web.Invalid("file", "Send an MP3, M4A or OGG sound clip of up to 3 MB.")
		}
		if !ok {
			ext = form.File.Extension()
		}
		path, err = actions.StoreMedia(r, "questions/audio", ext, data)
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"path": path, "url": catalog.ImageURL(r, &path)}).WithStatus(201)
}

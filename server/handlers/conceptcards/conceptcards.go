// Package conceptcards lets content managers write each topic's concept card on the Syllabus screen.
package conceptcards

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
	"app/models"
)

type Card struct {
	BodyEn      string      `json:"body_en"`
	BodyBn      string      `json:"body_bn"`
	Formula     string      `json:"formula"`
	Image       *web.Upload `json:"image"`
	RemoveImage bool        `json:"remove_image"`
}

func (f *Card) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BodyEn, rule.Required, rule.Max(4000)),
		rule.Field(&f.BodyBn, rule.Required, rule.Max(4000)),
		rule.Field(&f.Formula, rule.Max(500)),
		rule.Field(&f.Image, rule.Image, rule.Max(2048)),
	)
}

// Store writes the topic's card, adding it or replacing the one it has.
func Store(r *web.Request) *web.Response {
	topic, err := model.Query[models.Topic]().With("card").FromRoute(r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Card]()
	if err != nil {
		return web.Fail(err)
	}
	disk := storage.Use("public")

	values := db.Values{
		"topic_id": topic.ID, "body_en": strings.TrimSpace(form.BodyEn), "body_bn": strings.TrimSpace(form.BodyBn),
		"formula": nil, "updated_by": models.CurrentUser(r).ID, "updated_at": date.Now(r),
	}
	if f := strings.TrimSpace(form.Formula); f != "" {
		values["formula"] = f
	}
	var old *string
	if topic.Card != nil {
		old = topic.Card.ImagePath
	}
	switch {
	case form.Image != nil:
		path, err := form.Image.Store(r, disk, "cards")
		if err != nil {
			return web.Fail(err)
		}
		values["image_path"] = path
	case form.RemoveImage:
		values["image_path"] = nil
	default:
		old = nil
	}

	if topic.Card == nil {
		values["created_at"] = date.Now(r)
		err = db.Table("concept_cards").Insert(r, values)
	} else {
		err = model.Update(r, topic.Card, values)
	}
	if err != nil {
		return web.Fail(err)
	}
	if old != nil {
		_ = disk.Delete(r, *old)
	}
	if err := actions.Audit(r, "syllabus.card_saved", "topic", topic.ID, map[string]any{"topic": topic.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Concept card saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	topic, err := model.Query[models.Topic]().With("card").FromRoute(r, "topic")
	if err != nil {
		return web.Fail(err)
	}
	if topic.Card == nil {
		return web.Back()
	}
	if err := model.Delete(r, topic.Card); err != nil {
		return web.Fail(err)
	}
	if topic.Card.ImagePath != nil {
		_ = storage.Use("public").Delete(r, *topic.Card.ImagePath)
	}
	if err := actions.Audit(r, "syllabus.card_removed", "topic", topic.ID, map[string]any{"topic": topic.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Concept card removed.")

	return web.Back()
}

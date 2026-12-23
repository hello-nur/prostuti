// Package profileaikeys saves the student's own Groq or Gemini key for the AI tutor and, when they say so, their AI sets. Keys are stored encrypted and
// never sent back to the browser: the profile only shows whether each one is set.
package profileaikeys

import (
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

const (
	Groq   = "groq"
	Gemini = "gemini"
)

// Status says which keys the student has saved, with each key's last four characters so they can tell them apart.
func Status(r *web.Request, userID int64) (map[string]any, error) {
	key, err := actions.StudentAIKey(r, userID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"groq": hint(key.Groq()), "gemini": hint(key.Gemini()), "for_sets": key.ForSets}, nil
}

func hint(key string) *string {
	if key == "" {
		return nil
	}
	end := "…" + key[max(0, len(key)-4):]

	return &end
}

type Keys struct {
	GroqKey   *string `json:"groq_key"`
	GeminiKey *string `json:"gemini_key"`
	// ForSets lets the key write the student's AI practice sets and tests too; left out, it stays as it was.
	ForSets *bool `json:"for_sets"`
}

func (f *Keys) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GroqKey, rule.Max(200), rule.Regex(`^\S*$`)),
		rule.Field(&f.GeminiKey, rule.Max(200), rule.Regex(`^\S*$`)),
	)
}

// Update saves the keys the student typed; a blank field keeps the key already saved.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Keys]()
	if err != nil {
		return web.Fail(err)
	}
	groq, gemini := clean(form.GroqKey), clean(form.GeminiKey)
	// The two keys look different, and a key pasted in the wrong box would only fail later with a confusing error.
	if strings.HasPrefix(groq, "AIza") {
		return web.Invalid("groq_key", "This looks like a Google Gemini key. Paste it in the Gemini box.")
	}
	if strings.HasPrefix(gemini, "gsk_") {
		return web.Invalid("gemini_key", "This looks like a Groq key. Paste it in the Groq box.")
	}

	user := models.CurrentUser(r)
	key, err := actions.StudentAIKey(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	onlyUse := groq == "" && gemini == ""
	if onlyUse && (key.ID == 0 || form.ForSets == nil) {
		return web.Invalid("groq_key", "Paste a Groq or Gemini key first.")
	}
	if form.ForSets != nil {
		key.ForSets = *form.ForSets
	}
	if groq != "" {
		v := crypt.NewEncrypted(groq)
		key.GroqKey = &v
	}
	if gemini != "" {
		v := crypt.NewEncrypted(gemini)
		key.GeminiKey = &v
	}
	if err := save(r, &key); err != nil {
		return web.Fail(err)
	}

	message := "AI key saved. Your tutor now uses it, with no daily limit."
	if onlyUse {
		message = "Saved."
	} else if key.ForSets {
		message = "AI key saved. Your tutor, AI practice and AI tests now use it, with no daily limit."
	}
	lang.Flash(r, "toast", message)
	return web.Back()
}

// Destroy removes one saved key: groq or gemini.
func Destroy(r *web.Request) *web.Response {
	provider := r.PathValue("provider")
	if provider != Groq && provider != Gemini {
		return web.Abort(404)
	}

	key, err := actions.StudentAIKey(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if provider == Groq {
		key.GroqKey = nil
	} else {
		key.GeminiKey = nil
	}
	if err := save(r, &key); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "AI key removed.")
	return web.Back()
}

// save keeps the row while it holds a key, and deletes it once both are gone.
func save(r *web.Request, key *models.AIKey) error {
	switch {
	case key.GroqKey == nil && key.GeminiKey == nil:
		if key.ID == 0 {
			return nil
		}
		return model.Delete(r, key)
	case key.ID == 0:
		return model.Create(r, key)
	default:
		return model.Save(r, key)
	}
}

func clean(s *string) string {
	if s == nil {
		return ""
	}

	return strings.TrimSpace(*s)
}

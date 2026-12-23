// Package profileaikeys saves the student's own Groq key, which every AI feature on their account runs on. The key is
// stored encrypted and never sent back to the browser: the profile only shows whether it is set.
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

// Status says which keys the student has saved, with each key's last four characters so they can tell them apart. A
// Gemini key from before keys were Groq only is no longer used, but the student can still see and remove it.
func Status(r *web.Request, userID int64) (map[string]any, error) {
	key, err := actions.StudentAIKey(r, userID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"groq": hint(key.Groq()), "gemini": hint(key.Gemini())}, nil
}

func hint(key string) *string {
	if key == "" {
		return nil
	}
	end := "…" + key[max(0, len(key)-4):]

	return &end
}

type Keys struct {
	GroqKey string `json:"groq_key"`
}

func (f *Keys) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.GroqKey, rule.Max(200), rule.Regex(`^\S*$`)))
}

// Update saves the key the student typed.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Keys]()
	if err != nil {
		return web.Fail(err)
	}
	groq := strings.TrimSpace(form.GroqKey)
	if groq == "" {
		return web.Invalid("groq_key", "Paste your Groq key first.")
	}
	// A key from another website would only fail later with a confusing error.
	if !strings.HasPrefix(groq, "gsk_") {
		return web.Invalid("groq_key", "This is not a Groq key. A Groq key starts with gsk_.")
	}

	key, err := actions.StudentAIKey(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	v := crypt.NewEncrypted(groq)
	key.GroqKey = &v
	if err := save(r, &key); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "AI key saved. AI now works on your account, with no daily limit from Prostuti.")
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

// Package profileaikeys saves the student's own keys for the AI services, which every AI feature on their account runs on.
// A key is stored encrypted and never sent back to the browser: the profile only shows whether it is set.
package profileaikeys

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// Status says which keys the student has saved, with each key's last four characters so they can tell them apart. A key
// for a service that was turned off is not used, but the student can still see and remove it.
func Status(r *web.Request, userID int64) (map[string]any, error) {
	keys, err := actions.StudentAIKey(r, userID)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	status := map[string]any{}
	for _, s := range cfg.AllAI() {
		status[s.Key] = hint(keys.Get(s.Key))
	}

	return status, nil
}

// Names are the services' names by key, for a saved key whose service is off and so not in the list of services.
func Names(r *web.Request) (map[string]string, error) {
	cfg, err := settings.Get(r)
	names := map[string]string{}
	for _, s := range cfg.AllAI() {
		names[s.Key] = s.Title
	}

	return names, err
}

func hint(key string) *string {
	if key == "" {
		return nil
	}
	end := "…" + key[max(0, len(key)-4):]

	return &end
}

type Keys struct {
	GroqKey   string `json:"groq_key"`
	GeminiKey string `json:"gemini_key"`
	ClaudeKey string `json:"claude_key"`
	// Service and Key save the key of one service by its name, also of one an admin added.
	Service string `json:"service"`
	Key     string `json:"key"`
}

func (f *Keys) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GroqKey, rule.Max(200), rule.Regex(`^\S*$`)),
		rule.Field(&f.GeminiKey, rule.Max(200), rule.Regex(`^\S*$`)),
		rule.Field(&f.ClaudeKey, rule.Max(200), rule.Regex(`^\S*$`)),
		rule.Field(&f.Key, rule.Max(500), rule.Regex(`^\s*\S*\s*$`)),
	)
}

// Update saves the keys the student typed; an empty one keeps what is saved.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Keys]()
	if err != nil {
		return web.Fail(err)
	}
	open, err := actions.KeyServices(r)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := actions.StudentAIKey(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	typed := map[string]string{settings.Groq: form.GroqKey, settings.Gemini: form.GeminiKey, settings.Claude: form.ClaudeKey}
	if form.Service != "" {
		typed = map[string]string{form.Service: form.Key}
	}
	saved := false
	for _, name := range slices.Sorted(maps.Keys(typed)) {
		key := strings.TrimSpace(typed[name])
		if key == "" {
			continue
		}
		if !slices.ContainsFunc(open, func(s actions.KeyService) bool { return s.Key == name }) {
			return web.Invalid(name+"_key", "This AI service is not in use right now.")
		}
		if problem := actions.AIKeyProblem(name, key); problem != "" {
			return web.Invalid(name+"_key", problem)
		}
		saved = true
		v := crypt.NewEncrypted(key)
		if box := keys.Box(name); box != nil {
			*box = &v
			err = save(r, &keys)
		} else {
			err = saveAdded(r, keys.UserID, name, v)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	if !saved {
		return web.Invalid(cmp.Or(form.Service, settings.Groq)+"_key", "Paste your key first.")
	}

	lang.Flash(r, "toast", "AI key saved. AI now works on your account, with no daily limit from Prostuti.")
	return web.Back()
}

// Destroy removes the saved key of one service.
func Destroy(r *web.Request) *web.Response {
	keys, err := actions.StudentAIKey(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	service := r.PathValue("provider")
	if box := keys.Box(service); box != nil {
		*box = nil
		err = save(r, &keys)
	} else if keys.Get(service) == "" {
		return web.Abort(404)
	} else {
		_, err = model.Query[models.AddedAIKey]().WhereEq("user_id", keys.UserID).WhereEq("service", service).Delete(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "AI key removed.")
	return web.Back()
}

// saveAdded saves the key of a service an admin added, in place of an older one.
func saveAdded(r *web.Request, userID int64, service string, key crypt.Encrypted[string]) error {
	row, err := model.Query[models.AddedAIKey]().WhereEq("user_id", userID).WhereEq("service", service).First(r)
	if db.IsNotFound(err) {
		return model.Create(r, &models.AddedAIKey{UserID: userID, Service: service, Key: key})
	}
	if err != nil {
		return err
	}
	row.Key = key

	return model.Save(r, &row)
}

// save keeps the row while it holds a key, and deletes it once all are gone.
func save(r *web.Request, keys *models.AIKey) error {
	switch {
	case keys.GroqKey == nil && keys.GeminiKey == nil && keys.ClaudeKey == nil:
		if keys.ID == 0 {
			return nil
		}
		return model.Delete(r, keys)
	case keys.ID == 0:
		return model.Create(r, keys)
	default:
		return model.Save(r, keys)
	}
}

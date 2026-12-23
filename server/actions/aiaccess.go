package actions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

var (
	ErrStudyAIOff = errors.New("AI practice and the tutor are turned off right now")
	ErrAILimit    = errors.New("you have used today's AI limit: try again tomorrow, or practise the question bank")
	// ErrNoAIKey is for a student who has to add their own key first. Code that only asks whether AI is off for the
	// student finds it by ErrStudyAIOff.
	ErrNoAIKey error = noAIKey{}
)

type noAIKey struct{}

func (noAIKey) Error() string {
	return "Add your own free Groq key on your profile first, then AI works on your account."
}

func (noAIKey) Is(target error) bool { return target == ErrStudyAIOff }

// AIAccess is how a student may use AI right now: on their own key with no daily limit, or, when an admin shares the
// site's key, on that with the limits from Settings (a limit of 0 means none).
type AIAccess struct {
	Client *ai.Client
	OwnKey bool
	Limit  int
}

// limited keeps a daily limit for the site's key only.
func (a AIAccess) limited(limit int) int {
	if a.OwnKey {
		return 0
	}

	return limit
}

// StudentAI returns the AI a student's own requests run on. Their key serves only their account. Without one there is no
// AI, unless an admin shares the site's key with students and it is set and within its monthly budget.
func StudentAI(ctx context.Context, userID int64) (AIAccess, settings.Settings, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return AIAccess{}, cfg, err
	}
	if !cfg.StudentAI {
		return AIAccess{}, cfg, ErrStudyAIOff
	}
	site, err := services.AI(ctx)
	if err != nil {
		return AIAccess{}, cfg, err
	}
	key, err := StudentAIKey(ctx, userID)
	if err != nil {
		return AIAccess{}, cfg, err
	}
	if key.Groq() != "" {
		own := *site
		// Students add Groq keys only; a Gemini key saved before that rule is not used.
		own.GroqKey, own.GeminiKey, own.OwnKey = key.Groq(), "", true

		return AIAccess{Client: &own, OwnKey: true}, cfg, nil
	}
	if !cfg.ShareSiteAI {
		return AIAccess{}, cfg, ErrNoAIKey
	}
	if on, err := siteReady(ctx, site); err != nil || !on {
		if err == nil {
			err = ErrNoAIKey
		}
		return AIAccess{}, cfg, err
	}

	return AIAccess{Client: site}, cfg, nil
}

// What a student's pages show about AI: it is off for everyone, they need a key first, or it works.
const (
	AIOff      = "off"
	AINeedsKey = "needs_key"
	AIWorks    = "on"
)

// AIState is what AI is for a student right now.
func AIState(ctx context.Context, userID int64) (string, error) {
	_, _, err := StudentAI(ctx, userID)
	switch {
	case err == nil:
		return AIWorks, nil
	case errors.Is(err, ErrNoAIKey):
		return AINeedsKey, nil
	case errors.Is(err, ErrStudyAIOff):
		return AIOff, nil
	}

	return "", err
}

// StudyAIOn reports whether the site has AI features for students. A student may still need a key of their own.
func StudyAIOn(ctx context.Context) bool {
	cfg, err := settings.Get(ctx)

	return err == nil && cfg.StudentAI
}

// SiteAIOn reports whether the site's own key works for staff: set, and within its monthly budget.
func SiteAIOn(ctx context.Context) bool {
	site, err := services.AI(ctx)
	if err != nil {
		return false
	}
	on, err := siteReady(ctx, site)

	return err == nil && on
}

func siteReady(ctx context.Context, site *ai.Client) (bool, error) {
	if !site.Configured() {
		return false, nil
	}
	over, err := site.OverBudget(ctx)

	return !over, err
}

// StudentAIKey returns the student's saved keys, empty when they have none.
func StudentAIKey(ctx context.Context, userID int64) (models.AIKey, error) {
	key, err := model.Query[models.AIKey]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return models.AIKey{UserID: userID}, nil
	}

	return key, err
}

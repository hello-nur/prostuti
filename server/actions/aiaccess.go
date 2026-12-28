package actions

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

var (
	ErrStudyAIOff = errors.New("AI practice and the tutor are turned off right now")
	ErrAILimit    = ai.ErrDailyLimit
	// ErrNoAIKey is for a student who has to add their own key first. Code that only asks whether AI is off for the
	// student finds it by ErrStudyAIOff.
	ErrNoAIKey error = noAIKey{}
	// ErrNoAIAge is for a student who may use AI once the site knows they are 18.
	ErrNoAIAge error = noAIAge{}
	// ErrNoPhotoAI and ErrNoPhotoAnswers are for someone whose AI does not take pictures.
	ErrNoPhotoAI      error = noPhotos("Photo questions are not part of free AI. Type your question to the tutor instead.")
	ErrNoPhotoAnswers error = noPhotos("Photos are not part of free AI. Type your answers instead.")
)

type noAIKey struct{}

func (noAIKey) Error() string {
	return "Add your own AI key on your profile first, then AI works on your account."
}

func (noAIKey) Is(target error) bool { return target == ErrStudyAIOff }

type noAIAge struct{}

func (noAIAge) Error() string {
	return "Add your birth date first. The AI here is for people who are 18 or older."
}

func (noAIAge) Is(target error) bool { return target == ErrStudyAIOff }

type noPhotos string

func (e noPhotos) Error() string { return string(e) }

func (noPhotos) Is(target error) bool { return target == ErrStudyAIOff }

// AIAccess is how a student may use AI right now: on their own keys with no daily limit, or, when an admin lets them use
// the site's, on those with the limits from the admin panel.
type AIAccess struct {
	Client *ai.Client
	OwnKey bool
	// PerDay is how many requests of all kinds the person may send in 24 hours; 0 means no limit. OwnLimit says an admin
	// set it for them alone, and then no other daily limit counts.
	PerDay   int
	OwnLimit bool
}

// Allowance is a daily limit, 0 for none, and how much of it is used.
type Allowance struct {
	Limit int
	Used  int
}

// allowance returns what a person has left of one feature: its own limit or the one for all AI, whichever ends first.
// The error is ErrAILimit when nothing is left.
func (a AIAccess) allowance(ctx context.Context, userID int64, limit int, used func(context.Context, int64) (int, error)) (Allowance, error) {
	if a.OwnKey {
		return Allowance{}, nil
	}
	if a.OwnLimit {
		limit = 0
	}
	n, err := used(ctx, userID)
	if err != nil {
		return Allowance{}, err
	}
	left := Allowance{Limit: limit, Used: n}
	if a.PerDay > 0 {
		all, err := AIUsed(ctx, userID)
		if err != nil {
			return Allowance{}, err
		}
		if limit == 0 || a.PerDay-all < limit-n {
			left = Allowance{Limit: a.PerDay, Used: all}
		}
	}
	if left.Limit > 0 && left.Used >= left.Limit {
		return left, ErrAILimit
	}

	return left, nil
}

// AIUsed counts everything a person asked AI for in the last 24 hours, failed requests aside.
func AIUsed(ctx context.Context, userID int64) (int, error) {
	total := 0
	for _, count := range []func(context.Context, int64) (int, error){
		TutorAskedToday, AIPracticeUsed, SnapsUsed, CQMarkingUsed, IELTSUsed, SpeakingUsed, boardAIUsed,
	} {
		n, err := count(ctx, userID)
		if err != nil {
			return 0, err
		}
		total += n
	}

	return total, nil
}

// StudentAI returns the AI a person's own requests run on. Their keys serve only their account, for the services where an
// admin allows that. Someone without a key gets the site's keys that an admin lets them use, while the budget lasts.
func StudentAI(ctx context.Context, userID int64) (AIAccess, settings.Settings, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return AIAccess{}, cfg, err
	}
	if !cfg.StudentAI {
		return AIAccess{}, cfg, ErrStudyAIOff
	}
	keys, err := StudentAIKey(ctx, userID)
	if err != nil {
		return AIAccess{}, cfg, err
	}
	user, err := model.Query[models.User]().With("student").Find(ctx, userID)
	if err != nil && !db.IsNotFound(err) {
		return AIAccess{}, cfg, err
	}
	staff, adult := user.IsStaff(), OldEnough(ctx, &user)

	access := AIAccess{}
	access.PerDay, access.OwnLimit = cfg.AILimits.For(userID, staff)
	if !staff && !access.OwnLimit && cfg.AILimits.Plus > 0 {
		if user.IsPremium(date.Now(ctx)) {
			access.PerDay = cfg.AILimits.ForPlus()
		}
	}

	own := map[string]bool{}
	// Without a service to add a key for, there is nothing a person can do: AI is off for them.
	none := ErrStudyAIOff
	for _, s := range cfg.AllAI() {
		if s.On && s.OwnKeys {
			none = ErrNoAIKey
			if keys.Get(s.Key) != "" {
				own[s.Key] = true
			}
		}
	}
	if asksBirthDate(cfg, &user) {
		none = ErrNoAIAge
	}
	client, err := services.AIFor(ctx, func(name string, s settings.AIService) bool {
		// Beside keys of their own, a person keeps the site's Claude or added service when an admin gave it to them.
		return s.Lets(userID, staff, adult) && (len(own) == 0 || !settings.SiteWork(name))
	})
	if err != nil {
		return AIAccess{}, cfg, err
	}
	client.TextOnly = cfg.AITextOnly && !staff
	if access.OwnLimit {
		client.PerDay = nil
	}
	access.Client, access.OwnKey = client, len(own) > 0
	if access.OwnKey {
		if access.PerDay > 0 {
			used, err := AIUsed(ctx, userID)
			if err != nil {
				return AIAccess{}, cfg, err
			}
			if used >= access.PerDay {
				// The rest of the day runs on the person's own keys alone.
				for _, s := range cfg.AllAI() {
					client.SetKey(s.Key, "")
				}
			}
		}
		client.Own = own
		for name := range own {
			client.SetKey(name, keys.Get(name))
		}

		return access, cfg, nil
	}
	if on, err := client.Open(ctx); err != nil || !on {
		return AIAccess{}, cfg, cmp.Or(err, none)
	}

	return access, cfg, nil
}

// StaffAI is the AI a staff member's work with questions runs on: the site's Groq and Gemini keys, and Claude or an
// added service when an admin gave it to them or chose it for that work. Without a person it is the site's own work.
func StaffAI(ctx context.Context, userID *int64) (*ai.Client, error) {
	if userID == nil {
		return services.AI(ctx)
	}
	staff, err := isStaff(ctx, *userID)
	if err != nil {
		return nil, err
	}
	client, err := services.AIForSite(ctx, ai.SiteParts, func(name string, s settings.AIService) bool { return s.Lets(*userID, staff, false) })
	if err != nil {
		return nil, err
	}
	// The daily limits of Groq and Gemini are for what people ask AI for themselves.
	delete(client.PerDay, settings.Groq)
	delete(client.PerDay, settings.Gemini)

	return client, nil
}

func isStaff(ctx context.Context, userID int64) (bool, error) {
	user, err := model.Find[models.User](ctx, userID)
	if db.IsNotFound(err) {
		return false, nil
	}

	return err == nil && user.IsStaff(), err
}

// What a student's pages show about AI: it is off for everyone, they need a key first, or it works.
const (
	AIOff = "off"
	// AINeedsKey is also for one who has to give their birth date first.
	AINeedsKey = "needs_key"
	AIWorks    = "on"
)

// AIState is what AI is for a student right now.
func AIState(ctx context.Context, userID int64) (string, error) {
	_, _, err := StudentAI(ctx, userID)
	switch {
	case err == nil:
		return AIWorks, nil
	case errors.Is(err, ErrNoAIKey), errors.Is(err, ErrNoAIAge):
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
	on, err := site.Open(ctx)

	return err == nil && on
}

// StudentAIKey returns the student's saved keys, empty when they have none.
func StudentAIKey(ctx context.Context, userID int64) (models.AIKey, error) {
	key, err := model.Query[models.AIKey]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		key, err = models.AIKey{UserID: userID}, nil
	}
	if err != nil {
		return key, err
	}
	added, err := model.Query[models.AddedAIKey]().WhereEq("user_id", userID).Get(ctx)
	key.Added = map[string]string{}
	for _, a := range added {
		key.Added[a.Service] = a.Key.Value
	}

	return key, err
}

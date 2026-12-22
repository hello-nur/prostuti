package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// TutorAccess is how a student may use the tutor right now: on their own key with no daily limit, or on the site's key
// with the limit from Settings (0 means none).
type TutorAccess struct {
	Client *ai.Client
	OwnKey bool
	Limit  int
}

// Tutor returns how the student may use the tutor, or ErrStudyAIOff when they cannot. A student's own key works even
// when the site has no key or has spent its monthly budget, but not when an admin has switched student AI off.
func Tutor(ctx context.Context, user *models.User) (TutorAccess, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return TutorAccess{}, err
	}
	if !cfg.StudentAI {
		return TutorAccess{}, ErrStudyAIOff
	}

	site, err := services.AI(ctx)
	if err != nil {
		return TutorAccess{}, err
	}
	key, err := StudentAIKey(ctx, user.ID)
	if err != nil {
		return TutorAccess{}, err
	}
	if key.Groq() != "" || key.Gemini() != "" {
		own := *site
		own.GroqKey, own.GeminiKey, own.OwnKey = key.Groq(), key.Gemini(), true

		return TutorAccess{Client: &own, OwnKey: true}, nil
	}

	if _, err := studyAI(ctx); err != nil {
		return TutorAccess{}, err
	}

	return TutorAccess{Client: site, Limit: cfg.TutorPerDay}, nil
}

// StudentAIKey returns the student's saved keys, empty when they have none.
func StudentAIKey(ctx context.Context, userID int64) (models.AIKey, error) {
	key, err := model.Query[models.AIKey]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return models.AIKey{UserID: userID}, nil
	}

	return key, err
}

// TutorAskedToday counts the questions the student asked the tutor in the last 24 hours, in every chat.
func TutorAskedToday(ctx context.Context, userID int64) (int, error) {
	return model.Query[models.TutorMessage]().
		WhereEq("user_id", userID).
		WhereEq("role", "user").
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).
		Count(ctx)
}

// AskTutor saves the student's message in the chat and the tutor's reply. A failed reply leaves no trace, so the
// student can ask again.
func AskTutor(ctx context.Context, user *models.User, chat *models.TutorChat, message string) (*models.TutorMessage, error) {
	access, err := Tutor(ctx, user)
	if err != nil {
		return nil, err
	}
	if access.Limit > 0 {
		asked, err := TutorAskedToday(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		if asked >= access.Limit {
			return nil, ErrAILimit
		}
	}

	question := models.TutorMessage{UserID: user.ID, ChatID: &chat.ID, Role: "user", Content: strings.TrimSpace(message)}
	if err := model.Create(ctx, &question); err != nil {
		return nil, err
	}

	reply, err := tutorReply(ctx, access.Client, user, chat)
	if err != nil {
		_ = model.Delete(ctx, &question)
		return nil, err
	}

	answer := models.TutorMessage{UserID: user.ID, ChatID: &chat.ID, Role: "assistant", Content: reply}
	if err := model.Create(ctx, &answer); err != nil {
		return nil, err
	}

	// A chat named after nothing in particular takes its name from the first question, as the app does.
	if chat.Title == models.NewTutorChatTitle {
		chat.Title = shortTitle(question.Content)
	}
	chat.UpdatedAt = date.Now(ctx)
	if err := model.Save(ctx, chat); err != nil {
		return nil, err
	}

	return &answer, nil
}

func tutorReply(ctx context.Context, client *ai.Client, user *models.User, chat *models.TutorChat) (string, error) {
	recent, err := model.Query[models.TutorMessage]().WhereEq("chat_id", chat.ID).OrderByDesc("id").Limit(12).Get(ctx)
	if err != nil {
		return "", err
	}
	history := make([]ai.Turn, 0, len(recent))
	for i := len(recent) - 1; i >= 0; i-- {
		history = append(history, ai.Turn{Role: recent[i].Role, Content: recent[i].Content})
	}

	return client.Tutor(ctx, studentLevel(ctx, user), tutorAbout(ctx, chat), history, &user.ID)
}

// studentLevel names what the student studies for the AI, such as "SSC Science".
func studentLevel(ctx context.Context, user *models.User) string {
	if user.HasProfile() {
		if track, err := model.Query[models.Track]().With("level").WhereEq("slug", user.TrackSlug()).First(ctx); err == nil {
			return track.Level.NameEn + " " + track.NameEn
		}
	}

	return "secondary school"
}

// tutorAbout is what the chat is about in words, such as "Physics — Vectors".
func tutorAbout(ctx context.Context, chat *models.TutorChat) string {
	var parts []string
	if chat.Subject != nil {
		name := *chat.Subject
		if subject, err := model.Query[models.Subject]().WhereEq("slug", name).First(ctx); err == nil {
			name = subject.NameEn
		}
		parts = append(parts, name)
	}
	if chat.Topic != nil && *chat.Topic != "" {
		parts = append(parts, *chat.Topic)
	}

	return strings.Join(parts, " — ")
}

func shortTitle(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > 60 {
		return strings.TrimSpace(string(runes[:57])) + "…"
	}

	return text
}

// LatestTutorChat returns the student's most recently used chat. With create, a student with no chat gets a new one;
// without it, nil means they have none.
func LatestTutorChat(ctx context.Context, userID int64, create bool) (*models.TutorChat, error) {
	chat, err := model.Query[models.TutorChat]().WhereEq("user_id", userID).OrderByDesc("updated_at").OrderByDesc("id").First(ctx)
	if err == nil {
		return &chat, nil
	}
	if !db.IsNotFound(err) || !create {
		return nil, ignoreNotFound(err)
	}

	chat = models.NewTutorChat(userID)
	if err := model.Create(ctx, &chat); err != nil {
		return nil, err
	}

	return &chat, nil
}

func ignoreNotFound(err error) error {
	if db.IsNotFound(err) {
		return nil
	}

	return err
}

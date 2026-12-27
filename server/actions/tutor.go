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
)

// Tutor returns what the student has left of the tutor, or ErrStudyAIOff when they cannot use it.
func Tutor(ctx context.Context, user *models.User) (AIAccess, Allowance, error) {
	access, cfg, err := StudentAI(ctx, user.ID)
	if err != nil {
		return access, Allowance{}, err
	}
	left, err := access.allowance(ctx, user.ID, cfg.TutorPerDay, TutorAskedToday)

	return access, left, err
}

// SetAccess is the same for AI practice sets and tests.
func SetAccess(ctx context.Context, user *models.User) (AIAccess, Allowance, error) {
	access, cfg, err := StudentAI(ctx, user.ID)
	if err != nil {
		return access, Allowance{}, err
	}
	left, err := access.allowance(ctx, user.ID, cfg.AIPracticePerDay, AIPracticeUsed)

	return access, left, err
}

// TutorAskedToday counts the questions the student asked the tutor in the last 24 hours, in every chat. The log of
// requests still knows the ones in a chat they deleted.
func TutorAskedToday(ctx context.Context, userID int64) (int, error) {
	since := date.Now(ctx).Add(-24 * time.Hour)
	asked, err := model.Query[models.TutorMessage]().WhereEq("user_id", userID).WhereEq("role", "user").
		WhereGe("created_at", since).Count(ctx)
	if err != nil {
		return 0, err
	}
	answered, err := model.Query[models.AIRequest]().WhereEq("user_id", userID).WhereEq("purpose", "tutor").WhereEq("ok", true).
		WhereGe("created_at", since).Count(ctx)

	return max(asked, answered), err
}

// AskTutor saves the student's message in the chat and the tutor's reply. A failed reply leaves no trace, so the
// student can ask again. onText, when set, gets the reply piece by piece as it is written. Leaving the page does not
// stop the tutor: the reply is in the chat when the student comes back, and a notification says so.
func AskTutor(ctx context.Context, user *models.User, chat *models.TutorChat, message string, onText func(string)) (*models.TutorMessage, error) {
	page := ctx
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tutorLongest)
	defer cancel()
	access, _, err := Tutor(ctx, user)
	if err != nil {
		return nil, err
	}

	question := models.TutorMessage{UserID: user.ID, ChatID: &chat.ID, Role: "user", Content: strings.TrimSpace(message)}
	if err := model.Create(ctx, &question); err != nil {
		return nil, err
	}

	reply, err := tutorReply(ctx, access.Client, user, chat, question.ID, onText)
	if err != nil {
		// The time may have run out, and the question must go all the same.
		_ = model.Delete(context.WithoutCancel(ctx), &question)
		if page.Err() != nil {
			tellAIDone(ctx, user.ID, AITutor, question.ID, tutorURL(chat.UUID), shortTitle(question.Content), true)
		}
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

	if page.Err() != nil {
		tellAIDone(ctx, user.ID, AITutor, question.ID, tutorURL(chat.UUID), shortTitle(question.Content), false)
	}

	return &answer, nil
}

// SeeTutorChat marks the notification about an answer read, because the student has its chat open.
func SeeTutorChat(ctx context.Context, chat *models.TutorChat) error {
	return ReadMessagesFor(ctx, chat.UserID, tutorURL(chat.UUID))
}

// tutorTurns is the most messages of a chat to look back on; the AI client keeps as many as fit.
const tutorTurns = 40

func tutorReply(ctx context.Context, client *ai.Client, user *models.User, chat *models.TutorChat, questionID int64, onText func(string)) (string, error) {
	// Up to this question only: another tab may have asked something else in the meantime.
	recent, err := model.Query[models.TutorMessage]().WhereEq("chat_id", chat.ID).WhereLe("id", questionID).
		OrderByDesc("id").Limit(tutorTurns).Get(ctx)
	if err != nil {
		return "", err
	}
	history := make([]ai.Turn, 0, len(recent))
	for i := len(recent) - 1; i >= 0; i-- {
		history = append(history, ai.Turn{Role: recent[i].Role, Content: recent[i].Content})
	}

	return client.Tutor(ctx, studentLevel(ctx, user), tutorAbout(ctx, chat), history, &user.ID, onText)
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

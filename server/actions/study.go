package actions

import (
	"context"
	"errors"
	"fmt"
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

var (
	ErrStudyAIOff = errors.New("AI practice and the tutor are turned off right now")
	ErrAILimit    = errors.New("you have used today's AI limit: try again tomorrow, or practise the question bank")
)

type AIPracticeRequest struct {
	ChapterIDs []int64
	Count      int
	Difficulty int
	Language   string
}

// StartAIPractice creates an AI practice set that waits for the AI to write its questions.
// The caller queues jobs.PrepareAIPractice for it.
func StartAIPractice(ctx context.Context, user *models.User, in AIPracticeRequest) (*models.Attempt, error) {
	cfg, err := studyAI(ctx)
	if err != nil {
		return nil, err
	}
	used, err := AIPracticeUsed(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if cfg.AIPracticePerDay > 0 && used >= cfg.AIPracticePerDay {
		return nil, ErrAILimit
	}

	chapterIDs := uniqueIDs(in.ChapterIDs)
	chapters, err := model.Query[models.Chapter]().With("subject").WhereIn("id", chapterIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(chapters) == 0 {
		return nil, errors.New("choose a chapter first")
	}

	subjectIDs := make([]int64, 0, len(chapters))
	names := make([]string, 0, len(chapters))
	seenSubjects := make(map[int64]struct{}, len(chapters))
	for _, c := range chapters {
		if _, ok := seenSubjects[c.SubjectID]; ok {
			continue
		}
		seenSubjects[c.SubjectID] = struct{}{}
		subjectIDs = append(subjectIDs, c.SubjectID)
		names = append(names, c.Subject.NameEn)
	}

	pending := models.AIPending
	attempt := models.Attempt{
		UserID: user.ID,
		Mode:   models.AIPractice,
		Title:  fmt.Sprintf("AI practice: %s", strings.Join(names, ", ")),
		Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{
			SubjectIDs: subjectIDs, ChapterIDs: chapterIDs,
			Count: in.Count, Difficulty: in.Difficulty, Language: in.Language,
		}},
		StartedAt: date.Now(ctx),
		AIStatus:  &pending,
	}
	if err := model.Create(ctx, &attempt); err != nil {
		return nil, fmt.Errorf("start AI practice: %w", err)
	}

	return &attempt, nil
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// AIPracticeUsed counts the AI practice sets a student started in the last 24 hours. Sets the AI failed to write do not count.
func AIPracticeUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.Attempt]().
		WhereEq("user_id", userID).
		WhereEq("mode", models.AIPractice).
		WhereNe("ai_status", models.AIFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).
		Count(ctx)

	return int(n), err
}

// AskTutor saves the student's message and the tutor's reply. A failed reply leaves no trace, so the student can ask again.
func AskTutor(ctx context.Context, user *models.User, message string) (*models.TutorMessage, error) {
	cfg, err := studyAI(ctx)
	if err != nil {
		return nil, err
	}
	asked, err := model.Query[models.TutorMessage]().
		WhereEq("user_id", user.ID).
		WhereEq("role", "user").
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	if cfg.TutorPerDay > 0 && asked >= cfg.TutorPerDay {
		return nil, ErrAILimit
	}

	question := models.TutorMessage{UserID: user.ID, Role: "user", Content: strings.TrimSpace(message)}
	if err := model.Create(ctx, &question); err != nil {
		return nil, err
	}

	reply, err := tutorReply(ctx, user)
	if err != nil {
		_ = model.Delete(ctx, &question)
		return nil, err
	}

	answer := models.TutorMessage{UserID: user.ID, Role: "assistant", Content: reply}
	if err := model.Create(ctx, &answer); err != nil {
		return nil, err
	}

	return &answer, nil
}

func tutorReply(ctx context.Context, user *models.User) (string, error) {
	recent, err := model.Query[models.TutorMessage]().WhereEq("user_id", user.ID).OrderByDesc("id").Limit(12).Get(ctx)
	if err != nil {
		return "", err
	}
	history := make([]ai.Turn, 0, len(recent))
	for i := len(recent) - 1; i >= 0; i-- {
		history = append(history, ai.Turn{Role: recent[i].Role, Content: recent[i].Content})
	}

	level := "secondary school"
	if user.HasProfile() {
		if track, err := model.Query[models.Track]().With("level").WhereEq("slug", user.TrackSlug()).First(ctx); err == nil {
			level = track.Level.NameEn + " " + track.NameEn
		}
	}

	client, err := services.AI(ctx)
	if err != nil {
		return "", err
	}

	return client.Tutor(ctx, level, history, &user.ID)
}

// studyAI returns the settings when students may use AI now, or why they may not.
// StudyAIOn reports whether students can use AI practice and the tutor right now: switched on, a key set and the
// monthly budget not spent. Pages use it so a student never fills in a form that can only fail.
func StudyAIOn(ctx context.Context) bool {
	_, err := studyAI(ctx)
	return err == nil
}

func studyAI(ctx context.Context) (settings.Settings, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return cfg, err
	}
	if !cfg.StudentAI {
		return cfg, ErrStudyAIOff
	}

	client, err := services.AI(ctx)
	if err != nil {
		return cfg, err
	}
	if !client.Configured() {
		return cfg, ErrStudyAIOff
	}
	if over, err := client.OverBudget(ctx); err != nil || over {
		if err == nil {
			err = ErrStudyAIOff
		}
		return cfg, err
	}

	return cfg, nil
}

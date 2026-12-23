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
	// Minutes makes it a timed test, whose clock starts when the questions are ready; 0 is practice.
	Minutes int
	// BanglaTitle names the set by its subjects' Bangla names.
	BanglaTitle bool
}

// StartAIPractice creates an AI practice set that waits for the AI to write its questions.
// The caller queues jobs.PrepareAIPractice for it.
func StartAIPractice(ctx context.Context, user *models.User, in AIPracticeRequest) (*models.Attempt, error) {
	access, err := SetAccess(ctx, user)
	if err != nil {
		return nil, err
	}
	if access.Limit > 0 {
		used, err := AIPracticeUsed(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		if used >= access.Limit {
			return nil, ErrAILimit
		}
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
		if in.BanglaTitle && c.Subject.NameBn != "" {
			names = append(names, c.Subject.NameBn)
			continue
		}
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
	if in.Minutes > 0 {
		seconds := in.Minutes * 60
		attempt.Mode, attempt.DurationSeconds = models.Mock, &seconds
		attempt.Title = fmt.Sprintf("AI test: %s", strings.Join(names, ", "))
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

// AIPracticeUsed counts the AI sets, practice and tests, that a student started in the last 24 hours. Sets the AI failed to write do not count.
func AIPracticeUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.Attempt]().
		WhereEq("user_id", userID).
		WhereNotNull("ai_status").
		WhereNe("ai_status", models.AIFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).
		Count(ctx)

	return int(n), err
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

package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/catalog"
	"app/models"
)

var errNothingRead = errors.New("no question could be read in the photo")

// SnapsUsed counts the photos a student sent in the last 24 hours, failed ones aside.
func SnapsUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.Snap]().WhereEq("user_id", userID).WhereNe("status", models.SnapFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)

	return int(n), err
}

// SnapOpen returns the daily limit (0 for none) when a student may send a photo now, or why not.
func SnapOpen(ctx context.Context, userID int64) (int, error) {
	access, cfg, err := StudentAI(ctx, userID)
	if err != nil {
		return 0, err
	}
	if cfg.SnapPerDay <= 0 {
		return 0, ErrStudyAIOff
	}
	limit := access.limited(cfg.SnapPerDay)
	if limit == 0 {
		return 0, nil
	}
	used, err := SnapsUsed(ctx, userID)
	if err == nil && used >= limit {
		err = ErrAILimit
	}

	return limit, err
}

// StartSnap keeps the photo; jobs.SolveSnap then explains it.
func StartSnap(ctx context.Context, user *models.User, photo ai.Image, language string) (*models.Snap, error) {
	if _, err := SnapOpen(ctx, user.ID); err != nil {
		return nil, err
	}
	path, err := storePrivateImage(ctx, "snaps", user.ID, photo)
	if err != nil {
		return nil, err
	}
	snap := models.Snap{UserID: user.ID, ImagePath: path, Language: language, Status: models.SnapPending}
	if err := model.Create(ctx, &snap); err != nil {
		return nil, fmt.Errorf("save snap: %w", err)
	}

	return &snap, nil
}

// SolveSnap has the AI read and explain the photo, then picks three similar questions: from the bank, on the same
// chapter and closest in wording, when it has them; otherwise the AI's own, marked as unreviewed.
func SolveSnap(ctx context.Context, snapID int64) error {
	snap, err := model.Find[models.Snap](ctx, snapID)
	if err != nil {
		return err
	}
	if snap.Status != models.SnapPending {
		return nil
	}
	if err := startAI(ctx, AISnap, snap.ID); err != nil {
		return err
	}
	fail := func(err error) error { return endAI(ctx, AISnap, snap.ID, snap.UserID, nil, err) }
	user, err := model.Query[models.User]().With("student").Find(ctx, snap.UserID)
	if err != nil {
		return err
	}
	level, chapters, err := snapChapters(ctx, &user)
	if err != nil {
		return err
	}
	photo, err := CQImage(ctx, snap.ImagePath)
	if err != nil {
		return fail(err)
	}
	access, _, err := StudentAI(ctx, user.ID)
	if err != nil {
		return fail(err)
	}
	res, err := access.Client.ExplainSnap(ctx, level, snap.Language, chapters, photo, &user.ID)
	if err != nil {
		return fail(err)
	}
	if res.Read == "" {
		return fail(errNothingRead)
	}

	values := db.Values{"status": models.SnapDone, "read": res.Read, "steps": res.Steps, "answer": res.Answer}
	var items []models.SnapItem
	known := false
	for _, ch := range chapters {
		known = known || ch.ID == res.ChapterID
	}
	if known {
		chapter, err := model.Find[models.Chapter](ctx, res.ChapterID)
		if err != nil {
			return err
		}
		values["chapter_id"], values["subject_id"] = chapter.ID, chapter.SubjectID
		items, err = bankLike(ctx, chapter.ID, snap.Language, res.Read, 3)
		if err != nil {
			return err
		}
	}
	for _, s := range res.Similar {
		if len(items) >= 3 {
			break
		}
		items = append(items, models.SnapItem{Stem: s.Q, Options: s.Options, Answer: s.Answer, Explanation: s.Explanation, Unreviewed: true})
	}
	values["similar"] = db.JSON[[]models.SnapItem]{V: items}

	return endAI(ctx, AISnap, snap.ID, snap.UserID, values, nil)
}

// snapChapters lists the chapters of the student's subjects, and names their level for the AI.
func snapChapters(ctx context.Context, user *models.User) (string, []ai.SnapChapter, error) {
	level := "secondary school"
	if !user.HasProfile() {
		return level, nil, nil
	}
	track, subjects, err := catalog.TrackSubjects(ctx, user.TrackSlug())
	if err != nil {
		return level, nil, err
	}
	if track.Level != nil {
		level = track.Level.NameEn + " " + track.NameEn
	}
	names := map[int64]string{}
	ids := make([]int64, 0, len(subjects))
	for _, s := range subjects {
		names[s.ID] = s.NameEn
		ids = append(ids, s.ID)
	}
	list, err := model.Query[models.Chapter]().WhereIn("subject_id", ids).OrderBy("subject_id").OrderBy("number").Get(ctx)
	if err != nil {
		return level, nil, err
	}
	out := make([]ai.SnapChapter, len(list))
	for i, c := range list {
		out[i] = ai.SnapChapter{ID: c.ID, Name: fmt.Sprintf("%s — %d. %s", names[c.SubjectID], c.Number, c.Name)}
	}

	return level, out, nil
}

// bankLike picks the published multiple-choice questions of a chapter in language whose wording is closest to text.
func bankLike(ctx context.Context, chapterID int64, language, text string, n int) ([]models.SnapItem, error) {
	list, err := model.Query[models.Question]().With("translation").
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WhereEq("chapter_id", chapterID).
		WhereEq("status", models.Published).WhereEq("type", models.MCQ).OrderByDesc("id").Limit(300).Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i] = list[i].In(language)
	}
	list = slices.DeleteFunc(list, func(q models.Question) bool { return q.Language != language })
	sort.SliceStable(list, func(i, j int) bool { return ai.Similarity(list[i].Stem, text) > ai.Similarity(list[j].Stem, text) })
	var out []models.SnapItem
	for _, q := range list {
		if len(out) == n || len(q.Options) < 2 {
			continue
		}
		item := models.SnapItem{QuestionID: &q.ID, Stem: q.Stem}
		sort.Slice(q.Options, func(i, j int) bool { return q.Options[i].Position < q.Options[j].Position })
		for i, o := range q.Options {
			item.Options = append(item.Options, o.Text)
			if o.IsCorrect {
				item.Answer = i
			}
		}
		if q.Explanation != nil {
			item.Explanation = *q.Explanation
		}
		out = append(out, item)
	}

	return out, nil
}

// Package catalog reads the syllabus and student statistics shared by several pages.
package catalog

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// published counts the questions the reader can practise: published MCQs in their version.
func published(ctx context.Context) func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return publishedIn(models.StudyVersion(ctx))
}

func publishedIn(version string) func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
		return models.InVersion(q.WhereEq("status", models.Published).WhereEq("type", models.MCQ), version)
	}
}

// TrackSubjects returns a track and its subjects in syllabus order, each with its published question count.
func TrackSubjects(ctx context.Context, slug string) (*models.Track, []models.Subject, error) {
	track, err := model.Query[models.Track]().With("level").WhereEq("slug", slug).First(ctx)
	if err != nil {
		return nil, nil, err
	}

	subjects, err := model.Query[models.Subject]().
		Join("subject_track", "subject_track.subject_id", "=", "subjects.id").
		WhereEq("subject_track.track_id", track.ID).
		OrderBy("subject_track.sort").
		WithCountQuery("questions", published(ctx)).
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	return &track, subjects, nil
}

// SubjectChapters returns chapters in order, named in the reader's version, with their published question counts.
func SubjectChapters(ctx context.Context, subjectIDs []int64) ([]models.Chapter, error) {
	return SubjectChaptersIn(ctx, models.StudyVersion(ctx), subjectIDs)
}

// SubjectChaptersIn is SubjectChapters in a given version.
func SubjectChaptersIn(ctx context.Context, version string, subjectIDs []int64) ([]models.Chapter, error) {
	chapters, err := model.Query[models.Chapter]().
		WhereIn("subject_id", subjectIDs).
		WithCountQuery("questions", publishedIn(version)).
		OrderBy("subject_id").
		OrderBy("number").
		Get(ctx)

	return models.ChaptersIn(version, chapters), err
}

type Stats struct {
	Tests    int     `json:"tests"`
	Answered int     `json:"answered"`
	Correct  int     `json:"correct"`
	Accuracy float64 `json:"accuracy"`
}

func StudentStats(ctx context.Context, userID int64) (Stats, error) {
	var s Stats
	var err error

	// A set the student opened but never answered is not a test taken.
	s.Tests, err = model.Query[models.Attempt]().WhereEq("user_id", userID).
		WhereRaw(`(submitted_at is not null or exists (select 1 from attempt_answers aa
			where aa.attempt_id = attempts.id and aa.is_correct is not null))`).
		Count(ctx)
	if err != nil {
		return s, err
	}

	answers := db.Table("attempt_answers").
		Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", userID).
		WhereNotNull("attempt_answers.is_correct")

	s.Answered, err = answers.Count(ctx)
	if err != nil {
		return s, err
	}
	s.Correct, err = answers.WhereEq("attempt_answers.is_correct", true).Count(ctx)
	if err != nil {
		return s, err
	}
	if s.Answered > 0 {
		s.Accuracy = float64(s.Correct*1000/s.Answered) / 10
	}

	return s, nil
}

// OpenTracks lists the slugs of groups that students can pick: those switched on with at least one published question.
// New levels, such as school classes, stay closed until content managers publish their first questions.
func OpenTracks(ctx context.Context) ([]string, error) {
	return db.Table("tracks").WhereEq("active", true).
		WhereRaw(`exists (select 1 from subject_track st join questions q on q.subject_id = st.subject_id
			where st.track_id = tracks.id and q.status = ?)`, models.Published).
		OrderBy("sort").OrderBy("id").
		Pluck[string](ctx, "slug")
}

// AllTracks lists every class and exam group with its level, in the order students see them.
func AllTracks(ctx context.Context) ([]models.Track, error) {
	tracks, err := model.Query[models.Track]().With("level").OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(tracks, func(a, b models.Track) int {
		return cmp.Compare(a.Level.Sort, b.Level.Sort)
	})

	return tracks, nil
}

// SubjectsWithChapters lists every subject with its chapters in order, for pickers in the admin panel.
func SubjectsWithChapters(ctx context.Context) ([]models.Subject, error) {
	return model.Query[models.Subject]().With("chapters").OrderBy("sort").OrderBy("name_en").Get(ctx)
}

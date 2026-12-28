// Package catalog reads the syllabus and student statistics shared by several pages.
package catalog

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// published counts the questions the reader can practise: published MCQs in their version, without AI-written ones for a
// group that gets none.
func published(ctx context.Context) func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return publishedIn(models.StudyVersion(ctx), readerBankOnly(ctx))
}

func readerBankOnly(ctx context.Context) bool {
	if auth.ID(ctx) == "" {
		return false
	}
	user := models.CurrentUser(ctx)

	return user != nil && user.BankOnly()
}

func publishedIn(version string, bankOnly bool) func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	return func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
		q = q.WhereEq("status", models.Published).WhereEq("type", models.MCQ)
		if bankOnly {
			q = q.WhereNe("origin", models.FromAI)
		}

		return models.InVersion(q, version)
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
	return SubjectChaptersIn(ctx, models.StudyVersion(ctx), subjectIDs, readerBankOnly(ctx))
}

// SubjectChaptersIn is SubjectChapters in a given version, with bankOnly counting no AI-written questions.
func SubjectChaptersIn(ctx context.Context, version string, subjectIDs []int64, bankOnly bool) ([]models.Chapter, error) {
	chapters, err := model.Query[models.Chapter]().
		WhereIn("subject_id", subjectIDs).
		WithCountQuery("questions", publishedIn(version, bankOnly)).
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

// SubjectChoice, ChapterChoice and TopicChoice are what a picker in the admin panel needs. Whole models would make every
// page with a picker several times bigger.
type SubjectChoice struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	NameEn     string `json:"name_en"`
	NameBn     string `json:"name_bn"`
	OneVersion bool   `json:"one_version,omitempty"`
}

type ChapterChoice struct {
	ID        int64  `json:"id"`
	SubjectID int64  `json:"subject_id"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
}

type TopicChoice struct {
	ID        int64  `json:"id"`
	ChapterID int64  `json:"chapter_id"`
	Name      string `json:"name"`
}

func SubjectChoices(ctx context.Context) ([]SubjectChoice, error) {
	return db.Select[SubjectChoice](ctx, "select id, slug, name_en, name_bn, one_version from subjects order by sort, name_en")
}

// ClassChoice is a class or exam group with the slugs of its subjects, in syllabus order.
type ClassChoice struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Level    string   `json:"level"`
	Subjects []string `json:"subjects"`
}

// ClassChoices lists every class and exam group that has subjects, for picking the class before the subject.
func ClassChoices(ctx context.Context) ([]ClassChoice, error) {
	rows, err := db.Select[struct {
		Slug    string `db:"slug"`
		Name    string `db:"name_en"`
		Level   string `db:"level"`
		Subject string `db:"subject"`
	}](ctx, `select t.slug, t.name_en, l.name_en as level, s.slug as subject from tracks t join levels l on l.id = t.level_id
		join subject_track st on st.track_id = t.id join subjects s on s.id = st.subject_id
		order by l.sort, l.id, t.sort, t.id, st.sort, s.id`)
	if err != nil {
		return nil, err
	}

	classes := []ClassChoice{}
	for _, r := range rows {
		if len(classes) == 0 || classes[len(classes)-1].Slug != r.Slug {
			classes = append(classes, ClassChoice{Slug: r.Slug, Name: r.Name, Level: r.Level})
		}
		c := &classes[len(classes)-1]
		c.Subjects = append(c.Subjects, r.Subject)
	}

	return classes, nil
}

// ChapterChoices lists every chapter by subject, in order.
func ChapterChoices(ctx context.Context) ([]ChapterChoice, error) {
	return db.Select[ChapterChoice](ctx, "select id, subject_id, number, name from chapters order by subject_id, number")
}

func TopicChoices(ctx context.Context) ([]TopicChoice, error) {
	return db.Select[TopicChoice](ctx, "select id, chapter_id, name from topics order by name")
}

// HomeworkLevel is a level with the subjects a teacher can set homework in.
type HomeworkLevel struct {
	ID       int64             `json:"id"`
	NameEn   string            `json:"name_en"`
	NameBn   string            `json:"name_bn"`
	Subjects []HomeworkSubject `json:"subjects"`
}

type HomeworkSubject struct {
	ID       int64             `json:"id"`
	NameEn   string            `json:"name_en"`
	NameBn   string            `json:"name_bn"`
	Chapters []HomeworkChapter `json:"chapters"`
}

type HomeworkChapter struct {
	ID        int64  `json:"id"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
	Questions int    `json:"questions"`
	// Written counts the creative questions, which only printed papers use.
	Written int `json:"written"`
}

// HomeworkLevels lists every level, subject and chapter with published questions, so a teacher never sets homework that
// has none. A subject shared by several levels is listed in each.
func HomeworkLevels(ctx context.Context, version string) ([]HomeworkLevel, error) {
	return levelsWith(ctx, version, `select chapter_id, cast(count(*) as integer) as questions, 0 as written from questions
		where status = ? and type = ? group by chapter_id`, models.Published, models.MCQ)
}

// PaperLevels lists every level, subject and chapter with published questions a paper in this version can use.
func PaperLevels(ctx context.Context, version string) ([]HomeworkLevel, error) {
	return levelsWith(ctx, version, `select chapter_id, cast(count(*) filter (where type = ?) as integer) as questions,
			cast(count(*) filter (where type = ?) as integer) as written
		from questions where status = ? and type in (?, ?) and `+models.VersionSQL("questions")+` group by chapter_id`,
		models.MCQ, models.CQ, models.Published, models.MCQ, models.CQ, version)
}

// levelsWith lists the levels, subjects and chapters of the counts that a query gives by chapter.
func levelsWith(ctx context.Context, version, counts string, args ...any) ([]HomeworkLevel, error) {
	rows, err := db.Select[struct {
		LevelID   int64  `db:"level_id"`
		LevelEn   string `db:"level_en"`
		LevelBn   string `db:"level_bn"`
		SubjectID int64  `db:"subject_id"`
		SubjectEn string `db:"subject_en"`
		SubjectBn string `db:"subject_bn"`
		ChapterID int64  `db:"chapter_id"`
		Number    int    `db:"number"`
		Name      string `db:"name"`
		Questions int    `db:"questions"`
		Written   int    `db:"written"`
	}](ctx, `select l.id as level_id, l.name_en as level_en, l.name_bn as level_bn, s.id as subject_id,
			s.name_en as subject_en, s.name_bn as subject_bn, c.id as chapter_id, c.number,
			`+models.ChapterNameSQL(version, "c")+` as name, n.questions, n.written
		from (`+counts+`) n
		join chapters c on c.id = n.chapter_id join subjects s on s.id = c.subject_id
		join (select distinct st.subject_id, t.level_id from subject_track st join tracks t on t.id = st.track_id
			where t.active) used on used.subject_id = s.id
		join levels l on l.id = used.level_id
		order by l.sort, l.id, s.sort, s.name_en, s.id, c.number, c.id`, args...)
	if err != nil {
		return nil, err
	}

	levels := []HomeworkLevel{}
	for _, r := range rows {
		if len(levels) == 0 || levels[len(levels)-1].ID != r.LevelID {
			levels = append(levels, HomeworkLevel{ID: r.LevelID, NameEn: r.LevelEn, NameBn: r.LevelBn})
		}
		level := &levels[len(levels)-1]
		if len(level.Subjects) == 0 || level.Subjects[len(level.Subjects)-1].ID != r.SubjectID {
			level.Subjects = append(level.Subjects, HomeworkSubject{ID: r.SubjectID, NameEn: r.SubjectEn, NameBn: r.SubjectBn})
		}
		subject := &level.Subjects[len(level.Subjects)-1]
		subject.Chapters = append(subject.Chapters, HomeworkChapter{ID: r.ChapterID, Number: r.Number, Name: r.Name, Questions: r.Questions, Written: r.Written})
	}

	return levels, nil
}

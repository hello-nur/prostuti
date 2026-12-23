package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "catalog", Run: Catalog, WithoutEvents: true},
	{Name: "bank", Run: Bank, WithoutEvents: true},
	{Name: "board_papers", Run: BoardPapers, WithoutEvents: true},
	{Name: "school", Run: School, WithoutEvents: true},
	{Name: "versions", Run: Versions, WithoutEvents: true},
	{Name: "reading", Run: Reading, WithoutEvents: true},
	{Name: "book_chapters", Run: BookChapters, WithoutEvents: true},
	{Name: "written_questions", Run: WrittenQuestions, WithoutEvents: true},
	{Name: "templates", Run: Templates, WithoutEvents: true},
	{Name: "ielts", Run: IELTS, WithoutEvents: true},
	{Name: "exam_routines", Run: ExamRoutines, WithoutEvents: true},
	{Name: "paper_links", Run: PaperLinks, WithoutEvents: true},
	{Name: "admission", Run: Admission, WithoutEvents: true},
	{Name: "help", Run: Help, WithoutEvents: true},
}

//go:embed data/catalog.json
var catalogJSON []byte

//go:embed data/questions.json
var questionsJSON []byte

//go:embed data/school.json
var schoolJSON []byte

type catalogFile struct {
	Levels []struct {
		Slug   string `json:"slug"`
		NameEn string `json:"name_en"`
		NameBn string `json:"name_bn"`
		Tracks []struct {
			Slug         string   `json:"slug"`
			NameEn       string   `json:"name_en"`
			NameBn       string   `json:"name_bn"`
			NegativeMark float64  `json:"negative_mark"`
			Subjects     []string `json:"subjects"`
			// Hidden groups start switched off until their content target is met.
			Hidden bool `json:"hidden"`
		} `json:"tracks"`
	} `json:"levels"`
	Subjects []struct {
		Slug     string   `json:"slug"`
		NameEn   string   `json:"name_en"`
		NameBn   string   `json:"name_bn"`
		Icon     string   `json:"icon"`
		Chapters []string `json:"chapters"`
	} `json:"subjects"`
}

type bankQuestion struct {
	Subject     string   `json:"subject"`
	Chapter     int      `json:"chapter"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
}

// Catalog adds any missing levels, groups, subjects and chapters. It never overwrites admin edits, so it is safe on every deploy.
func Catalog(ctx context.Context) error {
	var file catalogFile
	if err := json.Unmarshal(catalogJSON, &file); err != nil {
		return fmt.Errorf("read catalog: %w", err)
	}

	subjectIDs := map[string]int64{}
	for i, s := range file.Subjects {
		subject, _, err := model.FirstOrCreate[models.Subject](ctx,
			db.Values{"slug": s.Slug},
			db.Values{"name_en": s.NameEn, "name_bn": s.NameBn, "icon": s.Icon, "sort": i, "one_version": !twoVersions.MatchString(s.Slug)},
		)
		if err != nil {
			return fmt.Errorf("subject %s: %w", s.Slug, err)
		}
		subjectIDs[s.Slug] = subject.ID

		for n, name := range s.Chapters {
			_, _, err := model.FirstOrCreate[models.Chapter](ctx,
				db.Values{"subject_id": subject.ID, "number": n + 1},
				db.Values{"name": name},
			)
			if err != nil {
				return fmt.Errorf("chapter %s %d: %w", s.Slug, n+1, err)
			}
		}
	}

	for i, l := range file.Levels {
		level, _, err := model.FirstOrCreate[models.Level](ctx,
			db.Values{"slug": l.Slug},
			db.Values{"name_en": l.NameEn, "name_bn": l.NameBn, "sort": i},
		)
		if err != nil {
			return fmt.Errorf("level %s: %w", l.Slug, err)
		}

		for j, t := range l.Tracks {
			track, created, err := model.FirstOrCreate[models.Track](ctx,
				db.Values{"slug": t.Slug},
				db.Values{"level_id": level.ID, "name_en": t.NameEn, "name_bn": t.NameBn, "negative_mark": t.NegativeMark, "sort": j, "active": !t.Hidden},
			)
			if err != nil {
				return fmt.Errorf("track %s: %w", t.Slug, err)
			}
			if !created {
				continue
			}

			links := map[int64]db.Values{}
			for k, slug := range t.Subjects {
				id, ok := subjectIDs[slug]
				if !ok {
					return fmt.Errorf("track %s lists unknown subject %s", t.Slug, slug)
				}
				links[id] = db.Values{"sort": k}
			}
			if _, err := model.SyncWith(ctx, &track, "subjects", links); err != nil {
				return fmt.Errorf("track %s subjects: %w", t.Slug, err)
			}
		}
	}

	return nil
}

// Bank adds the Android app's built-in questions that the database does not have yet, so questions added to the app
// later reach the server on the next deploy.
func Bank(ctx context.Context) error {
	var questions []bankQuestion
	if err := json.Unmarshal(questionsJSON, &questions); err != nil {
		return fmt.Errorf("read questions: %w", err)
	}

	return addQuestions(ctx, questions, "Prostuti app built-in bank")
}

// School adds chapters and a starter set of questions for Class 1–8, which the app's bank does not cover, so those
// classes open for students. Teachers are expected to review and extend them in the admin panel.
func School(ctx context.Context) error {
	var file struct {
		Chapters  map[string][]string `json:"chapters"`
		Questions []bankQuestion      `json:"questions"`
	}
	if err := json.Unmarshal(schoolJSON, &file); err != nil {
		return fmt.Errorf("read school questions: %w", err)
	}

	for slug, names := range file.Chapters {
		subject, err := model.Query[models.Subject]().WhereEq("slug", slug).First(ctx)
		if err != nil {
			return fmt.Errorf("subject %s: %w", slug, err)
		}
		for n, name := range names {
			_, _, err := model.FirstOrCreate[models.Chapter](ctx,
				db.Values{"subject_id": subject.ID, "number": n + 1},
				db.Values{"name": name},
			)
			if err != nil {
				return fmt.Errorf("chapter %s %d: %w", slug, n+1, err)
			}
		}
	}

	return addQuestions(ctx, file.Questions, "Prostuti starter set for school classes")
}

// addQuestions publishes the questions the database does not have yet. A question counts as present when its subject
// already has one with the same text, whoever wrote it, so admin edits and deletions of other questions are left alone.
func addQuestions(ctx context.Context, questions []bankQuestion, note string) error {
	chapters, err := model.Query[models.Chapter]().With("subject").Get(ctx)
	if err != nil {
		return err
	}
	chapterIDs := map[string]models.Chapter{}
	for _, c := range chapters {
		chapterIDs[fmt.Sprintf("%s/%d", c.Subject.Slug, c.ForApp())] = c
	}

	var present []struct {
		SubjectID int64  `db:"subject_id"`
		Stem      string `db:"stem"`
	}
	if err := db.Table("questions").Select("subject_id", "stem").GetInto(ctx, &present); err != nil {
		return err
	}
	have := map[string]bool{}
	for _, p := range present {
		have[fmt.Sprintf("%d/%s", p.SubjectID, p.Stem)] = true
	}

	for _, q := range questions {
		chapter, ok := chapterIDs[fmt.Sprintf("%s/%d", q.Subject, q.Chapter+1)]
		if !ok {
			return fmt.Errorf("unknown chapter %s %d for %q", q.Subject, q.Chapter, q.Stem)
		}
		if have[fmt.Sprintf("%d/%s", chapter.SubjectID, q.Stem)] {
			continue
		}

		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{
			SubjectID:   chapter.SubjectID,
			ChapterID:   chapter.ID,
			Stem:        q.Stem,
			Options:     q.Options,
			Correct:     q.Correct,
			Explanation: q.Explanation,
			Difficulty:  3,
			Status:      models.Published,
			Origin:      models.FromBank,
			SourceNote:  note,
		})
		if err != nil {
			return fmt.Errorf("question %q: %w", q.Stem, err)
		}
	}
	return nil
}

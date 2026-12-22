package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

//go:embed data/versions.json
var versionsJSON []byte

// twoVersions are the subjects taught in a Bangla and an English version. The rest, such as Bangla, English and the job
// exams, are the same for everyone.
var twoVersions = regexp.MustCompile(`^(ssc|hsc|gk)_|^c[0-9]+_(math|sci|bgs|ict)`)

type versionsFile struct {
	// Chapters are each subject's chapter names, in order, in the language the syllabus file does not have.
	Chapters  map[string][]string `json:"chapters"`
	Questions []struct {
		Subject string `json:"subject"`
		// Of is the text of the question this is the other version of.
		Of          string   `json:"of"`
		Language    string   `json:"language"`
		Stem        string   `json:"stem"`
		Options     []string `json:"options"`
		Explanation string   `json:"explanation"`
	} `json:"questions"`
}

// Versions adds the other version, Bangla or English, of the starter questions and chapter names. It fills only what is
// missing, so names and texts that staff wrote stay.
func Versions(ctx context.Context) error {
	var file versionsFile
	if err := json.Unmarshal(versionsJSON, &file); err != nil {
		return fmt.Errorf("read versions: %w", err)
	}
	if err := nameChapters(ctx, file.Chapters); err != nil {
		return err
	}

	questions, err := model.Query[models.Question]().With("subject", "options").
		WhereRaw("not exists (select 1 from question_translations t where t.question_id = questions.id)").
		WhereEq("type", models.MCQ).Get(ctx)
	if err != nil {
		return err
	}
	waiting := map[string][]models.Question{}
	for _, q := range questions {
		key := q.Subject.Slug + "/" + q.Stem
		waiting[key] = append(waiting[key], q)
	}
	for _, t := range file.Questions {
		for _, q := range waiting[t.Subject+"/"+t.Of] {
			if q.Language == t.Language || len(q.Options) != len(t.Options) {
				continue
			}
			row := models.QuestionTranslation{QuestionID: q.ID, Language: t.Language, Stem: t.Stem,
				Options: db.JSON[[]string]{V: t.Options}, Pairs: db.JSON[[]string]{V: []string{}},
				Parts: db.JSON[[]models.TranslatedPart]{V: []models.TranslatedPart{}}}
			if t.Explanation != "" {
				row.Explanation = &t.Explanation
			}
			if err := model.Create(ctx, &row); err != nil {
				return fmt.Errorf("other version of %q: %w", t.Of, err)
			}
		}
	}

	return nil
}

// nameChapters gives a chapter its name in the other version while it still has the name the syllabus file gave it.
func nameChapters(ctx context.Context, names map[string][]string) error {
	var syllabus catalogFile
	if err := json.Unmarshal(catalogJSON, &syllabus); err != nil {
		return fmt.Errorf("read catalog: %w", err)
	}
	var school struct {
		Chapters map[string][]string `json:"chapters"`
	}
	if err := json.Unmarshal(schoolJSON, &school); err != nil {
		return fmt.Errorf("read school chapters: %w", err)
	}
	original := school.Chapters
	for _, s := range syllabus.Subjects {
		if len(s.Chapters) > 0 {
			original[s.Slug] = s.Chapters
		}
	}

	chapters, err := model.Query[models.Chapter]().With("subject").Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range chapters {
		list, was := names[c.Subject.Slug], original[c.Subject.Slug]
		if c.NameBn != nil || c.NameEn != nil || c.Number < 1 || c.Number > len(list) || c.Number > len(was) || was[c.Number-1] != c.Name {
			continue
		}
		name, column := list[c.Number-1], "name_en"
		if bengali.MatchString(name) {
			column = "name_bn"
		}
		if name == c.Name {
			continue
		}
		if err := model.Update(ctx, &c, db.Values{column: name}); err != nil {
			return fmt.Errorf("chapter %s %d: %w", c.Subject.Slug, c.Number, err)
		}
	}

	return nil
}

var bengali = regexp.MustCompile(`\p{Bengali}`)

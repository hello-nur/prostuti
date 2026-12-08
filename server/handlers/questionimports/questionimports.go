// Package questionimports reads questions from a CSV file (Excel: File → Save As → CSV UTF-8).
package questionimports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

var Columns = []string{"subject", "chapter", "question", "option_a", "option_b", "option_c", "option_d", "answer", "explanation", "difficulty"}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Admin/Questions/Import", inertia.Props{"columns": Columns})
}

type Upload struct {
	File    *web.Upload `json:"file"`
	Publish bool        `json:"publish"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Mimes("csv", "txt"), rule.Max(5120)))
}

type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	chapters, err := chapterIndex(r)
	if err != nil {
		return web.Fail(err)
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	status := models.InReview
	var reviewer *int64
	if form.Publish && user.CanReview() {
		status = models.Published
		reviewer = &user.ID
	}

	var rows []actions.QuestionInput
	var problems []RowError
	for line := 1; ; line++ {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			problems = append(problems, RowError{line, "Could not read this line: " + err.Error()})
			break
		}
		if line == 1 && strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(record[0]), "\ufeff"), "subject") {
			continue
		}

		in, err := parseRow(record, chapters)
		if err == nil {
			err = in.Check()
		}
		if err != nil {
			problems = append(problems, RowError{line, err.Error()})
			continue
		}

		in.Status, in.Origin, in.CreatedBy, in.ReviewedBy = status, models.FromImport, &user.ID, reviewer
		rows = append(rows, in)
	}

	if len(problems) > 0 {
		inertia.Flash(r, "importErrors", problems)
		inertia.Flash(r, "error", fmt.Sprintf("Nothing was imported: %d rows have problems. Fix them and upload again.", len(problems)))
		return web.Back()
	}
	if len(rows) == 0 {
		return web.Invalid("file", "The file has no questions.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, in := range rows {
			if _, err := actions.CreateQuestion(ctx, in); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%d questions imported as %s.", len(rows), status))

	return web.RedirectRoute("admin.questions.index")
}

type chapterKey struct {
	subject string
	number  int
}

func chapterIndex(r *web.Request) (map[chapterKey]models.Chapter, error) {
	chapters, err := model.Query[models.Chapter]().With("subject").Get(r)
	if err != nil {
		return nil, err
	}

	index := make(map[chapterKey]models.Chapter, len(chapters))
	for _, c := range chapters {
		index[chapterKey{c.Subject.Slug, c.Number}] = c
	}

	return index, nil
}

func parseRow(record []string, chapters map[chapterKey]models.Chapter) (actions.QuestionInput, error) {
	if len(record) < 8 {
		return actions.QuestionInput{}, fmt.Errorf("needs at least 8 columns (%s…), found %d", strings.Join(Columns[:8], ", "), len(record))
	}
	cell := func(i int) string {
		if i < len(record) {
			return strings.TrimSpace(record[i])
		}
		return ""
	}

	number, err := strconv.Atoi(cell(1))
	if err != nil {
		return actions.QuestionInput{}, fmt.Errorf("chapter must be a number, got %q", cell(1))
	}
	chapter, ok := chapters[chapterKey{strings.ToLower(cell(0)), number}]
	if !ok {
		return actions.QuestionInput{}, fmt.Errorf("no chapter %d in subject %q (use the subject code, like ssc_phy)", number, cell(0))
	}

	correct := strings.Index("ABCD", strings.ToUpper(cell(7)))
	if n, err := strconv.Atoi(cell(7)); err == nil {
		correct = n - 1
	}
	if correct < 0 || correct > 3 || cell(7) == "" {
		return actions.QuestionInput{}, fmt.Errorf("answer must be A, B, C or D (or 1 to 4), got %q", cell(7))
	}

	difficulty := 3
	if d, err := strconv.Atoi(cell(9)); err == nil {
		difficulty = d
	}

	return actions.QuestionInput{
		SubjectID:   chapter.SubjectID,
		ChapterID:   chapter.ID,
		Stem:        cell(2),
		Options:     []string{cell(3), cell(4), cell(5), cell(6)},
		Correct:     correct,
		Explanation: cell(8),
		Difficulty:  difficulty,
	}, nil
}

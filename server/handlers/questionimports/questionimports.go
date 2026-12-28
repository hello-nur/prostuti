// Package questionimports reads questions from a CSV file (Excel: File → Save As → CSV UTF-8).
package questionimports

import (
	"context"
	"fmt"
	"slices"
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
	"app/permissions"
)

// Columns are the sheet's columns in order. Exam, board and year are optional and mark a past board or admission
// question; institution and unit, at the end, name the university, such as RU and A. Type is optional too and defaults to mcq: truefalse takes True or False as the answer; fill lists accepted
// answers in the option columns; order lists the steps in their right order; match writes each pair as "left = right".
// Picture and listening questions need uploads, so they are made in the editor.
var Columns = []string{"subject", "chapter", "question", "option_a", "option_b", "option_c", "option_d", "answer", "explanation", "difficulty", "exam", "board", "year", "type", "institution", "unit"}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Admin/Questions/Import", inertia.Props{"columns": Columns, "boards": models.Boards, "exams": models.SourceExams})
}

type Upload struct {
	File    *web.Upload `json:"file"`
	Publish bool        `json:"publish"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Mimes("csv", "txt", "xlsx"), rule.Max(5120)))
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

	records, err := readRows(file, form.File.Extension())
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	status := models.InReview
	var reviewer *int64
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	// An import can span subjects, so only reviewers of every subject publish straight away; others send rows to review.
	if _, everywhere := access.Scopes(permissions.QuestionsPublish); form.Publish && everywhere {
		status = models.Published
		reviewer = &user.ID
	}

	var rows []actions.QuestionInput
	var problems []RowError
	for i, record := range records {
		line := i + 1
		if blank(record) {
			continue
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

		in.Status, in.CreatedBy, in.ReviewedBy = status, &user.ID, reviewer
		in.Origin = models.FromImport
		if len(in.Sources) > 0 {
			in.Origin = models.FromBoard
		}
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

	if err := actions.Audit(r, "questions.imported", "", 0, map[string]any{"count": len(rows), "status": status}); err != nil {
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

	kind := models.QuestionType(strings.ToLower(cell(13)))
	if kind == "" {
		kind = models.MCQ
	}
	options := []string{cell(3), cell(4), cell(5), cell(6)}
	var pairs []string
	correct := 0
	switch kind {
	case models.MCQ:
		correct = strings.Index("ABCD", strings.ToUpper(cell(7)))
		if n, err := strconv.Atoi(cell(7)); err == nil {
			correct = n - 1
		}
		if correct < 0 || correct > 3 || cell(7) == "" {
			return actions.QuestionInput{}, fmt.Errorf("answer must be A, B, C or D (or 1 to 4), got %q", cell(7))
		}
	case models.TrueFalse:
		switch strings.ToLower(cell(7)) {
		case "true", "t", "সত্য":
			correct = 0
		case "false", "f", "মিথ্যা":
			correct = 1
		default:
			return actions.QuestionInput{}, fmt.Errorf("answer must be True or False, got %q", cell(7))
		}
	case models.Fill, models.Order:
	case models.Match:
		var left []string
		for _, o := range options {
			if o == "" {
				continue
			}
			l, r, ok := strings.Cut(o, "=")
			if !ok {
				return actions.QuestionInput{}, fmt.Errorf("write each match pair as left = right, got %q", o)
			}
			left, pairs = append(left, strings.TrimSpace(l)), append(pairs, strings.TrimSpace(r))
		}
		options = left
	case models.Picture, models.Listening:
		return actions.QuestionInput{}, fmt.Errorf("%s questions need pictures or sound, so add them in the question editor", kind)
	default:
		return actions.QuestionInput{}, fmt.Errorf("type must be mcq, truefalse, fill, order or match, got %q", cell(13))
	}

	// Without a level the question gets one from students' answers.
	difficulty, _ := strconv.Atoi(cell(9))

	var sources []actions.SourceInput
	if cell(10) != "" || cell(11) != "" || cell(12) != "" || cell(14) != "" || cell(15) != "" {
		source, err := parseSource(cell(10), cell(11), cell(12))
		if err != nil {
			return actions.QuestionInput{}, err
		}
		source.Institution, source.Unit = cell(14), cell(15)
		sources = append(sources, source)
	}

	return actions.QuestionInput{
		Type:          kind,
		Pairs:         pairs,
		Sources:       sources,
		SubjectID:     chapter.SubjectID,
		ChapterID:     chapter.ID,
		Stem:          cell(2),
		Options:       options,
		Correct:       correct,
		Explanation:   cell(8),
		Difficulty:    difficulty,
		DifficultySet: difficulty > 0,
	}, nil
}

func parseSource(exam, board, year string) (actions.SourceInput, error) {
	if i := slices.IndexFunc(models.SourceExams, func(e string) bool { return strings.EqualFold(e, exam) }); i >= 0 {
		exam = models.SourceExams[i]
	} else {
		return actions.SourceInput{}, fmt.Errorf("exam must be one of %s, got %q", strings.Join(models.SourceExams, ", "), exam)
	}
	if board != "" {
		i := slices.IndexFunc(models.Boards, func(b string) bool { return strings.EqualFold(b, board) })
		if i < 0 {
			return actions.SourceInput{}, fmt.Errorf("board must be one of %s, got %q", strings.Join(models.Boards, ", "), board)
		}
		board = models.Boards[i]
	}
	y, err := strconv.Atoi(strings.TrimSuffix(year, ".0"))
	if err != nil {
		return actions.SourceInput{}, fmt.Errorf("year must be a number like 2023, got %q", year)
	}

	return actions.SourceInput{Exam: exam, Board: board, Year: y}, nil
}

func blank(record []string) bool {
	return !slices.ContainsFunc(record, func(c string) bool { return strings.TrimSpace(c) != "" })
}

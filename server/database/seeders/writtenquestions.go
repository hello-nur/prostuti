package seeders

import (
	"context"
	"embed"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand/v2"
	"path"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/models"
)

// writtenFiles hold the questions written for a chapter, as subject/chapter.txt. A blank line ends a question. Each starts
// with "# mcq" or "# cq" and its difficulty, then the Bangla version. A line with "---" and the English version may follow.
// A question from real admission tests names them, each with the first year of its session, such as 2020 for 2020-21:
//
//	# mcq 3
//	@ MBBS 2020, BDS 2017
//	the question, on one or more lines
//	* the right option
//	- a wrong option (three of them)
//	= the explanation
//
//	# cq 3
//	the situation
//	? a part's question (four parts for 1, 2, 3 and 4 marks, or in maths three for 2, 4 and 4)
//	> its model answer, on one or more lines
//
//go:embed data/questions data/bangla_tutor data/medical_admission
var writtenFiles embed.FS

// writtenSource is a folder of these files. Its note begins the source note of every question in it, so the ones from
// one source can be found, or hidden, together.
type writtenSource struct {
	folder, note string
	origin       models.Origin
}

var writtenSources = []writtenSource{
	{"data/questions", "Written by Claude from the chapter text", models.FromAI},
	// Picked and reworded from the dataset of Ifti et al., which its licence allows with the credit on the terms page.
	{"data/bangla_tutor", "SSC-BanglaTutor, CC BY 4.0, doi.org/10.17632/krn9bzypsn.2", models.FromImport},
	// Past MBBS, BDS and AFMC questions picked and corrected from the dataset of Sultana et al., with explanations written
	// for this site. Its licence allows that with the credit on the terms page.
	{"data/medical_admission", "BanglaMedQA, CC BY-SA 4.0, huggingface.co/datasets/ajwad-abrar/BanglaMedQA", models.FromImport},
}

// WrittenQuestion is one question of these files.
type WrittenQuestion struct {
	Subject string
	Chapter int
	Input   actions.QuestionInput
}

// ReadWrittenQuestions reads every file and reports the first question that is not complete.
func ReadWrittenQuestions() ([]WrittenQuestion, error) {
	var all []WrittenQuestion
	for _, source := range writtenSources {
		questions, err := source.read()
		if err != nil {
			return nil, err
		}
		all = append(all, questions...)
	}

	return all, nil
}

func (s writtenSource) read() ([]WrittenQuestion, error) {
	var all []WrittenQuestion
	err := fs.WalkDir(writtenFiles, s.folder, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		chapter, err := strconv.Atoi(strings.TrimSuffix(path.Base(file), ".txt"))
		if err != nil {
			return fmt.Errorf("%s is not named chapter.txt", file)
		}
		body, err := writtenFiles.ReadFile(file)
		if err != nil {
			return err
		}
		for i, block := range strings.Split(strings.TrimSpace(string(body)), "\n\n") {
			in, err := readWritten(block)
			if err != nil {
				return fmt.Errorf("%s, question %d: %w", file, i+1, err)
			}
			in.Origin, in.SourceNote = s.origin, fmt.Sprintf("%s · %x", s.note, stemHash(in.Stem))
			all = append(all, WrittenQuestion{path.Base(path.Dir(file)), chapter, in})
		}
		return nil
	})

	return all, err
}

type writtenSide struct {
	stem, explanation string
	options           []string
	right             int
	parts             []models.TranslatedPart
}

func readWritten(block string) (actions.QuestionInput, error) {
	head, rest, _ := strings.Cut(block, "\n")
	fields := strings.Fields(head)
	if len(fields) != 3 || fields[0] != "#" {
		return actions.QuestionInput{}, fmt.Errorf("want \"# mcq 3\" or \"# cq 3\", got %q", head)
	}
	kind := models.QuestionType(fields[1])
	difficulty, err := strconv.Atoi(fields[2])
	if err != nil {
		return actions.QuestionInput{}, err
	}
	var exams []actions.SourceInput
	if line, after, ok := strings.Cut(rest, "\n"); ok && strings.HasPrefix(line, "@ ") {
		if exams, err = readExams(line[2:]); err != nil {
			return actions.QuestionInput{}, err
		}
		rest = after
	}
	first, second, both := strings.Cut(rest, "\n---\n")
	bn, en := readSide(first), readSide(second)
	sides := []writtenSide{bn}
	if both {
		sides = append(sides, en)
	}
	for _, s := range sides {
		if s.stem == "" || kind == models.MCQ && (len(s.options) != 4 || s.right < 0 || s.explanation == "") || kind == models.CQ && models.CQPartMarks[len(s.parts)] == nil {
			return actions.QuestionInput{}, fmt.Errorf("incomplete: %q", s.stem)
		}
	}
	if both && kind == models.MCQ && bn.right != en.right {
		return actions.QuestionInput{}, fmt.Errorf("the versions mark different answers: %q", bn.stem)
	}
	in := actions.QuestionInput{Type: kind, Stem: bn.stem, Explanation: bn.explanation, Difficulty: difficulty, Sources: exams}
	tr := actions.TranslationInput{Stem: en.stem, Explanation: en.explanation, Parts: en.parts}
	for i, p := range bn.parts {
		in.Parts = append(in.Parts, actions.PartInput{Prompt: p.Prompt, ModelAnswer: p.ModelAnswer, Marks: models.CQPartMarks[len(bn.parts)][i]})
	}
	if kind == models.MCQ {
		order := []int{0, 1, 2, 3}
		// The combinations of i, ii and iii keep their usual order; other options are mixed, always the same way.
		if !strings.HasPrefix(bn.options[0], "i") {
			order = rand.New(rand.NewPCG(stemHash(bn.stem), 0)).Perm(4)
		}
		for to, from := range order {
			in.Options = append(in.Options, bn.options[from])
			if both {
				tr.Options = append(tr.Options, en.options[from])
			}
			if from == bn.right {
				in.Correct = to
			}
		}
	}
	if both {
		in.Translation = &tr
	}

	return in, in.CheckTranslation()
}

// readExams reads the admission tests a question came in, such as "MBBS 2020, BDS 2017".
func readExams(list string) ([]actions.SourceInput, error) {
	var exams []actions.SourceInput
	for _, exam := range strings.Split(list, ", ") {
		name, year, _ := strings.Cut(exam, " ")
		y, err := strconv.Atoi(year)
		if err != nil || name == "" {
			return nil, fmt.Errorf("want an exam and its year, got %q", exam)
		}
		exams = append(exams, actions.SourceInput{Exam: "Admission", Institution: name, Year: y})
	}

	return exams, nil
}

func readSide(text string) writtenSide {
	s := writtenSide{right: -1}
	var stem []string
	answering := false
	for _, line := range strings.Split(text, "\n") {
		mark, rest, _ := strings.Cut(line, " ")
		switch mark {
		case "*":
			s.right = len(s.options)
			s.options = append(s.options, rest)
		case "-":
			s.options = append(s.options, rest)
		case "=":
			s.explanation = rest
		case "?":
			s.parts = append(s.parts, models.TranslatedPart{Prompt: rest})
		case ">":
			if n := len(s.parts); n > 0 {
				s.parts[n-1].ModelAnswer, answering = rest, true
			}
		default:
			if answering {
				s.parts[len(s.parts)-1].ModelAnswer += "\n" + line
			} else {
				stem = append(stem, line)
			}
		}
	}
	s.stem = strings.TrimSpace(strings.Join(stem, "\n"))

	return s
}

func stemHash(stem string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(stem))

	return h.Sum64()
}

// WrittenQuestions publishes the questions of these files that the database never had. Each keeps a mark in its source
// note, so one that staff rewrote does not come back in its old words.
func WrittenQuestions(ctx context.Context) error {
	questions, err := ReadWrittenQuestions()
	if err != nil {
		return err
	}
	chapters, err := model.Query[models.Chapter]().With("subject").Get(ctx)
	if err != nil {
		return err
	}
	byNumber := map[string]models.Chapter{}
	for _, c := range chapters {
		byNumber[fmt.Sprintf("%s/%d", c.Subject.Slug, c.Number)] = c
	}
	notes, err := db.Table("questions").WhereNotNull("source_note").Pluck[string](ctx, "source_note")
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, n := range notes {
		for _, line := range strings.Split(n, "\n") {
			have[line] = true
		}
	}
	past := map[int64]map[string]int64{}
	for _, q := range questions {
		chapter, ok := byNumber[fmt.Sprintf("%s/%d", q.Subject, q.Chapter)]
		if !ok {
			return fmt.Errorf("unknown chapter %s %d", q.Subject, q.Chapter)
		}
		in := q.Input
		if have[in.SourceNote] {
			continue
		}
		if len(in.Sources) > 0 {
			if past[chapter.SubjectID] == nil {
				if past[chapter.SubjectID], err = bankQuestions(ctx, chapter.SubjectID); err != nil {
					return err
				}
			}
			if id := past[chapter.SubjectID][askedKey(in.Stem, in.Options[in.Correct])]; id != 0 {
				if err := nameExams(ctx, id, in); err != nil {
					return err
				}
				continue
			}
		}
		in.SubjectID, in.ChapterID, in.Status = chapter.SubjectID, chapter.ID, models.Published
		if _, err := actions.CreateQuestion(ctx, in); err != nil {
			return fmt.Errorf("question %q: %w", in.Stem, err)
		}
	}

	return nil
}

func askedKey(stem, answer string) string {
	return ai.Normalize(stem) + "\n" + ai.Normalize(answer)
}

// bankQuestions are a subject's published questions that the AI did not write, by their text and right answer.
func bankQuestions(ctx context.Context, subjectID int64) (map[string]int64, error) {
	rows, err := db.Select[struct {
		ID           int64
		Stem, Answer string
	}](ctx, `select q.id, q.stem, o.text as answer from questions q join question_options o on o.question_id = q.id and o.is_correct
		where q.subject_id = ? and q.type = ? and q.status = ? and q.origin <> ? order by q.id desc`,
		subjectID, models.MCQ, models.Published, models.FromAI)
	if err != nil {
		return nil, fmt.Errorf("load the bank to compare with: %w", err)
	}
	byText := make(map[string]int64, len(rows))
	for _, r := range rows {
		byText[askedKey(r.Stem, r.Answer)] = r.ID
	}

	return byText, nil
}

// nameExams adds the admission tests of in to a question the bank already has in the same words. Its source note gets
// in's as a second line, so exams that staff take off later do not come back.
func nameExams(ctx context.Context, questionID int64, in actions.QuestionInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, s := range in.Sources {
			if _, err := db.Exec(ctx, `insert into question_sources (question_id, exam, institution, year)
				select ?, ?, ?, ? where not exists (select 1 from question_sources where question_id = ? and institution = ? and year = ?)`,
				questionID, s.Exam, s.Institution, s.Year, questionID, s.Institution, s.Year); err != nil {
				return fmt.Errorf("name the exams of question %d: %w", questionID, err)
			}
		}
		_, err := db.Exec(ctx, `update questions set source_note = concat_ws(chr(10), source_note, cast(? as text))
			where id = ? and length(coalesce(source_note, '')) + length(cast(? as text)) < 255`, in.SourceNote, questionID, in.SourceNote)

		return err
	})
}

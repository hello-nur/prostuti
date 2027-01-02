package actions

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
)

// PackHeader is the first line of a question pack: a gzipped file with one JSON object on each line.
type PackHeader struct {
	Pack   string `json:"pack"`
	Title  string `json:"title"`
	Credit string `json:"credit"`
	URL    string `json:"url"`
	// Papers are the past papers the questions came from. They are prepared with their reuse rights still to be decided.
	Papers []PackPaper `json:"papers,omitempty"`
}

// PackPaper is a past paper that a pack holds all or part of. Its name should say so when it is only a part.
type PackPaper struct {
	Exam         string  `json:"exam"`
	Institution  string  `json:"institution"`
	Year         int     `json:"year"`
	Track        string  `json:"track"`
	NameEn       string  `json:"name_en"`
	NameBn       string  `json:"name_bn"`
	NegativeMark float64 `json:"negative_mark"`
	// Hash is the SHA-256 of the file the questions were taken from.
	Hash string `json:"hash"`
}

// PackQuestion is one multiple-choice question of a pack. ID is its number in the pack, so a pack that is uploaded again
// adds only what is new.
type PackQuestion struct {
	ID          string   `json:"id"`
	Subject     string   `json:"s"`
	Chapter     int      `json:"c"`
	Stem        string   `json:"q"`
	Options     []string `json:"o"`
	Answer      int      `json:"a"`
	Explanation string   `json:"e"`
	Difficulty  int      `json:"d"`
	// Check keeps the question from students until the AI has solved it and agrees with its answer.
	Check bool `json:"check"`
	// Doubt says why the answer looks wrong. A question students see goes back to the review queue with it.
	Doubt string `json:"doubt,omitempty"`
	// Was is how an earlier file had the question, when this one corrects its text or answer.
	Was *PackWas `json:"was,omitempty"`
	// Translation is the question in the other version, Bangla or English, with its options in the same order.
	Translation *PackTranslation `json:"t,omitempty"`
	// Exams are the past exams the question came in, each with the question's place on the paper.
	Exams []PackExam `json:"x,omitempty"`
	// Sources are those exams and the board exams noted at the end of the question's text.
	Sources []SourceInput `json:"-"`
}

type PackExam struct {
	Exam        string `json:"exam"`
	Institution string `json:"institution"`
	Year        int    `json:"year"`
	Item        string `json:"item"`
}

type PackTranslation struct {
	Stem    string   `json:"q"`
	Options []string `json:"o"`
}

type PackWas struct {
	Stem    string   `json:"q"`
	Options []string `json:"o"`
	Answer  int      `json:"a"`
}

// maxPack is the largest pack once unzipped, so a small file cannot fill the server's memory.
const maxPack = 200 << 20

var (
	packSlug = regexp.MustCompile(`^[a-z0-9-]{2,40}$`)
	packHash = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

func examFits(institution string, year int) bool {
	return len([]rune(institution)) <= 150 && year >= FirstPaperYear && year <= 2100
}

// ReadPack reads a question pack.
func ReadPack(file io.Reader) (PackHeader, []PackQuestion, error) {
	var header PackHeader
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return header, nil, errors.New("this is not a question pack: a pack is a .jsonl.gz file")
	}
	limited := &io.LimitedReader{R: unzipped, N: maxPack + 1}
	lines := bufio.NewScanner(limited)
	lines.Buffer(nil, 1<<20)

	if !lines.Scan() || json.Unmarshal(lines.Bytes(), &header) != nil || !packSlug.MatchString(header.Pack) ||
		header.Title == "" || header.Credit == "" || len([]rune(header.Title)) > 120 {
		return header, nil, errors.New("this is not a question pack: its first line must give the pack, title and credit")
	}
	if !strings.HasPrefix(header.URL, "https://") {
		return header, nil, errors.New("the pack's url must start with https://")
	}
	for _, p := range header.Papers {
		if !slices.Contains(models.SourceExams, p.Exam) || !examFits(p.Institution, p.Year) || p.Institution == "" ||
			p.NameEn == "" || len([]rune(p.NameEn)) > 200 || len([]rune(p.NameBn)) > 200 || !packHash.MatchString(p.Hash) {
			return header, nil, fmt.Errorf("the pack's paper %q is not complete", p.NameEn)
		}
	}
	var questions []PackQuestion
	for n := 2; lines.Scan(); n++ {
		if len(bytes.TrimSpace(lines.Bytes())) == 0 {
			continue
		}
		var q PackQuestion
		if err := json.Unmarshal(lines.Bytes(), &q); err != nil || q.ID == "" || len(q.ID) > 60 {
			return header, nil, fmt.Errorf("line %d of the pack is not a question", n)
		}
		stem, tags := models.CutBoardTags(q.Subject, q.Stem)
		q.Stem = stem
		if q.Was != nil {
			q.Was.Stem, _ = models.CutBoardTags(q.Subject, q.Was.Stem)
		}
		for _, s := range tags {
			q.Sources = append(q.Sources, SourceInput{Exam: s.Exam, Board: *s.Board, Year: *s.Year})
		}
		for _, x := range q.Exams {
			if !slices.Contains(models.SourceExams, x.Exam) || !examFits(x.Institution, x.Year) || len([]rune(x.Item)) > 40 {
				return header, nil, fmt.Errorf("line %d of the pack names an exam the site does not know", n)
			}
			q.Sources = append(q.Sources, SourceInput{Exam: x.Exam, Institution: x.Institution, Year: x.Year, PaperItem: x.Item})
		}
		questions = append(questions, q)
	}
	if err := lines.Err(); err != nil {
		return header, nil, fmt.Errorf("the pack is damaged: %w", err)
	}
	if limited.N <= 0 {
		return header, nil, errors.New("the pack is too large")
	}
	if len(questions) == 0 {
		return header, nil, errors.New("the pack has no questions")
	}

	return header, questions, nil
}

// PackNote is the source note of a pack's question. It tells which one of the pack it is.
func PackNote(pack models.QuestionPack, id string) string {
	return pack.Title + " · " + id
}

// SubjectQuestions holds the multiple-choice questions a subject has, whatever their status, so a repeat is found among them.
// One that staff turned down stays out for good. The ids are in the bank's order, and a merged question has that of the one kept.
func SubjectQuestions(ctx context.Context, subjectID int64) (*ai.Bank, []int64, error) {
	rows, err := db.Select[struct {
		ID     int64  `db:"id"`
		Stem   string `db:"stem"`
		Answer string `db:"answer"`
	}](ctx, `select coalesce(q.merged_into, q.id) as id, q.stem, coalesce(o.text, '') as answer from questions q
		left join question_options o on o.question_id = q.id and o.is_correct
		where q.subject_id = ? and q.type = ?`, subjectID, models.MCQ)
	if err != nil {
		return nil, nil, fmt.Errorf("load the subject's questions: %w", err)
	}
	asked, ids := make([]ai.Asked, len(rows)), make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
		asked[i] = ai.Asked{Stem: r.Stem, Answer: r.Answer}
	}

	return ai.NewBank(asked), ids, nil
}

// NotePackExams notes on a question the site already had the past exams that a pack says it came in, so it has their badge and
// its place on their papers.
func NotePackExams(ctx context.Context, questionID int64, exams []PackExam) error {
	for _, x := range exams {
		_, err := db.Exec(ctx, `insert into question_sources (question_id, exam, institution, year, paper_item)
			select cast(? as bigint), ?, ?, cast(? as integer), ? where not exists (select 1 from question_sources
				where question_id = ? and exam = ? and institution = ? and year = ? and paper_item is not null)`,
			questionID, x.Exam, x.Institution, x.Year, optional(x.Item), questionID, x.Exam, x.Institution, x.Year)
		if err != nil {
			return fmt.Errorf("note a question's past exams: %w", err)
		}
	}

	return nil
}

// ExplainPackQuestion adds the explanation of a question the pack brought earlier, or sends it to the reviewers when its
// answer is in doubt. It leaves a question alone whose text, answer or explanation staff changed. It reports whether an
// explanation was added.
func ExplainPackQuestion(ctx context.Context, id int64, in PackQuestion) (bool, error) {
	if (in.Explanation == "" && in.Doubt == "") || in.Answer < 0 || in.Answer >= len(in.Options) {
		return false, nil
	}
	same := db.Table("questions").WhereEq("id", id).WhereEq("stem", strings.TrimSpace(in.Stem)).
		WhereRaw("coalesce(explanation, '') = ''").WhereNull("reviewed_by").
		WhereRaw("exists (select 1 from question_options o where o.question_id = questions.id and o.is_correct and o.text = ?)", strings.TrimSpace(in.Options[in.Answer]))
	if in.Doubt != "" {
		_, err := same.WhereIn("status", []models.QuestionStatus{models.Published, models.Draft}).
			Update(ctx, db.Values{"status": models.InReview, "examiner_note": Shorten(in.Doubt, 500), "updated_at": date.Now(ctx)})
		if err != nil {
			return false, fmt.Errorf("doubt a pack's question: %w", err)
		}
		return false, nil
	}
	changed, err := same.Update(ctx, db.Values{"explanation": strings.TrimSpace(in.Explanation), "updated_at": date.Now(ctx)})
	if err != nil {
		return false, fmt.Errorf("explain a pack's question: %w", err)
	}

	return changed > 0, nil
}

// CorrectPackQuestion gives a question the pack brought earlier its corrected text and answer. It leaves a question alone that
// staff reviewed or changed, and reports whether it was corrected. An explanation of another answer goes.
func CorrectPackQuestion(ctx context.Context, id int64, in PackQuestion) (bool, error) {
	if in.Was == nil || in.Answer < 0 || in.Answer >= len(in.Options) {
		return false, nil
	}
	corrected := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		found, err := model.Query[models.Question]().
			WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
				return q.OrderBy("position")
			}).
			WhereEq("id", id).WhereEq("stem", strings.TrimSpace(in.Was.Stem)).WhereNull("reviewed_by").LockForUpdate().Get(ctx)
		if err != nil {
			return fmt.Errorf("find the question to correct: %w", err)
		}
		if len(found) != 1 || !sameOptions(found[0].Options, *in.Was) || len(in.Options) != len(in.Was.Options) {
			return nil
		}
		q := found[0]
		stem := strings.TrimSpace(in.Stem)
		values := db.Values{"stem": stem, "language": Language(stem + " " + strings.Join(in.Options, " ")), "updated_at": date.Now(ctx)}
		if in.Answer != in.Was.Answer {
			values["explanation"] = nil
		}
		if err := model.Update(ctx, &q, values); err != nil {
			return fmt.Errorf("correct a pack's question: %w", err)
		}
		for i := range q.Options {
			if err := model.Update(ctx, &q.Options[i], db.Values{"text": strings.TrimSpace(in.Options[i]), "is_correct": i == in.Answer}); err != nil {
				return fmt.Errorf("correct a pack's option: %w", err)
			}
		}
		corrected = true

		return nil
	})

	return corrected, err
}

func sameOptions(options []models.QuestionOption, was PackWas) bool {
	if len(options) != len(was.Options) {
		return false
	}
	for i, o := range options {
		if o.Text != strings.TrimSpace(was.Options[i]) || o.IsCorrect != (i == was.Answer) {
			return false
		}
	}

	return true
}

// Shorten cuts a text to at most most letters.
func Shorten(text string, most int) string {
	letters := []rune(strings.TrimSpace(text))

	return strings.TrimSpace(string(letters[:min(len(letters), most)]))
}

// HidePack takes a pack's questions away from students, or gives them back. Questions that wait for a check or were hidden
// for another reason, such as reports, stay as they are.
func HidePack(ctx context.Context, pack *models.QuestionPack, hide bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		var hiddenAt *time.Time
		if hide {
			now := date.Now(ctx)
			hiddenAt = &now
		}
		// The pack comes first: its row makes an import that is under way wait.
		if err := model.Update(ctx, pack, db.Values{"hidden_at": hiddenAt}); err != nil {
			return err
		}
		if hide {
			return HidePublished(ctx, pack.ID)
		}
		_, err := db.Table("questions").WhereEq("pack_id", pack.ID).WhereEq("hidden_with_pack", true).Update(ctx, db.Values{
			"status":           db.Raw("case when status = 'hidden' then 'published' else status end"),
			"hidden_with_pack": false,
		})
		if err != nil {
			return fmt.Errorf("show the pack: %w", err)
		}

		return nil
	})
}

// HidePublished hides the published questions of a hidden pack.
func HidePublished(ctx context.Context, packID int64) error {
	_, err := db.Table("questions").WhereEq("pack_id", packID).WhereEq("status", models.Published).
		Update(ctx, db.Values{"status": models.Hidden, "hidden_with_pack": true})
	if err != nil {
		return fmt.Errorf("hide the pack: %w", err)
	}

	return nil
}

// PackCount is how a pack's questions stand.
type PackCount struct {
	PackID    int64 `json:"pack_id" db:"pack_id"`
	Published int   `json:"published" db:"published"`
	// Waiting are hidden until the AI has solved them, and Doubtful are the ones where its answer was another.
	Waiting  int `json:"waiting" db:"waiting"`
	Doubtful int `json:"doubtful" db:"doubtful"`
}

func PackCounts(ctx context.Context) ([]PackCount, error) {
	counts, err := db.Select[PackCount](ctx, `select pack_id,
			cast(count(*) filter (where status = 'published') as integer) as published,
			cast(count(*) filter (where status = 'draft') as integer) as waiting,
			cast(count(*) filter (where status = 'review') as integer) as doubtful
		from questions where pack_id is not null and merged_into is null group by pack_id`)
	if err != nil {
		return nil, fmt.Errorf("count the packs' questions: %w", err)
	}

	return counts, nil
}

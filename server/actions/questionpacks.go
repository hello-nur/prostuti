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
}

// maxPack is the largest pack once unzipped, so a small file cannot fill the server's memory.
const maxPack = 200 << 20

var packSlug = regexp.MustCompile(`^[a-z0-9-]{2,40}$`)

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
	var questions []PackQuestion
	for n := 2; lines.Scan(); n++ {
		if len(bytes.TrimSpace(lines.Bytes())) == 0 {
			continue
		}
		var q PackQuestion
		if err := json.Unmarshal(lines.Bytes(), &q); err != nil || q.ID == "" || len(q.ID) > 60 {
			return header, nil, fmt.Errorf("line %d of the pack is not a question", n)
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
// One that staff turned down stays out for good.
func SubjectQuestions(ctx context.Context, subjectID int64) (*ai.Bank, error) {
	rows, err := db.Select[struct {
		Stem   string `db:"stem"`
		Answer string `db:"answer"`
	}](ctx, `select q.stem, coalesce(o.text, '') as answer from questions q
		left join question_options o on o.question_id = q.id and o.is_correct
		where q.subject_id = ? and q.type = ?`, subjectID, models.MCQ)
	if err != nil {
		return nil, fmt.Errorf("load the subject's questions: %w", err)
	}
	asked := make([]ai.Asked, len(rows))
	for i, r := range rows {
		asked[i] = ai.Asked{Stem: r.Stem, Answer: r.Answer}
	}

	return ai.NewBank(asked), nil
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

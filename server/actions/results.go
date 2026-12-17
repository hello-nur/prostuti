package actions

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var digits = regexp.MustCompile(`\d+`)

// Rolls finds the roll numbers in a result's text: every number of 5 to 10 digits, once each, in the order they
// appear. Shorter numbers are years, serials and page numbers. Bangla digits count too, since some boards print them.
func Rolls(text string) []string {
	text = strings.Map(func(r rune) rune {
		if r >= '০' && r <= '৯' {
			return '0' + (r - '০')
		}
		return r
	}, text)

	seen := map[string]bool{}
	var rolls []string
	for _, roll := range digits.FindAllString(text, -1) {
		if len(roll) >= 5 && len(roll) <= 10 && !seen[roll] {
			seen[roll] = true
			rolls = append(rolls, roll)
		}
	}

	return rolls
}

// PDFText reads the text of a result PDF. Scanned PDFs have no text; the admin pastes the rolls instead.
func PDFText(f io.ReaderAt, size int64) (text string, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("this PDF could not be read")
		}
	}()

	reader, err := pdf.NewReader(f, size)
	if err != nil {
		return "", fmt.Errorf("this PDF could not be read: %w", err)
	}
	plain, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("this PDF could not be read: %w", err)
	}
	b, err := io.ReadAll(plain)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

// SetRolls replaces the rolls stored for a result.
func SetRolls(ctx context.Context, source *models.ResultSource, rolls []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("result_rolls").WhereEq("result_source_id", source.ID).Delete(ctx); err != nil {
			return err
		}
		for start := 0; start < len(rolls); start += 1000 {
			end := min(start+1000, len(rolls))
			rows := make([]db.Values, 0, end-start)
			for _, roll := range rolls[start:end] {
				rows = append(rows, db.Values{"result_source_id": source.ID, "roll": roll})
			}
			if err := db.Table("result_rolls").Insert(ctx, rows...); err != nil {
				return err
			}
		}

		return model.Update(ctx, source, db.Values{"rolls_count": len(rolls)})
	})
}

// Outcome texts a student sees after checking a roll.
const (
	Passed   = "passed"
	NotFound = "not_found"
)

// CheckRoll looks the roll up in a published result and keeps the check in the student's results.
func CheckRoll(ctx context.Context, user *models.User, source *models.ResultSource, roll string) (string, error) {
	roll = strings.TrimSpace(roll)
	found, err := model.Query[models.ResultRoll]().WhereEq("result_source_id", source.ID).WhereEq("roll", roll).Exists(ctx)
	if err != nil {
		return "", err
	}

	outcome := NotFound
	if found {
		outcome = Passed
	}

	_, _, err = model.UpdateOrCreate[models.SavedResult](ctx,
		db.Values{"user_id": user.ID, "result_source_id": source.ID, "roll": roll},
		db.Values{"title": source.Title, "outcome": outcome})

	return outcome, err
}

// PublishResult makes the result visible to students and tells them with a notice.
func PublishResult(ctx context.Context, source *models.ResultSource, by int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, source, db.Values{"status": models.ExamPublished}); err != nil {
			return err
		}

		body := "The result is out. Open Results and enter your roll number to check it."
		if source.RollsCount == 0 {
			body = "The result is out. Open Results for the official link."
		}
		link := "/results"
		notice := models.Notice{Title: source.Title, Body: body, Link: &link, PublishedAt: new(date.Now(ctx)), CreatedBy: &by}

		return model.Create(ctx, &notice)
	})
}

// VisibleNotices are the published notices meant for everyone or for the student's level.
func VisibleNotices(user *models.User) *model.Builder[models.Notice] {
	q := model.Query[models.Notice]().WhereNotNull("published_at")
	if user.Role == models.StudentRole {
		level := user.LevelSlug()
		q = q.WhereGroup(func(q *model.Builder[models.Notice]) *model.Builder[models.Notice] {
			return q.WhereNull("level").OrWhereEq("level", level)
		})
	}

	return q
}

// UnreadNotices counts the notices published since the student last opened the notice board, on the web or in the
// app. It reads the time from the database, since the other one may have just changed it.
func UnreadNotices(ctx context.Context, user *models.User) (int, error) {
	n, err := VisibleNotices(user).
		WhereRaw("published_at > coalesce((select notices_seen_at from users where id = ?), '-infinity')", user.ID).
		Count(ctx)

	return int(n), err
}

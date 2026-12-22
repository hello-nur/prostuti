package seeders

import (
	"context"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

//go:embed data/board_papers.json
var boardPapersJSON []byte

type BoardPaperSeed struct {
	SourceKey        string                  `json:"source_key"`
	Exam             string                  `json:"exam"`
	Board            string                  `json:"board"`
	Year             int                     `json:"year"`
	Subject          string                  `json:"subject"`
	PaperCode        string                  `json:"paper_code"`
	SourceURL        string                  `json:"source_url"`
	SourceHash       string                  `json:"source_hash"`
	RightsBasis      models.PaperRightsBasis `json:"rights_basis"`
	RightsReference  string                  `json:"rights_reference"`
	RightsVerifiedAt time.Time               `json:"rights_verified_at"`
	Questions        []BoardQuestionSeed     `json:"questions"`
}

type BoardQuestionSeed struct {
	Item        string              `json:"item"`
	Chapter     int                 `json:"chapter"`
	Type        models.QuestionType `json:"type"`
	Stem        string              `json:"stem"`
	Options     []string            `json:"options"`
	Correct     int                 `json:"correct"`
	Parts       []actions.PartInput `json:"parts"`
	Explanation string              `json:"explanation"`
	Difficulty  int                 `json:"difficulty"`
}

func BoardPapers(ctx context.Context) error {
	var papers []BoardPaperSeed
	if err := json.Unmarshal(boardPapersJSON, &papers); err != nil {
		return fmt.Errorf("read board paper seeds: %w", err)
	}

	for i, paper := range papers {
		if err := SeedBoardPaper(ctx, paper); err != nil {
			return fmt.Errorf("board paper seed %d (%s): %w", i+1, paper.SourceKey, err)
		}
	}

	return nil
}

// SeedBoardPaper records verified reuse rights and queues each paper item for content review.
func SeedBoardPaper(ctx context.Context, seed BoardPaperSeed) error {
	if err := validateBoardPaperSeed(&seed); err != nil {
		return err
	}

	subject, err := model.Query[models.Subject]().WhereEq("slug", seed.Subject).First(ctx)
	if err != nil {
		return fmt.Errorf("find subject %s: %w", seed.Subject, err)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		paper, err := findOrCreateQuestionPaper(ctx, seed, subject.ID)
		if err != nil {
			return err
		}

		for _, item := range seed.Questions {
			chapter, err := model.Query[models.Chapter]().
				WhereEq("subject_id", subject.ID).
				WhereRaw(models.AppNumberSQL+" = ?", item.Chapter).
				First(ctx)
			if err != nil {
				return fmt.Errorf("find chapter %s %d: %w", seed.Subject, item.Chapter, err)
			}

			exists, err := model.Query[models.QuestionSource]().
				WhereEq("paper_id", paper.ID).
				WhereEq("paper_item", item.Item).
				Exists(ctx)
			if err != nil {
				return fmt.Errorf("check paper item %s: %w", item.Item, err)
			}
			if exists {
				continue
			}

			kind := item.Type
			if kind == "" {
				kind = models.MCQ
			}
			input := actions.QuestionInput{
				Type: kind, SubjectID: subject.ID, ChapterID: chapter.ID, Stem: item.Stem,
				Options: item.Options, Correct: item.Correct, Parts: item.Parts,
				Explanation: item.Explanation, Difficulty: item.Difficulty, Status: models.InReview,
				Origin: models.FromBoard, Sources: []actions.SourceInput{{
					Exam: seed.Exam, Board: seed.Board, Year: seed.Year, PaperID: paper.ID, PaperItem: item.Item,
				}},
			}
			if err := input.Check(); err != nil {
				return fmt.Errorf("validate item %s: %w", item.Item, err)
			}
			if _, err := actions.CreateQuestion(ctx, input); err != nil {
				return fmt.Errorf("create item %s: %w", item.Item, err)
			}
		}

		return nil
	})
}

func validateBoardPaperSeed(seed *BoardPaperSeed) error {
	seed.SourceKey = strings.TrimSpace(seed.SourceKey)
	seed.Exam = strings.TrimSpace(seed.Exam)
	seed.Board = strings.TrimSpace(seed.Board)
	seed.Subject = strings.ToLower(strings.TrimSpace(seed.Subject))
	seed.PaperCode = strings.TrimSpace(seed.PaperCode)
	seed.SourceURL = strings.TrimSpace(seed.SourceURL)
	seed.SourceHash = strings.ToLower(strings.TrimSpace(seed.SourceHash))
	seed.RightsReference = strings.TrimSpace(seed.RightsReference)
	seed.RightsVerifiedAt = seed.RightsVerifiedAt.UTC().Truncate(time.Microsecond)

	if seed.SourceKey == "" || len(seed.SourceKey) > 120 {
		return fmt.Errorf("source_key must contain 1 to 120 characters")
	}
	if !slices.Contains(models.SourceExams, seed.Exam) {
		return fmt.Errorf("exam %q is not supported", seed.Exam)
	}
	if seed.Exam == "SSC" || seed.Exam == "HSC" {
		if !slices.Contains(models.Boards, seed.Board) {
			return fmt.Errorf("board %q is not supported for %s", seed.Board, seed.Exam)
		}
	}
	if seed.Year < 1990 || seed.Year > 2100 {
		return fmt.Errorf("year %d is outside the supported range", seed.Year)
	}
	if seed.Subject == "" {
		return fmt.Errorf("subject is required")
	}
	if err := validatePaperURL(seed.SourceURL); err != nil {
		return err
	}
	hash, err := hex.DecodeString(seed.SourceHash)
	if err != nil || len(hash) != 32 {
		return fmt.Errorf("source_hash must be a 64-character SHA-256 hex digest")
	}
	switch seed.RightsBasis {
	case models.OpenLicense, models.WrittenPermission, models.PublicDomain, models.RightsHolderOwned:
	default:
		return fmt.Errorf("rights_basis must identify an open license, written permission, public domain, or rights-holder ownership")
	}
	if seed.RightsReference == "" {
		return fmt.Errorf("rights_reference is required")
	}
	if seed.RightsVerifiedAt.IsZero() {
		return fmt.Errorf("rights_verified_at is required")
	}
	if len(seed.Questions) == 0 {
		return fmt.Errorf("paper must contain at least one question")
	}

	seen := map[string]bool{}
	for i := range seed.Questions {
		item := &seed.Questions[i]
		item.Item = strings.TrimSpace(item.Item)
		item.Stem = strings.TrimSpace(item.Stem)
		if item.Item == "" || len(item.Item) > 40 {
			return fmt.Errorf("each question needs a paper item label of at most 40 characters")
		}
		if seen[item.Item] {
			return fmt.Errorf("paper item %q appears more than once", item.Item)
		}
		seen[item.Item] = true
		if item.Chapter < 1 {
			return fmt.Errorf("paper item %s needs a valid chapter number", item.Item)
		}
		if item.Stem == "" {
			return fmt.Errorf("paper item %s needs question text", item.Item)
		}
		if item.Type != "" && item.Type != models.MCQ && item.Type != models.CQ {
			return fmt.Errorf("paper item %s must be an MCQ or CQ", item.Item)
		}
	}

	return nil
}

func findOrCreateQuestionPaper(ctx context.Context, seed BoardPaperSeed, subjectID int64) (*models.QuestionPaper, error) {
	exists, err := model.Query[models.QuestionPaper]().WhereEq("source_key", seed.SourceKey).Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("check source key: %w", err)
	}

	year := seed.Year
	paper := models.QuestionPaper{
		SourceKey: seed.SourceKey, Exam: seed.Exam, Board: optionalPaperText(seed.Board), Year: &year, SubjectID: &subjectID,
		PaperCode: optionalPaperText(seed.PaperCode), SourceURL: seed.SourceURL, SourceHash: seed.SourceHash,
		RightsBasis: seed.RightsBasis, RightsReference: seed.RightsReference,
		RightsStatus: models.PaperRightsAuthorized, RightsVerifiedAt: &seed.RightsVerifiedAt,
	}
	if !exists {
		if err := model.Create(ctx, &paper); err != nil {
			return nil, fmt.Errorf("create source paper: %w", err)
		}

		return &paper, nil
	}

	existing, err := model.Query[models.QuestionPaper]().WhereEq("source_key", seed.SourceKey).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("load source paper: %w", err)
	}
	if !sameQuestionPaper(existing, paper) {
		return nil, fmt.Errorf("source_key %q already exists with different paper or rights metadata", seed.SourceKey)
	}

	return &existing, nil
}

func sameQuestionPaper(a, b models.QuestionPaper) bool {
	return a.SourceKey == b.SourceKey && a.Exam == b.Exam && sameOptionalText(a.Board, b.Board) &&
		sameOptionalInt(a.Year, b.Year) && sameOptionalID(a.SubjectID, b.SubjectID) && sameOptionalText(a.PaperCode, b.PaperCode) &&
		a.SourceURL == b.SourceURL && a.SourceHash == b.SourceHash && a.RightsBasis == b.RightsBasis &&
		a.RightsReference == b.RightsReference && a.RightsStatus == b.RightsStatus &&
		a.RightsVerifiedAt != nil && b.RightsVerifiedAt != nil && a.RightsVerifiedAt.Equal(*b.RightsVerifiedAt)
}

func validatePaperURL(source string) error {
	parsed, err := url.ParseRequestURI(source)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return fmt.Errorf("source_url must be an absolute HTTP or HTTPS URL")
	}

	return nil
}

func optionalPaperText(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func sameOptionalID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func sameOptionalText(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func sameOptionalInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

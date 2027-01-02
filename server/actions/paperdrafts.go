package actions

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrPaperAdded = errors.New("this paper is here already, and its questions are no longer waiting")

// PreparedPaper is a file with a past paper's details and its solved questions.
type PreparedPaper struct {
	SourceKey string `json:"source_key"`
	Exam      string `json:"exam"`
	Board     string `json:"board"`
	Year      int    `json:"year"`
	// Subject is the slug of a paper's one subject. A paper across several has Track, its group's slug, instead.
	Subject         string                    `json:"subject"`
	Track           string                    `json:"track"`
	Institution     string                    `json:"institution"`
	Unit            string                    `json:"unit"`
	NameEn          string                    `json:"name_en"`
	NameBn          string                    `json:"name_bn"`
	PaperCode       string                    `json:"paper_code"`
	DurationMinutes int                       `json:"duration_minutes"`
	NegativeMark    float64                   `json:"negative_mark"`
	SourceURL       string                    `json:"source_url"`
	SourceHash      string                    `json:"source_hash"`
	RightsReference string                    `json:"rights_reference"`
	Questions       []models.PreparedQuestion `json:"questions"`
}

// ReadPreparedPaper reads a prepared paper and checks all of it, so half a paper is never saved.
func ReadPreparedPaper(ctx context.Context, file io.Reader) (*PreparedPaper, error) {
	var p PreparedPaper
	if err := json.NewDecoder(file).Decode(&p); err != nil {
		return nil, errors.New("this is not a prepared paper file")
	}
	source, err := url.ParseRequestURI(p.SourceURL)
	hash, hashErr := hex.DecodeString(p.SourceHash)
	switch {
	case p.SourceKey == "" || len(p.SourceKey) > 120:
		return nil, errors.New("source_key must have 1 to 120 characters")
	case !slices.Contains(models.SourceExams, p.Exam):
		return nil, fmt.Errorf("the exam %q is not known", p.Exam)
	case p.Board != "" && !slices.Contains(models.Boards, p.Board), p.Board == "" && (p.Exam == "SSC" || p.Exam == "HSC"):
		return nil, fmt.Errorf("the board %q is not known", p.Board)
	case p.Exam == "Admission" && p.Institution == "":
		return nil, errors.New("an admission paper needs its university")
	case p.Year < 1990 || p.Year > 2100:
		return nil, errors.New("the year must be from 1990 to 2100")
	case p.DurationMinutes < 0 || p.DurationMinutes > 600 || p.NegativeMark < 0 || p.NegativeMark > 5:
		return nil, errors.New("the time or the negative mark is out of range")
	case err != nil || (source.Scheme != "https" && source.Scheme != "http"):
		return nil, errors.New("source_url must be a web address")
	case hashErr != nil || len(hash) != 32:
		return nil, errors.New("source_hash must be the original file's SHA-256")
	case strings.TrimSpace(p.RightsReference) == "":
		return nil, errors.New("rights_reference must say where the paper came from and who owns it")
	case len(p.Questions) == 0 || len(p.Questions) > 300:
		return nil, errors.New("a paper has 1 to 300 questions")
	}

	seen := map[string]bool{}
	chapters, err := preparedChapters(ctx, p.Questions)
	if err != nil {
		return nil, err
	}
	for i, q := range p.Questions {
		if q.Item == "" || len(q.Item) > 40 || seen[q.Item] {
			return nil, fmt.Errorf("question %d needs a place on the paper that no other question has", i+1)
		}
		seen[q.Item] = true
		if p.Subject != "" && q.Subject != p.Subject {
			return nil, fmt.Errorf("%s is not of the paper's subject", q.Item)
		}
		in := preparedInput(q, chapters[i])
		if err := in.Check(); err != nil {
			return nil, fmt.Errorf("%s: %w", q.Item, err)
		}
	}

	return &p, nil
}

// preparedChapters finds the chapter of each prepared question, in the questions' order.
func preparedChapters(ctx context.Context, questions []models.PreparedQuestion) ([]models.Chapter, error) {
	type place struct {
		subject string
		number  int
	}
	found := map[place]models.Chapter{}
	chapters := make([]models.Chapter, len(questions))
	for i, q := range questions {
		at := place{q.Subject, q.Chapter}
		chapter, ok := found[at]
		if !ok {
			var err error
			chapter, err = model.Query[models.Chapter]().With("subject").
				WhereRaw("subject_id in (select id from subjects where slug = ?)", q.Subject).
				WhereRaw(models.AppNumberSQL+" = ?", q.Chapter).OrderBy("id").First(ctx)
			if db.IsNotFound(err) {
				return nil, fmt.Errorf("%s: there is no chapter %d in the subject %q", q.Item, q.Chapter, q.Subject)
			}
			if err != nil {
				return nil, fmt.Errorf("find the chapter of %s: %w", q.Item, err)
			}
			found[at] = chapter
		}
		chapters[i] = chapter
	}

	return chapters, nil
}

func preparedInput(q models.PreparedQuestion, chapter models.Chapter) QuestionInput {
	return QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: q.Stem, Options: slices.Clone(q.Options),
		Correct: q.Correct, Explanation: q.Explanation, ExaminerNote: Shorten(q.Doubt, 500), Status: models.InReview, Origin: models.FromBoard,
	}
}

// SavePaperDraft records the paper with its rights not confirmed and keeps its questions for staff. The same paper again
// replaces the questions that still wait, and leaves the details staff may have changed.
func SavePaperDraft(ctx context.Context, p *PreparedPaper) (*models.QuestionPaper, error) {
	var paper models.QuestionPaper
	err := db.Transaction(ctx, func(ctx context.Context) error {
		questions := db.JSON[[]models.PreparedQuestion]{V: p.Questions}
		var err error
		paper, err = model.Query[models.QuestionPaper]().WhereEq("source_key", p.SourceKey).First(ctx)
		if err == nil {
			draft, err := model.Query[models.PaperDraft]().WhereEq("paper_id", paper.ID).First(ctx)
			if db.IsNotFound(err) {
				return ErrPaperAdded
			}
			if err != nil {
				return err
			}

			return model.Update(ctx, &draft, db.Values{"questions": questions})
		}
		if !db.IsNotFound(err) {
			return err
		}

		paper = models.QuestionPaper{
			SourceKey: p.SourceKey, Exam: p.Exam, Board: optional(p.Board), Year: &p.Year, Institution: optional(p.Institution),
			Unit: optional(p.Unit), NameEn: optional(p.NameEn), NameBn: optional(p.NameBn), PaperCode: optional(p.PaperCode),
			NegativeMark: p.NegativeMark, SourceURL: p.SourceURL, SourceHash: strings.ToLower(p.SourceHash),
			RightsBasis: models.RightsUnconfirmed, RightsReference: p.RightsReference, RightsStatus: models.PaperRightsPending,
		}
		if p.DurationMinutes > 0 {
			paper.DurationMinutes = &p.DurationMinutes
		}
		if p.Subject != "" {
			subject, err := model.Query[models.Subject]().WhereEq("slug", p.Subject).First(ctx)
			if err != nil {
				return fmt.Errorf("find the subject %s: %w", p.Subject, err)
			}
			paper.SubjectID = &subject.ID
		} else if p.Track != "" {
			track, err := model.Query[models.Track]().WhereEq("slug", p.Track).First(ctx)
			if err != nil {
				return fmt.Errorf("find the group %s: %w", p.Track, err)
			}
			paper.TrackID = &track.ID
		}
		if err := model.Create(ctx, &paper); err != nil {
			return err
		}

		return model.Create(ctx, &models.PaperDraft{PaperID: paper.ID, Questions: questions})
	})
	if err != nil {
		return nil, err
	}

	return &paper, nil
}

// AddPaperDraft moves the paper's waiting questions to the question bank, once its rights are settled. They go to the review
// queue, or with publish straight to students, except those whose answer is in doubt.
func AddPaperDraft(ctx context.Context, paper models.QuestionPaper, by int64, publish bool) (int, error) {
	if !paper.RightsStatus.Usable() {
		return 0, ErrPaperRights
	}
	added := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		draft, err := model.Query[models.PaperDraft]().WhereEq("paper_id", paper.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		chapters, err := preparedChapters(ctx, draft.Questions.V)
		if err != nil {
			return err
		}
		for i, q := range draft.Questions.V {
			in := preparedInput(q, chapters[i])
			in.CreatedBy, in.Sources = &by, []SourceInput{PaperSource(paper, q.Item)}
			if publish && q.Doubt == "" {
				in.Status = models.Published
			}
			if _, err := CreateQuestion(ctx, in); err != nil {
				return fmt.Errorf("%s: %w", q.Item, err)
			}
		}
		added = len(draft.Questions.V)
		_, err = db.Table("paper_drafts").WhereEq("id", draft.ID).Delete(ctx)

		return err
	})

	return added, err
}

// ShownPrepared is a prepared question as staff read it.
type ShownPrepared struct {
	models.PreparedQuestion
	SubjectName string `json:"subject_name"`
	ChapterName string `json:"chapter_name"`
}

// PaperDraftQuestions are the questions that wait on a paper, or none.
func PaperDraftQuestions(ctx context.Context, paperID int64) ([]ShownPrepared, error) {
	draft, err := model.Query[models.PaperDraft]().WhereEq("paper_id", paperID).First(ctx)
	if db.IsNotFound(err) {
		return []ShownPrepared{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load the prepared questions: %w", err)
	}
	chapters, err := preparedChapters(ctx, draft.Questions.V)
	if err != nil {
		return nil, err
	}
	shown := make([]ShownPrepared, len(chapters))
	for i, q := range draft.Questions.V {
		shown[i] = ShownPrepared{PreparedQuestion: q, SubjectName: chapters[i].Subject.NameEn, ChapterName: chapters[i].Name}
	}

	return shown, nil
}

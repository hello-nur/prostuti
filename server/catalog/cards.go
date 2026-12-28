package catalog

import (
	"context"
	"fmt"
	"strings"

	"app/models"
)

type CardOption struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type CardPart struct {
	Label       string  `json:"label"`
	Prompt      string  `json:"prompt"`
	ModelAnswer *string `json:"model_answer"`
	Marks       int     `json:"marks"`
}

// StudyCard is a question with its answer, for study pages where the student reveals the answer themself.
type StudyCard struct {
	ID          int64               `json:"id"`
	Type        models.QuestionType `json:"type"`
	Stem        string              `json:"stem"`
	Image       *string             `json:"image"`
	Subject     string              `json:"subject"`
	SubjectBn   string              `json:"subject_bn"`
	Chapter     string              `json:"chapter"`
	Difficulty  int                 `json:"difficulty"`
	Options     []CardOption        `json:"options"`
	Parts       []CardPart          `json:"parts"`
	Explanation *string             `json:"explanation"`
	Sources     []string            `json:"sources"`
	// PastExams are the same exams as Sources in parts, for a badge in the reader's language.
	PastExams  []models.PastExam `json:"past_exams"`
	BookmarkID *int64            `json:"bookmark_id"`
}

// Card shapes a question loaded with LoadBody for a study page, in the reader's version.
func Card(ctx context.Context, q models.Question, saved map[int64]*int64) StudyCard {
	q = q.In(models.StudyVersion(ctx))
	card := StudyCard{
		ID: q.ID, Type: q.Type, Stem: q.Stem, Image: ImageURL(ctx, q.ImagePath), Difficulty: q.Difficulty,
		Explanation: q.Explanation, BookmarkID: saved[q.ID], Options: []CardOption{}, Parts: []CardPart{}, Sources: []string{},
		PastExams: append([]models.PastExam{}, q.PastExams()...),
	}
	if q.Subject != nil {
		card.Subject, card.SubjectBn = q.Subject.NameEn, q.Subject.NameBn
	}
	if q.Chapter != nil {
		card.Chapter = fmt.Sprintf("%d. %s", q.Chapter.Number, q.Chapter.Name)
	}
	for _, o := range q.Options {
		card.Options = append(card.Options, CardOption{ID: o.ID, Text: o.Text, IsCorrect: o.IsCorrect})
	}
	for _, p := range q.Parts {
		label := models.PartLabel(q.Type, p.Part)
		card.Parts = append(card.Parts, CardPart{Label: label, Prompt: p.Prompt, ModelAnswer: p.ModelAnswer, Marks: p.Marks})
	}
	for _, s := range q.Sources {
		if q.Origin == models.FromAI {
			break
		}
		card.Sources = append(card.Sources, SourceText(s))
	}

	return card
}

// SourceText names where a question appeared, such as "SSC Dhaka Board 2024" or "Admission DU A unit 2023".
func SourceText(s models.QuestionSource) string {
	parts := []string{s.Exam}
	if s.Board != nil {
		parts = append(parts, *s.Board+" Board")
	}
	if s.Institution != nil {
		parts = append(parts, *s.Institution)
	}
	if s.Unit != nil {
		parts = append(parts, *s.Unit+" unit")
	}
	if s.Year != nil {
		parts = append(parts, fmt.Sprint(*s.Year))
	}

	return strings.Join(parts, " ")
}

// PickSubject returns the IDs to search: the chosen subject when it is one of the student's, or all of them.
func PickSubject(subjects []models.Subject, slug string) ([]int64, *models.Subject) {
	ids := make([]int64, 0, len(subjects))
	for i, s := range subjects {
		if s.Slug == slug {
			return []int64{s.ID}, &subjects[i]
		}
		ids = append(ids, s.ID)
	}

	return ids, nil
}

func QuestionIDs(questions []models.Question) []int64 {
	ids := make([]int64, len(questions))
	for i, q := range questions {
		ids[i] = q.ID
	}

	return ids
}

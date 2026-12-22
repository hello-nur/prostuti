package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
)

// TranslationInput is a question's text in the other version. An empty one removes the version.
type TranslationInput struct {
	Stem        string                  `json:"stem"`
	Options     []string                `json:"options"`
	Pairs       []string                `json:"pairs"`
	Parts       []models.TranslatedPart `json:"parts"`
	Explanation string                  `json:"explanation"`
}

func (t *TranslationInput) empty() bool {
	return t.Stem == "" && t.Explanation == "" && strings.Join(t.Options, "") == "" && strings.Join(t.Pairs, "") == "" &&
		!slices.ContainsFunc(t.Parts, func(p models.TranslatedPart) bool { return p.Prompt != "" || p.ModelAnswer != "" })
}

// CheckTranslation tidies the other version and makes sure it matches the question: the other language, and the same
// options, pairs and parts in the same order, because both versions share one answer key.
func (in *QuestionInput) CheckTranslation() error {
	t := in.Translation
	if t == nil {
		return nil
	}
	q := *in
	q.Options, q.Pairs, q.Parts = slices.Clone(in.Options), slices.Clone(in.Pairs), slices.Clone(in.Parts)
	if q.Check() != nil {
		return nil // the question itself is reported first
	}

	t.Stem, t.Explanation = strings.TrimSpace(t.Stem), strings.TrimSpace(t.Explanation)
	for i := range t.Options {
		t.Options[i] = strings.TrimSpace(t.Options[i])
	}
	for i := range t.Pairs {
		t.Pairs[i] = strings.TrimSpace(t.Pairs[i])
	}
	for i := range t.Parts {
		t.Parts[i].Prompt, t.Parts[i].ModelAnswer = strings.TrimSpace(t.Parts[i].Prompt), strings.TrimSpace(t.Parts[i].ModelAnswer)
	}
	if in.Type == models.TrueFalse {
		t.Options = nil
	}
	if t.empty() {
		return nil
	}

	switch q.Type {
	case models.TrueFalse:
		t.Options = q.Options // the pages show True and False in the reader's language
	case models.Order, models.Fill:
		t.Options = slices.DeleteFunc(t.Options, func(o string) bool { return o == "" })
	case models.CQ, models.Structured, models.Writing, models.Speaking:
		t.Options = nil
	}
	if q.Type != models.Match {
		t.Pairs = nil
	}
	if !q.Type.IsWritten() {
		t.Parts = nil
	}

	if t.Stem == "" {
		return errors.New("write the question itself in the other version too")
	}
	if len(t.Options) != len(q.Options) || len(t.Pairs) != len(q.Pairs) || len(t.Parts) != len(q.Parts) {
		return errors.New("the other version needs the same number of options, pairs and parts as the question")
	}
	for i, o := range t.Options {
		if o == "" && q.Options[i] != "" {
			return fmt.Errorf("option %d is empty in the other version", i+1)
		}
	}
	for i, p := range t.Pairs {
		if p == "" {
			return fmt.Errorf("pair %d is not complete in the other version", i+1)
		}
	}
	for i, p := range t.Parts {
		if p.Prompt == "" {
			return fmt.Errorf("part %d has no question in the other version", i+1)
		}
		if p.ModelAnswer == "" && q.Parts[i].ModelAnswer != "" {
			return fmt.Errorf("part %d has no model answer in the other version", i+1)
		}
	}
	other := QuestionInput{Stem: t.Stem, Options: t.Options, Pairs: t.Pairs}
	for _, p := range t.Parts {
		other.Parts = append(other.Parts, PartInput{Prompt: p.Prompt})
	}
	switch language := Language(q.text()); {
	case language == models.BanglaVersion && Language(other.text()) == models.BanglaVersion:
		return errors.New("the question is in Bangla, so write the other version in English")
	case language == models.EnglishVersion && Language(other.text()) == models.EnglishVersion && t.Stem != q.Stem:
		return errors.New("the question is in English, so write the other version in Bangla")
	}

	return nil
}

// saveTranslation keeps, replaces or removes the question's other version. in has passed CheckTranslation.
func saveTranslation(ctx context.Context, q *models.Question, in QuestionInput) error {
	t := in.Translation
	if t == nil {
		return nil
	}
	if t.empty() {
		_, err := db.Table("question_translations").WhereEq("question_id", q.ID).Delete(ctx)
		return err
	}

	old, err := model.Query[models.QuestionTranslation]().WhereEq("question_id", q.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err == nil {
		if err := model.Delete(ctx, &old); err != nil {
			return err
		}
	}
	saved := models.QuestionTranslation{
		QuestionID: q.ID, Language: models.OtherVersion(Language(in.text())), Stem: t.Stem, Explanation: optional(t.Explanation),
		Options: db.JSON[[]string]{V: orEmpty(t.Options)}, Pairs: db.JSON[[]string]{V: orEmpty(t.Pairs)},
		Parts: db.JSON[[]models.TranslatedPart]{V: orEmpty(t.Parts)}, UpdatedBy: in.TranslatedBy,
	}
	if err := model.Create(ctx, &saved); err != nil {
		return fmt.Errorf("save the other version: %w", err)
	}

	return nil
}

func orEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}

// DraftTranslation asks the AI to write the question in its other version, for a person to check and save.
func DraftTranslation(ctx context.Context, q models.Question, userID int64) (TranslationInput, error) {
	client, err := services.AI(ctx)
	if err != nil {
		return TranslationInput{}, err
	}
	text := ai.QuestionText{Stem: q.Stem, Explanation: deref(q.Explanation), Options: []string{}, Pairs: []string{}, Parts: []ai.PartText{}}
	for _, o := range q.Options {
		text.Options = append(text.Options, o.Text)
		if o.MatchText != nil {
			text.Pairs = append(text.Pairs, *o.MatchText)
		}
	}
	for _, p := range q.Parts {
		text.Parts = append(text.Parts, ai.PartText{Prompt: p.Prompt, ModelAnswer: deref(p.ModelAnswer)})
	}
	subject := ""
	if q.Subject != nil {
		subject = q.Subject.NameEn
	}
	got, err := client.Translate(ctx, subject, text, models.OtherVersion(q.Language), &userID)
	if err != nil {
		return TranslationInput{}, err
	}
	out := TranslationInput{Stem: got.Stem, Options: orEmpty(got.Options), Pairs: orEmpty(got.Pairs), Parts: []models.TranslatedPart{}, Explanation: got.Explanation}
	for _, p := range got.Parts {
		out.Parts = append(out.Parts, models.TranslatedPart(p))
	}

	return out, nil
}

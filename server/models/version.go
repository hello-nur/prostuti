package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// The two versions of the curriculum. A student studies in one of them, whatever language the menus are in.
const (
	BanglaVersion  = "bn"
	EnglishVersion = "en"
)

var StudyVersions = []string{BanglaVersion, EnglishVersion}

// englishLevels are the levels NCTB has an English version for: Class 1 to 12. The rest, such as job exams, BCS and
// admission, come in Bangla only. VersionSwitch.tsx keeps the same list.
var englishLevels = []string{"primary", "junior", "ssc", "hsc"}

// LevelHasEnglish reports whether the level with this slug has an English version.
func LevelHasEnglish(level string) bool {
	return slices.Contains(englishLevels, level)
}

// OtherVersion is the version that a question written in language still needs.
func OtherVersion(language string) string {
	if language == EnglishVersion {
		return BanglaVersion
	}

	return EnglishVersion
}

// StudyVersion is the version the signed-in person studies in: Bangla for visitors and background jobs.
func StudyVersion(ctx context.Context) string {
	if auth.ID(ctx) == "" {
		return BanglaVersion
	}
	if user := CurrentUser(ctx); user != nil {
		return user.Version()
	}

	return BanglaVersion
}

// QuestionTranslation is a question's text in the other version. Its options, pairs and parts follow the question's own
// order, so the answer key, statistics and past papers stay on the one question.
type QuestionTranslation struct {
	ID          int64                     `json:"id"`
	QuestionID  int64                     `json:"question_id"`
	Language    string                    `json:"language"`
	Stem        string                    `json:"stem"`
	Options     db.JSON[[]string]         `json:"options"`
	Pairs       db.JSON[[]string]         `json:"pairs"`
	Parts       db.JSON[[]TranslatedPart] `json:"parts"`
	Explanation *string                   `json:"explanation"`
	UpdatedBy   *int64                    `json:"updated_by"`
	CreatedAt   time.Time                 `json:"created_at"`
	UpdatedAt   time.Time                 `json:"updated_at"`
}

type TranslatedPart struct {
	Prompt      string `json:"prompt"`
	ModelAnswer string `json:"model_answer"`
}

// In is the question in the given version. One without that version stays as it was written. The question needs its
// translation loaded, and its options and parts in order.
func (q Question) In(version string) Question {
	if q.Chapter != nil {
		chapter := q.Chapter.In(version)
		q.Chapter = &chapter
	}
	t := q.Translation
	if t == nil || q.Language == version || t.Language != version ||
		len(t.Options.V) != len(q.Options) || len(t.Parts.V) != len(q.Parts) {
		return q
	}

	q.Stem, q.Explanation, q.Language = t.Stem, t.Explanation, t.Language
	q.Options = slices.Clone(q.Options)
	for i := range q.Options {
		q.Options[i].Text = t.Options.V[i]
		if q.Options[i].MatchText != nil && i < len(t.Pairs.V) {
			q.Options[i].MatchText = &t.Pairs.V[i]
		}
	}
	q.Parts = slices.Clone(q.Parts)
	for i, p := range t.Parts.V {
		q.Parts[i].Prompt = p.Prompt
		if q.Parts[i].ModelAnswer != nil && p.ModelAnswer != "" {
			q.Parts[i].ModelAnswer = &p.ModelAnswer
		}
	}

	return q
}

// In is the chapter with its name in the given version, when it has one there.
func (c Chapter) In(version string) Chapter {
	if version == BanglaVersion && c.NameBn != nil {
		c.Name = *c.NameBn
	}
	if version == EnglishVersion && c.NameEn != nil {
		c.Name = *c.NameEn
	}

	return c
}

// BothNames is the chapter's name in the given version, with the other version's name after it when it has one.
func (c Chapter) BothNames(version string) string {
	name, other := c.In(version).Name, c.In(OtherVersion(version)).Name
	if name == other {
		return name
	}

	return name + " (" + other + ")"
}

// ChaptersIn names every chapter in the given version.
func ChaptersIn(version string, chapters []Chapter) []Chapter {
	for i := range chapters {
		chapters[i] = chapters[i].In(version)
	}

	return chapters
}

// ChapterNameSQL is the name of the chapters table called alias in the given version.
func ChapterNameSQL(version, alias string) string {
	column := "name_bn"
	if version == EnglishVersion {
		column = "name_en"
	}

	return "coalesce(" + alias + "." + column + ", " + alias + ".name)"
}

// VersionSQL is true for the rows of the questions table called alias that students of a version see. Its one argument
// is the version.
func VersionSQL(alias string) string {
	return `(` + alias + `.language = ? or ` + alias + `.stem !~ '[A-Za-zঀ-৾]'
		or exists (select 1 from question_translations qt where qt.question_id = ` + alias + `.id and qt.language <> ` + alias + `.language)
		or exists (select 1 from subjects vs where vs.id = ` + alias + `.subject_id and vs.one_version))`
}

// InVersion keeps the questions that students of a version see: those with a text in it, those without words such as
// "2 + 3 = ?", and every question of a subject that both versions share.
func InVersion(q *model.Builder[Question], version string) *model.Builder[Question] {
	return q.WhereRaw(VersionSQL("questions"), version)
}

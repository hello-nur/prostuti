package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ieltsPrompts are starter IELTS Writing Task 2 prompts, so the scoring works before the content team adds more.
var ieltsPrompts = []string{
	"Some people think that young people should spend a year working or travelling before they start university. Others believe they should go straight to higher education. Discuss both views and give your own opinion.",
	"In many cities, more people now work from home than in an office. Do the advantages of this development outweigh the disadvantages?",
	"Many students in developing countries study abroad. What are the reasons for this, and what problems can it cause for their home countries?",
}

// IELTS adds the starter Writing prompts that are missing.
func IELTS(ctx context.Context) error {
	subject, err := model.Query[models.Subject]().WhereEq("slug", actions.IELTSSubject).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).WhereEq("number", 2).First(ctx)
	if err != nil {
		return err
	}
	for _, stem := range ieltsPrompts {
		have, err := model.Query[models.Question]().WhereEq("subject_id", subject.ID).WhereEq("stem", stem).Exists(ctx)
		if err != nil || have {
			if err != nil {
				return err
			}
			continue
		}
		_, err = actions.CreateQuestion(ctx, actions.QuestionInput{
			Type: models.Writing, SubjectID: subject.ID, ChapterID: chapter.ID, Stem: stem, Difficulty: 3,
			Status: models.Published, Origin: models.FromManual, SourceNote: "Prostuti starter IELTS prompt",
		})
		if err != nil {
			return err
		}
	}

	return nil
}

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

// speakingPrompts are starter IELTS Speaking questions for each part, so the speaking partner works before the content
// team adds more.
var speakingPrompts = map[int][]string{
	1: {
		"Let's talk about where you live. Do you live in a house or a flat? What do you like about it?",
		"Do you work or are you a student? What do you enjoy most about it?",
		"How do you usually spend your weekends?",
		"Do you like cooking? Why or why not?",
		"What kind of music do you enjoy, and when do you listen to it?",
		"Do you prefer travelling by bus or by train? Why?",
	},
	2: {
		"Describe a teacher who has influenced you. You should say: who this teacher was, what subject they taught, what they did that was special, and explain why they influenced you. You have one minute to prepare and should speak for one to two minutes.",
		"Describe a place in Bangladesh you would like to visit. You should say: where it is, how you know about it, what you would do there, and explain why you want to visit it. You have one minute to prepare and should speak for one to two minutes.",
		"Describe a skill you learned that took a long time. You should say: what the skill is, when you started learning it, how you learned it, and explain why it took so long. You have one minute to prepare and should speak for one to two minutes.",
	},
	3: {
		"What makes a good teacher, in your opinion?",
		"Do you think online learning will replace classrooms in the future? Why or why not?",
		"How has tourism changed the places people visit in your country?",
		"Should governments spend more on public transport or on roads? Why?",
		"Why do some people find it hard to learn new skills as adults?",
	},
}

// IELTS adds the starter Writing and Speaking prompts that are missing.
func IELTS(ctx context.Context) error {
	if err := speaking(ctx); err != nil {
		return err
	}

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

func speaking(ctx context.Context) error {
	subject, err := model.Query[models.Subject]().WhereEq("slug", actions.SpeakingSubject).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for part, stems := range speakingPrompts {
		chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).WhereEq("number", part).First(ctx)
		if err != nil {
			return err
		}
		for _, stem := range stems {
			have, err := model.Query[models.Question]().WhereEq("subject_id", subject.ID).WhereEq("stem", stem).Exists(ctx)
			if err != nil {
				return err
			}
			if have {
				continue
			}
			_, err = actions.CreateQuestion(ctx, actions.QuestionInput{
				Type: models.Speaking, SubjectID: subject.ID, ChapterID: chapter.ID, Stem: stem, Difficulty: 3,
				Status: models.Published, Origin: models.FromManual, SourceNote: "Prostuti starter IELTS Speaking question",
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

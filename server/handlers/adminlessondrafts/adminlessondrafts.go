// Package adminlessondrafts has the AI write the lessons of chapters that have no text, as drafts for staff to check.
package adminlessondrafts

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
	"app/services"
)

// Store asks for one chapter's lessons.
func Store(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	return order(r, []models.Chapter{chapter}, "chapter", chapter.ID)
}

// StoreAll asks for the lessons of every chapter of a subject that has none.
func StoreAll(r *web.Request) *web.Response {
	subject, err := model.FromRoute[models.Subject](r, "subject")
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := model.Query[models.Chapter]().With("subject").WhereEq("subject_id", subject.ID).OrderBy("number").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return order(r, chapters, "subject", subject.ID)
}

func order(r *web.Request, chapters []models.Chapter, kind string, id int64) *web.Response {
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.ReadsBooks() {
		return web.Invalid("lessons", ai.ErrNoReader.Error())
	}
	ids := make([]int64, len(chapters))
	for i, c := range chapters {
		ids[i] = c.ID
	}
	// A text in either version is left to the people who write it.
	written, err := db.Table("chapter_readings").WhereIn("chapter_id", ids).Pluck[int64](r, "chapter_id")
	if err != nil {
		return web.Fail(err)
	}
	busy, err := db.Table("lesson_drafts").WhereIn("chapter_id", ids).
		WhereIn("status", []models.AIBatchStatus{models.BatchQueued, models.BatchRunning}).Pluck[int64](r, "chapter_id")
	if err != nil {
		return web.Fail(err)
	}
	skip := map[int64]bool{}
	for _, id := range append(written, busy...) {
		skip[id] = true
	}

	asked := 0
	user := models.CurrentUser(r)
	for _, c := range chapters {
		if skip[c.ID] || c.QuestionPages(*c.Subject) == nil {
			continue
		}
		_, err := db.Table("lesson_drafts").Upsert(r, []db.Values{{
			"chapter_id": c.ID, "user_id": user.ID, "status": models.BatchQueued, "error": nil, "tries": 0, "created_at": date.Now(r), "updated_at": date.Now(r),
		}}, []string{"chapter_id"}, []string{"user_id", "status", "error", "tries", "updated_at"})
		if err != nil {
			return web.Fail(err)
		}
		asked++
	}
	if asked == 0 {
		return web.Invalid("lessons", "Nothing to write: each chapter has a text, is being written, or has no pages set in its textbook.")
	}
	if err := actions.Audit(r, "syllabus.lessons_requested", kind, id, map[string]any{"chapters": asked}); err != nil {
		return web.Fail(err)
	}
	if err := jobs.QueueLessons(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("The AI is writing drafts for %d chapters, one after another. Students see nothing until you publish.", asked))

	return web.Back()
}

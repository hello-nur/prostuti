// Package adminbooknotes has the AI read a chapter's pages of the textbook, so questions can be written from them.
package adminbooknotes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/models"
	"app/services"
)

// Store reads the chapter's pages now, whether or not its subject is switched on, and again when they were read before.
func Store(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}
	if !client.ReadsBooks() {
		return web.Invalid("book", ai.ErrNoReader.Error())
	}
	if chapter.QuestionPages(*chapter.Subject) == nil {
		return web.Invalid("book", "Set the chapter's first and last page in the textbook first.")
	}
	if err := jobs.QueueReading(r, chapter); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "ai.book_reading_requested", "chapter", chapter.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The AI is reading the chapter's pages. This takes a few minutes.")

	return web.Back()
}

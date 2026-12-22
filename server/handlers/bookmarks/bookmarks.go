// Package bookmarks keeps the questions a student saved, with their own notes, ready to print as a PDF.
package bookmarks

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/lang"
	"app/models"
)

type SavedCard struct {
	catalog.StudyCard
	Note *string `json:"note"`
}

func Index(r *web.Request) *web.Response {
	marks, err := Saved(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bookmarks/Index", inertia.Props{"bookmarks": marks})
}

// Saved returns the user's bookmarks, newest first, each with its question and note.
func Saved(ctx context.Context, user *models.User) ([]SavedCard, error) {
	marks, err := model.Query[models.Bookmark]().
		WhereEq("user_id", user.ID).
		WithQuery("question", catalog.LoadBody).
		OrderByDesc("id").
		Limit(500).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]SavedCard, 0, len(marks))
	for _, b := range marks {
		if b.Question == nil {
			continue
		}
		card := catalog.Card(ctx, *b.Question, map[int64]*int64{b.QuestionID: &b.ID})
		out = append(out, SavedCard{StudyCard: card, Note: b.Note})
	}

	return out, nil
}

type NewBookmark struct {
	QuestionID int64 `json:"question_id"`
}

func (f *NewBookmark) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.QuestionID, rule.Required, model.Exists[models.Question]()))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBookmark]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := Add(r, models.CurrentUser(r), form.QuestionID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Add saves a question for the user, or returns the bookmark they already have for it.
func Add(ctx context.Context, user *models.User, questionID int64) (*models.Bookmark, error) {
	mark, _, err := model.FirstOrCreate[models.Bookmark](ctx,
		db.Values{"user_id": user.ID, "question_id": questionID},
		db.Values{},
	)

	return &mark, err
}

type Note struct {
	Note *string `json:"note"`
}

func (f *Note) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Max(2000)))
}

func Update(r *web.Request) *web.Response {
	mark, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Note]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &mark, db.Values{"note": form.Note}); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Note saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	mark, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &mark); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func owned(r *web.Request) (models.Bookmark, error) {
	mark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return mark, err
	}

	return mark, auth.Authorize(r, models.EditBookmark(&mark))
}

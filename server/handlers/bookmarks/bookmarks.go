// Package bookmarks keeps the questions a student saved, with their own notes, ready to print as a PDF.
package bookmarks

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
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
	marks, err := SavedPage(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bookmarks/Index", inertia.Props{"bookmarks": marks})
}

// mostPrinted is how many saved questions one print holds.
const mostPrinted = 500

// SavedPage is one page of the signed-in user's bookmarks, or with ?print=1 all of them, to print together.
func SavedPage(r *web.Request) (*pagination.Paginator[SavedCard], error) {
	page := r.Page(20)
	if r.URL.Query().Get("print") == "1" {
		page = r.Page(mostPrinted)
	}
	user := models.CurrentUser(r)
	total, err := model.Query[models.Bookmark]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return nil, err
	}
	marks, err := saved(r, user, page)
	if err != nil {
		return nil, err
	}

	return pagination.New(marks, total, page), nil
}

// Saved returns the user's bookmarks, newest first, each with its question and note.
func Saved(ctx context.Context, user *models.User) ([]SavedCard, error) {
	return saved(ctx, user, pagination.Page{Number: 1, Size: 500})
}

func saved(ctx context.Context, user *models.User, page pagination.Page) ([]SavedCard, error) {
	marks, err := model.Query[models.Bookmark]().
		WhereEq("user_id", user.ID).
		WithQuery("question", catalog.LoadBody).
		OrderByDesc("id").
		Limit(page.Size).
		Offset(page.Offset()).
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
		return Refuse(err)
	}

	return web.Back()
}

// ErrNotNow is why a question cannot be saved: it is not published.
var ErrNotNow = errors.New("this question cannot be saved now")

// Refuse answers a question that Add would not save.
func Refuse(err error) *web.Response {
	if errors.Is(err, ErrNotNow) {
		return web.Invalid("question_id", err.Error())
	}

	return web.Fail(err)
}

// Add saves a question for the user, or returns the bookmark they already have for it.
func Add(ctx context.Context, user *models.User, questionID int64) (*models.Bookmark, error) {
	question, err := model.Find[models.Question](ctx, questionID)
	if err != nil {
		return nil, err
	}
	allowed, err := auth.Can(ctx, models.SaveQuestion(&question))
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrNotNow
	}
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

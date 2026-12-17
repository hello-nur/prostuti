// Package aibatchbookmarks saves every question an AI batch wrote to the reviewer's saved questions, or takes them all out again.
package aibatchbookmarks

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	batch, err := model.FromRoute[models.AIBatch](r, "batch")
	if err != nil {
		return web.Fail(err)
	}

	ids, err := model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).Pluck[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, id := range ids {
			if _, _, err := model.FirstOrCreate[models.Bookmark](ctx, db.Values{"user_id": user.ID, "question_id": id}, db.Values{}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Saved %d questions to your saved questions.", len(ids)))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	batch, err := model.FromRoute[models.AIBatch](r, "batch")
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.Bookmark]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereIn("question_id", model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).Select("id")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Removed this batch's questions from your saved questions.")

	return web.Back()
}

// Package adminquestionpacks adds whole collections of questions that others made and we may use, and hides or shows each
// collection as one.
package adminquestionpacks

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/permissions"
	"app/services"
)

// MaxMB is the largest pack that can be uploaded, in megabytes.
const MaxMB = 50

// lostAfter is how long an import may show no progress before the pack can be uploaded again.
const lostAfter = 10 * time.Minute

type row struct {
	models.QuestionPack
	Counts actions.PackCount `json:"counts"`
}

func Index(r *web.Request) *web.Response {
	if err := publishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/Packs", inertia.Props{
		"packs": inertia.Lazy(packs), "maxMB": MaxMB, "configured": client.Configured(),
	})
}

func packs(ctx context.Context) ([]row, error) {
	list, err := model.Query[models.QuestionPack]().OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := actions.PackCounts(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]row, len(list))
	for i, p := range list {
		rows[i].QuestionPack = p
		for _, c := range counts {
			if c.PackID == p.ID {
				rows[i].Counts = c
			}
		}
	}

	return rows, nil
}

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Extensions("gz"), rule.Max(MaxMB*1024)))
}

// Store takes a pack and queues its import. The same pack uploaded again adds only what is new in it.
func Store(r *web.Request) *web.Response {
	if err := publishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	header, questions, err := actions.ReadPack(file)
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	pack, err := model.Query[models.QuestionPack]().WhereEq("slug", header.Pack).First(r)
	switch {
	case db.IsNotFound(err):
		pack = models.QuestionPack{Slug: header.Pack, Title: header.Title, Credit: header.Credit, URL: header.URL, CreatedBy: &models.CurrentUser(r).ID}
		err = model.Create(r, &pack)
	case err == nil && (pack.Status == models.BatchQueued || pack.Status == models.BatchRunning) && pack.UpdatedAt.After(date.Now(r).Add(-lostAfter)):
		return web.Invalid("file", "This pack is being added now. Wait until it is done.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := form.File.StoreAs(r, storage.From(r), "packs", header.Pack+".jsonl.gz"); err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &pack, db.Values{
		"title": header.Title, "credit": header.Credit, "url": header.URL, "status": models.BatchQueued, "error": nil,
		"total": len(questions), "read": 0, "added": 0, "repeats": 0, "unfit": 0, "explained": 0, "corrected": 0,
	})
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.ImportPack{PackID: pack.ID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "questions.pack_uploaded", "question_pack", pack.ID, map[string]any{"pack": header.Pack, "questions": len(questions)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The questions are being added. This page shows how far it is.")

	return web.Back()
}

type Visibility struct {
	Hidden bool `json:"hidden"`
}

func Update(r *web.Request) *web.Response {
	if err := publishesEverywhere(r); err != nil {
		return web.Fail(err)
	}
	pack, err := model.FromRoute[models.QuestionPack](r, "pack")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Visibility]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.HidePack(r, &pack, form.Hidden); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "questions.pack_visibility", "question_pack", pack.ID, map[string]any{"hidden": form.Hidden}); err != nil {
		return web.Fail(err)
	}
	toast := "Students can see " + pack.Title + " again."
	if form.Hidden {
		toast = "Students no longer see any question of " + pack.Title + "."
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}

// publishesEverywhere stops staff who publish in some subjects only.
func publishesEverywhere(r *web.Request) error {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return err
	}
	if _, everywhere := access.Scopes(permissions.QuestionsPublish); !everywhere {
		return web.Errorf(http.StatusForbidden, "Question packs need the right to publish in every subject.")
	}

	return nil
}

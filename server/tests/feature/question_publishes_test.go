package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

// drafts adds n draft questions to a chapter.
func drafts(t *testing.T, client *laraveltest.Client, chapter models.Chapter, n int) []int64 {
	t.Helper()
	ids := make([]int64, n)
	for i := range ids {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Type: models.MCQ, Stem: fmt.Sprintf("Bulk question %d?", i),
			Options: []string{"a", "b", "c", "d"}, Status: models.Draft, Origin: models.FromImport,
		})
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = q.ID
	}

	return ids
}

func withStatus(t *testing.T, client *laraveltest.Client, ids []int64, status models.QuestionStatus) int {
	t.Helper()
	n, err := model.Query[models.Question]().WhereIn("id", ids).WhereEq("status", status).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return int(n)
}

func lastPublish(t *testing.T, client *laraveltest.Client) models.QuestionPublish {
	t.Helper()
	p, err := model.Query[models.QuestionPublish]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func TestStaffPublishEveryMatchAndUndoIt(t *testing.T) {
	client := tests.New(t)
	queue := queuetest.New(client)
	ctx := client.Context()
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	ids := drafts(t, client, chapter, 205)
	other := drafts(t, client, versionedChapter(t, client, "ssc_bio", 2), 1)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	list := "/admin/questions?status=draft&search=Bulk&chapter_id=" + id(chapter.ID)
	form := url.Values{"status": {"draft"}, "search": {"Bulk"}, "chapter_id": {id(chapter.ID)}}
	as := client.ActingAs(&admin).From(list)

	as.Get(list).AssertOK().AssertProp("publishable.total", 205).AssertProp("publishable.unchecked", 205)
	as.Get("/admin/questions?status=hidden").AssertOK().AssertProp("publishable", nil)
	as.Post("/admin/question-publishes", url.Values{"status": {"rejected"}}).AssertRedirectBackWithErrors("status")
	as.Post("/admin/question-publishes", form).AssertRedirectBackWithoutErrors()
	as.Post("/admin/question-publishes", form).AssertRedirectBackWithErrors("status")
	publish := lastPublish(t, client)
	job := jobs.PublishQuestions{PublishID: publish.ID}
	queue.AssertPushedTimes[jobs.PublishQuestions](1)

	// One step, then a person rejects a question that still waits.
	if more, err := actions.PublishStep(ctx, publish.ID); err != nil || !more {
		t.Fatalf("want more steps, got %v (%v)", more, err)
	}
	as.Get(list).AssertProp("publishes.0.published", 200).AssertProp("publishes.0.waiting", 5).AssertProp("publishes.0.status", "running")
	as.Put("/admin/question-statuses", url.Values{"status": {"rejected"}, "ids[0]": {id(ids[204])}}).AssertRedirectBackWithoutErrors()
	client.Attempt(job).AssertSucceeded()
	if live := withStatus(t, client, ids, models.Published); live != 204 || withStatus(t, client, other, models.Draft) != 1 {
		t.Fatalf("want 204 published and the other chapter left alone, got %d", live)
	}
	reviewed, err := model.Query[models.Question]().WhereIn("id", ids[:204]).WhereNotNull("reviewed_by").Exists(ctx)
	if err != nil || reviewed {
		t.Fatalf("a bulk publish must not say that a person checked the questions (%v)", err)
	}
	as.Get(list).AssertProp("publishes.0.status", "done").AssertProp("publishes.0.skipped", 1)

	// A question that a person confirmed since stays with students.
	if _, err := db.Table("questions").WhereEq("id", ids[0]).Update(ctx, db.Values{"reviewed_by": admin.ID, "reviewed_at": date.Now(ctx)}); err != nil {
		t.Fatal(err)
	}
	undo := fmt.Sprintf("/admin/question-publishes/%d", publish.ID)
	as.Delete(undo).AssertRedirectBackWithoutErrors()
	client.Attempt(job).AssertSucceeded()
	if back := withStatus(t, client, ids, models.Draft); back != 203 || withStatus(t, client, ids[:1], models.Published) != 1 {
		t.Fatalf("want 203 drafts again and the confirmed one kept, got %d", back)
	}
	as.Get(list).AssertProp("publishes.0.status", "undone").AssertProp("publishes.0.undone", 203).AssertProp("publishable.total", 203)
}

func TestABulkPublishStaysInTheReviewersSubjects(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	bio := drafts(t, client, versionedChapter(t, client, "ssc_bio", 1), 2)
	physics := drafts(t, client, versionedChapter(t, client, "ssc_phy", 1), 2)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))
	form := url.Values{"status": {"draft"}, "search": {"Bulk"}}
	client.ActingAs(&reviewer).From("/admin/questions").Post("/admin/question-publishes", form).AssertRedirectBackWithoutErrors()
	publish := lastPublish(t, client)
	client.Attempt(jobs.PublishQuestions{PublishID: publish.ID}).AssertSucceeded()
	if withStatus(t, client, physics, models.Published) != 2 || withStatus(t, client, bio, models.Draft) != 2 {
		t.Fatal("want only the reviewer's subject published")
	}

	// Neither another subject's reviewer nor a student may undo it.
	path := fmt.Sprintf("/admin/question-publishes/%d", publish.ID)
	second := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_bio"}}))
	client.ActingAs(&second).From("/admin/questions").Delete(path).AssertForbidden()
	client.ActingAs(&second).Get("/admin/questions").AssertOK().AssertProp("publishes", []any{})
	student := client.Create(factories.Student)
	client.ActingAs(&student).From("/").Post("/admin/question-publishes", form).AssertForbidden()
}

func TestABulkPublishLeavesOutHiddenPacks(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	versionedChapter(t, client, "ssc_bio", 1)
	pack := addPack(t, client, packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", true))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	list := "/admin/questions?status=draft&pack_id=" + id(pack.ID)
	client.ActingAs(&admin).Get(list).AssertOK().AssertProp("publishable.total", 1)
	client.ActingAs(&admin).From("/admin/question-packs").Put("/admin/question-packs/"+id(pack.ID), url.Values{"hidden": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get(list).AssertOK().AssertProp("questions.total", 1).AssertProp("publishable", nil)
}

package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaffLabelTheImportantChapters(t *testing.T) {
	client := tests.New(t)
	physics := subject(t, client, "ssc_phy")
	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", physics.ID).OrderBy("number").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	path := "/admin/chapters/" + id(chapter.ID)

	client.ActingAs(&student).Put(path, url.Values{"name": {chapter.Name}, "importance": {"2"}}).AssertForbidden()
	as := client.ActingAs(&admin)
	as.From("/admin/syllabus").Put(path, url.Values{"name": {chapter.Name}, "importance": {"3"}}).AssertRedirectBackWithErrors("importance")
	as.From("/admin/syllabus").Put(path, url.Values{"name": {chapter.Name}, "importance": {"2"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.chapter_renamed", "subject_id": chapter.ID, "user_id": admin.ID})

	// Saving only the name keeps the label.
	client.ActingAs(&admin).From("/admin/syllabus").Put(path, url.Values{"name": {"Measurement"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("chapters.0.importance", 2).AssertProp("chapters.1.importance", 0)
}

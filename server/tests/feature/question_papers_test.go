package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/tests"
)

func TestAdminsManageBoardPaperRightsAndAddLinkedQuestions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)

	client.ActingAs(&admin).Get("/admin/question-papers").
		AssertOK().AssertInertia("Admin/QuestionPapers/Index")
	client.ActingAs(&admin).Get("/admin/question-papers/create").
		AssertOK().AssertInertia("Admin/QuestionPapers/Edit")

	paperForm := url.Values{
		"source_key": {"local-ssc-rajshahi-physics-2023"},
		"exam":       {"SSC"}, "board": {"Rajshahi"}, "year": {"2023"},
		"subject_id": {id(chapter.SubjectID)}, "paper_code": {"Physics"},
		"source_url":         {"https://example.test/authorized-paper.pdf"},
		"source_hash":        {strings.Repeat("a", 64)},
		"rights_basis":       {string(models.WrittenPermission)},
		"rights_reference":   {"local permission letter"},
		"rights_status":      {string(models.PaperRightsPending)},
		"rights_verified_at": {""},
	}
	client.ActingAs(&admin).From("/admin/question-papers/create").
		Post("/admin/question-papers", paperForm).
		AssertRedirectContains("/admin/question-papers/")

	paper, err := model.Query[models.QuestionPaper]().
		WhereEq("source_key", "local-ssc-rajshahi-physics-2023").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if paper.RightsStatus != models.PaperRightsPending {
		t.Fatalf("new paper rights should wait for review, got %s", paper.RightsStatus)
	}
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/question-papers/%d", paper.ID)).
		AssertOK().AssertInertia("Admin/QuestionPapers/Show").AssertProp("canAddQuestions", false)

	paperForm.Set("rights_status", string(models.PaperRightsAuthorized))
	paperForm.Set("rights_verified_at", "2026-12-22T12:00")
	client.ActingAs(&admin).From(fmt.Sprintf("/admin/question-papers/%d/edit", paper.ID)).
		Put(fmt.Sprintf("/admin/question-papers/%d", paper.ID), paperForm).
		AssertRedirect(fmt.Sprintf("/admin/question-papers/%d", paper.ID))

	updated, err := model.Find[models.QuestionPaper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.RightsStatus != models.PaperRightsAuthorized || updated.RightsVerifiedAt == nil {
		t.Fatalf("paper rights were not authorized with verification time: %+v", updated)
	}

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/questions/create?paper_id=%d", paper.ID)).
		AssertOK().AssertInertia("Admin/Questions/Edit").
		AssertProp("initialSources.0.paper_id", float64(paper.ID)).
		AssertProp("initialSources.0.board", "Rajshahi")

	question, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem: "A synthetic local fixture question?", Options: []string{"one", "two", "three", "four"},
		Correct: 0, Status: models.Published, Origin: models.FromBoard,
		Sources: []actions.SourceInput{{
			Exam: "SSC", Board: "Rajshahi", Year: 2023, PaperID: paper.ID, PaperItem: "MCQ 1",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("question_sources", db.Values{"question_id": question.ID, "paper_id": paper.ID, "paper_item": "MCQ 1"})
	client.ActingAs(&student).Get("/bank?subject=ssc_phy&board=Rajshahi&year=2023").
		AssertProp("questions.total", 1).
		AssertProp("questions.data.0.sources", []any{"SSC Rajshahi Board 2023"})
}

func TestStaffWithoutPublishPermissionCannotAuthorizePaperRights(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User)
	role := models.Role{Slug: "paper_importer_test", NameEn: "Paper importer"}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.RolePermission{RoleID: role.ID, Permission: permissions.QuestionsImport}); err != nil {
		t.Fatal(err)
	}
	if err := actions.AssignRole(client.Context(), &manager, role.Slug, models.Scope{Subjects: []string{"ssc_phy"}}); err != nil {
		t.Fatal(err)
	}
	chapter := chapterOf(t, client, "ssc_phy", 1)
	paper := models.QuestionPaper{
		SourceKey: "rights-review-test", Exam: "SSC", Board: str("Dhaka"), Year: intRef(2023),
		SubjectID: &chapter.SubjectID, SourceURL: "https://example.test/paper.pdf",
		SourceHash: strings.Repeat("b", 64), RightsBasis: models.WrittenPermission,
		RightsReference: "permission evidence", RightsStatus: models.PaperRightsPending,
	}
	if err := model.Create(client.Context(), &paper); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).From(fmt.Sprintf("/admin/question-papers/%d/edit", paper.ID)).
		Put(fmt.Sprintf("/admin/question-papers/%d", paper.ID), url.Values{
			"source_key": {"rights-review-test"},
			"exam":       {"SSC"}, "board": {"Dhaka"}, "year": {"2023"}, "subject_id": {id(chapter.SubjectID)},
			"source_url": {"https://example.test/paper.pdf"}, "source_hash": {strings.Repeat("b", 64)},
			"rights_basis": {string(models.WrittenPermission)}, "rights_reference": {"tampered evidence"},
			"rights_status": {string(models.PaperRightsPending)}, "rights_verified_at": {""},
		}).AssertForbidden()

	client.ActingAs(&manager).From(fmt.Sprintf("/admin/question-papers/%d/edit", paper.ID)).
		Put(fmt.Sprintf("/admin/question-papers/%d", paper.ID), url.Values{
			"source_key": {"rights-review-test"},
			"exam":       {"SSC"}, "board": {"Dhaka"}, "year": {"2023"}, "subject_id": {id(chapter.SubjectID)},
			"source_url": {"https://example.test/paper.pdf"}, "source_hash": {strings.Repeat("b", 64)},
			"rights_basis": {string(models.WrittenPermission)}, "rights_reference": {"permission evidence"},
			"rights_status": {string(models.PaperRightsAuthorized)}, "rights_verified_at": {"2026-12-22T12:00"},
		}).AssertForbidden()

	persisted, err := model.Find[models.QuestionPaper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.RightsStatus != models.PaperRightsPending || persisted.RightsReference != "permission evidence" {
		t.Fatalf("unauthorized staff changed rights status or evidence: %+v", persisted)
	}
}

func str(value string) *string { return &value }

func intRef(value int) *int { return &value }

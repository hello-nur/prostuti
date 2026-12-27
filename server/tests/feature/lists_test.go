package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func addQuestions(t *testing.T, client *laraveltest.Client, chapter models.Chapter, count int, status models.QuestionStatus) []int64 {
	t.Helper()
	ids := make([]int64, count)
	for i := range ids {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: fmt.Sprintf("Quokka %d eats how many leaves?", i),
			Options: []string{"1", "2", "3", "4"}, Status: status, Origin: models.FromManual,
		})
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = q.ID
	}

	return ids
}

func TestStaffReachEveryQuestionPageByPage(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.SuperAdmin)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	waiting := addQuestions(t, client, chapter, 27, models.InReview)

	review := fmt.Sprintf("/admin/review?subject_id=%d", chapter.SubjectID)
	next := client.ActingAs(&manager).Get(review).AssertOK().AssertProp("questions.total", 27).
		AssertProp("questions.data.0.id", waiting[0]).AssertPropMissing("questions.data.20").Prop[string]("questions.next_page_url")
	client.ActingAs(&manager).Get(next).AssertOK().AssertProp("questions.data.0.id", waiting[20]).
		AssertProp("questions.data.6.id", waiting[26]).AssertProp("filters.subject_id", chapter.SubjectID)

	next = client.ActingAs(&manager).Get("/admin/questions?search=Quokka").AssertOK().AssertProp("questions.total", 27).
		Prop[string]("questions.next_page_url")
	client.ActingAs(&manager).Get(next).AssertOK().AssertProp("questions.total", 27).AssertProp("questions.data.1.id", waiting[0])
}

func TestStudentsTurnThePagesOfTheirSavedQuestionsAndPrintAll(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	for _, q := range addQuestions(t, client, chapterOf(t, client, "ssc_phy", 2), 23, models.Published) {
		if err := model.Create(client.Context(), &models.Bookmark{UserID: student.ID, QuestionID: q}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&student).Get("/bookmarks").AssertProp("bookmarks.total", 23).AssertProp("bookmarks.last_page", 2).
		AssertPropMissing("bookmarks.data.20")
	client.ActingAs(&student).Get("/bookmarks?page=2").AssertProp("bookmarks.data.2.stem", "Quokka 0 eats how many leaves?").
		AssertPropMissing("bookmarks.data.3")
	client.ActingAs(&student).Get("/bookmarks?print=1").AssertProp("bookmarks.data.22.stem", "Quokka 0 eats how many leaves?")
}

func TestBoardPagesReachOlderQuestions(t *testing.T) {
	client := tests.New(t)
	student, teacher := client.Create(factories.Student), client.Create(factories.Staff(models.Teacher))
	physics := subject(t, client, "ssc_phy")
	for i := range 22 {
		err := model.Create(client.Context(), &models.BoardQuestion{
			UserID: student.ID, SubjectID: physics.ID, Body: fmt.Sprintf("Question number %d", i), Status: models.BoardApproved,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	next := client.ActingAs(&student).Get("/ask?subject=ssc_phy").AssertProp("items.total", 22).Prop[string]("items.next_page_url")
	client.ActingAs(&student).Get(next).AssertProp("board.subject", "ssc_phy").AssertProp("items.data.1.body", "Question number 0")
	client.ActingAs(&teacher).Get("/teacher/questions?page=2").AssertProp("items.data.1.body", "Question number 0")
	client.ActingAs(&teacher).Get("/teacher/questions?tab=answered").AssertProp("items.total", 0)
}

func TestListsOnOnePageTurnOnTheirOwn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	for i := range 21 {
		reported, reporter := client.Create(factories.Student), client.Create(factories.Student)
		// A group whose members all left still shows.
		if err := model.Create(client.Context(), &models.StudyGroup{Name: fmt.Sprintf("Group %d", i), OwnerID: reported.ID, InviteCode: fmt.Sprintf("LST%03d", i)}); err != nil {
			t.Fatal(err)
		}
		err := db.Table("user_reports").Insert(client.Context(), db.Values{
			"reported_id": reported.ID, "user_id": reporter.ID, "status": models.UserReportOpen, "created_at": date.Now(client.Context()), "updated_at": date.Now(client.Context()),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	next := client.ActingAs(&admin).Get("/admin/study-groups?page=2").AssertOK().
		AssertProp("groups.data.0.name", "Group 0").AssertProp("groups.data.0.people", []any{}).
		AssertProp("userReports.current_page", 1).Prop[string]("userReports.next_page_url")
	if !strings.Contains(next, "page=2") || !strings.Contains(next, "people=2") {
		t.Fatalf("the reports' next page should keep the groups on theirs, got %q", next)
	}
	client.ActingAs(&admin).Get(next).AssertProp("groups.current_page", 2).AssertProp("userReports.current_page", 2).
		AssertPropMissing("userReports.data.1")
}

func TestTheSyllabusLoadsTheChaptersOfTheOpenSubjectOnly(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	physics := subject(t, client, "ssc_phy")
	chapter := chapterOf(t, client, "ssc_phy", 1)

	page := client.ActingAs(&admin).Get(fmt.Sprintf("/admin/syllabus?subject=%d", physics.ID)).AssertOK()
	for i, s := range page.Prop[[]models.Subject]("subjects") {
		if open := s.ID == physics.ID; open != (len(s.Chapters) > 0) {
			t.Fatalf("subject %d (%s) has %d chapters", i, s.Slug, len(s.Chapters))
		}
		if s.ID == physics.ID && (s.Chapters[0].ID != chapter.ID || *s.ChaptersCount != len(s.Chapters)) {
			t.Fatalf("physics should have its %d chapters, starting with %q, got %d", *s.ChaptersCount, chapter.Name, len(s.Chapters))
		}
	}
}

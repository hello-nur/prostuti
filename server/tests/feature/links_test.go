package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/links"
	"app/models"
	"app/tests"
)

// sealedClient is a client of the site as visitors use it. The other tests keep the numbers in their addresses.
func sealedClient(t *testing.T) (*laraveltest.Client, *links.Sealer) {
	t.Helper()
	client := tests.New(t)
	links.Plain = false
	t.Cleanup(func() { links.Plain = true })

	return client, links.From(client.Context())
}

func TestPagesOpenByTheirLettersAndNotByNumber(t *testing.T) {
	client, seal := sealedClient(t)
	leader, member := client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &member)
	letters := seal.Seal("StudyGroup", group.ID)
	as := client.ActingAs(&member)

	as.Get("/groups/"+letters).AssertOK().AssertProp("group.id", letters).AssertProp("group.owner_id", seal.Seal("User", leader.ID))
	as.Get("/groups").AssertOK().AssertProp("groups.0.id", letters)

	// Counting up finds nothing, even for the group's own members, and the letters of one kind open no other.
	as.Get("/groups/" + id(group.ID)).AssertNotFound()
	as.Get("/groups/" + seal.Seal("Exam", group.ID)).AssertNotFound()
	as.Get("/exams/" + letters).AssertNotFound()
	as.Get("/bookmarks?subject_id=1").AssertNotFound()

	// The letters are not a key: who may open a page is still checked.
	client.ActingAs(&leader).PostJSON("/tests", map[string]any{
		"mode": "practice", "subject_ids": []string{seal.Seal("Subject", chapterOf(t, client, "ssc_phy", 1).SubjectID)}, "count": 5,
	}).AssertOK()
	attempt := latestAttempt(t, client, leader.ID).ID
	as.Get("/tests/" + seal.Seal("Attempt", attempt)).AssertNotFound()
	client.ActingAs(&leader).Get("/tests/"+seal.Seal("Attempt", attempt)).AssertOK().AssertProp("attempt.id", seal.Seal("Attempt", attempt))
}

func TestFormsAndRedirectsUseLetters(t *testing.T) {
	client, seal := sealedClient(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	question, err := model.Query[models.Question]().WhereEq("chapter_id", chapter.ID).WhereEq("status", models.Published).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&student).From("/bookmarks")
	letters := seal.Seal("Question", question.ID)

	as.Post("/bookmarks", url.Values{"question_id": {letters}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("bookmarks", db.Values{"user_id": student.ID, "question_id": question.ID})
	as.Get("/bookmarks").AssertOK().AssertProp("bookmarks.data.0.id", letters)

	res := as.WithoutRedirects().PostJSON("/tests", map[string]any{
		"mode": "practice", "subject_ids": []string{seal.Seal("Subject", chapter.SubjectID)}, "chapter_ids": []string{seal.Seal("Chapter", chapter.ID)}, "count": 5,
	})
	if res.Status >= 400 {
		t.Fatalf("no test started: %d %s", res.Status, res.Body)
	}
	attempt := latestAttempt(t, client, student.ID)
	if to := res.Header.Get("Location"); !strings.HasSuffix(to, "/tests/"+seal.Seal("Attempt", attempt.ID)) {
		t.Errorf("redirected to %q, want the letters of the test", to)
	}

	// Going back never tells anyone the letters of a number they made up.
	res = client.ActingAs(&student).WithoutRedirects().From("/groups/7").Post("/bookmarks", url.Values{"question_id": {letters}})
	if to := res.Header.Get("Location"); strings.Contains(to, seal.Seal("StudyGroup", 7)) {
		t.Errorf("going back told the letters of a number: %q", to)
	}
}

func TestTheAppKeepsNumbersAndGetsLettersForTheWebsite(t *testing.T) {
	client, seal := sealedClient(t)
	student := client.Create(factories.Student)
	for _, to := range []string{"/groups/5", "/exams/5", "/support?ticket=5"} {
		if err := actions.Notify(client.Context(), []int64{student.ID}, actions.Note{Kind: models.NoteAI, TitleEn: to, TitleBn: to, URL: to}); err != nil {
			t.Fatal(err)
		}
	}
	token, err := actions.IssueToken(client.Context(), &student, "test phone")
	if err != nil {
		t.Fatal(err)
	}
	message, err := model.Query[models.InboxMessage]().WhereEq("user_id", student.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// The app opens a group itself and an exam on the website.
	client.NewBrowser().WithToken(token).GetJSON("/api/v1/inbox").AssertOK().
		AssertJSONPath("messages.0.id", message.ID).
		AssertJSONPath("messages.0.url", "/support?ticket="+seal.Seal("SupportTicket", 5)).
		AssertJSONPath("messages.1.url", "/exams/"+seal.Seal("Exam", 5)).
		AssertJSONPath("messages.2.url", "/groups/5")

	res := client.ActingAs(&student).WithoutRedirects().Get("/inbox/" + seal.Seal("InboxMessage", message.ID))
	if to := res.Header.Get("Location"); !strings.HasSuffix(to, "/support?ticket="+seal.Seal("SupportTicket", 5)) {
		t.Errorf("the message opens %q", to)
	}
}

func TestEveryRouteSaysWhatItsNumbersCount(t *testing.T) {
	tests.New(t)
	if missing := links.Undeclared(); len(missing) > 0 {
		t.Errorf("add the parameters of these routes to links/kinds.go: %s", strings.Join(missing, ", "))
	}
}

func TestStaffOpenTheBookPreviewByItsLetters(t *testing.T) {
	client, seal := sealedClient(t)
	admin := client.Create(factories.SuperAdmin)
	chapter := versionedChapter(t, client, "ssc_che", 1)
	letters := seal.Seal("Chapter", chapter.ID)
	as := client.ActingAs(&admin)

	as.Get("/admin/preview/books?group=ssc-science").AssertOK()
	as.Get("/admin/preview/books/ssc_che?group=ssc-science").AssertOK().AssertProp("chapters.0.id", letters)
	as.Get("/admin/preview/subjects/ssc_che?group=ssc-science").AssertOK().AssertProp("chapters.0.id", letters)
	as.Get("/admin/preview/chapter/"+letters+"?group=ssc-science&subject=ssc_che").AssertOK().AssertProp("chapter.id", letters)
}

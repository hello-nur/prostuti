package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func openTicket(t *testing.T, client *laraveltest.Client, user *models.User, message string) *models.SupportTicket {
	t.Helper()
	ticket, err := actions.OpenTicket(client.Context(), user, actions.TicketInput{Category: "app", Message: message})
	if err != nil {
		t.Fatal(err)
	}

	return ticket
}

func TestAReplyToAReportNotifiesTheOtherSide(t *testing.T) {
	client := tests.New(t)
	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	ticket := openTicket(t, client, &student, "The timer froze.")
	page := "/admin/tickets/" + id(ticket.ID)

	client.ActingAs(&support).From(page).Post(page+"/replies", url.Values{"body": {"Fixed, please update."}}).AssertRedirectBackWithoutErrors()
	got := messagesOf(t, client, student.ID)
	if len(got) != 1 || got[0].Kind != models.NoteSupport || *got[0].URL != "/support?ticket="+id(ticket.ID) || got[0].BodyEn != "Prostuti team: Fixed, please update." {
		t.Fatalf("want the student notified of the reply, got %+v", got)
	}
	client.ActingAs(&student).Get("/dashboard").AssertProp("auth.user.unread_inbox", 1)
	// The page with the answer clears it, on the same visit.
	client.ActingAs(&student).Get("/support").AssertOK().AssertProp("auth.user.unread_inbox", 0)

	client.ActingAs(&student).From("/support").Post("/support/"+id(ticket.ID)+"/replies", url.Values{"body": {"Still frozen."}}).AssertRedirectBackWithoutErrors()
	got = messagesOf(t, client, support.ID)
	if len(got) != 2 || got[1].Kind != models.NoteStaff || *got[1].URL != page || got[1].BodyEn != "The app or website is not working: Still frozen." {
		t.Fatalf("want support notified of the report and the answer, got %+v", got)
	}
	client.ActingAs(&support).Get("/admin").AssertProp("auth.user.unread_inbox", 1)
	client.ActingAs(&support).Get(page).AssertOK().AssertProp("auth.user.unread_inbox", 0)
}

func TestMessagesReachWhoeverAnswersThemUntilOneDoes(t *testing.T) {
	client := tests.New(t)
	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	owner := client.Create(factories.WithRole(models.SuperAdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	unread := func(u models.User, want int) {
		t.Helper()
		if n, err := actions.UnreadInbox(client.Context(), u.ID); err != nil || n != want {
			t.Fatalf("want %d unread for %s, got %d (%v)", want, u.Name, n, err)
		}
	}

	// The warning that AI does not work opens the form with its topic picked.
	client.ActingAs(&student).Get("/support?category=ai&page=/ai-practice").AssertOK().AssertProp("category", "ai").AssertProp("page", "/ai-practice")
	client.ActingAs(&student).Post("/support", url.Values{"category": {"ai"}, "message": {"My Groq key does not work."}, "page": {"/ai-practice"}}).AssertRedirect("/support")
	unread(support, 1)
	unread(owner, 1)
	unread(reviewer, 0)
	unread(student, 0)

	// One answer clears it for everyone, and then only the person it is assigned to hears back.
	ticket, err := model.Query[models.SupportTicket]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page := "/admin/tickets/" + id(ticket.ID)
	client.ActingAs(&support).Get(page).AssertOK().AssertProp("reporter.study.own_ai_key", "")
	client.ActingAs(&support).From(page).Post(page+"/replies", url.Values{"body": {"Make a new key and save it."}}).AssertRedirectBackWithoutErrors()
	unread(owner, 0)
	unread(student, 1)
	client.ActingAs(&support).From(page).Put(page, url.Values{"status": {"waiting"}, "assigned_to": {id(support.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).From("/support").Post("/support/"+id(ticket.ID)+"/replies", url.Values{"body": {"It works now."}}).AssertRedirectBackWithoutErrors()
	unread(support, 1)
	unread(owner, 0)
	// The report also waits in the bell's list of work, which does not count it a second time.
	client.ActingAs(&support).Get("/admin").AssertProp("alerts.0.count", 1).AssertProp("alerts.0.new", 0)
	client.ActingAs(&owner).From(page).Put(page, url.Values{"status": {"closed"}}).AssertRedirectBackWithoutErrors()
	unread(support, 0)
}

func TestEveryRoleMarksNotificationsReadAndUnread(t *testing.T) {
	client := tests.New(t)
	users := []models.User{
		client.Create(studentFrom("ssc-science", "Dhaka")),
		client.Create(factories.WithRole(models.TeacherRole, models.Scope{})),
		client.Create(factories.WithRole(models.AdminRole, models.Scope{})),
	}
	other := client.Create(factories.Student)
	for _, u := range users {
		for i := range 2 {
			note := actions.Note{Kind: models.NoteAccount, TitleEn: "Hello", TitleBn: "হ্যালো", BodyEn: "x", BodyBn: "x", URL: "/help", Dedupe: fmt.Sprint("n", i)}
			if err := actions.Notify(client.Context(), []int64{u.ID}, note); err != nil {
				t.Fatal(err)
			}
		}
		list := messagesOf(t, client, u.ID)
		first := "/inbox/" + id(list[0].ID)
		me := client.ActingAs(&u)

		// Looking at the list reads nothing; opening one message reads that one.
		me.Get("/inbox").AssertOK().AssertProp("unread", 2).AssertProp("messages.total", 2)
		me.GetJSON("/bell").AssertOK().AssertJSONPath("unread", 2).AssertJSONCount("messages", 2)
		me.Get(first).AssertRedirect("/help")
		me.Get("/inbox?show=unread").AssertProp("messages.total", 1).AssertProp("auth.user.unread_inbox", 1)
		me.PutJSON(first, map[string]bool{"read": false}).AssertOK().AssertJSONPath("unread", 2)
		me.PutJSON(first, map[string]bool{"read": true}).AssertOK().AssertJSONPath("unread", 1)

		client.ActingAs(&other).Get(first).AssertRedirect("/inbox")
		client.ActingAs(&other).PutJSON(first, map[string]bool{"read": false}).AssertNotFound()
		client.ActingAs(&u).PutJSON("/bell", nil).AssertOK().AssertJSONPath("unread", 0).AssertJSONPath("notices", 0)
	}

	app := tokenBrowser(t, client, &users[0])
	list := messagesOf(t, client, users[0].ID)
	app.PutJSON("/api/v1/inbox/"+id(list[0].ID), map[string]bool{"read": false}).AssertOK().AssertJSONPath("unread", 1)
	app.GetJSON("/api/v1/inbox").AssertOK().AssertJSONPath("unread", 1)
}

func TestTheStaffBellCountsOnlyWorkThatCameAfterItWasRead(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	colleague := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	questions, err := model.Query[models.Question]().OrderBy("id").Limit(3).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	set := func(q models.Question, status models.QuestionStatus) {
		t.Helper()
		if _, err := db.Table("questions").WhereEq("id", q.ID).Update(client.Context(), db.Values{"status": status}); err != nil {
			t.Fatal(err)
		}
	}
	set(questions[0], models.InReview)
	set(questions[1], models.InReview)

	client.ActingAs(&student).GetJSON("/admin/bell").AssertForbidden()
	client.ActingAs(&reviewer).GetJSON("/admin/bell").AssertOK().AssertJSONPath("alerts.0.new", 2)
	// Opening the page an alert leads to reads it.
	client.ActingAs(&reviewer).Get("/admin/review").AssertOK().AssertProp("alerts.0.count", 2).AssertProp("alerts.0.new", 0)
	client.ActingAs(&reviewer).Get("/admin").AssertProp("alerts.0.new", 0)
	client.ActingAs(&colleague).GetJSON("/admin/bell").AssertJSONPath("alerts.0.new", 2)

	// One is done and another arrives: the total is two again, and one of them is new.
	set(questions[0], models.Published)
	client.ActingAs(&reviewer).GetJSON("/admin/bell").AssertJSONPath("alerts.0.count", 1).AssertJSONPath("alerts.0.new", 0)
	set(questions[2], models.InReview)
	client.ActingAs(&reviewer).Get("/admin").AssertProp("alerts.0.count", 2).AssertProp("alerts.0.new", 1)
	client.ActingAs(&reviewer).PutJSON("/admin/bell", nil).AssertOK().AssertJSONPath("alerts.0.new", 0)
	client.ActingAs(&reviewer).Get("/admin/inbox").AssertOK().AssertInertia("Admin/Inbox")
}

func TestATicketShowsItsReportersProfile(t *testing.T) {
	client := tests.New(t)
	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	sylhet := client.Create(factories.WithRole(models.SupportRole, models.Scope{Districts: []string{"Sylhet"}}))
	openTicket(t, client, &student, "An older problem.")
	page := "/admin/tickets/" + id(openTicket(t, client, &student, "A new problem.").ID)

	client.ActingAs(&support).Get(page).AssertOK().
		AssertProp("reporter.id", student.ID).
		AssertProp("reporter.reports", 2).
		AssertProp("reporter.others.0.message", "An older problem.").
		AssertProp("reporter.can_open", true).
		AssertProp("reporter.study.district", "Dhaka").
		AssertProp("reporter.study.track_en", "Science")

	// Staff limited to another district answer the report without the study details.
	client.ActingAs(&sylhet).Get(page).AssertOK().AssertProp("reporter.name", student.Name).
		AssertProp("reporter.can_open", false).AssertProp("reporter.study", nil)
}

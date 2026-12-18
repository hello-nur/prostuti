package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudentsReportAProblemAndFollowTheReplies(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))

	client.ActingAs(&student).Get("/support?page=/tests/12").AssertOK().AssertInertia("Support/Index").AssertProp("page", "/tests/12")
	client.ActingAs(&student).From("/support").Post("/support", url.Values{"category": {"nope"}, "message": {"x"}}).
		AssertRedirectBackWithErrors("category", "message")
	client.ActingAs(&student).Post("/support", url.Values{
		"category": {"exam"}, "message": {"My live exam timer froze."}, "page": {"/tests/12"},
	}).AssertRedirect("/support")
	client.AssertDatabaseHas("support_tickets", db.Values{"user_id": student.ID, "category": "exam", "page": "/tests/12", "status": "open"})
	ticket, err := model.Query[models.SupportTicket]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// The inbox shows it, and the overview counts it as new.
	client.ActingAs(&support).Get("/admin/tickets?status=open").AssertOK().AssertProp("tickets.total", 1)
	client.ActingAs(&support).Get("/admin").AssertOK().AssertProp("stats.new_tickets", 1)

	client.ActingAs(&support).From("/admin/tickets/"+id(ticket.ID)).Post("/admin/tickets/"+id(ticket.ID)+"/replies", url.Values{"body": {"Thanks, fixed now."}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "waiting"})
	client.AssertDatabaseHas("support_ticket_messages", db.Values{"support_ticket_id": ticket.ID, "from_staff": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "support.ticket_replied", "subject_id": ticket.ID})

	client.ActingAs(&student).Get("/support").AssertOK().
		AssertProp("tickets.data.0.status", "waiting").
		AssertProp("tickets.data.0.messages.0.body", "Thanks, fixed now.")

	// The student's answer puts it back in the inbox.
	client.ActingAs(&student).From("/support").Post("/support/"+id(ticket.ID)+"/replies", url.Values{"body": {"Still frozen on my phone."}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "open"})

	client.ActingAs(&support).From("/admin/tickets/"+id(ticket.ID)).Put("/admin/tickets/"+id(ticket.ID), url.Values{
		"status": {"closed"}, "assigned_to": {id(support.ID)},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("support_tickets", db.Values{"id": ticket.ID, "status": "closed", "assigned_to": support.ID})
	client.AssertDatabaseMissing("support_tickets", db.Values{"id": ticket.ID, "closed_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "support.ticket_updated", "subject_id": ticket.ID})
	client.ActingAs(&support).Get("/admin/tickets?assigned=me").AssertOK().AssertProp("tickets.total", 1)
	client.ActingAs(&support).Get("/admin/tickets/"+id(ticket.ID)).AssertOK().AssertProp("ticket.messages.1.body", "Still frozen on my phone.")
}

func TestStudentsSeeOnlyTheirOwnTickets(t *testing.T) {
	client := tests.New(t)
	rahim := client.Create(factories.Student)
	karim := client.Create(factories.Student)

	client.ActingAs(&rahim).Post("/support", url.Values{"category": {"account"}, "message": {"I cannot change my name."}}).AssertRedirect("/support")
	ticket, err := model.Query[models.SupportTicket]().WhereEq("user_id", rahim.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&karim).Get("/support").AssertOK().AssertProp("tickets.total", 0)
	client.ActingAs(&karim).Post("/support/"+id(ticket.ID)+"/replies", url.Values{"body": {"Hi"}}).AssertNotFound()
	client.ActingAs(&karim).GetJSON("/api/v1/support").AssertOK().AssertJSONCount("tickets", 0)
}

func TestOnlySupportStaffOpenTheInboxAndHelpEditor(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))

	client.ActingAs(&student).Get("/admin/tickets").AssertForbidden()
	client.ActingAs(&reviewer).Get("/admin/tickets").AssertForbidden()
	client.ActingAs(&reviewer).Get("/admin/help-articles").AssertForbidden()
	client.ActingAs(&support).Get("/admin/tickets").AssertOK()
	client.ActingAs(&support).Get("/admin/help-articles").AssertOK()

	// A ticket can only be given to someone who answers tickets.
	client.ActingAs(&student).Post("/support", url.Values{"category": {"app"}, "message": {"The app closes itself."}})
	ticket, err := model.Query[models.SupportTicket]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&support).From("/admin/tickets").Put("/admin/tickets/"+id(ticket.ID), url.Values{"status": {"open"}, "assigned_to": {id(reviewer.ID)}}).
		AssertRedirectBackWithErrors("assigned_to")
}

func TestHelpArticlesAreWrittenInBothLanguagesAndShownWhenPublished(t *testing.T) {
	client := tests.New(t)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	article := url.Values{
		"slug": {"forgot-password"}, "category": {"Account"}, "title_en": {"I forgot my password"}, "title_bn": {"পাসওয়ার্ড ভুলে গেছি"},
		"body_en": {"Tap Forgot password on the sign-in page."}, "body_bn": {"সাইন ইন পাতায় পাসওয়ার্ড ভুলে গেছি চাপো।"},
	}

	client.ActingAs(&support).From("/admin/help-articles").Post("/admin/help-articles", url.Values{"slug": {"x"}}).
		AssertRedirectBackWithErrors("title_en", "title_bn", "body_en", "body_bn")
	client.ActingAs(&support).From("/admin/help-articles").Post("/admin/help-articles", article).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "help.article_created"})

	client.Get("/help").AssertOK().AssertInertia("Help").AssertProp("articles", []any{})
	client.GetJSON("/api/v1/help").AssertOK().AssertJSONCount("articles", 0)

	saved, err := model.Query[models.HelpArticle]().WhereEq("slug", "forgot-password").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	article.Set("published", "true")
	client.ActingAs(&support).From("/admin/help-articles").Put("/admin/help-articles/"+id(saved.ID), article).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "help.article_updated", "subject_id": saved.ID})

	client.Get("/help").AssertOK().AssertProp("articles.0.title_bn", "পাসওয়ার্ড ভুলে গেছি")
	client.GetJSON("/api/v1/help").AssertOK().AssertJSONPath("articles.0.slug", "forgot-password")

	client.ActingAs(&support).From("/admin/help-articles").Delete("/admin/help-articles/" + id(saved.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("help_articles", db.Values{"id": saved.ID})
}

func TestTheAppSendsAndListsProblemReports(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	token, err := actions.IssueToken(client.Context(), &student, "test phone")
	if err != nil {
		t.Fatal(err)
	}
	app := client.NewBrowser().WithToken(token)

	app.PostJSON("/api/v1/support", map[string]string{"category": "app"}).AssertUnprocessable()
	app.PostJSON("/api/v1/support", map[string]string{
		"category": "app", "message": "Offline practice will not open.", "page": "practice", "app_version": "2.3.0",
	}).AssertCreated().AssertJSONPath("ticket.status", "open")
	client.AssertDatabaseHas("support_tickets", db.Values{"user_id": student.ID, "page": "practice", "app_version": "2.3.0"})

	app.GetJSON("/api/v1/support").AssertOK().
		AssertJSONCount("tickets", 1).
		AssertJSONPath("tickets.0.message", "Offline practice will not open.").
		AssertJSONPath("categories.0.key", "account")

	ticket, err := model.Query[models.SupportTicket]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	app.PostJSON("/api/v1/support/"+id(ticket.ID)+"/replies", map[string]string{"body": "It works after an update."}).AssertCreated()
	app.GetJSON("/api/v1/support").AssertOK().AssertJSONPath("tickets.0.messages.0.from_staff", false)
	client.NewBrowser().GetJSON("/api/v1/support").AssertUnauthorized()
}

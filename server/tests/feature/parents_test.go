package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestParentsLinkWithTheChildsCodeAndSeeOnlyTheirChildren(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	texts := smstest.New(client)
	child := client.Create(factories.Student)
	if err := model.Update(ctx, &child, db.Values{"name": "Rafi Ahmed"}); err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.Student)
	parent := client.Create(factories.User)
	if err := model.Update(ctx, &parent, db.Values{"phone": "+8801712345678"}); err != nil {
		t.Fatal(err)
	}

	// The child sees their code on the profile page; the app gets the same code.
	code := client.ActingAs(&child).Get("/profile").AssertOK().Prop[string]("parents.code")
	if len(code) != 8 {
		t.Fatalf("parent code = %q", code)
	}
	tokenBrowser(t, client, &child).GetJSON("/api/v1/parent-code").AssertOK().AssertJSONPath("code", code)

	// A wrong code or the parent's own code links nothing.
	client.ActingAs(&parent).From("/parent").Post("/parent/children", url.Values{"code": {"WRONG123"}}).AssertRedirectBackWithErrors("code")
	client.AssertDatabaseCount("guardian_links", 0)
	client.ActingAs(&parent).From("/parent").Post("/parent/children", url.Values{"code": {strings.ToLower(code)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("guardian_links", db.Values{"guardian_id": parent.ID, "student_id": child.ID, "weekly_sms": true})
	client.ActingAs(&parent).From("/parent").Post("/parent/children", url.Values{"code": {code}}).AssertRedirectBackWithErrors("code")

	// The child studies: a finished mock test and a streak day.
	mock := models.Attempt{UserID: child.ID, Mode: models.Mock, Title: "Mock", StartedAt: time.Now(), SubmittedAt: new(time.Now()),
		Settings: db.JSON[models.AttemptSettings]{}}
	if err := model.Create(ctx, &mock); err != nil {
		t.Fatal(err)
	}
	if err := actions.RecordActiveDay(ctx, child.ID, actions.Today(ctx)); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(&parent).Get("/parent").AssertOK().AssertInertia("Parent/Index").
		AssertProp("children.0.name", "Rafi").AssertProp("children.0.group_bn", "বিজ্ঞান").AssertProp("children.0.mocks", 1).AssertProp("children.0.streak", 1)
	body := page.Body
	for _, private := range []string{"Ahmed", *child.Email, other.Name, *other.Email} {
		if strings.Contains(body, private) {
			t.Fatalf("the parent page shows %q", private)
		}
	}
	link, err := model.Query[models.GuardianLink]().WhereEq("guardian_id", parent.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// The private link works without signing in; another parent cannot open this link's settings.
	client.Get("/p/"+link.Token).AssertOK().AssertInertia("Parent/Summary").AssertProp("child.name", "Rafi").
		AssertHeader("X-Robots-Tag", "noindex, nofollow")
	client.Get("/p/not-a-token").AssertNotFound()
	stranger := client.Create(factories.User)
	client.ActingAs(&stranger).From("/parent").Put(fmt.Sprintf("/parent/children/%d", link.ID), url.Values{"sms_language": {"en"}}).AssertNotFound()
	client.ActingAs(&stranger).Get("/parent").AssertOK().AssertProp("children", []any{})

	// The weekly text goes once a week, with the private link.
	if err := actions.SendParentSummaries(ctx); err != nil {
		t.Fatal(err)
	}
	texts.AssertSent(func(m sms.Message) bool {
		return m.To == "+8801712345678" && strings.Contains(m.Text, "Rafi") && strings.Contains(m.Text, "/p/"+link.Token)
	})
	if err := actions.SendParentSummaries(ctx); err != nil {
		t.Fatal(err)
	}
	texts.AssertSentTimes(1)

	// The child can make a new code and remove a parent.
	client.ActingAs(&child).From("/profile").Put("/parent-code", url.Values{}).AssertRedirectBackWithoutErrors()
	if fresh := client.ActingAs(&child).Get("/profile").Prop[string]("parents.code"); fresh == code {
		t.Fatal("the code did not change")
	}
	client.ActingAs(&other).From("/profile").Delete(fmt.Sprintf("/guardians/%d", link.ID)).AssertNotFound()
	client.ActingAs(&child).From("/profile").Delete(fmt.Sprintf("/guardians/%d", link.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("guardian_links", 0)
	client.Get("/p/" + link.Token).AssertNotFound()
}

func TestAnalystsExportSuccessMeasuresWithoutPersonalData(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	if err := model.Update(ctx, &student, db.Values{"phone": "+8801812345678"}); err != nil {
		t.Fatal(err)
	}
	analyst := client.Create(factories.WithRole(models.AnalystRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	if err := actions.RecordMetrics(ctx); err != nil {
		t.Fatal(err)
	}

	for _, period := range []string{"weekly", "daily"} {
		res := client.ActingAs(&analyst).Get("/admin/success/export?period="+period).AssertOK().
			AssertHeader("Content-Type", "text/csv; charset=utf-8")
		body := res.Body
		if !strings.Contains(body, "new_students") {
			t.Fatalf("%s export has no header: %q", period, body)
		}
		for _, private := range []string{student.Name, *student.Email, "8801812345678", "01812345678"} {
			if strings.Contains(body, private) {
				t.Fatalf("%s export contains %q", period, private)
			}
		}
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "analytics.exported", "user_id": analyst.ID})
	client.ActingAs(&reviewer).Get("/admin/success/export").AssertForbidden()
	client.ActingAs(&analyst).From("/admin/success").Get("/admin/success/export?period=yearly").AssertRedirectBackWithErrors("period")
}

func TestAdminsSetTheParentsSummary(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	analyst := client.Create(factories.WithRole(models.AnalystRole, models.Scope{}))
	client.ActingAs(&admin).Get("/admin/parents").AssertOK().AssertInertia("Admin/Parents")
	client.ActingAs(&analyst).Get("/admin/parents").AssertForbidden()
	form := url.Values{"weekly_sms": {"true"}, "max_children": {"3"}, "sms_en": {"{name}: {streak} days."}, "sms_bn": {"{name}: {streak} দিন। {link}"}}
	client.ActingAs(&admin).From("/admin/parents").Put("/admin/parents", form).AssertRedirectBackWithErrors("sms_en")
	form.Set("sms_en", "{name}: {streak} days. {link}")
	client.ActingAs(&admin).From("/admin/parents").Put("/admin/parents", form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.parents_updated", "user_id": admin.ID})
}

func TestParentsOpenTheirOwnAccountFromTheChildsLink(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	child := client.Create(factories.Student)
	code := client.ActingAs(&child).Get("/profile").AssertOK().Prop[string]("parents.code")

	// The link a child sends works without signing in, and the parent never has to pick a class.
	guest := client.NewBrowser()
	guest.Get("/for-parents?code="+strings.ToLower(code)).AssertOK().AssertInertia("Parent/Guide").AssertProp("code", code)
	guest.Get("/register?as=parent").AssertOK().AssertProp("parent", true)
	guest.Post("/register", url.Values{"as": {"parent"}, "name": {"Karima Begum"}, "phone": {"01712345679"}, "password": {"a-good-password"}}).
		AssertRedirect("/parent")
	guest.Get("/parent").AssertOK().AssertProp("code", code)
	guest.Get("/dashboard").AssertRedirect("/parent")
	guest.From("/parent").Post("/parent/children", url.Values{"code": {code}}).AssertRedirectBackWithoutErrors()
	guest.Get("/parent").AssertOK().AssertProp("code", "").AssertProp("children.0.name", strings.Fields(child.Name)[0])

	// Someone who signed up as a student by mistake becomes a parent from the class page; a student does not.
	stranger := client.Create(factories.User)
	client.ActingAs(&stranger).Get("/dashboard").AssertRedirect("/profile/class")
	client.ActingAs(&stranger).Post("/parent/account", url.Values{}).AssertRedirect("/parent")
	stranger, err := model.Find[models.User](ctx, stranger.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&stranger).Get("/dashboard").AssertRedirect("/parent")
	client.ActingAs(&child).Post("/parent/account", url.Values{}).AssertRedirect("/parent")
	saved, err := model.Find[models.User](ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.IsParent {
		t.Fatal("a student with a class was marked as a parent")
	}
}

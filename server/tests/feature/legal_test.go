package feature

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/legal"
	"app/models"
	"app/tests"
)

func TestPrivacyAndTermsArePublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/privacy").AssertOK().AssertInertia("Legal").AssertProp("page", "privacy").AssertProp("text.body_en", legal.BuiltIn("privacy").BodyEn)
	client.Get("/terms").AssertOK().AssertInertia("Legal").AssertProp("page", "terms").AssertProp("text.body_en", legal.BuiltIn("terms").BodyEn)
	// The payment form links to this heading.
	for _, body := range []string{legal.BuiltIn("terms").BodyEn, legal.BuiltIn("terms").BodyBn} {
		if !strings.Contains(body, "{#paid-plans}") {
			t.Error("the terms have no paid-plans heading")
		}
	}
}

func TestTheBuiltInTextsSayTheSameInBothLanguages(t *testing.T) {
	links := regexp.MustCompile(`\]\([^)]+\)`)
	for _, page := range legal.Pages {
		text := legal.BuiltIn(page)
		for _, mark := range []string{"## ", "\n- "} {
			if en, bn := strings.Count(text.BodyEn, mark), strings.Count(text.BodyBn, mark); en != bn {
				t.Errorf("%s has %d of %q in English and %d in Bangla", page, en, mark, bn)
			}
		}
		if en, bn := links.FindAllString(text.BodyEn, -1), links.FindAllString(text.BodyBn, -1); !slices.Equal(en, bn) {
			t.Errorf("%s links to %v in English and %v in Bangla", page, en, bn)
		}
	}
}

func TestAnAdminWritesThePrivacyPolicyAndTerms(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	as := client.ActingAs(&admin).From("/admin/legal")

	as.Get("/admin/legal").AssertOK().AssertInertia("Admin/Legal").AssertProp("pages.privacy.0.built_in", true).AssertProp("pages.terms.0.built_in", true)
	as.Put("/admin/legal", url.Values{"page": {"privacy"}, "body_en": {"First text.\r\n"}, "body_bn": {"প্রথম লেখা।"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("legal_texts", db.Values{"page": "privacy", "body_en": "First text.", "user_id": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "legal.privacy_updated", "user_id": admin.ID})

	visitor := client.NewBrowser()
	visitor.Get("/privacy").AssertOK().AssertProp("text.body_en", "First text.").AssertProp("text.body_bn", "প্রথম লেখা।")
	visitor.Get("/terms").AssertOK().AssertProp("text.body_en", legal.BuiltIn("terms").BodyEn)

	// The same words again are not a new version, so the date readers see stays.
	as.Put("/admin/legal", url.Values{"page": {"privacy"}, "body_en": {"First text."}, "body_bn": {"প্রথম লেখা।"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("legal_texts", 1)

	as.Put("/admin/legal", url.Values{"page": {"privacy"}, "body_en": {"Second text."}}).AssertRedirectBackWithoutErrors()
	visitor.Get("/privacy").AssertProp("text.body_en", "Second text.").AssertProp("text.body_bn", "")
	as.Get("/admin/legal").AssertProp("pages.privacy.0.body_en", "Second text.").AssertProp("pages.privacy.1.body_en", "First text.").
		AssertProp("pages.privacy.1.by", admin.Name).AssertProp("pages.privacy.2.built_in", true)

	as.Put("/admin/legal", url.Values{"page": {"privacy"}, "body_en": {" "}}).AssertRedirectBackWithErrors("body_en")
	as.Put("/admin/legal", url.Values{"page": {"cookies"}, "body_en": {"Text"}}).AssertRedirectBackWithErrors("page")
}

func TestOnlySettingsStaffWriteThePrivacyPolicy(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	student := client.Create(factories.Student)

	for _, user := range []*models.User{&reviewer, &student} {
		client.ActingAs(user).Get("/admin/legal").AssertForbidden()
		client.ActingAs(user).From("/dashboard").Put("/admin/legal", url.Values{"page": {"terms"}, "body_en": {"Mine now."}}).AssertForbidden()
	}
	client.AssertDatabaseCount("legal_texts", 0)
}

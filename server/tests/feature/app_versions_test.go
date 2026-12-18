package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsSetTheAppVersionsTheVersionEndpointReports(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))

	// Older apps read "app"; it stays.
	client.GetJSON("/api/v1/version").AssertOK().
		AssertJSONPath("app", "prostuti").
		AssertJSONPath("latest_version", 0).
		AssertJSONPath("min_version", 0).
		AssertJSONPath("update_url", "https://play.google.com/store/apps/details?id=com.prostuti.app")

	form := url.Values{"latest_version": {"14"}, "latest_name": {"2.3"}, "min_version": {"9"}, "update_url": {"https://play.google.com/store/apps/details?id=com.prostuti.app"}}
	client.ActingAs(&reviewer).From("/admin/app").Put("/admin/app", form).AssertForbidden()
	client.ActingAs(&reviewer).Get("/admin/app").AssertForbidden()
	bad := url.Values{"latest_version": {"5"}, "latest_name": {"1.0"}, "min_version": {"9"}, "update_url": {"https://example.com"}}
	client.ActingAs(&admin).From("/admin/app").Put("/admin/app", bad).AssertRedirectBackWithErrors("min_version")
	client.ActingAs(&admin).From("/admin/app").Put("/admin/app", form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.app_versions_updated", "user_id": admin.ID})

	client.GetJSON("/api/v1/version").AssertOK().
		AssertJSONPath("app", "prostuti").
		AssertJSONPath("latest_version", 14).
		AssertJSONPath("latest_name", "2.3").
		AssertJSONPath("min_version", 9)

	client.ActingAs(&admin).Get("/admin/app").AssertOK().AssertInertia("Admin/App").AssertProp("app.min_version", 9)
}

func TestTheAppReportsCrashesAndScriptErrors(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)

	client.PostJSON("/api/v1/client-errors", map[string]any{
		"kind": "crash", "message": "java.lang.NullPointerException", "stack": "at com.prostuti.app.MainActivity.onCreate",
		"app_version": 12, "version_name": "2.1", "device": "Walton Primo · Android 11",
	}).AssertStatus(201)
	tokenBrowser(t, client, &student).PostJSON("/api/v1/client-errors", map[string]any{
		"kind": "js", "message": strings.Repeat("x", 3000), "source": "app.js:120", "app_version": 12,
	}).AssertStatus(201)
	client.PostJSON("/api/v1/client-errors", map[string]any{"kind": "virus", "message": "?"}).AssertStatus(422)

	client.AssertDatabaseHas("client_errors", db.Values{"kind": "crash", "message": "java.lang.NullPointerException", "app_version": 12, "user_id": nil})
	client.AssertDatabaseHas("client_errors", db.Values{"kind": "js", "user_id": student.ID, "message": strings.Repeat("x", 1000)})
	client.ActingAs(&admin).Get("/admin/app").AssertOK().AssertProp("errors.total", 2).AssertProp("errors.data.1.device", "Walton Primo · Android 11")
	client.ActingAs(&admin).Get("/admin/app?version=13").AssertOK().AssertProp("errors.total", 0)
}

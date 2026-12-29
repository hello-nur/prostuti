package feature_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestErrorAlertsGoOutWhenTheThresholdIsReached(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Freeze()
	saveAlertSettings(t, client, 3, "ops@prostuti.test")

	if err := actions.SendErrorAlerts(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.Travel(5 * time.Minute)
	addServerErrors(t, client, 2)
	addFailedJob(t, client, "job-1")
	client.Travel(time.Second)

	if err := actions.SendErrorAlerts(client.Context()); err != nil {
		t.Fatal(err)
	}

	emails.AssertSentTimes[mail.Message](1)
	emails.AssertSent(func(_ mail.Message, email *mail.Email) bool {
		return email.HasTo("ops@prostuti.test") &&
			strings.Contains(email.Text, "2 server errors and 1 failed jobs") &&
			strings.Contains(email.Text, "প্রস্তুতি")
	})

	client.Travel(5 * time.Minute)
	if err := actions.SendErrorAlerts(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertSentTimes[mail.Message](1)
}

func TestErrorAlertsStayQuietBelowTheThreshold(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	texts := smstest.New(client)
	client.Freeze()
	saveAlertSettings(t, client, 3, "01712345678")

	addServerErrors(t, client, 2)
	client.Travel(time.Second)
	if err := actions.SendErrorAlerts(client.Context()); err != nil {
		t.Fatal(err)
	}

	emails.AssertNothingSent()
	texts.AssertSentTimes(0)
}

func TestErrorAlertsTextAPhoneContact(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	client.Freeze()
	saveAlertSettings(t, client, 1, "01712-345678")

	addServerErrors(t, client, 1)
	client.Travel(time.Second)
	if err := actions.SendErrorAlerts(client.Context()); err != nil {
		t.Fatal(err)
	}

	texts.AssertSent(func(m sms.Message) bool {
		return m.To == "+8801712345678" && strings.Contains(m.Text, "1 server errors")
	})
}

func TestAdminsSetTheAlertThresholdAndContact(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"alert_contact": "not a contact"})).
		AssertInvalid("alert_contact")
	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"alert_threshold": "25", "alert_contact": " 01812345678 "})).
		AssertRedirectBackWithoutErrors()

	saved, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved.AlertThreshold != 25 || saved.AlertContact != "01812345678" {
		t.Fatalf("want threshold 25 and contact 01812345678, got %d and %q", saved.AlertThreshold, saved.AlertContact)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.updated"})
}

func TestTheDashboardShowsDeployBackupAndErrors(t *testing.T) {
	backups := t.TempDir()
	client := tests.New(t, laraveltest.Env(map[string]string{"BACKUP_DIR": backups}))
	admin := client.Create(factories.Staff(models.Admin))

	if err := os.WriteFile(filepath.Join(backups, "prostuti-2026-12-18-0300.dump"), []byte("dump"), 0o600); err != nil {
		t.Fatal(err)
	}
	client.Command("deploy:record --commit=abc1234").AssertSuccessful()
	addServerErrors(t, client, 2)
	addFailedJob(t, client, "job-1")
	if err := db.Table("error_events").Insert(client.Context(), db.Values{
		"method": "GET", "path": "/old", "message": "yesterday", "created_at": client.Now().Add(-25 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin").AssertOK().
		AssertProp("health.last_deploy.kind", "deploy").
		AssertProp("health.last_deploy.commit", "abc1234").
		AssertProp("backup.name", "prostuti-2026-12-18-0300.dump").
		AssertProp("drive_copy", nil).
		AssertProp("health.errors_24h.server_errors", 2).
		AssertProp("health.errors_24h.failed_jobs", 1)

	marker := filepath.Join(backups, "drive-copy")
	copied := time.Date(2026, 12, 18, 3, 31, 0, 0, time.UTC)
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(marker, copied, copied); err != nil {
		t.Fatal(err)
	}
	client.Command("deploy:record --kind=rollback").AssertSuccessful()
	client.ActingAs(&admin).Get("/admin").AssertOK().
		AssertProp("health.last_deploy.kind", "rollback").
		AssertProp("drive_copy", copied.Local().Format(time.RFC3339))
	client.Command("deploy:record --kind=oops").AssertFailed()
}

func saveAlertSettings(t *testing.T, client *laraveltest.Client, threshold int, contact string) {
	t.Helper()
	cfg := settings.Defaults()
	cfg.AlertThreshold = threshold
	cfg.AlertContact = contact
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

func addServerErrors(t *testing.T, client *laraveltest.Client, n int) {
	t.Helper()
	for i := range n {
		if err := db.Table("error_events").Insert(client.Context(), db.Values{
			"method": "GET", "path": fmt.Sprintf("/broken/%d", i), "message": "boom", "created_at": client.Now(),
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func addFailedJob(t *testing.T, client *laraveltest.Client, id string) {
	t.Helper()
	if err := db.Table("failed_jobs").Insert(client.Context(), db.Values{
		"job_id": id, "connection": "database", "queue": "default", "payload": "{}", "error": "boom", "failed_at": client.Now(),
	}); err != nil {
		t.Fatal(err)
	}
}

package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNewStudentsAreOfferedAPlacementTestTheyCanSkip(t *testing.T) {
	client := tests.New(t)
	fillSubject(t, client, "ssc_phy", 12)
	newcomer := client.Create(factories.User)

	client.ActingAs(&newcomer).From("/profile").Put("/profile", url.Values{"name": {"Mitu"}, "track": {"ssc-science"}}).AssertRedirect("/placement")
	newcomer, err := model.Query[models.User]().With("student").Find(client.Context(), newcomer.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&newcomer).Get("/placement").AssertOK().AssertInertia("Placement").
		AssertProp("track.placement_count", 20).AssertProp("last", nil)

	// Skipping is just going on: everything works without it.
	client.ActingAs(&newcomer).Get("/dashboard").AssertOK()
	client.ActingAs(&newcomer).Post("/today", url.Values{})
	if a := latestAttempt(t, client, newcomer.ID); a.Mode != models.Daily {
		t.Fatalf("want the Daily Dose without a placement test, got %s", a.Mode)
	}
	client.AssertDatabaseCount("mastery", 0)
}

func TestThePlacementResultSetsFirstLevels(t *testing.T) {
	client := tests.New(t)
	fillSubject(t, client, "ssc_phy", 12)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Post("/placement", nil)
	test := latestAttempt(t, client, student.ID)
	if test.Mode != models.Placement || test.DeadlineAt == nil || test.Total == 0 || test.Total > 20 {
		t.Fatalf("want a timed placement test of up to 20 questions, got %+v", test)
	}
	if !test.DeadlineAt.Equal(test.StartedAt.Add(10 * 60e9)) {
		t.Fatalf("want 10 minutes, got %v to %v", test.StartedAt, test.DeadlineAt)
	}
	chapters, err := db.Select[int64](client.Context(), `select q.chapter_id from attempt_answers aa join questions q on q.id = aa.question_id
		where aa.attempt_id = ?`, test.ID)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for _, c := range chapters {
		if seen[c] {
			t.Fatalf("want one question per chapter, chapter %d twice", c)
		}
		seen[c] = true
	}
	// Reopening while it runs returns the same test.
	client.ActingAs(&student).Post("/placement", nil).AssertRedirect(fmt.Sprintf("/tests/%d", test.ID))

	answerAll(t, client, &student, test, true)
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", test.ID), nil)
	strong, err := model.Query[models.Mastery]().WhereEq("user_id", student.ID).WhereEq("level", models.Strong).Pluck[int64](client.Context(), "chapter_id")
	if err != nil {
		t.Fatal(err)
	}
	if len(strong) != len(chapters) {
		t.Fatalf("want every chapter answered right placed Strong, got %d of %d", len(strong), len(chapters))
	}
	if got := xpTotal(t, client, student.ID, models.XPLevel); got != 0 {
		t.Fatalf("want no level XP for placed levels, got %d", got)
	}
	phy := subject(t, client, "ssc_phy")
	next, err := actions.NextChapters(client.Context(), student.ID, []int64{phy.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range strong {
		if slices.Contains(next, c) {
			t.Fatalf("want the Daily Dose to start past placed chapters, got %v", next)
		}
	}
	client.ActingAs(&student).Get("/placement").AssertOK().AssertProp("last.id", test.ID)
	client.ActingAs(&student).Get("/progress").AssertOK()
}

func TestContentManagersSizeThePlacementTest(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	fillSubject(t, client, "ssc_phy", 12)
	track := trackOf(t, client, "ssc-science")
	path := fmt.Sprintf("/admin/tracks/%d/placement", track.ID)
	form := url.Values{"placement_count": {"6"}, "placement_minutes": {"4"}}

	client.ActingAs(&reviewer).From("/admin/syllabus").Put(path, form).AssertForbidden()
	client.ActingAs(&manager).From("/admin/syllabus").Put(path, url.Values{"placement_count": {"500"}, "placement_minutes": {"4"}}).AssertRedirectBackWithErrors("placement_count")
	client.ActingAs(&manager).From("/admin/syllabus").Put(path, form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"id": track.ID, "placement_count": 6, "placement_minutes": 4})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.placement_updated", "user_id": manager.ID})

	student := client.Create(factories.Student)
	client.ActingAs(&student).Post("/placement", nil)
	if test := latestAttempt(t, client, student.ID); test.Total != 6 {
		t.Fatalf("want 6 questions, got %d", test.Total)
	}
}

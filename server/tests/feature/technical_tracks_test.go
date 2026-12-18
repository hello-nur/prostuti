package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestTechnicalTracksShareGeneralSubjectsAndOpenOnlyAtTheirTarget(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	cfg := settings.Defaults()
	cfg.StaffTwoFactor, cfg.CoverageTarget = false, 1
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	app := tokenBrowser(t, client, &student)

	technical := []string{"ssc-voc-computer", "ssc-voc-electrical", "ssc-voc-mechanics", "hsc-voc-computer", "hsc-voc-electrical",
		"hsc-bm", "diploma-computer", "diploma-civil", "diploma-electrical", "diploma-mechanical"}
	for _, slug := range technical {
		client.AssertDatabaseHas("tracks", db.Values{"slug": slug, "active": false})
	}
	got := trackSlugs(t, app.GetJSON("/api/v1/catalog").AssertOK().JSON[map[string]any]())
	if slices.ContainsFunc(got, func(s string) bool { return slices.Contains(technical, s) }) {
		t.Fatalf("hidden technical groups are in the catalog: %v", got)
	}

	// Every diploma technology starts with the same general subjects, and SSC (Vocational) shares SSC's books.
	for _, slug := range []string{"diploma-civil", "diploma-computer"} {
		track, subjects := trackWithSubjects(t, client, slug)
		if !slices.Contains(subjects, "dip_math") || !slices.Contains(subjects, "dip_phy") || !slices.Contains(subjects, "dip_eng") {
			t.Fatalf("%s subjects = %v", track.Slug, subjects)
		}
	}
	if _, subjects := trackWithSubjects(t, client, "ssc-voc-computer"); !slices.Contains(subjects, "ssc_math") || !slices.Contains(subjects, "voc_trade_computer") {
		t.Fatalf("ssc-voc-computer subjects = %v", subjects)
	}

	track, _ := trackWithSubjects(t, client, "diploma-computer")
	path := fmt.Sprintf("/admin/tracks/%d/switch", track.ID)
	client.ActingAs(&admin).From("/admin/coverage").Put(path, url.Values{"active": {"true"}}).AssertRedirectBackWithErrors("active")

	chapters, err := db.Select[models.Chapter](ctx, `select c.* from chapters c join subject_track st on st.subject_id = c.subject_id
		where st.track_id = ?`, track.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chapters {
		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{Type: models.TrueFalse, SubjectID: c.SubjectID, ChapterID: c.ID,
			Stem: fmt.Sprintf("Technical statement %d.", c.ID), Correct: 0, Status: models.Published, Origin: models.FromManual})
		if err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&admin).From("/admin/coverage").Put(path, url.Values{"active": {"true"}}).AssertRedirectBackWithoutErrors()
	got = trackSlugs(t, app.GetJSON("/api/v1/catalog").AssertOK().JSON[map[string]any]())
	if !slices.Contains(got, "diploma-computer") || slices.Contains(got, "diploma-civil") {
		t.Fatalf("catalog tracks = %v", got)
	}
}

func trackWithSubjects(t *testing.T, client interface{ Context() context.Context }, slug string) (models.Track, []string) {
	t.Helper()
	track, err := model.Query[models.Track]().With("subjects").WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, s := range track.Subjects {
		subjects = append(subjects, s.Slug)
	}

	return track, subjects
}

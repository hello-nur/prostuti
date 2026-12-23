package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func trackSlugs(t *testing.T, body map[string]any) []string {
	t.Helper()
	var slugs []string
	levels, _ := body["levels"].([]any)
	for _, l := range levels {
		tracks, _ := l.(map[string]any)["tracks"].([]any)
		for _, tr := range tracks {
			slugs = append(slugs, tr.(map[string]any)["slug"].(string))
		}
	}

	return slugs
}

func TestNewTracksStayHiddenUntilTheirContentTargetIsMet(t *testing.T) {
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

	for _, slug := range []string{"ebtedayi", "dakhil", "alim", "english-school", "english-ssc-hsc", "english-adult", "ielts-academic", "agri", "iba"} {
		client.AssertDatabaseHas("tracks", db.Values{"slug": slug, "active": false})
	}
	for _, slug := range []string{"ielts-reading", "ielts-listening", "agri-cluster", "iba-bba"} {
		client.AssertDatabaseHas("mock_templates", db.Values{"slug": slug})
	}
	if got := trackSlugs(t, app.GetJSON("/api/v1/catalog").AssertOK().JSON[map[string]any]()); strings.Contains(strings.Join(got, ","), "ielts-academic") {
		t.Fatal("a hidden group is not in the catalog")
	}
	client.ActingAs(&student).Get("/learn/ielts/ielts-academic").AssertNotFound()

	ielts, err := model.Query[models.Track]().WhereEq("slug", "ielts-academic").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/tracks/%d/switch", ielts.ID)
	client.ActingAs(&admin).From("/admin/coverage").Put(path, url.Values{"active": {"true"}}).AssertRedirectBackWithErrors("active")
	client.ActingAs(&admin).Get("/admin/coverage").AssertOK().AssertInertia("Admin/Coverage")

	// One published question in every chapter meets a target of one.
	chapters, err := db.Select[models.Chapter](ctx, `select c.* from chapters c join subject_track st on st.subject_id = c.subject_id
		where st.track_id = ? and not exists (select 1 from questions q where q.chapter_id = c.id and q.status = 'published')`, ielts.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chapters {
		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{Type: models.TrueFalse, SubjectID: c.SubjectID, ChapterID: c.ID,
			Stem: fmt.Sprintf("Statement %d.", c.ID), Correct: 0, Status: models.Published, Origin: models.FromManual})
		if err != nil {
			t.Fatal(err)
		}
	}
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	client.ActingAs(&reviewer).From("/admin/coverage").Put(path, url.Values{"active": {"true"}}).AssertForbidden()
	client.ActingAs(&admin).From("/admin/coverage").Put(path, url.Values{"active": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "track.opened", "user_id": admin.ID})

	got := trackSlugs(t, app.GetJSON("/api/v1/catalog").AssertOK().JSON[map[string]any]())
	if !strings.Contains(strings.Join(got, ","), "ielts-academic") {
		t.Fatalf("catalog tracks = %v", got)
	}
	client.ActingAs(&admin).From("/admin/coverage").Put(path, url.Values{"active": {"false"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"slug": "ielts-academic", "active": false})
}

func TestIELTSWritingIsScoredOnTheFourCriteriaWithinADailyLimit(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	ctx := client.Context()
	student := client.Create(factories.Student)
	prompts, err := actions.IELTSPrompts(ctx)
	if err != nil || len(prompts) == 0 {
		t.Fatalf("starter prompts = %d (%v)", len(prompts), err)
	}
	// Task 1 comes first; this test answers the essays of Task 2.
	prompts = slices.DeleteFunc(prompts, func(q models.Question) bool { return q.Chapter.Number != 2 })
	fake := httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(`{"task":6,"coherence":7,"lexical":6,"grammar":6,"feedback_en":"Clear position; add examples.","feedback_bn":"অবস্থান স্পষ্ট; উদাহরণ যোগ করো।"}`),
		groqReply(`{"task":12,"coherence":7.4,"lexical":-1,"grammar":6,"feedback_en":"Odd.","feedback_bn":"অদ্ভুত।"}`),
		groqReply(`{"task":5,"coherence":5,"lexical":5,"grammar":5,"feedback_en":"Fine.","feedback_bn":"ভালো।"}`),
		groqReply(`{"task":7,"coherence":7,"lexical":7,"grammar":7,"feedback_en":"Fine.","feedback_bn":"ভালো।"}`),
	))
	essay := strings.Repeat("Working from home saves time and money for many people. ", 30)

	client.ActingAs(&student).Get("/ielts/writing").AssertOK().AssertInertia("IELTS/Writing").AssertProp("limit", 2)
	client.ActingAs(&student).From("/ielts/writing").Post("/ielts/writing", url.Values{"question_id": {id(prompts[0].ID)}, "essay": {"Too short."}}).
		AssertRedirectBackWithErrors("essay")
	client.ActingAs(&student).Post("/ielts/writing", url.Values{"question_id": {id(prompts[0].ID)}, "essay": {essay}}).
		AssertRedirectContains("/ielts/writing/")

	w, err := model.Query[models.IELTSWriting]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil || w.Status != models.WritingScored || w.Bands == nil {
		t.Fatalf("want a scored answer, got %+v (%v)", w, err)
	}
	// 6, 7, 6, 6 average 6.25, which IELTS rounds up to 6.5.
	if b := w.Bands.V; b.Task != 6 || b.Coherence != 7 || b.Overall != 6.5 || w.Task != 2 || w.Words < 250 {
		t.Fatalf("bands = %+v, task %d, words %d", b, w.Task, w.Words)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, "Task Response") && strings.Contains(body, "Lexical Resource") && strings.Contains(body, "Working from home")
	})
	client.ActingAs(&student).Get(fmt.Sprintf("/ielts/writing/%d", w.ID)).AssertOK().AssertProp("writing.bands.overall", 6.5)

	// A reply with bands outside 0 to 9 is refused and asked again; the app gets the same scoring.
	app := tokenBrowser(t, client, &student)
	app.GetJSON("/api/v1/ielts-prompts").AssertOK().AssertJSONPath("prompts.0.task", float64(1))
	res := app.PostJSON("/api/v1/ielts-writings", map[string]any{"question_id": prompts[1].ID, "essay": essay}).AssertCreated()
	second := res.JSON[struct {
		Writing struct {
			ID int64 `json:"id"`
		} `json:"writing"`
	}]()
	app.GetJSON(fmt.Sprintf("/api/v1/ielts-writings/%d", second.Writing.ID)).AssertOK().
		AssertJSONPath("writing.bands.task", float64(5)).AssertJSONPath("writing.bands.overall", float64(5)).
		AssertJSONPath("writing.feedback_bn", "ভালো।")

	// Two a day by default; another student cannot read this one.
	app.PostJSON("/api/v1/ielts-writings", map[string]any{"question_id": prompts[0].ID, "essay": essay}).AssertUnprocessable()
	other := client.Create(factories.Student)
	client.ActingAs(&other).Get(fmt.Sprintf("/ielts/writing/%d", w.ID)).AssertNotFound()

	for _, c := range []struct{ a, b, c, d, want float64 }{{6, 6, 6, 7, 6.5}, {6, 7, 7, 7, 7}, {5, 5, 5, 6, 5.5}, {6, 6, 7, 7, 6.5}, {4, 4, 4, 4, 4}} {
		if got := actions.OverallBand(c.a, c.b, c.c, c.d); got != c.want {
			t.Errorf("OverallBand(%v,%v,%v,%v) = %v, want %v", c.a, c.b, c.c, c.d, got, c.want)
		}
	}
}

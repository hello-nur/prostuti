package feature_test

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"
	"testing"

	pdfread "github.com/ledongthuc/pdf"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestFilteredNamesAreRefused(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(studentFrom("ssc-science", "Dhaka"))

	as := client.ActingAs(&student).From("/profile")
	as.Put("/profile", url.Values{"name": {"F.u.c.k Boy"}}).AssertRedirectBackWithErrors("name")
	as.Put("/profile", url.Values{"name": {"খানকি"}}).AssertRedirectBackWithErrors("name")
	// Short words match only on their own, so ordinary names that contain them still pass.
	as.Put("/profile", url.Values{"name": {"Sussex Hassan"}}).AssertRedirect("/profile")
	client.ActingAs(&student).From("/friends").Post("/groups", url.Values{"name": {"sh1t squad"}, "weekly_goal": {"500"}}).AssertRedirectBackWithErrors("name")
	tokenBrowser(t, client, &student).PutJSON("/api/v1/me", map[string]any{"name": "B1tch", "track": "ssc-science"}).
		AssertUnprocessable().AssertJSONStructure(map[string]any{"errors": []any{"name"}})

	// Moderators add their own words in the Community screen.
	words := url.Values{"challenges_per_day": {"5"}, "group_size": {"20"}, "school_min_active": {"3"}, "blocked_words[]": {"goru", "pagla"}}
	client.ActingAs(&admin).From("/admin/study-groups").Put("/admin/community", words).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "settings.community_updated", "user_id": admin.ID})
	client.ActingAs(&student).From("/friends").Post("/groups", url.Values{"name": {"Pagla Gang"}, "weekly_goal": {"500"}}).AssertRedirectBackWithErrors("name")
	client.ActingAs(&student).From("/friends").Post("/groups", url.Values{"name": {"Physics Friends"}, "weekly_goal": {"500"}}).AssertRedirectContains("/groups/")
}

func TestStudentsReportOthersAndModeratorsWarnOrBlock(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	rafi := client.Create(studentFrom("ssc-science", "Dhaka"))
	mim := client.Create(studentFrom("ssc-science", "Dhaka"))
	tuli := client.Create(studentFrom("ssc-science", "Dhaka"))
	stranger := client.Create(studentFrom("ssc-science", "Dhaka"))

	client.ActingAs(&rafi).From("/friends").Post("/groups", url.Values{"name": {"Science Crew"}, "weekly_goal": {"500"}}).AssertRedirectContains("/groups/")
	group, err := model.Query[models.StudyGroup]().WhereEq("name", "Science Crew").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&mim).From("/friends").Post("/group-members", url.Values{"code": {group.InviteCode}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&tuli).From("/friends").Post("/group-members", url.Values{"code": {group.InviteCode}}).AssertRedirectBackWithoutErrors()
	for _, u := range []models.User{mim, tuli} {
		client.ActingAs(&rafi).From("/friends").Put(fmt.Sprintf("/groups/%d/requests/%d", group.ID, u.ID), nil).AssertRedirectBackWithoutErrors()
	}

	// Group members see each other's ids so they can report one; strangers who hid themselves cannot be reported.
	client.ActingAs(&rafi).Get("/friends").AssertOK().AssertProp("groups.0.people.1.id", float64(mim.ID))
	client.ActingAs(&rafi).From("/friends").Post(fmt.Sprintf("/users/%d/reports", mim.ID), url.Values{"reason": {"Rude messages"}, "place": {"group"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&rafi).From("/friends").Post(fmt.Sprintf("/users/%d/reports", mim.ID), url.Values{"reason": {"Again"}, "place": {"group"}}).AssertRedirectBackWithoutErrors()
	tokenBrowser(t, client, &tuli).PostJSON(fmt.Sprintf("/api/v1/users/%d/reports", mim.ID), map[string]any{"place": "group"}).AssertNoContent()
	client.ActingAs(&stranger).From("/friends").Put("/friend-settings", url.Values{"listed": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&rafi).From("/friends").Post(fmt.Sprintf("/users/%d/reports", stranger.ID), url.Values{"reason": {"x"}}).AssertNotFound()
	client.ActingAs(&rafi).From("/friends").Post(fmt.Sprintf("/users/%d/reports", rafi.ID), url.Values{}).AssertRedirectBackWithErrors("user")
	client.AssertDatabaseCount("user_reports", 2)

	client.ActingAs(&admin).Get("/admin/study-groups").AssertOK().
		AssertProp("userReports.data.0.name", mim.Name).AssertProp("userReports.data.0.reports", float64(2)).AssertProp("userReports.data.0.reporters", float64(2))

	// A warning reaches the student's inbox, after the news that the leader let them in, and closes the reports.
	client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/user-reports/%d", mim.ID), url.Values{"action": {"warn"}, "note": {"Please be kind."}}).AssertRedirectBackWithoutErrors()
	msgs := messagesOf(t, client, mim.ID)
	if len(msgs) != 2 || msgs[1].Kind != models.NoteAccount || !strings.Contains(msgs[1].BodyEn, "Please be kind.") {
		t.Fatalf("warning = %+v", msgs)
	}
	client.AssertDatabaseCount("user_reports", 2)
	client.AssertDatabaseMissing("user_reports", map[string]any{"status": models.UserReportOpen})
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "user_report.warned", "subject_id": mim.ID})

	// A second report, then a block.
	client.ActingAs(&rafi).From("/friends").Post(fmt.Sprintf("/users/%d/reports", mim.ID), url.Values{"reason": {"Still rude"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/study-groups").AssertOK().AssertProp("userReports.data.0.warnings", float64(2))
	client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/user-reports/%d", mim.ID), url.Values{"action": {"block"}}).AssertRedirectBackWithoutErrors()
	blocked, err := model.Find[models.User](client.Context(), mim.ID)
	if err != nil || blocked.BlockedAt == nil {
		t.Fatalf("mim not blocked: %v", err)
	}
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "user_report.blocked", "subject_id": mim.ID})
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "user.blocked", "subject_id": mim.ID})

	// Students cannot moderate.
	client.ActingAs(&rafi).From("/friends").Put(fmt.Sprintf("/admin/user-reports/%d", tuli.ID), url.Values{"action": {"block"}}).AssertForbidden()
}

func TestFormulaSheetIsServedAsOnePagePDF(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	chapter := chapterOf(t, client, "ssc_phy", 3)
	path := fmt.Sprintf("/admin/chapters/%d/sheet", chapter.ID)

	client.Get(fmt.Sprintf("/sheets/%d", chapter.ID)).AssertNotFound()
	client.ActingAs(&reviewer).From(path).Put(path, url.Values{"sheet": {"# x"}}).AssertForbidden()
	client.ActingAs(&admin).Get(path).AssertOK().AssertInertia("Admin/Sheet")
	client.ActingAs(&admin).From(path).Put(path, url.Values{"sheet": {strings.Repeat("x", 4001)}}).AssertRedirectBackWithErrors("sheet")
	sheet := "# গতির সমীকরণ\n- v = u + at\n- s = ut + ½at²\n## Force\n**Newton's second law:** F = ma, θ, Δv → H₂O"
	client.ActingAs(&admin).From(path).Put(path, url.Values{"sheet": {sheet}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "syllabus.sheet_updated", "subject_id": chapter.ID})

	res := client.Get(fmt.Sprintf("/sheets/%d", chapter.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf")
	body := []byte(res.Body)
	r, err := pdfread.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	if r.NumPage() != 1 {
		t.Fatalf("pages = %d", r.NumPage())
	}
	text, err := r.Page(1).GetPlainText(nil)
	if err != nil || !strings.Contains(text, "Physics") || !strings.Contains(text, "Newton") {
		t.Fatalf("pdf text = %q, %v", text, err)
	}

	// The subject page and the app's offline pack point to it.
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK()
	pack := tokenBrowser(t, client, &student).GetJSON("/api/v1/packs/ssc_phy").AssertOK().JSON[struct {
		Chapters []struct {
			Number int     `json:"number"`
			Sheet  *string `json:"sheet"`
		} `json:"chapters"`
	}]()
	found := false
	for _, c := range pack.Chapters {
		if c.Number == 3 {
			found = c.Sheet != nil && strings.HasSuffix(*c.Sheet, fmt.Sprintf("/sheets/%d", chapter.ID))
		} else if c.Sheet != nil {
			t.Fatalf("chapter %d has a sheet", c.Number)
		}
	}
	if !found {
		t.Fatalf("pack chapters = %+v", pack.Chapters)
	}

	// Emptying the sheet hides it again.
	client.ActingAs(&admin).From(path).Put(path, url.Values{"sheet": {"  "}}).AssertRedirectBackWithoutErrors()
	client.Get(fmt.Sprintf("/sheets/%d", chapter.ID)).AssertNotFound()
}

func TestExperimentSplitIsStablePerStudent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))

	// The same student always lands in the same bucket, and the SQL agrees with Go.
	for id := int64(1); id <= 300; id++ {
		a, b := actions.ExperimentBucket("new_home", id), actions.ExperimentBucket("new_home", id)
		if a != b || a < 0 || a > 99 {
			t.Fatalf("bucket(%d) = %d then %d", id, a, b)
		}
	}
	in := 0
	for id := int64(1); id <= 2000; id++ {
		if actions.ExperimentBucket("new_home", id) < 30 {
			in++
		}
	}
	if in < 500 || in > 700 {
		t.Fatalf("%d of 2000 in a 30%% switch", in)
	}

	client.ActingAs(&admin).From("/admin/success").Post("/admin/experiments", url.Values{"key": {"Bad Key"}, "name": {"x"}, "percent": {"120"}}).
		AssertRedirectBackWithErrors("key", "percent")
	client.ActingAs(&admin).From("/admin/success").Post("/admin/experiments", url.Values{"key": {"new_home"}, "name": {"New home page"}, "percent": {"50"}, "active": {"true"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "experiment.created", "user_id": admin.ID})
	e, err := model.Query[models.Experiment]().WhereEq("key", "new_home").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	var with, without []models.User
	for len(with) < 3 || len(without) < 3 {
		s := client.Create(studentFrom("ssc-science", "Dhaka"))
		if actions.InExperiment(e, s.ID) {
			with = append(with, s)
		} else {
			without = append(without, s)
		}
	}
	type bucket struct {
		B int `db:"b"`
	}
	for _, s := range append(with, without...) {
		rows, err := db.Select[bucket](ctx, "select cast(mod(mod((cast(? as numeric) + ?) * 2654435761, 4294967296), 100) as integer) as b", s.ID, actions.ExperimentSeed("new_home"))
		if err != nil || rows[0].B != actions.ExperimentBucket("new_home", s.ID) {
			t.Fatalf("sql bucket for %d = %v, go %d (%v)", s.ID, rows, actions.ExperimentBucket("new_home", s.ID), err)
		}
	}

	// The website and the app tell each student whether they see it, the same answer every time.
	for i := 0; i < 2; i++ {
		client.ActingAs(&with[0]).Get("/dashboard").AssertOK().AssertProp("auth.user.experiments", []any{"new_home"})
		client.ActingAs(&without[0]).Get("/dashboard").AssertOK().AssertProp("auth.user.experiments", []any{})
	}
	tokenBrowser(t, client, &with[1]).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("experiments.0", "new_home")

	// Raising the share keeps everyone who had it.
	client.ActingAs(&admin).From("/admin/success").Put(fmt.Sprintf("/admin/experiments/%d", e.ID), url.Values{"key": {"new_home"}, "name": {"New home page"}, "percent": {"80"}, "active": {"true"}}).
		AssertRedirectBackWithoutErrors()
	e.Percent = 80
	for _, s := range with {
		if !actions.InExperiment(e, s.ID) {
			t.Fatalf("student %d lost the feature when the share went up", s.ID)
		}
	}

	// The success dashboard compares the two groups.
	page := client.ActingAs(&admin).Get("/admin/success").AssertOK()
	results := page.Prop[[]actions.ExperimentResult]("experiments")
	if len(results) != 1 || results[0].With.Students+results[0].Without.Students < 6 {
		t.Fatalf("experiments = %+v", results)
	}

	// Switched off, nobody sees it.
	client.ActingAs(&admin).From("/admin/success").Put(fmt.Sprintf("/admin/experiments/%d", e.ID), url.Values{"key": {"new_home"}, "name": {"New home page"}, "percent": {"80"}}).
		AssertRedirectBackWithoutErrors()
	client.ActingAs(&with[0]).Get("/dashboard").AssertOK().AssertProp("auth.user.experiments", []any{})
}

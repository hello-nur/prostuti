package feature_test

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func openLab(t *testing.T, client *laraveltest.Client, change func(*settings.Lab)) {
	t.Helper()
	changeGroups(t, client, func(s *settings.Settings) {
		s.Lab.Who = settings.ForEveryone
		if change != nil {
			change(&s.Lab)
		}
	})
}

func labTry(ref, subject string) map[string]any {
	return map[string]any{"tries": []map[string]any{{"ref": ref, "subject": subject, "experiment": "mixing"}}}
}

func TestTheLabIsClosedUntilAnAdminOpensIt(t *testing.T) {
	client := tests.New(t)
	student := client.Create(studentOf("ssc", "ssc-science"))
	client.ActingAs(&student).Get("/lab").AssertOK().AssertInertia("Lab").AssertProp("subjects", []any{}).AssertProp("locked", false)
	client.NewBrowser().GetJSON("/api/v1/lab").AssertOK().AssertJSONPath("who", "off").AssertJSONMissingPath("experiments")

	openLab(t, client, nil)
	client.ActingAs(&student).Get("/lab").AssertOK().AssertProp("stage", "ssc").AssertProp("subjects.0.key", "chemistry").
		AssertProp("subjects.0.left", nil).AssertProp("subjects.3.experiments.0.key", "solids")
}

func TestTheLabFollowsTheGroup(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, nil)
	for _, c := range []struct {
		level, track, stage string
		negative            float64
		subjects            []string
	}{
		{"hsc", "hsc-science", "hsc", 0, []string{"chemistry", "physics", "biology", "higher-math"}},
		{"admission", "med", "adm", 0.25, []string{"chemistry", "physics", "biology"}},
		{"admission", "engg", "adm", 0, []string{"chemistry", "physics", "higher-math"}},
		{"ssc", "ssc-business", "ssc", 0, nil},
	} {
		student := client.Create(studentOf(c.level, c.track))
		page := client.ActingAs(&student).Get("/lab").AssertOK().AssertProp("stage", c.stage).AssertProp("negative", c.negative)
		wantCount(t, page, "subjects", len(c.subjects))
		for i, key := range c.subjects {
			page.AssertProp("subjects."+id(int64(i))+".key", key)
		}
	}

	newYear := settings.Lab{Who: settings.ForEveryone, Subjects: settings.DefaultLab().Subjects}
	if n := len(newYear.For("ssc-science-2028")); n != 4 {
		t.Errorf("the group's new curriculum version sees %d subjects, want 4", n)
	}

	// An admin pauses biology, and nobody gets it until it is back.
	openLab(t, client, func(l *settings.Lab) { l.Subjects[2].On = false })
	student := client.Create(studentOf("admission", "med"))
	wantCount(t, client.ActingAs(&student).Get("/lab").AssertOK(), "subjects", 2)
}

func TestPracticesStopAtTheSmallerLimit(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, func(l *settings.Lab) { l.FreePerDay, l.PlusPerDay, l.Subjects[0].FreePerDay = 3, 10, 2 })
	student := client.Create(studentOf("ssc", "ssc-science"))
	as := client.ActingAs(&student)

	as.PostJSON("/lab/tries", labTry("a", "chemistry")).AssertOK().AssertJSONPath("left.chemistry", 1).AssertJSONPath("left.physics", 2)
	// Sending the same practice again does not count twice.
	as.PostJSON("/lab/tries", labTry("a", "chemistry")).AssertOK().AssertJSONPath("left.chemistry", 1)
	as.PostJSON("/lab/tries", labTry("b", "chemistry")).AssertOK().AssertJSONPath("left.chemistry", 0).AssertJSONPath("left.physics", 1)
	as.PostJSON("/lab/tries", labTry("c", "physics")).AssertOK().AssertJSONPath("left.physics", 0)
	as.PostJSON("/lab/tries", labTry("d", "astrology")).AssertOK()
	client.AssertDatabaseCount("lab_tries", 3)
	as.Get("/lab").AssertProp("subjects.0.left", 0)

	client.TravelTo(date.Now(client.Context()).Add(24 * time.Hour))
	client.ActingAs(&student).Get("/lab").AssertProp("subjects.0.left", 2)

	until := date.Now(client.Context()).Add(48 * time.Hour)
	if err := model.Update(client.Context(), &student, db.Values{"premium_until": until}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/lab").AssertProp("subjects.0.left", 10)
}

func TestThePlusLabIsLockedForFreeStudents(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, func(l *settings.Lab) { l.Who = settings.ForPaid })
	student := client.Create(studentOf("ssc", "ssc-science"))
	client.ActingAs(&student).Get("/lab").AssertOK().AssertProp("locked", true).AssertProp("subjects", []any{})
	student.PremiumUntil = new(date.Now(client.Context()).Add(time.Hour))
	if err := model.Update(client.Context(), &student, db.Values{"premium_until": student.PremiumUntil}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/lab").AssertProp("locked", false).AssertProp("subjects.0.key", "chemistry")
}

func TestTheAppGetsTheLabOnceAndSendsPracticesLater(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, func(l *settings.Lab) { l.Subjects[2].On = false })
	var version string
	client.NewBrowser().GetJSON("/api/v1/lab").AssertOK().AssertJSONPath("subjects.0.name.0", "Chemistry").
		AssertJSONPath("subjects.2.key", "higher-math").AssertJSONPath("experiments.0.items.0.key", "water").
		AssertJSONPathWhere("version", func(v string) bool {
			version = v
			return v != ""
		})
	client.NewBrowser().GetJSON("/api/v1/lab?version="+version).AssertOK().AssertJSONPath("version", version).AssertJSONMissingPath("experiments")

	student := client.Create(studentOf("hsc", "hsc-science"))
	token, err := actions.IssueToken(client.Context(), &student, "test phone")
	if err != nil {
		t.Fatal(err)
	}
	today := actions.Today(client.Context())
	tries := []map[string]any{}
	for i, day := range []string{today.Format(time.DateOnly), today.AddDate(0, 0, -2).Format(time.DateOnly), today.AddDate(0, 0, -30).Format(time.DateOnly)} {
		tries = append(tries, map[string]any{"ref": "phone-" + id(int64(i)), "subject": "physics", "experiment": "pendulum", "day": day})
	}
	openLab(t, client, func(l *settings.Lab) { l.Subjects[1].FreePerDay = 5 })
	client.NewBrowser().WithToken(token).PostJSON("/api/v1/lab/tries", map[string]any{"tries": tries}).AssertOK().AssertJSONPath("left.physics", 4)
	client.AssertDatabaseCount("lab_tries", 2)
}

func TestVisitorsPractiseWithoutAnAccountUpToTheirLimit(t *testing.T) {
	client := tests.New(t)
	visitor := client.NewBrowser()
	visitor.Get("/try-lab").AssertRedirect("/")
	visitor.PostJSON("/try-lab", map[string]any{"subject": "chemistry"}).AssertNotFound()
	visitor.Get("/").AssertProp("site.lab", false)

	openLab(t, client, func(l *settings.Lab) { l.VisitorsPerDay, l.FreePerDay, l.Subjects[2].On = 2, 15, false })
	visitor.Get("/").AssertProp("site.lab", true)
	page := visitor.Get("/try-lab?stage=hsc").AssertOK().AssertInertia("TryLab").AssertProp("stage", "hsc").AssertProp("per_day", 2).AssertProp("free_per_day", 15).AssertProp("subjects.0.left", 2)
	wantCount(t, page, "subjects", 3)
	visitor.PostJSON("/try-lab", map[string]any{"subject": "chemistry"}).AssertOK().AssertJSONPath("left.physics", 1).AssertJSONMissingPath("left.biology")
	visitor.PostJSON("/try-lab", map[string]any{"subject": "physics"}).AssertOK().AssertJSONPath("left.physics", 0)
	visitor.PostJSON("/try-lab", map[string]any{"subject": "physics"}).AssertOK().AssertJSONPath("left.physics", 0)
	visitor.Get("/try-lab").AssertProp("subjects.0.left", 0)
	client.NewBrowser().Get("/try-lab").AssertProp("subjects.0.left", 2)
	client.NewBrowser().GetJSON("/api/v1/lab").AssertJSONPath("visitors", true).AssertJSONPath("visitors_per_day", 2)

	client.TravelTo(date.Now(client.Context()).Add(24 * time.Hour))
	visitor.Get("/try-lab").AssertProp("subjects.0.left", 2)

	student := client.Create(studentOf("ssc", "ssc-science"))
	client.ActingAs(&student).Get("/try-lab").AssertRedirect("/lab")

	for name, change := range map[string]func(*settings.Lab){
		"visitors are off":  func(l *settings.Lab) { l.Visitors = false },
		"the lab is closed": func(l *settings.Lab) { l.Visitors, l.Who = true, settings.ForNobody },
		"the lab is paid":   func(l *settings.Lab) { l.Visitors, l.Who = true, settings.ForPaid },
	} {
		t.Log(name)
		openLab(t, client, change)
		client.NewBrowser().Get("/try-lab").AssertRedirect("/")
		client.NewBrowser().Get("/").AssertProp("site.lab", false)
	}
}

func TestStaffManageTheLab(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin, reviewer, student := client.Create(factories.Staff(models.AdminRole)), client.Create(factories.Staff(models.ReviewerRole)), client.Create(studentOf("ssc", "ssc-science"))
	client.ActingAs(&student).Get("/admin/lab").AssertForbidden()
	client.ActingAs(&reviewer).Get("/admin/lab").AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/lab")
	as.Get("/admin/lab").AssertOK().AssertInertia("Admin/Lab").AssertProp("lab.who", "off")
	as.Get("/admin/lab/preview?stage=adm").AssertOK().AssertInertia("Admin/LabPreview").AssertProp("stage", "adm").AssertProp("subjects.0.experiments.0.key", "mixing")

	lab := settings.DefaultLab()
	lab.Readings = 5
	lab.Who, lab.FreePerDay, lab.Subjects[2].On, lab.Subjects[0].Tracks = settings.ForEveryone, 6, false, []string{"ssc-science", "no-such-group"}
	as.PutJSON("/admin/lab", lab)
	cfg, err := settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Lab.FreePerDay != 6 || cfg.Lab.Readings != 5 || cfg.Lab.Subjects[2].On || !slices.Equal(cfg.Lab.Subjects[0].Tracks, []string{"ssc-science"}) {
		t.Fatalf("saved %+v", cfg.Lab)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "lab.settings_updated", "user_id": admin.ID})
	lab.FreePerDay = -1
	as.PutJSON("/admin/lab", lab).AssertStatus(422)
	lab.FreePerDay, lab.Readings = 6, 2
	as.PutJSON("/admin/lab", lab).AssertStatus(422)
	lab.Readings, lab.VisitorsPerDay = 3, 0
	as.PutJSON("/admin/lab", lab).AssertStatus(422)

	mix, err := model.Query[models.LabItem]().WhereEq("key", "hydrogen+oxygen").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	texts := mix.Texts.V
	texts["see"] = models.LabText{"It pops.", "শব্দ করে জ্বলে।"}
	form := map[string]any{"formula": "H2 + O2 -> H2O", "texts": texts, "ssc": true, "featured": true, "on": true, "checked": true}
	path := "/admin/lab/items/" + id(mix.ID)
	as.PutJSON(path, form).AssertStatus(422)
	form["formula"] = *mix.Formula
	as.PutJSON(path, form)
	client.AssertDatabaseHas("lab_items", db.Values{"id": mix.ID, "checked_by": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "lab.item_updated", "subject_id": mix.ID})
	client.ActingAs(&student).PutJSON(path, form).AssertForbidden()

	pendulum, err := model.Query[models.LabExperiment]().WhereEq("key", "pendulum").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	as = client.ActingAs(&admin).From("/admin/lab")
	as.PutJSON("/admin/lab/experiments/"+id(pendulum.ID), map[string]any{"name_en": "Pendulum", "name_bn": "দোলক", "stages": []string{"hsc"}, "on": true})
	wantCount(t, client.ActingAs(&student).Get("/lab").AssertOK(), "subjects.1.experiments", 6)
}

// Every pair of substances has a result, in both languages, and every equation is balanced.
func TestTheLabNeverHasToGuess(t *testing.T) {
	client := tests.New(t)
	scenes, err := actions.LabScenes(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	substances, mixtures := []string{}, map[string]bool{}
	for _, item := range scenes[0].Items {
		for name, text := range item.Texts {
			if text[0] == "" || text[1] == "" {
				t.Errorf("%s has no %s in one language", item.Key, name)
			}
		}
		if item.Kind == models.LabMixture {
			mixtures[item.Key] = true
			if item.Formula != "" && !actions.Balanced(item.Formula) {
				t.Errorf("%s is not balanced: %s", item.Key, item.Formula)
			}
			continue
		}
		substances = append(substances, item.Key)
	}
	for i, a := range substances {
		for _, b := range substances[i+1:] {
			if !mixtures[a+"+"+b] && !mixtures[b+"+"+a] {
				t.Errorf("no result for %s with %s", a, b)
			}
		}
	}
	if len(mixtures) != len(substances)*(len(substances)-1)/2 {
		t.Errorf("got %d mixtures of %d substances", len(mixtures), len(substances))
	}
}

// Every measuring experiment has a scene, and its practical texts stay out of the items that older apps draw.
func TestEveryMeasuringExperimentHasASceneAndItsPracticalTexts(t *testing.T) {
	client := tests.New(t)
	scenes, err := actions.LabScenes(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	engine, err := os.ReadFile("../../resources/js/lab/measure.js")
	if err != nil {
		t.Fatal(err)
	}
	measuring := 0
	for _, s := range scenes {
		if s.Guide == nil {
			continue
		}
		measuring++
		if !strings.Contains(string(engine), "scenes."+s.Key+" =") && !strings.Contains(string(engine), "scenes['"+s.Key+"'] =") {
			t.Errorf("%s has no scene", s.Key)
		}
		if len(s.Items) != 0 || len(s.Viva) < 3 {
			t.Errorf("%s has %d items and %d viva questions", s.Key, len(s.Items), len(s.Viva))
		}
		for _, name := range []string{"theory", "steps", "care"} {
			if s.Guide[name][0] == "" || s.Guide[name][1] == "" {
				t.Errorf("%s has no %s in one language", s.Key, name)
			}
		}
	}
	if measuring != 11 {
		t.Errorf("got %d measuring experiments, want 11", measuring)
	}

	// An admin corrects a viva answer, and the app gets it with the number of readings.
	admin := client.Create(factories.Staff(models.AdminRole))
	viva, err := model.Query[models.LabItem]().WhereEq("kind", models.LabViva).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	texts := viva.Texts.V
	texts["answer"] = models.LabText{"A new answer.", "নতুন উত্তর।"}
	client.ActingAs(&admin).From("/admin/lab").PutJSON("/admin/lab/items/"+id(viva.ID), map[string]any{"texts": texts, "ssc": true, "on": true, "checked": true})
	openLab(t, client, func(l *settings.Lab) { l.Readings = 4 })
	client.NewBrowser().GetJSON("/api/v1/lab").AssertJSONPath("readings", 4).
		AssertJSONPath("experiments.5.key", "callipers").AssertJSONPath("experiments.5.viva.0.texts.answer.0", "A new answer.")
}

func TestTheAppHasTheSameLabAsTheWebsite(t *testing.T) {
	for website, app := range map[string]string{"engine.js": "lab.js", "engine.css": "lab.css", "measure.js": "measure.js"} {
		a, err := os.ReadFile("../../resources/js/lab/" + website)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile("../../../web/lab/" + app)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("copy server/resources/js/lab/%s to web/lab/%s", website, app)
		}
		if strings.HasSuffix(app, ".js") && (strings.Contains(string(a), "??=") || strings.Contains(string(a), "import ")) {
			t.Error("old Android WebViews cannot read " + app)
		}
	}
}

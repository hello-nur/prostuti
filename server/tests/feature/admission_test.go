package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/portal"
	"app/tests"
)

// withAdmission starts the app on the day the exam dates were checked, with the units and dates a deploy adds.
func withAdmission(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)
	client.TravelTo(dhakaTime(2026, 12, 23, 12, 0))
	if err := seeders.Admission(client.Context()); err != nil {
		t.Fatal(err)
	}

	return client
}

func admissionUnit(t *testing.T, client *laraveltest.Client, slug string) models.AdmissionUnit {
	t.Helper()
	u, err := model.Query[models.AdmissionUnit]().With("papers").WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return u
}

func latestSet(t *testing.T, client *laraveltest.Client) models.Attempt {
	t.Helper()
	a, err := model.Query[models.Attempt]().With("answers.question").OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return a
}

func TestEveryAdmissionUnitHasSubjectsAndASourceForItsPapers(t *testing.T) {
	client := withAdmission(t)
	ctx := client.Context()
	units, err := model.Query[models.AdmissionUnit]().With("papers").Get(ctx)
	if err != nil || len(units) < 20 {
		t.Fatalf("%d units, %v", len(units), err)
	}
	for _, u := range units {
		found, err := model.Query[models.Subject]().WhereIn("slug", u.Subjects.V).Count(ctx)
		if err != nil || found != len(u.Subjects.V) || found == 0 {
			t.Errorf("%s: %d of %v exist, %v", u.Slug, found, u.Subjects.V, err)
		}
		tracks, err := model.Query[models.Track]().WhereIn("slug", u.Tracks.V).Count(ctx)
		if err != nil || tracks != len(u.Tracks.V) || tracks == 0 {
			t.Errorf("%s: %d of %v exist, %v", u.Slug, tracks, u.Tracks.V, err)
		}
		for _, p := range u.Papers {
			if link, err := url.Parse(p.Link); err != nil || link.Scheme != "https" || p.SourceName == "" || p.Session == nil && p.Title == nil {
				t.Errorf("%s: paper %+v", u.Slug, p)
			}
		}
	}

	// A second deploy adds nothing and keeps what staff changed or removed.
	papers, _ := db.Table("admission_papers").Count(ctx)
	du := admissionUnit(t, client, "du-a")
	if err := model.Update(ctx, &du, db.Values{"name": "নতুন নাম"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &du.Papers[0], db.Values{"link": "https://example.test/moved"}); err != nil {
		t.Fatal(err)
	}
	removed := circularNamed(t, client, "RUET admission test, 2026-27")
	if err := model.Delete(ctx, &removed); err != nil {
		t.Fatal(err)
	}
	dates, _ := db.Table("circulars").Count(ctx)
	if err := seeders.Admission(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("admission_papers", papers)
	client.AssertDatabaseCount("circulars", dates)
	client.AssertDatabaseHas("admission_units", db.Values{"slug": "du-a", "name": "নতুন নাম"})
}

func TestAnExamStaffAlreadyTypedIsNotAddedTwice(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2026, 12, 1, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	typed := examCircular("RUET by staff", "2027-01-07T17:00", "2027-01-28")
	typed.Set("link", "https://admission.ruet.ac.bd/notice")
	client.ActingAs(&admin).From("/admin/circulars").Post("/admin/circulars", typed).AssertRedirectBackWithoutErrors()
	if err := seeders.Admission(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("circulars", db.Values{"title_en": "RUET admission test, 2026-27"})
	client.AssertDatabaseHas("circulars", db.Values{"title_en": "KUET admission test, 2026-27"})
}

func TestAnHSCStudentPreparesForAUnit(t *testing.T) {
	client := withAdmission(t)
	ctx := client.Context()
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	// An English version student still gets admission in Bangla.
	if err := model.Update(ctx, &student, db.Values{"study_version": "en"}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&student).From("/admission/du-a")

	client.ActingAs(&student).Get("/admission").AssertOK().AssertInertia("Admission/Index").
		AssertProp("units.0.slug", "du-a").AssertProp("units.0.fits", true).AssertProp("units.1.fits", false).
		AssertProp("today", "2026-12-23").AssertSee("KUET admission test, 2026-27")
	page := client.ActingAs(&student).Get("/admission/du-a").AssertOK().AssertInertia("Admission/Show")
	page.AssertProp("subjects.0.slug", "hsc_phy").AssertProp("exams.0.title_en", "DU A unit (Science), 2026-27").
		AssertDontSee("DU B unit").AssertProp("sessions.0.session", "2025-26").AssertDontSee("Admission Circular BD").AssertDontSee("admissioncircular.bd")

	physics, chemistry := subject(t, client, "hsc_phy"), subject(t, client, "hsc_che")
	chapter := versionedChapter(t, client, "hsc_phy", 11)
	practice := url.Values{"mode": {"practice"}, "parts[0][subject_id]": {id(physics.ID)}, "parts[0][count]": {"5"}, "parts[0][chapter_ids][0]": {id(chapter.ID)}}
	as.Post("/admission/du-a/attempts", practice).AssertRedirectContains("/tests/")
	attempt := latestSet(t, client)
	if attempt.Mode != models.Practice || attempt.Settings.V.Version != "bn" || attempt.Total == 0 {
		t.Fatalf("practice %+v", attempt)
	}
	for _, a := range attempt.Answers {
		if a.Question.ChapterID != chapter.ID {
			t.Errorf("question of chapter %d", a.Question.ChapterID)
		}
	}
	answers, err := catalog.SheetAnswers(ctx, attempt.ID)
	if err != nil {
		t.Fatal(err)
	}
	stem := answers[0].Question.In("bn").Stem
	if !banglaText.MatchString(stem) {
		t.Fatalf("no Bangla in %q", stem)
	}
	client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK().AssertProp("questions.0.stem", stem)

	mock := url.Values{
		"mode": {"mock"}, "minutes": {"25"}, "negative_mark": {"0.5"},
		"parts[0][subject_id]": {id(physics.ID)}, "parts[0][count]": {"4"}, "parts[0][chapter_ids][0]": {id(chapter.ID)},
		"parts[1][subject_id]": {id(chemistry.ID)}, "parts[1][count]": {"6"},
	}
	as.Post("/admission/du-a/attempts", mock).AssertRedirectContains("/tests/")
	attempt = latestSet(t, client)
	count := map[int64]int{}
	for _, a := range attempt.Answers {
		count[a.Question.SubjectID]++
	}
	if attempt.Mode != models.Mock || attempt.Total != 10 || count[physics.ID] != 4 || count[chemistry.ID] != 6 ||
		attempt.NegativeMark != 0.5 || *attempt.DurationSeconds != 25*60 || attempt.DeadlineAt == nil {
		t.Fatalf("mock %+v with %v", attempt, count)
	}
	if attempt.Title != "ঢাবি A ইউনিট (বিজ্ঞান): মক টেস্ট" {
		t.Errorf("title %q", attempt.Title)
	}
}

func TestAdmissionSetsMustFitTheUnit(t *testing.T) {
	client := withAdmission(t)
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	physics, accounting := subject(t, client, "hsc_phy"), subject(t, client, "hsc_acc")
	other := versionedChapter(t, client, "hsc_che", 1)
	good := func() url.Values {
		return url.Values{"mode": {"mock"}, "minutes": {"30"}, "parts[0][subject_id]": {id(physics.ID)}, "parts[0][count]": {"5"}}
	}
	for name, change := range map[string]struct{ key, value, field string }{
		"a subject of another unit":    {"parts[0][subject_id]", id(accounting.ID), "parts"},
		"a chapter of another subject": {"parts[0][chapter_ids][0]", id(other.ID), "parts"},
		"too many questions":           {"parts[0][count]", "101", "parts"},
		"no questions":                 {"parts[0][count]", "0", "parts"},
		"too long":                     {"minutes", "181", "minutes"},
		"too harsh":                    {"negative_mark", "2", "negative_mark"},
		"an unknown kind":              {"mode", "exam", "mode"},
	} {
		t.Log(name)
		form := good()
		form.Set(change.key, change.value)
		client.ActingAs(&student).From("/admission/du-a").Post("/admission/du-a/attempts", form).AssertRedirectBackWithErrors(change.field)
	}
	client.AssertDatabaseCount("attempts", 0)
	client.ActingAs(&student).Get("/admission/nowhere").AssertNotFound()
}

func TestAdmissionIsInTheMenuOfHSCAndAdmissionStudentsOnly(t *testing.T) {
	client := withAdmission(t)
	for track, hidden := range map[string]bool{"hsc-science": false, "hsc-humanities": false, "du-a": false, "ssc-science": true, "class-8": true, "job-bcs": true} {
		list, err := portal.Hidden(client.Context(), track)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(list, "/admission") != hidden {
			t.Errorf("%s: hidden %v", track, !hidden)
		}
	}
}

func TestStaffKeepTheAdmissionUnits(t *testing.T) {
	client := withAdmission(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	client.ActingAs(&student).Get("/admin/admission").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/admission").AssertOK().AssertInertia("Admin/Admission").AssertProp("units.0.slug", "du-a")

	as := client.ActingAs(&admin).From("/admin/admission")
	form := url.Values{
		"university": {"শাহজালাল বিশ্ববিদ্যালয়"}, "short": {"শাবিপ্রবি"}, "name": {"A ইউনিট"}, "institution": {"SUST"}, "unit": {"A"},
		"subjects[0]": {"hsc_phy"}, "tracks[0]": {"hsc-science"}, "questions": {"50"}, "minutes": {"60"}, "negative_mark": {"0.25"},
		"link": {"https://admission.example.test"}, "sort": {"30"}, "active": {"true"},
	}
	as.Post("/admin/admission", form).AssertRedirectBackWithoutErrors()
	as.Post("/admin/admission", form).AssertRedirectBackWithoutErrors()
	unit := admissionUnit(t, client, "sust-a")
	// The questions of each subject are for ticked subjects and add up to the test.
	for subject, n := range map[string]string{"hsc_che": "50", "hsc_phy": "40"} {
		form.Set("split["+subject+"]", n)
		as.Put(fmt.Sprintf("/admin/admission/%d", unit.ID), form).AssertRedirectBackWithErrors("split")
		form.Del("split[" + subject + "]")
	}
	form.Set("split[hsc_phy]", "50")
	as.Put(fmt.Sprintf("/admin/admission/%d", unit.ID), form).AssertRedirectBackWithoutErrors()
	if got := admissionUnit(t, client, "sust-a").Split.V["hsc_phy"]; got != 50 {
		t.Errorf("the split has %d questions of Physics", got)
	}
	client.AssertDatabaseHas("admission_units", db.Values{"slug": "sust-a-2"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admission_unit.created", "subject_id": unit.ID})

	paper := url.Values{"session": {"2025-26"}, "source_name": {"SUST"}, "link": {"https://papers.example.test/a"}}
	as.Post(fmt.Sprintf("/admin/admission/%d/papers", unit.ID), url.Values{"link": {"javascript:alert(1)"}, "source_name": {"x"}}).AssertRedirectBackWithErrors("link")
	as.Post(fmt.Sprintf("/admin/admission/%d/papers", unit.ID), url.Values{"link": {"https://papers.example.test/a"}}).AssertRedirectBackWithErrors("source_name")
	as.Post(fmt.Sprintf("/admin/admission/%d/papers", unit.ID), paper).AssertRedirectBackWithoutErrors()
	// The link is for staff. Students see the year once its questions are counted by chapter, until staff hide it.
	client.ActingAs(&admin).Get("/admin/admission").AssertSee("papers.example.test")
	client.ActingAs(&student).Get("/admission/sust-a").AssertOK().AssertDontSee("papers.example.test").AssertDontSee("2025-26")
	added := admissionUnit(t, client, "sust-a").Papers[0]
	pattern := []models.TemplatePart{{SubjectID: subject(t, client, "hsc_phy").ID, Count: 3}}
	if err := model.Update(client.Context(), &added, db.Values{"pattern": db.JSON[[]models.TemplatePart]{V: pattern}}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/admission/sust-a").AssertProp("sessions.0.session", "2025-26")
	paper.Set("hidden", "true")
	as.Put(fmt.Sprintf("/admin/admission/papers/%d", added.ID), paper).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/admission/sust-a").AssertOK().AssertDontSee("2025-26")
	client.ActingAs(&student).From("/admission/sust-a").Post("/admission/sust-a/patterns", url.Values{"session": {"2025-26"}}).AssertRedirectBackWithErrors("parts")

	// A circular that names the unit gives it its dates.
	circular := examCircular("SUST A", "2027-01-05T17:00", "2027-01-17", "hsc-science")
	circular.Set("admission_unit_id", id(unit.ID))
	client.ActingAs(&admin).From("/admin/circulars").Post("/admin/circulars", circular).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/admission/sust-a").AssertProp("exams.0.title_en", "SUST A")

	form.Set("active", "false")
	as.Put(fmt.Sprintf("/admin/admission/%d", unit.ID), form).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/admission/sust-a").AssertNotFound()
}

func TestArtsAdmissionSetsHaveNoAIWrittenQuestions(t *testing.T) {
	client := withAdmission(t)
	ctx := client.Context()
	chapter := versionedChapter(t, client, "gk_bd", 1)
	add := func(stem string, origin models.Origin, sources ...actions.SourceInput) int64 {
		q, err := actions.CreateQuestion(ctx, actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"ক", "খ", "গ", "ঘ"}, Correct: 1,
			Explanation: "কারণ", Difficulty: 3, Status: models.Published, Origin: origin, Sources: sources,
		})
		if err != nil {
			t.Fatal(err)
		}
		return q.ID
	}
	ai := map[int64]bool{}
	for i := range 8 {
		ai[add(fmt.Sprintf("AI-এর লেখা প্রশ্ন %d", i), models.FromAI)] = true
		add(fmt.Sprintf("সংগ্রহের প্রশ্ন %d", i), models.FromImport)
	}
	past := add("আসল ভর্তি পরীক্ষার প্রশ্ন", models.FromManual, actions.SourceInput{Exam: "Admission", Institution: "DU", Unit: "B", Year: 2024})

	check := func(name string) models.Attempt {
		t.Helper()
		set := latestSet(t, client)
		found := false
		for _, a := range set.Answers {
			if a.Question.Origin == models.FromAI {
				t.Errorf("%s: AI-written question %q", name, a.Question.Stem)
			}
			found = found || a.QuestionID == past
		}
		if !found {
			t.Errorf("%s: the real exam question is missing", name)
		}
		return set
	}

	arts := client.Create(studentFrom("du-b", "Dhaka"))
	client.ActingAs(&arts).Get("/tests/new").AssertOK().AssertProp("bankOnly", true)
	client.ActingAs(&arts).Post("/tests", url.Values{
		"mode": {"mock"}, "source": {"system"}, "count": {"5"}, "minutes": {"5"},
		"subject_ids[0]": {id(chapter.SubjectID)}, "chapter_ids[0]": {id(chapter.ID)},
	}).AssertRedirectContains("/tests/")
	check("the test builder")

	form := url.Values{"mode": {"mock"}, "minutes": {"5"}, "parts[0][subject_id]": {id(chapter.SubjectID)}, "parts[0][count]": {"5"}, "parts[0][chapter_ids][0]": {id(chapter.ID)}}
	hsc := client.Create(studentFrom("hsc-humanities", "Dhaka"))
	client.ActingAs(&hsc).Post("/admission/du-b/attempts", form).AssertRedirectContains("/tests/")
	check("a unit's mock test")

	count := func(unit string) int {
		subjects, err := catalog.AdmissionSubjects(ctx, admissionUnit(t, client, unit))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range subjects {
			for _, c := range s.Chapters {
				if c.ID == chapter.ID {
					return *c.QuestionsCount
				}
			}
		}
		t.Fatalf("%s has no such chapter", unit)
		return 0
	}
	// The medical unit tests general knowledge too, and still counts every question.
	if got, all := count("du-b"), count("medical"); all-got != len(ai) {
		t.Errorf("%d questions for Arts and %d for medical, want %d fewer", got, all, len(ai))
	}
}

func TestArtsAdmissionGroupsStudyEverySubjectTheirUnitsTest(t *testing.T) {
	client := withAdmission(t)
	want := []string{"hsc_ban1", "ban", "job_ban", "eng", "job_eng", "gk_bd", "job_bd", "gk_int", "job_int"}
	for _, group := range []string{"du-b", "gst-arts"} {
		_, subjects, err := catalog.TrackSubjects(client.Context(), group)
		if err != nil {
			t.Fatal(err)
		}
		slugs := make([]string, len(subjects))
		for i, s := range subjects {
			slugs[i] = s.Slug
		}
		if !slices.Equal(slugs, want) {
			t.Errorf("%s studies %v", group, slugs)
		}
	}
	for _, unit := range []string{"du-b", "ru-a", "cu-b", "jnu-b", "gst-b"} {
		if got := admissionUnit(t, client, unit).Subjects.V; !slices.Equal(got, want) {
			t.Errorf("%s tests %v", unit, got)
		}
	}
}

func TestAPastYearAndTheLikelyQuestionsOpenAsTestsOnThisSite(t *testing.T) {
	client := withAdmission(t)
	ctx := client.Context()
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	unit := admissionUnit(t, client, "du-a")
	physics, chemistry := subject(t, client, "hsc_phy"), subject(t, client, "hsc_che")
	heat, organic := versionedChapter(t, client, "hsc_phy", 11), versionedChapter(t, client, "hsc_che", 7)
	// The latest year asked three times as much about heat as about chemistry; the year before only organic chemistry.
	patterns := map[string][]models.TemplatePart{
		"2025-26": {{SubjectID: physics.ID, Count: 6, ChapterIDs: []int64{heat.ID}}, {SubjectID: chemistry.ID, Count: 2}},
		"2024-25": {{SubjectID: chemistry.ID, Count: 50, ChapterIDs: []int64{organic.ID}}},
	}
	for _, p := range unit.Papers {
		if err := model.Update(ctx, &p, db.Values{"pattern": db.JSON[[]models.TemplatePart]{V: patterns[*p.Session]}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Update(ctx, &unit, db.Values{"questions": 8, "minutes": 9, "negative_mark": 0.25}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/admission/du-a").AssertOK().
		AssertProp("sessions.0.session", "2025-26").AssertProp("sessions.0.asked", 8).AssertProp("sessions.0.chapters", 1).
		AssertProp("sessions.1.session", "2024-25").AssertPropMissing("sessions.2").
		AssertProp("likely.0.chapter_id", organic.ID).AssertProp("likely.0.asked", 50).
		AssertProp("likely.1.chapter_id", heat.ID).AssertPropMissing("likely.2")

	open := func(session string) (models.Attempt, map[int64]int) {
		client.ActingAs(&student).From("/admission/du-a").Post("/admission/du-a/patterns", url.Values{"session": {session}}).AssertRedirectContains("/tests/")
		attempt, count := latestSet(t, client), map[int64]int{}
		for _, a := range attempt.Answers {
			count[a.Question.SubjectID]++
		}
		if attempt.Mode != models.Mock || attempt.Total != 8 || attempt.NegativeMark != 0.25 || *attempt.DurationSeconds != 9*60 {
			t.Fatalf("%q: %+v", session, attempt)
		}

		return attempt, count
	}
	attempt, count := open("2025-26")
	if count[physics.ID] != 6 || count[chemistry.ID] != 2 || attempt.Title != "ঢাবি A ইউনিট (বিজ্ঞান): 2025-26 এর ধাঁচে" {
		t.Errorf("a past year: %v in %q", count, attempt.Title)
	}
	// Heat has 0.75 of the latest year and organic chemistry 0.85 of a year, out of 1.85: 3 and 4 of 8, then the rest 1.
	if _, count = open(""); count[physics.ID] != 3 || count[chemistry.ID] != 5 {
		t.Errorf("likely questions: %v", count)
	}

	client.ActingAs(&student).From("/admission/du-a").Post("/admission/du-a/patterns", url.Values{"session": {"2019-20"}}).AssertRedirectBackWithErrors("parts")
	client.ActingAs(&student).Post("/admission/nowhere/patterns", url.Values{}).AssertNotFound()
}

func TestADeployAddsChapterCountsAndKeepsTheOnesThere(t *testing.T) {
	client := withAdmission(t)
	ctx := client.Context()
	counted := 0
	for _, slug := range []string{"du-a", "du-b", "du-c", "ru-a", "cu-b", "jnu-b", "jnu-d", "gst-a", "gst-b", "gst-c", "ru-b", "ru-c", "cu-a", "cu-c", "cu-d", "jnu-a", "jnu-c", "medical", "agriculture"} {
		unit := admissionUnit(t, client, slug)
		has := false
		for _, p := range unit.Papers {
			if len(p.Pattern.V) > 0 {
				has = true
				counted++
			}
		}
		if !has {
			t.Errorf("%s has no counted paper", slug)
		}
	}
	paper := admissionUnit(t, client, "ru-a").Papers[0]
	mine := db.JSON[[]models.TemplatePart]{V: []models.TemplatePart{{SubjectID: 1, Count: 1}}}
	if err := model.Update(ctx, &paper, db.Values{"pattern": mine}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Admission(ctx); err != nil {
		t.Fatal(err)
	}
	if now := admissionUnit(t, client, "ru-a"); !slices.ContainsFunc(now.Papers, func(p models.AdmissionPaper) bool { return p.ID == paper.ID && len(p.Pattern.V) == 1 }) {
		t.Error("the deploy changed a pattern that was there")
	}
}

func TestArtsPatternTestsHaveNoAIWrittenQuestions(t *testing.T) {
	client := withAdmission(t)
	student := client.Create(studentFrom("hsc-humanities", "Dhaka"))
	client.ActingAs(&student).From("/admission/ru-a").Post("/admission/ru-a/patterns", url.Values{"session": {"2025-26"}}).AssertRedirectContains("/tests/")
	attempt := latestSet(t, client)
	seen := map[int64]bool{}
	for _, a := range attempt.Answers {
		if a.Question.Origin == models.FromAI {
			t.Errorf("question %d is written by AI", a.QuestionID)
		}
		if seen[a.QuestionID] {
			t.Errorf("question %d comes twice", a.QuestionID)
		}
		seen[a.QuestionID] = true
	}
	t.Logf("%d questions", attempt.Total)
}

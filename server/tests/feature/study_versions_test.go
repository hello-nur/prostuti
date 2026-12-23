package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

var banglaText = regexp.MustCompile(`\p{Bengali}`)

func versionedChapter(t *testing.T, client interface{ Context() context.Context }, slug string, number int) models.Chapter {
	t.Helper()
	c, err := model.Query[models.Chapter]().WhereEq("subject_id", subject(t, client, slug).ID).WhereEq("number", number).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestAStudentChoosesTheirVersion(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	motion := versionedChapter(t, client, "ssc_phy", 2)

	// Bangla until they choose, whatever language the menus are in.
	english := "en"
	student.Language = &english
	client.ActingAs(&student).Get("/profile").AssertOK().AssertProp("auth.user.study_version", "bn")
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("chapters.1.name", *motion.NameBn)

	client.ActingAs(&student).From("/profile").Put("/study-version", url.Values{"version": {"en"}}).
		AssertRedirect("/profile").AssertFlash("toast", "You now study in the English version.")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "study_version": "en"})
	student.StudyVersion = "en"
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("chapters.1.name", motion.Name)

	client.ActingAs(&student).From("/profile").Put("/study-version", url.Values{"version": {"fr"}}).AssertRedirectBackWithErrors("version")
}

func TestTheEnglishVersionIsOnlyForClassOneToTwelve(t *testing.T) {
	client := tests.New(t)
	physics := versionedChapter(t, client, "hsc_phy", 1)
	english := url.Values{"version": {"en"}}
	for _, group := range []struct{ level, track string }{{"jobs", "job-bcs"}, {"jobs", "job-bank"}, {"admission", "du-a"}, {"dakhil", "dakhil"}} {
		student := client.Create(factories.Student)
		if err := model.Update(client.Context(), student.Student, db.Values{"level": group.level, "track": group.track}); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&student).From("/profile").Put("/study-version", english).AssertRedirectBackWithErrors("version")
		client.AssertDatabaseHas("users", db.Values{"id": student.ID, "study_version": "bn"})

		// A student who chose English in school reads in Bangla once they join such a group.
		student.StudyVersion = "en"
		client.ActingAs(&student).Get("/profile").AssertOK().AssertProp("auth.user.study_version", "bn")
		if group.track == "du-a" {
			client.ActingAs(&student).Get("/subjects/hsc_phy").AssertOK().AssertProp("chapters.0.name", physics.In("bn").Name)
		}
	}
	for _, group := range []struct{ level, track string }{{"primary", "class-5"}, {"junior", "class-8"}, {"hsc", "hsc-science"}} {
		student := client.Create(factories.Student)
		if err := model.Update(client.Context(), student.Student, db.Values{"level": group.level, "track": group.track}); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&student).From("/profile").Put("/study-version", english).AssertRedirectBackWithoutErrors()
		client.AssertDatabaseHas("users", db.Values{"id": student.ID, "study_version": "en"})
	}
}

func TestTestsComeInTheStudentsVersion(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, version := range models.StudyVersions {
		for _, slug := range []string{"ssc_phy", "c6_sci"} {
			student := client.Create(factories.Student)
			if err := model.Update(ctx, &student, db.Values{"study_version": version}); err != nil {
				t.Fatal(err)
			}
			attempt, err := actions.StartAttempt(ctx, &student, actions.NewAttempt{SubjectIDs: []int64{subject(t, client, slug).ID}, Count: 5, Mode: "practice"})
			if err != nil {
				t.Fatal(err)
			}
			answers, err := catalog.SheetAnswers(ctx, attempt.ID)
			if err != nil || len(answers) != 5 {
				t.Fatalf("%s %s: %d questions, %v", slug, version, len(answers), err)
			}
			for _, a := range answers {
				if q := a.Question.In(version); banglaText.MatchString(q.Stem) != (version == "bn") {
					t.Errorf("%s in %s shows %q", slug, version, q.Stem)
				}
			}
		}
	}
}

func TestEveryStarterQuestionAndChapterHasBothVersions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	missing, err := db.Select[string](ctx, `select s.slug || ': ' || q.stem from questions q join subjects s on s.id = q.subject_id
		where q.type = 'mcq' and not (`+models.VersionSQL("q")+` and `+models.VersionSQL("q")+`)`, "bn", "en")
	if err != nil || len(missing) > 0 {
		t.Fatalf("%d questions lack a version (%v), such as %v", len(missing), err, missing[:min(3, len(missing))])
	}
	unnamed, err := db.Select[string](ctx, `select s.slug || ' ' || c.number from chapters c join subjects s on s.id = c.subject_id
		where not s.one_version and c.name_bn is null and c.name_en is null and c.name ~ '[A-Za-z]{4}'`)
	if err != nil || len(unnamed) > 0 {
		t.Fatalf("chapters without a second name: %v (%v)", unnamed, err)
	}

	// Seeding again adds nothing and keeps what staff wrote.
	motion := versionedChapter(t, client, "ssc_phy", 2)
	if err := model.Update(ctx, &motion, db.Values{"name_bn": "গতিবিদ্যা"}); err != nil {
		t.Fatal(err)
	}
	before, _ := db.Table("question_translations").Count(ctx)
	if err := seeders.Versions(ctx); err != nil {
		t.Fatal(err)
	}
	if after, _ := db.Table("question_translations").Count(ctx); after != before {
		t.Fatalf("seeding again went from %d to %d", before, after)
	}
	client.AssertDatabaseHas("chapters", db.Values{"id": motion.ID, "name_bn": "গতিবিদ্যা"})
}

func TestStaffWriteBothVersionsOfAQuestion(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_phy", 2)
	if _, err := db.Table("questions").WhereEq("chapter_id", chapter.ID).Update(client.Context(), db.Values{"status": models.Draft}); err != nil {
		t.Fatal(err)
	}
	form := map[string]any{"type": "mcq", "subject_id": chapter.SubjectID, "chapter_id": chapter.ID, "stem": "What is the SI unit of speed?",
		"options": []string{"m/s", "km/h", "m", "s"}, "correct": 0, "difficulty": 3, "status": "published"}
	client.ActingAs(&admin).From("/admin/questions/create").PostJSON("/admin/questions", form).AssertOK()
	q, err := model.Query[models.Question]().WhereEq("stem", "What is the SI unit of speed?").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Without a Bangla version it waits: Bangla students do not get it, and staff find it in the list.
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertProp("chapters.1.questions_count", 0)
	client.ActingAs(&admin).Get("/admin/questions?missing=bn").AssertOK().AssertProp("questions.total", 1).AssertProp("questions.data.0.id", q.ID)

	edit := fmt.Sprintf("/admin/questions/%d", q.ID)
	form["translation"] = map[string]any{"stem": "Speed unit?", "options": []string{"a", "b", "c", "d"}}
	client.ActingAs(&admin).From(edit+"/edit").PutJSON(edit, form).AssertUnprocessable()
	form["translation"] = map[string]any{"stem": "দ্রুতির এসআই একক কোনটি?", "options": []string{"মি./সে.", "", "মিটার", "সেকেন্ড"}}
	client.ActingAs(&admin).From(edit+"/edit").PutJSON(edit, form).AssertUnprocessable()
	form["translation"] = map[string]any{"stem": "দ্রুতির এসআই একক কোনটি?", "options": []string{"মি./সে.", "কিমি/ঘণ্টা", "মিটার", "সেকেন্ড"}, "explanation": "দ্রুতি = দূরত্ব ÷ সময়"}
	client.ActingAs(&admin).From(edit+"/edit").PutJSON(edit, form).AssertOK()
	client.AssertDatabaseHas("question_translations", db.Values{"question_id": q.ID, "language": "bn", "updated_by": admin.ID})
	client.ActingAs(&admin).Get(edit+"/edit").AssertOK().AssertProp("question.translation.options.1", "কিমি/ঘণ্টা")
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertProp("chapters.1.questions_count", 1)

	// A form without the other version leaves it; an emptied one removes it.
	delete(form, "translation")
	client.ActingAs(&admin).From(edit+"/edit").PutJSON(edit, form).AssertOK()
	client.AssertDatabaseHas("question_translations", db.Values{"question_id": q.ID})
	form["translation"] = map[string]any{"stem": "", "options": []string{"", "", "", ""}}
	client.ActingAs(&admin).From(edit+"/edit").PutJSON(edit, form).AssertOK()
	client.AssertDatabaseMissing("question_translations", db.Values{"question_id": q.ID})

	// The AI writes a draft for the editor and saves nothing.
	httpclienttest.New(client).Respond("api.groq.com/*", groqReply(`{"stem":"দ্রুতির একক কোনটি?","options":["মি./সে.","কিমি/ঘণ্টা","মিটার","সেকেন্ড"],"pairs":[],"parts":[],"explanation":""}`))
	client.ActingAs(&admin).PostJSON(edit+"/translation-draft", map[string]any{}).AssertOK().AssertJSONPath("stem", "দ্রুতির একক কোনটি?")
	client.AssertDatabaseMissing("question_translations", db.Values{"question_id": q.ID})
	client.ActingAs(&student).PostJSON(edit+"/translation-draft", map[string]any{}).AssertForbidden()
}

func TestAnswersInEitherVersionCount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	q, err := actions.CreateQuestion(ctx, actions.QuestionInput{Type: models.Fill, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem: "Plants make food in the ____.", Options: []string{"leaf"}, Status: models.Published, Origin: models.FromManual,
		Translation: &actions.TranslationInput{Stem: "উদ্ভিদ ____ এ খাদ্য তৈরি করে।", Options: []string{"পাতা"}}})
	if err != nil {
		t.Fatal(err)
	}
	full, err := model.Query[models.Question]().With("options", "translation").Find(ctx, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := full.In("bn"); got.Options[0].Text != "পাতা" || got.Options[0].ID != full.Options[0].ID || full.Options[0].Text != "leaf" {
		t.Fatalf("Bangla version = %+v, original = %+v", got.Options, full.Options)
	}
	for _, text := range []string{"leaf", "পাতা"} {
		attempt := models.Attempt{UserID: student.ID, Mode: "practice", Title: "Fill", Total: 1, StartedAt: q.CreatedAt}
		if err := model.Create(ctx, &attempt); err != nil {
			t.Fatal(err)
		}
		if err := model.Create(ctx, &models.AttemptAnswer{AttemptID: attempt.ID, QuestionID: q.ID, Position: 1}); err != nil {
			t.Fatal(err)
		}
		answer, err := actions.Respond(ctx, &attempt, q.ID, models.Response{Text: text})
		if err != nil || answer.IsCorrect == nil || !*answer.IsCorrect {
			t.Errorf("%q was not marked right: %+v, %v", text, answer, err)
		}
	}
}

func TestStaffNameChaptersAndMarkSharedSubjects(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	chapter := versionedChapter(t, client, "ssc_phy", 2)
	path := fmt.Sprintf("/admin/chapters/%d", chapter.ID)

	client.ActingAs(&admin).From("/admin/syllabus").Put(path, url.Values{"name": {"Motion"}, "name_bn": {"গতি ও বেগ"}, "name_en": {""}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "name_bn": "গতি ও বেগ", "name_en": nil})
	client.ActingAs(&admin).From("/admin/syllabus").Put(path, url.Values{"name": {"Motion"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "name_bn": "গতি ও বেগ"})
	client.ActingAs(&admin).From("/admin/syllabus").Put(path, url.Values{"name": {"Motion"}, "name_bn": {""}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "name_bn": nil})

	physics := subject(t, client, "ssc_phy")
	client.ActingAs(&admin).From("/admin/syllabus").Put(fmt.Sprintf("/admin/subjects/%d", physics.ID),
		url.Values{"name_en": {"Physics"}, "name_bn": {"পদার্থবিজ্ঞান"}, "one_version": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("subjects", db.Values{"id": physics.ID, "one_version": true})
}

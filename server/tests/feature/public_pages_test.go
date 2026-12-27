package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePublicSyllabusIsPlainHTMLWithOnlyPublishedQuestions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapter := chapterOf(t, client, "ssc_phy", 2)
	explanation := "Speed has size only; velocity also has a direction."
	for _, q := range []actions.QuestionInput{
		{Stem: "Which of these is a vector quantity?", Status: models.Published, Explanation: explanation},
		{Stem: "A secret question still in review?", Status: models.InReview},
	} {
		q.SubjectID, q.ChapterID, q.Options, q.Origin = chapter.SubjectID, chapter.ID, []string{"Speed", "Velocity", "Mass", "Time"}, models.FromManual
		q.Correct = 1
		if _, err := actions.CreateQuestion(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	empty := models.Chapter{SubjectID: chapter.SubjectID, Number: 99, Name: "Draft chapter"}
	if err := model.Create(ctx, &empty); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateQuestion(ctx, actions.QuestionInput{
		SubjectID: chapter.SubjectID, ChapterID: empty.ID, Stem: "Only a draft?", Options: []string{"a", "b", "c", "d"},
		Status: models.InReview, Origin: models.FromManual,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/learn").AssertOK().AssertSee("SSC").AssertSee("/learn/ssc/ssc-science").AssertDontSee(`data-page="app"`)
	client.Get("/learn/ssc").AssertOK().AssertSee("Science")
	client.Get("/learn/ssc/ssc-science").AssertOK().AssertSee("/learn/ssc/ssc-science/ssc_phy")
	client.Get("/learn/ssc/ssc-business/ssc_phy").AssertNotFound()
	client.Get("/learn/ssc/ssc-science/ssc_phy").AssertOK().AssertSee(chapter.Name)

	client.Get("/learn/ssc/ssc-science/ssc_phy/2").AssertSee("পদার্থবিজ্ঞান · অধ্যায় 2")
	page := client.Get("/learn/ssc/ssc-science/ssc_phy/2").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertSee("Which of these is a vector quantity?").
		AssertSee(explanation).
		AssertSee("✓ Answer").
		AssertSee("Practise free").
		AssertSee(`href="/register"`).
		AssertSee(`<meta name="description"`).
		AssertSee(`lang="bn"`).
		AssertDontSee("A secret question still in review?").
		AssertDontSee(`data-page="app"`)
	page.AssertSee("<title>" + *chapter.NameBn + " (" + chapter.Name + ") MCQ")

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/learn/ssc/ssc-science/ssc_phy/2").AssertOK().AssertSee(`href=\"/subjects/ssc_phy\"`)

	sitemap := client.Get("/sitemap.xml").AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8")
	sitemap.AssertSee("/learn/ssc/ssc-science/ssc_phy/2</loc>").AssertDontSee("/ssc_phy/99<")
	client.Get("/robots.txt").AssertOK().AssertSee("Sitemap: ").AssertSee("Disallow: /admin")
}

func TestAdminsSwitchPublicSectionsAndTheirWords(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2027, 1, 10, 4, 0, 0, 0, time.UTC))
	admin := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	science := trackOf(t, client, "ssc-science")
	if err := model.Create(client.Context(), &models.ExamRoutine{
		TrackID: science.ID, PaperNameEn: "Bangla 1st paper", PaperNameBn: "বাংলা ১ম পত্র", StartsAt: time.Date(2027, 2, 15, 4, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	client.Get("/learn/ssc/ssc-science/routine").AssertOK().AssertSee("Bangla 1st paper").AssertSee("Mon 15 Feb 2027, 10:00 AM")
	client.Get("/sitemap.xml").AssertOK().AssertSee("/learn/ssc/ssc-science/routine</loc>")

	off := url.Values{
		"learn[on]": {"false"}, "learn[title]": {"MCQ for every exam"}, "learn[description]": {"Free chapter MCQs."},
		"routines[on]": {"true"}, "routines[title]": {"Exam routines"}, "routines[description]": {"Every paper's date."},
	}
	client.ActingAs(&reviewer).From("/admin/public-pages").Put("/admin/public-pages", off).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/public-pages").AssertOK().AssertInertia("Admin/PublicPages").AssertProp("pages.learn.on", true)
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", off).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.public_pages_updated", "user_id": admin.ID})

	client.Get("/learn").AssertNotFound()
	client.Get("/learn/ssc/ssc-science/ssc_phy/1").AssertNotFound()
	client.Get("/sitemap.xml").AssertOK().AssertDontSee("/learn/ssc/ssc-science/ssc_phy").AssertSee("/routine</loc>")
	client.Get("/learn/ssc/ssc-science/routine").AssertOK().AssertSee("Every paper")

	off.Set("learn[on]", "true")
	off.Set("learn[title]", "")
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", off).AssertRedirectBackWithErrors("learn.title")
	off.Set("learn[title]", "MCQ for every exam")
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", off).AssertRedirectBackWithoutErrors()
	client.Get("/learn").AssertOK().AssertSee("<title>MCQ for every exam · Prostuti</title>").AssertSee("Free chapter MCQs.")
}

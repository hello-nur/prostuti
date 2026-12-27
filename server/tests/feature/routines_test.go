package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestStudentsCountDownToTheirGroupsNextPaper(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2027, 1, 10, 4, 0, 0, 0, time.UTC))
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	science := trackOf(t, client, "ssc-science")
	business := trackOf(t, client, "ssc-business")
	paper := func(track models.Track, name, starts string) url.Values {
		return url.Values{"track_id": {id(track.ID)}, "paper_name_en": {name}, "paper_name_bn": {name + " (bn)"}, "starts_at": {starts}}
	}

	client.ActingAs(&reviewer).From("/admin/routines").Post("/admin/routines", paper(science, "Bangla 1st paper", "2027-02-15T10:00")).AssertForbidden()
	as := client.ActingAs(&manager).From("/admin/routines")
	as.Post("/admin/routines", paper(science, "Bangla 1st paper", "2027-02-15T10:00")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/routines", paper(science, "Physics", "2027-03-01T10:00")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/routines", paper(science, "Old mock board", "2027-01-05T10:00")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/routines", paper(business, "Accounting", "2027-02-01T10:00")).AssertRedirectBackWithoutErrors()
	bad := paper(science, "Bad", "tomorrow")
	bad.Set("link", "not a link")
	as.Post("/admin/routines", bad).AssertRedirectBackWithErrors("starts_at", "link")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "routine.added", "user_id": manager.ID})
	client.ActingAs(&manager).Get("/admin/routines").AssertOK().AssertInertia("Admin/Routines")

	// 10 am in Dhaka is 4 am UTC.
	client.AssertDatabaseHas("exam_routines", db.Values{"paper_name_en": "Bangla 1st paper", "starts_at": time.Date(2027, 2, 15, 4, 0, 0, 0, time.UTC)})

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/dashboard").AssertOK().
		AssertProp("routine.0.paper_name_en", "Bangla 1st paper").
		AssertProp("routine.1.paper_name_en", "Physics")
	if papers, _ := actions.Routine(client.Context(), "ssc-science"); len(papers) != 2 {
		t.Fatalf("want the past paper and other groups' papers hidden, got %d", len(papers))
	}
	tokenBrowser(t, client, &student).GetJSON("/api/v1/routine").AssertOK().
		AssertJSONPath("papers.0.paper_name_bn", "Bangla 1st paper (bn)")

	// Once a paper starts it leaves the routine.
	client.TravelTo(time.Date(2027, 2, 15, 4, 1, 0, 0, time.UTC))
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("routine.0.paper_name_en", "Physics")

	first, err := model.Query[models.ExamRoutine]().WhereEq("paper_name_en", "Physics").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.Put(fmt.Sprintf("/admin/routines/%d", first.ID), paper(science, "Physics", "2027-03-02T10:00")).AssertRedirectBackWithoutErrors()
	as.Delete(fmt.Sprintf("/admin/routines/%d", first.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "routine.removed", "user_id": manager.ID})
	papers, err := actions.Routine(client.Context(), "ssc-science")
	if err != nil || len(papers) != 0 {
		t.Fatalf("want no papers left for science, got %v (%v)", papers, err)
	}
}

func TestTheSSCRoutineIsAddedOnceWithItsSource(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2026, 12, 23, 12, 0))
	ctx := client.Context()
	business := trackOf(t, client, "ssc-business")
	own := models.ExamRoutine{TrackID: business.ID, PaperNameEn: "Our own", PaperNameBn: "নিজেদের", StartsAt: dhakaTime(2027, 3, 14, 10, 0)}
	if err := model.Create(ctx, &own); err != nil {
		t.Fatal(err)
	}
	if err := seeders.ExamRoutines(ctx); err != nil {
		t.Fatal(err)
	}
	for slug, want := range map[string]int{"ssc-science": 14, "ssc-business": 1, "ssc-humanities": 14} {
		if papers, err := actions.Routine(ctx, slug); err != nil || len(papers) != want {
			t.Fatalf("%s: want %d papers, got %d (%v)", slug, want, len(papers), err)
		}
	}

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/dashboard").AssertOK().
		AssertProp("routine.0.paper_name_en", "Bangla 1st paper").
		AssertProp("routine.0.source_link", "https://www.dhakaprokash24.com/education/news/92849")
	client.AssertDatabaseHas("exam_routines", db.Values{"paper_name_en": "Physics", "starts_at": time.Date(2027, 3, 30, 4, 0, 0, 0, time.UTC)})
	client.Get("/learn/ssc/ssc-science/routine").AssertOK().AssertSee("Dhaka Prokash, 24 August 2026").AssertSee("dhakaeducationboard.gov.bd/data/")

	// A later deploy does not bring back what staff removed.
	if _, err := db.Table("exam_routines").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := seeders.ExamRoutines(ctx); err != nil {
		t.Fatal(err)
	}
	if n, _ := model.Query[models.ExamRoutine]().Count(ctx); n != 0 {
		t.Fatalf("want the removed papers to stay removed, got %d", n)
	}
}

func TestJobStudentsPractiseEachMonthsCurrentAffairs(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	bd := subject(t, client, "job_bd")
	open := url.Values{"subject_id": {id(bd.ID)}, "month": {"2026-12"}}

	client.ActingAs(&reviewer).From("/admin/current-affairs").Post("/admin/current-affairs", open).AssertForbidden()
	as := client.ActingAs(&manager).From("/admin/current-affairs")
	as.Post("/admin/current-affairs", open).AssertRedirectBackWithoutErrors()
	as.Post("/admin/current-affairs", open).AssertRedirectBackWithErrors("month")
	as.Post("/admin/current-affairs", url.Values{"subject_id": {id(bd.ID)}, "month": {"2027-01"}}).AssertRedirectBackWithoutErrors()
	if n, _ := model.Query[models.Chapter]().WhereEq("subject_id", bd.ID).WhereEq("name", "Current affairs · সাম্প্রতিক বিষয়াবলি").Count(client.Context()); n != 1 {
		t.Fatalf("want one current affairs chapter for both months, got %d", n)
	}
	topic, err := model.Query[models.Topic]().WhereEq("month", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if topic.Name != "December 2026 · ডিসেম্বর ২০২৬" {
		t.Fatalf("want a bilingual month name, got %q", topic.Name)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.current_affairs_added", "user_id": manager.ID})
	client.ActingAs(&manager).Get("/admin/current-affairs").AssertOK().AssertInertia("Admin/CurrentAffairs").AssertProp("topics.0.name", "January 2027 · জানুয়ারি ২০২৭")

	chapter, err := model.Find[models.Chapter](client.Context(), topic.ChapterID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 120 {
		if _, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: bd.ID, ChapterID: chapter.ID, TopicID: &topic.ID, Stem: fmt.Sprintf("December news %d?", i),
			Options: []string{"a", "b", "c", "d"}, Status: models.Published, Origin: models.FromManual,
		}); err != nil {
			t.Fatal(err)
		}
	}

	jobSeeker := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = new("jobs"), new("job-bcs")
	})))
	client.ActingAs(&jobSeeker).Get("/current-affairs").AssertOK().AssertInertia("CurrentAffairs").
		AssertProp("topics.0.name", "January 2027 · জানুয়ারি ২০২৭").
		AssertProp("topics.0.subject_bn", bd.NameBn).
		AssertProp("topics.1.questions", 120)
	client.ActingAs(&jobSeeker).Post("/tests", url.Values{
		"mode": {"practice"}, "subject_ids[0]": {id(bd.ID)}, "topic_ids[0]": {id(topic.ID)}, "count": {"100"},
	})
	if set := latestAttempt(t, client, jobSeeker.ID); set.Total != 100 {
		t.Fatalf("want a 100-question set, got %d", set.Total)
	}

	sscStudent := client.Create(factories.Student)
	client.ActingAs(&sscStudent).Get("/current-affairs").AssertOK().AssertProp("topics", []any{})
}

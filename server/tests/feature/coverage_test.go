package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestSubjectsAndChaptersFollowACurriculumFromSettings(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	as := client.ActingAs(&manager)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "curriculum": "2012"})

	as.From("/admin/syllabus").Put("/admin/chapters/"+id(chapter.ID), url.Values{"name": {chapter.Name}, "curriculum": {"1999"}}).
		AssertRedirectBackWithErrors("curriculum")
	as.From("/admin/syllabus").Put("/admin/chapters/"+id(chapter.ID), url.Values{"name": {chapter.Name}, "curriculum": {"2027"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "curriculum": "2027"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.chapter_renamed", "subject_id": chapter.ID})

	// Older pages that send only a name keep the curriculum.
	as.From("/admin/syllabus").Put("/admin/chapters/"+id(chapter.ID), url.Values{"name": {"Motion and force"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "name": "Motion and force", "curriculum": "2027"})

	as.From("/admin/syllabus").Post("/admin/subjects", url.Values{
		"slug": {"ssc_new_sci"}, "name_en": {"Science"}, "name_bn": {"বিজ্ঞান"}, "curriculum": {"2028"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("subjects", db.Values{"slug": "ssc_new_sci", "curriculum": "2028"})
	added, err := model.Query[models.Subject]().WhereEq("slug", "ssc_new_sci").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.From("/admin/syllabus").Post("/admin/chapters", url.Values{"subject_id": {id(added.ID)}, "name": {"Cells"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapters", db.Values{"subject_id": added.ID, "name": "Cells", "curriculum": "2028"})

	as.Get("/admin/syllabus").AssertOK().AssertProp("curricula", []string{"2012", "2027", "2028"})
}

func TestQuestionFiltersFindPastPapersDifficultyAndCurriculum(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&admin)
	motion := chapterOf(t, client, "ssc_phy", 2)
	boardQuestion(t, client, motion, "Dhaka", 2023)
	boardQuestion(t, client, motion, "Dhaka", 2024)
	rajshahi := boardQuestion(t, client, motion, "Rajshahi", 2024)
	if err := model.Update(client.Context(), rajshahi, db.Values{"difficulty": 5}); err != nil {
		t.Fatal(err)
	}

	as.Get("/admin/questions?board=Dhaka").AssertOK().AssertProp("questions.total", 2).AssertProp("sources.boards", []string{"Dhaka", "Rajshahi"})
	as.Get("/admin/questions?year=2024").AssertOK().AssertProp("questions.total", 2)
	as.Get("/admin/questions?board=Dhaka&year=2024").AssertOK().AssertProp("questions.total", 1)
	as.Get("/admin/questions?exam=SSC").AssertOK().AssertProp("questions.total", 3)
	as.Get("/admin/questions?exam=HSC").AssertOK().AssertProp("questions.total", 0)
	as.Get("/admin/questions?difficulty=5&chapter_id="+id(motion.ID)).AssertOK().AssertProp("questions.total", 1)
	as.Get("/admin/questions?origin=board").AssertOK().AssertProp("questions.total", 3)

	as.Get("/admin/questions?curriculum=2027").AssertOK().AssertProp("questions.total", 0)
	if err := model.Update(client.Context(), &motion, db.Values{"curriculum": "2027"}); err != nil {
		t.Fatal(err)
	}
	inMotion, err := model.Query[models.Question]().WhereEq("chapter_id", motion.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.Get("/admin/questions?curriculum=2027").AssertOK().AssertProp("questions.total", inMotion)
}

func TestCoverageCountsPublishedAndInReviewQuestionsPerChapter(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	motion := chapterOf(t, client, "ssc_phy", 2)
	if err := model.Update(client.Context(), &motion, db.Values{"curriculum": "2027"}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: motion.SubjectID, ChapterID: motion.ID, Stem: "Waiting for review?",
		Options: []string{"a", "b", "c", "d"}, Difficulty: 2, Status: models.InReview, Origin: models.FromManual,
	}); err != nil {
		t.Fatal(err)
	}
	count := func(status models.QuestionStatus) int {
		n, err := model.Query[models.Question]().WhereEq("chapter_id", motion.ID).WhereEq("status", status).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	chapter := "chapters.0."
	client.ActingAs(&reviewer).Get("/admin/coverage?curriculum=2027").AssertOK().AssertProp("total.chapters", 1).AssertProp("chapters", []any{})
	client.ActingAs(&reviewer).Get("/admin/coverage?curriculum=2027&subject="+id(motion.SubjectID)).AssertOK().
		AssertInertia("Admin/Coverage").
		AssertProp("target", 30).
		AssertProp(chapter+"id", motion.ID).
		AssertProp(chapter+"published", count(models.Published)).
		AssertProp(chapter+"review", 1)

	changeSettings(t, client, func(s *settings.Settings) { s.CoverageTarget = 50; s.StaffTwoFactor = false })
	client.ActingAs(&reviewer).Get("/admin/coverage").AssertOK().AssertProp("target", 50)

	client.ActingAs(&teacher).Get("/admin/coverage").AssertForbidden()
}

func TestCoverageShowsOnlySubjectsInTheReviewersScope(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))

	client.ActingAs(&reviewer).Get("/admin/coverage").AssertOK().
		AssertProp("levels.0.tracks.0.subjects.0.slug", "ssc_phy").
		AssertPropMissing("levels.0.tracks.0.subjects.0.chapters.0").
		AssertPropMissing("levels.0.tracks.0.subjects.1")
}

func TestAHiddenGroupCanBeOpenedAgainBelowItsTarget(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	changeSettings(t, client, func(s *settings.Settings) { s.CoverageTarget = 10_000; s.StaffTwoFactor = false })
	as := client.ActingAs(&admin)
	path := func(slug string) string {
		track, _ := trackWithSubjects(t, client, slug)
		return "/admin/tracks/" + id(track.ID) + "/switch"
	}
	canOpen := func(slug string) bool {
		track, _ := trackWithSubjects(t, client, slug)
		levels := as.Get("/admin/coverage").AssertOK().Prop[[]struct {
			Tracks []struct {
				NameEn  string `json:"name_en"`
				CanOpen bool   `json:"can_open"`
			} `json:"tracks"`
		}]("levels")
		for _, l := range levels {
			for _, row := range l.Tracks {
				if row.NameEn == track.NameEn {
					return row.CanOpen
				}
			}
		}
		t.Fatalf("%s is not on the page", slug)
		return false
	}

	as.From("/admin/coverage").Put(path("du-a"), url.Values{"active": {"false"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"slug": "du-a", "active": false})
	if !canOpen("du-a") {
		t.Fatal("a group students had before cannot be opened again")
	}
	as.From("/admin/coverage").Put(path("du-a"), url.Values{"active": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"slug": "du-a", "active": true})

	// Hiding a group that was never open does not count as having been open.
	as.From("/admin/coverage").Put(path("iba"), url.Values{"active": {"false"}}).AssertRedirectBackWithoutErrors()
	iba, _ := trackWithSubjects(t, client, "iba")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "track.hidden", "subject_id": iba.ID})
	if canOpen("iba") {
		t.Fatal("a new group can be opened below its target")
	}
	as.From("/admin/coverage").Put(path("iba"), url.Values{"active": {"true"}}).AssertRedirectBackWithErrors("active")
}

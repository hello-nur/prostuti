package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTeachersMakeAPaperSwapQuestionsAndSeeTheAnswers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	school := models.School{NameEn: "Motijheel Model School", NameBn: "মতিঝিল মডেল স্কুল", District: "Dhaka"}
	if err := model.Create(ctx, &school); err != nil {
		t.Fatal(err)
	}
	chemistry := subject(t, client, "ssc_che")
	application := models.TeacherApplication{UserID: teacher.ID, SchoolID: school.ID, SubjectID: &chemistry.ID, Status: models.Approved}
	if err := model.Create(ctx, &application); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&teacher).From("/teacher/papers/create")

	// The form starts with the teacher's own school, in the language of the paper.
	as.Get("/teacher/papers/create?version=bn").AssertOK().AssertInertia("Teacher/Papers/Create").
		AssertProp("school", school.NameBn).AssertProp("subject_id", chemistry.ID)
	as.Get("/teacher/papers/create?version=en").AssertOK().AssertProp("school", school.NameEn)

	chapter := chapterOf(t, client, "ssc_che", 2)
	for i := range 8 {
		mcqIn(t, client, chapter, fmt.Sprintf("Paper question %d?", i))
	}
	physics := chapterOf(t, client, "ssc_phy", 2)
	fields := func(change url.Values) url.Values {
		out := url.Values{"school": {"মতিঝিল মডেল স্কুল"}, "title": {"শ্রেণি পরীক্ষা"}, "minutes": {"20"}, "version": {"bn"},
			"subject_id": {id(chemistry.ID)}, "chapter_ids[0]": {id(chapter.ID)}, "mcqs": {"5"}, "written": {"0"}}
		for k, v := range change {
			out[k] = v
		}
		return out
	}
	as.Post("/teacher/papers", fields(url.Values{"school": {""}, "minutes": {"2"}})).AssertRedirectBackWithErrors("school", "minutes")
	as.Post("/teacher/papers", fields(url.Values{"mcqs": {"0"}})).AssertRedirectBackWithErrors("mcqs")
	as.Post("/teacher/papers", fields(url.Values{"chapter_ids[0]": {id(physics.ID)}})).AssertRedirectBackWithErrors("chapter_ids")
	as.Post("/teacher/papers", fields(nil))

	load := func() models.TeacherPaper {
		t.Helper()
		paper, err := model.Query[models.TeacherPaper]().WhereEq("teacher_id", teacher.ID).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return paper
	}
	paper := load()
	ids := paper.QuestionIDs.V
	if len(ids) != 5 {
		t.Fatalf("want 5 questions, got %v", ids)
	}
	outside, err := model.Query[models.Question]().WhereIn("id", ids).WhereNotIn("chapter_id", []int64{chapter.ID}).Count(ctx)
	if err != nil || outside != 0 {
		t.Fatalf("want only questions of the chosen chapter, got %d others (%v)", outside, err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "paper.created", "user_id": teacher.ID})
	at := fmt.Sprintf("/teacher/papers/%d", paper.ID)
	as.Get("/teacher/papers").AssertOK().AssertProp("papers.data.0.questions", 5)
	as.Get(at).AssertOK().AssertInertia("Teacher/Papers/Show").AssertProp("questions.0.id", ids[0]).AssertProp("questions.4.id", ids[4]).
		AssertProp("chapters.0", chapter.In("bn").Name)

	// Swapping keeps the place, and the new question was not on the paper before.
	as.Put(fmt.Sprintf("%s/questions/%d", at, ids[1]), nil).AssertRedirectBackWithoutErrors()
	swapped := load().QuestionIDs.V
	if len(swapped) != 5 || slices.Contains(ids, swapped[1]) || swapped[0] != ids[0] || swapped[2] != ids[2] {
		t.Fatalf("want only the second question changed: %v became %v", ids, swapped)
	}
	as.Delete(fmt.Sprintf("%s/questions/%d", at, swapped[0])).AssertRedirectBackWithoutErrors()
	if left := load().QuestionIDs.V; !slices.Equal(left, swapped[1:]) {
		t.Fatalf("want the first question gone, got %v", left)
	}
	as.Post(at+"/questions", url.Values{"type": {"mcq"}}).AssertRedirectBackWithoutErrors()
	if n := len(load().QuestionIDs.V); n != 5 {
		t.Fatalf("want 5 questions again, got %d", n)
	}
	// This chapter has no more creative questions than those published, so an empty pool changes nothing.
	if _, err := db.Table("questions").WhereEq("chapter_id", chapter.ID).WhereEq("type", models.CQ).Update(ctx, db.Values{"status": models.Hidden}); err != nil {
		t.Fatal(err)
	}
	as.Post(at+"/questions", url.Values{"type": {"cq"}}).AssertRedirectBackWithoutErrors()
	if n := len(load().QuestionIDs.V); n != 5 {
		t.Fatalf("want the paper unchanged, got %d questions", n)
	}

	// A question that staff hide later is marked, so the teacher swaps it.
	first := load().QuestionIDs.V[0]
	if _, err := db.Table("questions").WhereEq("id", first).Update(ctx, db.Values{"status": models.Hidden}); err != nil {
		t.Fatal(err)
	}
	as.Get(at).AssertProp("questions.0.taken_down", true).AssertProp("questions.1.taken_down", false)

	as.Put(at, url.Values{"school": {"New School"}, "title": {"Half-yearly"}, "minutes": {"30"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("teacher_papers", db.Values{"id": paper.ID, "school": "New School", "title": "Half-yearly", "minutes": 30})

	// Nobody else can open or change it.
	other := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	client.ActingAs(&other).Get(at).AssertNotFound()
	client.ActingAs(&other).Put(fmt.Sprintf("%s/questions/%d", at, first), nil).AssertNotFound()
	client.ActingAs(&other).Delete(at).AssertNotFound()
	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/teacher/papers").AssertForbidden()

	client.ActingAs(&teacher).Delete(at).AssertRedirect("/teacher/papers")
	client.AssertDatabaseMissing("teacher_papers", db.Values{"id": paper.ID})
}

func TestPapersTakeCreativeQuestionsWithTheirModelAnswers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	q := creativeQuestion(t, client)

	client.ActingAs(&teacher).Post("/teacher/papers", url.Values{"school": {"A School"}, "title": {"Class test"}, "minutes": {"40"},
		"version": {"en"}, "subject_id": {id(q.SubjectID)}, "chapter_ids[0]": {id(q.ChapterID)}, "mcqs": {"0"}, "written": {"15"}})
	paper, err := model.Query[models.TeacherPaper]().WhereEq("teacher_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(paper.QuestionIDs.V, q.ID) {
		t.Fatalf("want creative question %d on the paper, got %v", q.ID, paper.QuestionIDs.V)
	}
	i := slices.Index(paper.QuestionIDs.V, q.ID)
	client.ActingAs(&teacher).Get(fmt.Sprintf("/teacher/papers/%d", paper.ID)).AssertOK().
		AssertProp(fmt.Sprintf("questions.%d.parts.3.marks", i), 4).
		AssertProp(fmt.Sprintf("questions.%d.parts.0.answer", i), "Model: What is velocity?")
}

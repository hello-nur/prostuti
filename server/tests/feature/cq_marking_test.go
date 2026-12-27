package feature_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// creativeQuestion adds a published creative question with four parts worth 1, 2, 3 and 4 marks.
func creativeQuestion(t *testing.T, client *laraveltest.Client) models.Question {
	t.Helper()
	ctx := client.Context()
	chapter := chapterOf(t, client, "ssc_phy", 2)
	q := models.Question{SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Type: models.CQ, Stem: "A car starts from rest and reaches 20 m/s in 5 s.",
		Difficulty: 3, Language: "en", Status: models.Published}
	if err := model.Create(ctx, &q); err != nil {
		t.Fatal(err)
	}
	for i, prompt := range []string{"What is velocity?", "Why is speed a scalar?", "Find the acceleration.", "Compare the two motions."} {
		answer := "Model: " + prompt
		p := models.CQPart{QuestionID: q.ID, Part: i + 1, Prompt: prompt, ModelAnswer: &answer, Marks: i + 1}
		if err := model.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
		q.Parts = append(q.Parts, p)
	}

	return q
}

func cqMarks(parts ...string) httpclienttest.Response {
	return groqReply(`{"parts":[` + strings.Join(parts, ",") + `]}`)
}

func TestWrittenAnswersAreMarkedAndNeverAboveAPartsMarks(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	q := creativeQuestion(t, client)

	fake := httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(groqReply("It has no direction"), cqMarks(
		`{"part":1,"read":"Speed with direction","marks":5,"missing":"","feedback":"Well done."}`,
		`{"part":2,"read":"It has no direction","marks":2,"missing":"","feedback":"Good."}`,
		`{"part":3,"read":"a = 20/5","marks":-1,"missing":"The unit m/s²","feedback":"Write the unit."}`,
	)))

	client.ActingAs(&student).Get(fmt.Sprintf("/creative/%d/answer", q.ID)).AssertOK().AssertInertia("Creative/Answer").
		AssertProp("limit", 3).AssertProp("question.parts.0.model_answer", nil)
	client.ActingAs(&student).From(fmt.Sprintf("/creative/%d/answer", q.ID)).
		Upload(fmt.Sprintf("/creative/%d/answers", q.ID), url.Values{}).AssertRedirectBackWithErrors("answer_1")
	res := client.ActingAs(&student).Upload(fmt.Sprintf("/creative/%d/answers", q.ID),
		url.Values{"answer_1": {"Velocity is speed in a given direction."}, "answer_3": {"a = 20/5 = 4"}},
		webtest.FakeImage("image_2", "part-two.png", 400, 300))
	res.AssertRedirectContains("/cq-answers/")

	answer, err := model.Query[models.CQAnswer]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil || answer.Status != models.CQMarked {
		t.Fatalf("want a marked answer, got %+v (%v)", answer, err)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, "qwen/qwen3.8-27b") && strings.Contains(body, `"image_url"`)
	})
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, "It has no direction") && strings.Contains(body, "Find the acceleration.") && !strings.Contains(body, `"image_url"`)
	})

	show := client.ActingAs(&student).Get(fmt.Sprintf("/cq-answers/%d", answer.ID)).AssertOK().AssertInertia("Creative/Marked").
		AssertProp("total", 3).AssertProp("max", 10).AssertProp("question.parts.0.model_answer", "Model: What is velocity?")
	marks := map[float64]float64{}
	for i := range 3 {
		marks[show.Prop[float64](fmt.Sprintf("parts.%d.cq_part_id", i))] = show.Prop[float64](fmt.Sprintf("parts.%d.ai_marks", i))
	}
	if marks[float64(q.Parts[0].ID)] != 1 || marks[float64(q.Parts[1].ID)] != 2 || marks[float64(q.Parts[2].ID)] != 0 {
		t.Fatalf("want marks kept within 0 and each part's marks, got %v", marks)
	}

	// Only the student (or their teacher) may see the photo.
	photo, err := model.Query[models.CQAnswerPart]().WhereEq("cq_answer_id", answer.ID).WhereNotNull("image_path").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(fmt.Sprintf("/cq-answers/%d/parts/%d/image", answer.ID, photo.ID)).AssertOK().AssertHeader("Content-Type", "image/png")
	client.ActingAs(&other).Get(fmt.Sprintf("/cq-answers/%d/parts/%d/image", answer.ID, photo.ID)).AssertNotFound()
	client.ActingAs(&other).Get(fmt.Sprintf("/cq-answers/%d", answer.ID)).AssertNotFound()
}

func TestTheCreativeListShowsWhatTheStudentGotForEachQuestion(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	q := creativeQuestion(t, client)
	answer := func(user models.User, status string, marks ...int) models.CQAnswer {
		t.Helper()
		a := models.CQAnswer{UserID: user.ID, QuestionID: q.ID, Status: status}
		if err := model.Create(ctx, &a); err != nil {
			t.Fatal(err)
		}
		for i, m := range marks {
			if err := model.Create(ctx, &models.CQAnswerPart{CQAnswerID: a.ID, CQPartID: q.Parts[i].ID, AIMarks: &m}); err != nil {
				t.Fatal(err)
			}
		}
		return a
	}
	page := func() *webtest.Response {
		t.Helper()
		return client.ActingAs(&student).Get("/creative?subject=ssc_phy&chapter=2").AssertOK()
	}
	key := fmt.Sprintf("results.%d", q.ID)

	answer(other, models.CQMarked, 1, 2)
	page().AssertProp("results", map[string]any{})

	answer(student, models.CQMarked, 1)
	latest := answer(student, models.CQMarked, 1, 2, 2)
	// The newest answer counts, and one that could not be marked does not hide it.
	answer(student, models.CQFailed)
	page().AssertProp(key+".answer_id", latest.ID).AssertProp(key+".marks", 5).AssertProp(key+".out_of", 10)

	teacherMark := 3
	part, err := model.Query[models.CQAnswerPart]().WhereEq("cq_answer_id", latest.ID).WhereEq("cq_part_id", q.Parts[2].ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &part, db.Values{"teacher_marks": teacherMark}); err != nil {
		t.Fatal(err)
	}
	page().AssertProp(key+".marks", 6)
}

func TestMarkingLimitsAndTeacherOverrides(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	student := client.Create(factories.Student)
	q := creativeQuestion(t, client)
	cfg := settings.Defaults()
	cfg.AITextOnly = false
	cfg.ShareSiteAI = true
	cfg.CQMarking.PerDay = 1
	cfg.StaffTwoFactor = false
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).Respond("api.groq.com/*", cqMarks(`{"part":4,"read":"","marks":2,"missing":"A decision","feedback":"Say which is better and why."}`))

	// The app sends a photo as base64.
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	app := tokenBrowser(t, client, &student)
	app.PostJSON(fmt.Sprintf("/api/v1/creative-questions/%d/answers", q.ID), map[string]any{
		"parts": []map[string]any{{"part": 4, "image": "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())}},
	}).AssertCreated().AssertJSONPath("answer.status", "marked").AssertJSONPath("total", 2)
	app.PostJSON(fmt.Sprintf("/api/v1/creative-questions/%d/answers", q.ID), map[string]any{
		"parts": []map[string]any{{"part": 1, "answer": "Speed with direction"}},
	}).AssertUnprocessable()
	answer, err := model.Query[models.CQAnswer]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	part, err := model.Query[models.CQAnswerPart]().WhereEq("cq_answer_id", answer.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Only a teacher of the student's class can change the mark, and never above the part's 4 marks.
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	stranger := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	class := models.Classroom{TeacherID: teacher.ID, Name: "Science A", InviteCode: "CQTEST"}
	if err := model.Create(ctx, &class); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("classroom_members").Insert(ctx, db.Values{"classroom_id": class.ID, "user_id": student.ID, "created_at": client.Now(), "updated_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/teacher/written-answers/%d/parts/%d", answer.ID, part.ID)
	client.ActingAs(&stranger).From("/teacher/written-answers").Put(path, url.Values{"marks": {"3"}}).AssertNotFound()
	client.ActingAs(&teacher).Get("/teacher/written-answers").AssertOK().AssertProp("answers.data.0.id", answer.ID)
	client.ActingAs(&teacher).Get(fmt.Sprintf("/teacher/written-answers/%d/parts/%d/image", answer.ID, part.ID)).AssertNotFound()
	client.ActingAs(&teacher).Get(fmt.Sprintf("/cq-answers/%d/parts/%d/image", answer.ID, part.ID)).AssertOK()
	client.ActingAs(&teacher).From(fmt.Sprintf("/teacher/written-answers/%d", answer.ID)).Put(path, url.Values{"marks": {"5"}}).AssertRedirectBackWithErrors("marks")
	client.ActingAs(&teacher).From(fmt.Sprintf("/teacher/written-answers/%d", answer.ID)).Put(path, url.Values{"marks": {"3"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("cq_answer_parts", db.Values{"id": part.ID, "ai_marks": 2, "teacher_marks": 3, "teacher_id": teacher.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "cq.mark_changed", "user_id": teacher.ID})
	app.GetJSON(fmt.Sprintf("/api/v1/cq-answers/%d", answer.ID)).AssertOK().AssertJSONPath("total", 3).AssertJSONPath("parts.0.teacher_marks", 3)
}

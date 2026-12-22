package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestStudentsAskModeratorsApproveAndTeachersAnswer(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 2)
	topic := topicWithQuestions(t, client, chapter, "Velocity", 0)
	ask := url.Values{"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)},
		"body": {"Why is velocity a vector but speed is not?"}}

	// A subject outside the student's group, rude words and short questions are refused.
	ielts, err := model.Query[models.Subject]().WhereEq("slug", "ielts_speaking").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).From("/ask").Post("/ask", url.Values{"subject_id": {id(ielts.ID)}, "body": ask["body"]}).
		AssertRedirectBackWithErrors("subject_id")
	client.ActingAs(&student).From("/ask").Post("/ask", url.Values{"subject_id": ask["subject_id"], "body": {"you bastard teacher, answer this"}}).
		AssertRedirectBackWithErrors("body")
	client.ActingAs(&student).From("/ask").Post("/ask", url.Values{"subject_id": ask["subject_id"], "body": {"why?"}}).
		AssertRedirectBackWithErrors("body")
	client.ActingAs(&student).From("/ask").Post("/ask", ask).AssertRedirectBackWithoutErrors()
	q, err := model.Query[models.BoardQuestion]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if q.Status != models.BoardPending {
		t.Fatalf("new question status = %q", q.Status)
	}

	// Pending questions show only to the asker and the moderators.
	client.ActingAs(&student).Get("/ask").AssertOK().AssertInertia("Board/Index").AssertProp("board.items.0.mine", true).
		AssertProp("board.left", 2)
	client.ActingAs(&other).Get("/ask").AssertOK().AssertProp("board.items", []any{})
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertNotFound()
	client.ActingAs(&teacher).Get("/admin/board?tab=pending").AssertForbidden()
	client.ActingAs(&support).Get("/admin/board").AssertOK().AssertInertia("Admin/Board").AssertProp("tab", "pending").
		AssertProp("items.0.id", q.ID)

	// Only moderators approve; only approved questions can be answered, and only by teachers.
	path := fmt.Sprintf("/admin/board/%d", q.ID)
	client.ActingAs(&teacher).From("/admin/board").Put(path, url.Values{"approve": {"true"}}).AssertForbidden()
	client.ActingAs(&teacher).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction."}}).
		AssertRedirectBackWithErrors("body")
	client.ActingAs(&support).From("/admin/board").Put(path, url.Values{"approve": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.approved", "user_id": support.ID})
	client.ActingAs(&support).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction."}}).AssertForbidden()
	client.ActingAs(&teacher).Get("/admin/board").AssertOK().AssertProp("tab", "answer").AssertProp("items.0.id", q.ID)
	client.ActingAs(&teacher).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction; speed is only how fast."}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.answered", "user_id": teacher.ID})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "url": fmt.Sprintf("/ask/%d", q.ID)})

	// Everyone in the group sees the answered question; the app gets the same board.
	client.ActingAs(&other).Get("/ask?subject=ssc_phy").AssertOK().AssertProp("board.items.0.answers.0.teacher", teacher.Name).
		AssertProp("board.items.0.mine", false)
	tokenBrowser(t, client, &other).GetJSON(fmt.Sprintf("/api/v1/ask/%d", q.ID)).AssertOK().
		AssertJSONPath("answers.0.body", "Because velocity has a direction; speed is only how fast.")

	// A moderator hides a poor answer; students stop seeing it.
	answer, err := model.Query[models.BoardAnswer]().WhereEq("board_question_id", q.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&support).From("/admin/board").Put(fmt.Sprintf("/admin/board-answers/%d", answer.ID), url.Values{"hidden": {"true"}}).
		AssertRedirectBackWithoutErrors()
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertOK().AssertProp("item.answers", []any{})
	client.ActingAs(&support).From("/admin/board").Put(fmt.Sprintf("/admin/board-answers/%d", answer.ID), url.Values{"hidden": {"false"}}).
		AssertRedirectBackWithoutErrors()

	// A content manager turns the answer into the topic's concept card.
	card := url.Values{"topic_id": {id(topic.ID)}, "body_en": {"Velocity is speed in a direction."}, "body_bn": {"বেগ হলো নির্দিষ্ট দিকে দ্রুতি।"}}
	cardPath := fmt.Sprintf("/admin/board-answers/%d/card", answer.ID)
	client.ActingAs(&teacher).From("/admin/board").Post(cardPath, card).AssertForbidden()
	wrong := topicWithQuestions(t, client, chapterOf(t, client, "ssc_che", 1), "Atoms", 0)
	client.ActingAs(&manager).From("/admin/board").Post(cardPath, url.Values{"topic_id": {id(wrong.ID)}, "body_en": card["body_en"], "body_bn": card["body_bn"]}).
		AssertRedirectBackWithErrors("topic_id")
	client.ActingAs(&manager).From("/admin/board").Post(cardPath, card).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("concept_cards", db.Values{"topic_id": topic.ID, "body_en": "Velocity is speed in a direction.", "updated_by": manager.ID})
	client.AssertDatabaseHas("board_answers", db.Values{"id": answer.ID, "card_topic_id": topic.ID})
}

func TestTheBoardLimitsQuestionsADayAndRejectedOnesStayPrivate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 1)

	client.ActingAs(&support).From("/admin/board").Put("/admin/board-settings", url.Values{"questions_per_day": {"1"}, "video_mb": {"30"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.board_updated", "user_id": support.ID})
	cfg, err := settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Board.QuestionsPerDay != 1 || cfg.Board.VideoMB != 30 {
		t.Fatalf("board settings = %+v", cfg.Board)
	}

	app := tokenBrowser(t, client, &student)
	app.PostJSON("/api/v1/ask", map[string]any{"subject_id": chapter.SubjectID, "body": "What is the SI unit of force, and why?"}).AssertStatus(201)
	app.PostJSON("/api/v1/ask", map[string]any{"subject_id": chapter.SubjectID, "body": "And what is the SI unit of work?"}).AssertUnprocessable()

	q, err := model.Query[models.BoardQuestion]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&support).From("/admin/board").Put(fmt.Sprintf("/admin/board/%d", q.ID), url.Values{"approve": {"false"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertOK().AssertProp("item.status", "rejected")
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertNotFound()
	app.GetJSON("/api/v1/ask").AssertOK().AssertJSONPath("left", float64(0))
}

func TestTopicsLinkAVideoExplainerShownUnderTheCard(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	disk := client.Disk("public")
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 2)
	topic := topicWithQuestions(t, client, chapter, "Velocity", 0)
	err := db.Table("concept_cards").Insert(client.Context(), db.Values{
		"topic_id": topic.ID, "body_en": "Velocity is speed in a direction.", "body_bn": "বেগ হলো নির্দিষ্ট দিকে দ্রুতি।",
		"created_at": client.Now(), "updated_at": client.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/topics/%d/video", topic.ID)

	client.ActingAs(&reviewer).From("/admin/syllabus").Post(path, url.Values{"video_url": {"https://youtu.be/dQw4w9WgXcQ"}}).AssertForbidden()
	client.ActingAs(&manager).From("/admin/syllabus").Post(path, url.Values{"video_url": {"https://example.com/video"}}).AssertRedirectBackWithErrors("video_url")
	client.ActingAs(&manager).From("/admin/syllabus").Post(path, url.Values{"video_url": {"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.video_saved", "user_id": manager.ID})

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().
		AssertProp("cards.0.video.kind", "youtube").
		AssertProp("cards.0.video.embed", "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ")
	tokenBrowser(t, client, &student).GetJSON("/api/v1/packs/ssc_phy").AssertOK().
		AssertJSONPath("cards.0.video.url", "https://www.youtube.com/watch?v=dQw4w9WgXcQ")

	// An uploaded MP4 replaces the link; removing the video deletes the file.
	mp4 := append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}, make([]byte, 64)...)
	client.ActingAs(&manager).From("/admin/syllabus").Upload(path, nil, webtest.File{Field: "file", Name: "velocity.mp4", Content: mp4}).AssertRedirectBackWithoutErrors()
	topic, err = model.Query[models.Topic]().Find(client.Context(), topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if topic.VideoPath == nil || topic.VideoURL != nil {
		t.Fatalf("after upload: path %v, url %v", topic.VideoPath, topic.VideoURL)
	}
	disk.AssertExists(*topic.VideoPath)
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("cards.0.video.kind", "file")

	client.ActingAs(&manager).From("/admin/syllabus").Delete(path).AssertRedirectBackWithoutErrors()
	disk.AssertMissing(*topic.VideoPath)
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("cards.0.video", nil)
}

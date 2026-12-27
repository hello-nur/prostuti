package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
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
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor, s.Board.AIAnswers = false, false })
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
	client.ActingAs(&student).Get("/ask").AssertOK().AssertInertia("Board/Index").AssertProp("items.data.0.mine", true).
		AssertProp("board.left", 2)
	client.ActingAs(&other).Get("/ask").AssertOK().AssertProp("items.data", []any{})
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertNotFound()
	client.ActingAs(&teacher).Get("/admin/board?tab=pending").AssertForbidden()
	client.ActingAs(&support).Get("/admin/board").AssertOK().AssertInertia("Admin/Board").AssertProp("tab", "pending").
		AssertProp("items.data.0.id", q.ID)

	// Only moderators approve; only approved questions can be answered, and only by teachers.
	path := fmt.Sprintf("/admin/board/%d", q.ID)
	client.ActingAs(&teacher).From("/admin/board").Put(path, url.Values{"approve": {"true"}}).AssertForbidden()
	client.ActingAs(&teacher).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction."}}).
		AssertRedirectBackWithErrors("body")
	client.ActingAs(&support).From("/admin/board").Put(path, url.Values{"approve": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.approved", "user_id": support.ID})
	client.ActingAs(&support).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction."}}).AssertForbidden()
	client.ActingAs(&teacher).Get("/admin/board").AssertOK().AssertProp("tab", "answer").AssertProp("items.data.0.id", q.ID)
	client.ActingAs(&teacher).From("/admin/board").Post(path+"/answers", url.Values{"body": {"Because velocity has a direction; speed is only how fast."}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.answered", "user_id": teacher.ID})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "url": fmt.Sprintf("/ask/%d", q.ID)})

	// Everyone in the group sees the answered question; the app gets the same board.
	client.ActingAs(&other).Get("/ask?subject=ssc_phy").AssertOK().AssertProp("items.data.0.answers.0.teacher", teacher.Name).
		AssertProp("items.data.0.mine", false)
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

func TestTheAITutorAnswersChecksAndLeavesDoubtsToPeople(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	ctx := client.Context()
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 2)
	fake := httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		// The first answer fails the check, the second passes.
		groqReply(`{"allowed":true,"sure":true,"answer":"The force is 5 N.","reason":""}`),
		groqReply(`{"correct":false,"problem":"2 kg times 5 m/s² is 10 N, not 5 N."}`),
		groqReply(`{"allowed":true,"sure":true,"answer":"F = ma = 2 × 5 = 10 N.","reason":""}`),
		groqReply(`{"correct":true,"problem":""}`),
		// Unsure: kept as a hidden draft.
		groqReply(`{"allowed":true,"sure":false,"answer":"It may be 3 m.","reason":"The figure is missing."}`),
		// Not about studies.
		groqReply(`{"allowed":false,"sure":true,"answer":"","reason":"It asks for a phone number."}`),
	))
	ask := func(body string) models.BoardQuestion {
		t.Helper()
		client.ActingAs(&student).From("/ask").Post("/ask", url.Values{"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)}, "body": {body}}).
			AssertRedirectBackWithoutErrors()
		q, err := model.Query[models.BoardQuestion]().WhereEq("user_id", student.ID).OrderByDesc("id").First(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return q
	}

	q := ask("What force gives a 2 kg body an acceleration of 5 m/s²?")
	if q.Status != models.BoardApproved || q.AIStatus == nil || *q.AIStatus != models.BoardAIAnswered {
		t.Fatalf("after the check: status %q, AI %v", q.Status, q.AIStatus)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return strings.Contains(string(r.Body), "refused by a checker") && strings.Contains(string(r.Body), "10 N, not 5 N")
	})
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertOK().
		AssertProp("item.answers.0.by_ai", true).AssertProp("item.answers.0.teacher", actions.BoardAITutor).
		AssertProp("item.answers.0.body", "F = ma = 2 × 5 = 10 N.").AssertProp("item.answers.0.checked_by", nil)
	tokenBrowser(t, client, &other).GetJSON(fmt.Sprintf("/api/v1/ask/%d", q.ID)).AssertOK().
		AssertJSONPath("answers.0.teacher", actions.BoardAITutor).AssertJSONPath("answers.0.teacher_id", float64(0))
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "url": fmt.Sprintf("/ask/%d", q.ID)})

	// A teacher corrects it, and students see who checked it; support staff may not.
	answer, err := model.Query[models.BoardAnswer]().WhereEq("board_question_id", q.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	check := fmt.Sprintf("/admin/board-answers/%d/check", answer.ID)
	body := url.Values{"body": {"F = ma, so F = 2 × 5 = 10 N, along the acceleration."}}
	client.ActingAs(&support).From("/admin/board").Put(check, body).AssertForbidden()
	client.ActingAs(&teacher).From("/admin/board").Put(check, body).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.answer_checked", "user_id": teacher.ID})
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", q.ID)).AssertProp("item.answers.0.checked_by", teacher.Name).
		AssertProp("item.answers.0.body", body.Get("body"))

	// An unsure answer stays hidden until staff use it. Students do not see the reason or the draft.
	unsure := ask("How far does the ball in the figure go?")
	if unsure.Status != models.BoardPending || *unsure.AIStatus != models.BoardAIUnsure {
		t.Fatalf("unsure question: status %q, AI %q", unsure.Status, *unsure.AIStatus)
	}
	client.ActingAs(&student).Get(fmt.Sprintf("/ask/%d", unsure.ID)).AssertOK().AssertProp("item.answers", []any{}).
		AssertProp("item.ai_status", "unsure").AssertDontSee("The figure is missing")
	client.ActingAs(&support).Get("/admin/board?tab=pending").AssertOK().AssertProp("items.data.0.answers.0.hidden", true).
		AssertProp("items.data.0.ai_note", "The AI tutor was not sure: The figure is missing.")
	draft, err := model.Query[models.BoardAnswer]().WhereEq("board_question_id", unsure.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&support).From("/admin/board").Put(fmt.Sprintf("/admin/board-answers/%d", draft.ID), url.Values{"hidden": {"false"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("board_questions", db.Values{"id": unsure.ID, "status": models.BoardApproved})
	client.ActingAs(&other).Get(fmt.Sprintf("/ask/%d", unsure.ID)).AssertOK().AssertProp("item.answers.0.body", "It may be 3 m.")

	// A question that does not belong on the board waits for a moderator with no draft.
	private := ask("Can someone give me the number of a good tutor?")
	if private.Status != models.BoardPending {
		t.Fatalf("private question status = %q", private.Status)
	}
	client.AssertDatabaseMissing("board_answers", db.Values{"board_question_id": private.ID})
}

func TestStaffSendAWaitingQuestionToTheAITutor(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 1)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor, s.Board.AIAnswers = false, false })
	client.ActingAs(&student).Get("/ask").AssertOK().AssertProp("board.ai", false)
	client.ActingAs(&student).From("/ask").Post("/ask", url.Values{"subject_id": {id(chapter.SubjectID)}, "body": {"What is the SI unit of force?"}}).
		AssertRedirectBackWithoutErrors()
	q, err := model.Query[models.BoardQuestion]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if q.AIStatus != nil || q.Status != models.BoardPending {
		t.Fatalf("with AI answers off: status %q, AI %v", q.Status, q.AIStatus)
	}

	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(`{"allowed":true,"sure":true,"answer":"The newton, N.","reason":""}`), groqReply(`{"correct":true,"problem":""}`)))
	path := fmt.Sprintf("/admin/board/%d/ai-answer", q.ID)
	client.ActingAs(&reviewer).From("/admin").Post(path, url.Values{}).AssertForbidden()
	client.ActingAs(&support).From("/admin/board").Post(path, url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "board.ai_asked", "user_id": support.ID})
	client.AssertDatabaseHas("board_answers", db.Values{"board_question_id": q.ID, "by_ai": true, "hidden": false})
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

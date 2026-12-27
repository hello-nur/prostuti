package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/smstest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/catalog"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestStudentsFilterPastBoardQuestions(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	boardQuestion(t, client, chapter, "Dhaka", 2023)
	boardQuestion(t, client, chapter, "Rajshahi", 2022)

	client.ActingAs(&student).Get("/bank").AssertOK().AssertInertia("Bank/Index").
		AssertProp("questions.total", 2).AssertProp("years", []any{2023.0, 2022.0})
	client.ActingAs(&student).Get("/bank?board=Dhaka").AssertProp("questions.total", 1).
		AssertProp("questions.data.0.sources", []any{"SSC Dhaka Board 2023"}).
		AssertProp("years", []any{2023.0})
	client.ActingAs(&student).Get("/bank?board=Dhaka&year=2022").AssertProp("questions.total", 0)
}

func TestPastBoardBankExcludesAIQuestionsEvenWhenTheyHaveSourceMetadata(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	paper := authorizedQuestionPaper(t, client.Context(), chapter.SubjectID, "Rajshahi", 2023, "ai-question")
	_, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem: "AI-generated question with a claimed board source?", Options: []string{"one", "two", "three", "four"},
		Status: models.Published, Origin: models.FromAI,
		Sources: []actions.SourceInput{{Exam: "SSC", Board: "Rajshahi", Year: 2023, PaperID: paper.ID, PaperItem: "1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	pendingPaper := authorizedQuestionPaper(t, client.Context(), chapter.SubjectID, "Rajshahi", 2023, "pending-question")
	_, err = actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem: "Synthetic board question from a paper whose permission was revoked?", Options: []string{"one", "two", "three", "four"},
		Status: models.Published, Origin: models.FromBoard,
		Sources: []actions.SourceInput{{Exam: "SSC", Board: "Rajshahi", Year: 2023, PaperID: pendingPaper.ID, PaperItem: "1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &pendingPaper, db.Values{"rights_status": models.PaperRightsPending}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).Get("/bank?board=Rajshahi").
		AssertProp("questions.total", 0).
		AssertProp("years", []any{})
}

func TestCreativeQuestionsShowTheirFourParts(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_phy", 2)

	form := url.Values{
		"type": {"cq"}, "subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)},
		"stem":       {"A car starts from rest and reaches 20 m/s in 5 s."},
		"difficulty": {"3"}, "status": {"published"},
	}
	for i, prompt := range []string{"What is velocity?", "Why is speed a scalar?", "Find the acceleration.", "Compare the two motions."} {
		form.Set(fmt.Sprintf("parts[%d][prompt]", i), prompt)
		form.Set(fmt.Sprintf("parts[%d][model_answer]", i), "Answer "+prompt)
	}
	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", form).AssertRedirectContains("/admin/questions/")
	client.AssertDatabaseCount("cq_parts", 4)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "question.created", "user_id": reviewer.ID})

	client.ActingAs(&student).Get("/creative").AssertOK().AssertInertia("Creative/Index").
		AssertProp("questions.total", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("questions.data.0.parts", 4).
				Equals("questions.data.0.parts.0.label", "ক").
				Equals("questions.data.0.parts.3.marks", 4.0).
				Etc()
		})

	missing := url.Values{"type": {"cq"}, "subject_id": form["subject_id"], "chapter_id": form["chapter_id"], "stem": {"Only a stem"}, "difficulty": {"3"}, "status": {"draft"}}
	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", missing).AssertRedirectBackWithErrors("parts")
}

func TestStudentsBookmarkQuestionsWithNotes(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	question := firstQuestion(t, client)

	client.ActingAs(&student).From("/bank").Post("/bookmarks", url.Values{"question_id": {id(question.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).From("/bank").Post("/bookmarks", url.Values{"question_id": {id(question.ID)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("bookmarks", 1)

	mark, err := model.Query[models.Bookmark]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/bookmarks/" + id(mark.ID)

	client.ActingAs(&student).From("/bookmarks").Put(path, url.Values{"note": {"Remember the formula"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("bookmarks", db.Values{"id": mark.ID, "note": "Remember the formula"})
	client.ActingAs(&student).Get("/bookmarks").AssertOK().AssertProp("bookmarks.data.0.note", "Remember the formula")

	client.ActingAs(&other).Put(path, url.Values{"note": {"mine now"}}).AssertNotFound()
	client.ActingAs(&other).Delete(path).AssertNotFound()

	client.ActingAs(&student).From("/bookmarks").Delete(path).AssertRedirectBack()
	client.AssertDatabaseEmpty("bookmarks")
}

func TestStudentsPracticeWithFreshAIQuestions(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 2)

	writer := `{"questions":[` +
		`{"q":"A body moves 60 m in 12 s. What is its speed?","options":["5 m/s","12 m/s","60 m/s","72 m/s"],"answer":0,"answer_text":"5 m/s"},` +
		`{"q":"Which of these is a vector quantity?","options":["Mass","Displacement","Time","Energy"],"answer":1,"answer_text":"Displacement"},` +
		`{"q":"What is the SI unit of acceleration?","options":["m/s","m/s²","N","J"],"answer":1,"answer_text":"m/s²"}]}`
	examiner := `{"results":[{"i":0,"correct":0,"subject_ok":true},{"i":1,"correct":1,"subject_ok":true},{"i":2,"correct":1,"subject_ok":true}]}`
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(writer), groqReply(examiner),
	).WhenEmpty(httpclienttest.Status(503)))

	client.ActingAs(&student).Get("/ai-practice").AssertOK().AssertInertia("AIPractice/Create").AssertProp("enabled", true)
	client.ActingAs(&student).From("/ai-practice").
		Post("/ai-practice", url.Values{"chapter_id": {id(chapter.ID)}, "count": {"3"}, "difficulty": {"2"}, "language": {"en"}}).
		AssertRedirectContains("/tests/")

	attempt := latestAttempt(t, client, student.ID)
	if attempt.Mode != models.AIPractice || attempt.AIStatus == nil || *attempt.AIStatus != models.AIReady || attempt.Total != 3 {
		t.Fatalf("want a ready AI practice set of 3, got %+v", attempt)
	}
	client.ActingAs(&student).Get("/tests/"+id(attempt.ID)).AssertOK().
		AssertProp("questions.0.from_ai", true).AssertPropMissing("questions.0.is_correct")
	client.AssertDatabaseHas("questions", db.Values{"stem": "Which of these is a vector quantity?", "status": "review", "origin": "ai"})

	limited := settings.Defaults()
	limited.ShareSiteAI = true
	limited.AIPracticePerDay = 1
	if err := settings.Save(client.Context(), limited, nil); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).From("/ai-practice").
		Post("/ai-practice", url.Values{"chapter_id": {id(chapter.ID)}, "count": {"3"}, "difficulty": {"2"}, "language": {"en"}}).
		AssertRedirectBackWithErrors("chapter_id")
}

func TestStudentsPracticeAcrossSubjectsWithAI(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	physics := chapterOf(t, client, "ssc_phy", 1)
	chemistry := chapterOf(t, client, "ssc_che", 1)

	physicsWriter := `{"questions":[` +
		`{"q":"Which quantity is conserved in a closed system?","options":["Energy","Temperature","Volume","Speed"],"answer":0,"answer_text":"Energy"},` +
		`{"q":"If a force of 10 N acts on a 2 kg mass, what is the acceleration?","options":["5 m/s²","10 m/s²","20 m/s²","0.5 m/s²"],"answer":0,"answer_text":"5 m/s²"},` +
		`{"q":"Which unit is used to measure electric current?","options":["Volt","Ohm","Ampere","Watt"],"answer":2,"answer_text":"Ampere"}]}`
	physicsExaminer := `{"results":[{"i":0,"correct":0,"subject_ok":true},{"i":1,"correct":0,"subject_ok":true},{"i":2,"correct":2,"subject_ok":true}]}`
	chemistryWriter := `{"questions":[` +
		`{"q":"What is the chemical symbol for sodium?","options":["Na","S","Mg","Cl"],"answer":0,"answer_text":"Na"},` +
		`{"q":"Which gas is used in welding?","options":["Oxygen","Hydrogen","Acetylene","Nitrogen"],"answer":2,"answer_text":"Acetylene"},` +
		`{"q":"What is the pH of a neutral solution at 25 C?","options":["0","7","10","14"],"answer":1,"answer_text":"7"}]}`
	chemistryExaminer := `{"results":[{"i":0,"correct":0,"subject_ok":true},{"i":1,"correct":2,"subject_ok":true},{"i":2,"correct":1,"subject_ok":true}]}`

	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(physicsWriter), groqReply(physicsExaminer),
		groqReply(chemistryWriter), groqReply(chemistryExaminer),
	).WhenEmpty(httpclienttest.Status(503)))

	client.ActingAs(&student).From("/tests/new").Post("/tests", url.Values{
		"mode":              {"mock"},
		"source":            {"ai"},
		"ai_chapter_ids[0]": {id(physics.ID)},
		"ai_chapter_ids[1]": {id(chemistry.ID)},
		"count":             {"5"},
		"difficulty":        {"3"},
		"ai_language":       {"en"},
	}).AssertRedirectContains("/tests/")

	attempt := latestAttempt(t, client, student.ID)
	if attempt.Mode != models.AIPractice || attempt.AIStatus == nil || *attempt.AIStatus != models.AIReady || attempt.Total != 5 {
		t.Fatalf("want a ready AI set of 5 across two chapters, got %+v", attempt)
	}
	if len(attempt.Settings.V.SubjectIDs) != 2 || len(attempt.Settings.V.ChapterIDs) != 2 {
		t.Fatalf("want two subjects and two chapters, got %+v", attempt.Settings.V)
	}
	client.AssertDatabaseHas("questions", db.Values{"stem": "If a force of 10 N acts on a 2 kg mass, what is the acceleration?", "status": "review", "origin": "ai"})
	client.AssertDatabaseHas("questions", db.Values{"stem": "What is the chemical symbol for sodium?", "status": "review", "origin": "ai"})
}

func TestStudentsAskTheAITutor(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	httpclienttest.New(client).Respond("api.groq.com/*", groqReply(`{"reply":"Velocity is speed in a given direction."}`))
	as := client.ActingAs(&student)

	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	tutorPath := fmt.Sprintf("/tutor?chat=%s", chat.UUID)
	as.From(tutorPath).Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"What is velocity?"}}).
		AssertRedirect(tutorPath)
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "chat_id": chat.ID, "role": "user", "content": "What is velocity?"})
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "chat_id": chat.ID, "role": "assistant", "content": "Velocity is speed in a given direction."})
	client.AssertDatabaseHas("ai_requests", db.Values{"purpose": "tutor", "ok": true})
	// A chat started without a subject or topic is named after its first question.
	client.AssertDatabaseHas("tutor_chats", db.Values{"id": chat.ID, "title": "What is velocity?"})
	as.Get("/tutor").AssertOK().
		AssertProp("chat.uuid", chat.UUID).
		AssertProp("messages.1.role", "assistant").
		AssertProp("ownKey", false).
		AssertProp("used", 1)

	off := settings.Defaults()
	off.ShareSiteAI = true
	off.StudentAI = false
	if err := settings.Save(client.Context(), off, nil); err != nil {
		t.Fatal(err)
	}
	as.From(tutorPath).Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"And speed?"}}).AssertRedirectBackWithErrors("message")
	as.Get("/tutor").AssertOK().AssertProp("enabled", false)
	as.Get("/ai-practice").AssertOK().AssertProp("enabled", false)

	as.From(tutorPath).Delete(fmt.Sprintf("/tutor/chats/%s", chat.UUID)).AssertRedirect("/tutor")
	client.AssertDatabaseMissing("tutor_messages", db.Values{"user_id": student.ID})
}

func TestStudentsSeeTheirProgress(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/progress").AssertOK().AssertInertia("Progress/Show").
		AssertProp("progress.stats.answered", 0.0).
		AssertProp("rules.mastered_score", 80).
		AssertProp("rules.mastery_days", 2)
}

func TestProgressListsWeakChaptersReadyToPractise(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	physics := subject(t, client, "ssc_phy")
	chapter := chapterOf(t, client, "ssc_phy", 1)
	// Enough questions in one chapter for it to count as weak, whatever the seeded bank already has there.
	for i := range catalog.WeakAfter + 1 {
		_, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			Type: models.MCQ, SubjectID: physics.ID, ChapterID: chapter.ID, Stem: fmt.Sprintf("Weak chapter question %d?", i),
			Options: []string{"a", "b", "c", "d"}, Difficulty: 3, Status: models.Published, Origin: models.FromManual,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&student).Post("/tests", url.Values{
		"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "chapter_ids[0]": {id(chapter.ID)}, "count": {"10"},
	})
	answerAll(t, client, &student, latestAttempt(t, client, student.ID), false)

	client.ActingAs(&student).Get("/progress").AssertOK().
		AssertProp("progress.weak.0.chapter_id", float64(chapter.ID)).
		AssertProp("progress.weak.0.subject_id", float64(physics.ID)).
		AssertProp("progress.weak.0.accuracy", 0.0)
}

func TestTheAppSignsInByPhoneAndTakesATest(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	turnOnPhoneLogin(t, client)

	client.PostJSON("/api/v1/auth/otp", map[string]string{"phone": "01612345678"}).AssertAccepted().AssertJSONPath("phone", "+8801612345678")
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"phone": "01612345678", "code": "000000"}).AssertUnprocessable()
	res := client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"phone": "01612345678", "code": lastCode(t, texts), "device": "Pixel 8"}).
		AssertCreated()
	token := res.JSON[struct {
		Token string `json:"token"`
	}]().Token
	client.AssertDatabaseHas("api_tokens", db.Values{"name": "Pixel 8"})
	client.AssertDatabaseMissing("api_tokens", db.Values{"token_hash": token})

	app := client.NewBrowser().WithToken(token)
	app.GetJSON("/api/v1/me").AssertOK().AssertJSONPath("needs_profile", true)
	app.PostJSON("/api/v1/attempts", map[string]any{"mode": "practice"}).AssertConflict().AssertJSONPath("code", "profile_required")
	app.PutJSON("/api/v1/me", map[string]any{"name": "Rafi", "track": "ssc-science", "class_no": 10}).AssertOK().AssertJSONPath("user.student.track", "ssc-science")
	freeStudyChanges(t, client, 0)
	app.PutJSON("/api/v1/me", map[string]any{"name": "Rafi", "track": "hsc-science", "class_no": 10}).AssertInvalid("track")
	app.PutJSON("/api/v1/me", map[string]any{
		"name": "Rafi", "track": "hsc-science", "class_no": 10, "reason": "I changed schools and need the HSC curriculum.",
	}).AssertOK().
		AssertJSONPath("study_change_requested", true).
		AssertJSONPath("user.student.track", "ssc-science")

	physics := subject(t, client, "ssc_phy")
	started := app.PostJSON("/api/v1/attempts", map[string]any{"mode": "practice", "subject_ids": []int64{physics.ID}, "count": 5}).AssertCreated()
	type sheet struct {
		Attempt   models.Attempt `json:"attempt"`
		Questions []struct {
			ID      int64 `json:"id"`
			Options []struct {
				ID int64 `json:"id"`
			} `json:"options"`
		} `json:"questions"`
	}
	got := started.JSON[sheet]()
	if len(got.Questions) != 5 {
		t.Fatalf("want 5 questions, got %d", len(got.Questions))
	}
	first := got.Questions[0]
	path := fmt.Sprintf("/api/v1/attempts/%d", got.Attempt.ID)
	app.PutJSON(fmt.Sprintf("%s/answers/%d", path, first.ID), map[string]int64{"option_id": first.Options[0].ID}).AssertOK().
		AssertJSONPathWhere("questions.0.is_correct", func(bool) bool { return true })
	app.PostJSON(path+"/submission", nil).AssertOK().AssertJSONPathWhere("attempt.submitted_at", func(s string) bool { return s != "" })
	app.GetJSON("/api/v1/attempts").AssertOK().AssertJSONPath("total", 1.0)
	app.GetJSON("/api/v1/progress").AssertOK()

	app.PostJSON("/api/v1/bookmarks", map[string]int64{"question_id": first.ID}).AssertCreated()
	app.GetJSON("/api/v1/bookmarks").AssertOK().AssertJSONCount("bookmarks", 1)

	stranger := client.Create(factories.Student)
	client.NewBrowser().ActingAs(&stranger).GetJSON(path).AssertNotFound()

	app.DeleteJSON("/api/v1/auth/token").AssertNoContent()
	app.GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestTheAppRejectsBadTokensAndBlockedUsers(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	token, err := actions.IssueToken(client.Context(), &student, "")
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken("pst_wrong").GetJSON("/api/v1/me").AssertUnauthorized()
	client.WithToken(token).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("user.id", float64(student.ID))
	client.AssertDatabaseMissing("api_tokens", db.Values{"user_id": student.ID, "last_used_at": nil})

	if err := model.Update(client.Context(), &student, db.Values{"blocked_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestTheAppSignsInWithGoogle(t *testing.T) {
	client := tests.New(t, tests.WithGoogle)
	http := httpclienttest.New(client)
	http.Respond("oauth2.googleapis.com/tokeninfo*", httpclienttest.JSON(map[string]string{
		"aud": "android-client", "iss": "https://accounts.google.com", "sub": "g-app-1", "email": "app@student.test",
		"email_verified": "true", "name": "App Student", "exp": fmt.Sprint(client.Now().Add(1e12).Unix()),
	}))

	client.PostJSON("/api/v1/auth/google", map[string]string{"id_token": "x"}).AssertUnprocessable()

	withApp := settings.Defaults()
	withApp.AndroidClientIDs = []string{"android-client"}
	if err := settings.Save(client.Context(), withApp, nil); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/v1/auth/google", map[string]string{"id_token": "x"}).AssertCreated().AssertJSONPath("user.email", "app@student.test")
	client.AssertDatabaseHas("users", db.Values{"email": "app@student.test", "provider_id": "g-app-1"})
}

func boardQuestion(t *testing.T, client interface{ Context() context.Context }, chapter models.Chapter, board string, year int) *models.Question {
	t.Helper()
	paper := authorizedQuestionPaper(t, client.Context(), chapter.SubjectID, board, year, fmt.Sprintf("%s-%d", board, year))
	q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem:    fmt.Sprintf("A %s board %d question about motion?", board, year),
		Options: []string{"one", "two", "three", "four"}, Difficulty: 3,
		Status: models.Published, Origin: models.FromBoard,
		Sources: []actions.SourceInput{{Exam: "SSC", Board: board, Year: year, PaperID: paper.ID, PaperItem: "1"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return q
}

func authorizedQuestionPaper(t *testing.T, ctx context.Context, subjectID int64, board string, year int, key string) models.QuestionPaper {
	t.Helper()
	verifiedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	paper := models.QuestionPaper{
		SourceKey: fmt.Sprintf("test-%s-%d-%s", board, year, key), Exam: "SSC", Board: &board, Year: &year,
		SubjectID: &subjectID, SourceURL: "https://example.test/authorized-paper.pdf",
		SourceHash: strings.Repeat("a", 64), RightsBasis: models.WrittenPermission,
		RightsReference: "test authorization record", RightsStatus: models.PaperRightsAuthorized,
		RightsVerifiedAt: &verifiedAt,
	}
	if err := model.Create(ctx, &paper); err != nil {
		t.Fatal(err)
	}

	return paper
}

func firstQuestion(t *testing.T, client interface{ Context() context.Context }) models.Question {
	t.Helper()
	q, err := model.Query[models.Question]().WhereEq("status", models.Published).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return q
}

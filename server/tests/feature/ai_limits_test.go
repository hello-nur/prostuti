package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// shareAdded lets every student and teacher use the site's key of one added service.
func shareAdded(s *settings.Settings) {
	s.AddedAI = []settings.AddedAI{chatGPT(func(a *settings.AddedAI) {
		a.Service.Students, a.Service.Teachers, a.Service.PerDay, a.MonthlyDollars = true, true, 1, 5
	})}
}

func TestEachPersonHasTheirOwnDailyLimitForAllAITogether(t *testing.T) {
	client := tests.New(t)
	student, special := client.Create(factories.Student), client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))
	ctx := client.Context()
	setAIServices(t, client, func(s *settings.Settings) {
		shareAdded(s)
		s.TutorPerDay, s.AIPracticePerDay = 30, 5
		s.AILimits = settings.AILimits{Students: 3, Teachers: 40, People: []settings.PersonLimit{{ID: special.ID, PerDay: 100}}}
	})
	// Two photos count for the tutor as well.
	for range 2 {
		snap := models.Snap{UserID: student.ID, ImagePath: "x", Language: "en", Status: models.SnapDone}
		if err := model.Create(ctx, &snap); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		user  models.User
		tutor actions.Allowance
		sets  actions.Allowance
	}{
		"student": {student, actions.Allowance{Limit: 3, Used: 2}, actions.Allowance{Limit: 3, Used: 2}},
		"special": {special, actions.Allowance{Limit: 100}, actions.Allowance{Limit: 100}},
		"teacher": {teacher, actions.Allowance{Limit: 30}, actions.Allowance{Limit: 5}},
	} {
		if _, left, err := actions.Tutor(ctx, &c.user); err != nil || left != c.tutor {
			t.Errorf("%s: tutor got %+v (%v), want %+v", name, left, err, c.tutor)
		}
		if _, left, err := actions.SetAccess(ctx, &c.user); err != nil || left != c.sets {
			t.Errorf("%s: sets got %+v (%v), want %+v", name, left, err, c.sets)
		}
	}
	// A limit of their own also takes the place of the service's.
	access, _, err := actions.StudentAI(ctx, special.ID)
	if err != nil || access.Client.PerDay["chatgpt-abc"] != 0 {
		t.Fatalf("got a limit of %d on the service (%v)", access.Client.PerDay["chatgpt-abc"], err)
	}
}

func TestAStudentUsesTheSharedServiceUntilTheDailyLimitThenTheirOwnKey(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		shareAdded(s)
		s.AddedAI[0].Service.PerDay = 0
		s.AILimits.Students = 1
	})
	fake := httpclienttest.New(client).
		Respond(openAIURL, chatReply("Ice floats.", 20, 10)).
		Respond("api.groq.com/*", groqReply("From Groq."))
	as := client.ActingAs(&student).From("/tutor")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	as.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"Why does ice float?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "Ice floats."})

	// Deleting the chat does not give the question back.
	as.Delete("/tutor/chats/" + chat.UUID)
	client.AssertDatabaseMissing("tutor_messages", db.Values{"user_id": student.ID})
	if _, left, err := actions.Tutor(client.Context(), &student); !errors.Is(err, actions.ErrAILimit) || left.Used != 1 {
		t.Fatalf("got %+v (%v), want the limit used up", left, err)
	}
	as.Get("/tutor").AssertOK().AssertProp("limit", 1).AssertProp("used", 1).AssertProp("enabled", true)
	if actions.BoardAIOn(client.Context(), student.ID) {
		t.Fatal("the AI still answers board questions")
	}

	groq := crypt.Encrypted[string]{Value: "gsk_own"}
	if err := model.Create(client.Context(), &models.AIKey{UserID: student.ID, GroqKey: &groq}); err != nil {
		t.Fatal(err)
	}
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	as.Post(fmt.Sprintf("/tutor/chats/%s/messages", latestTutorChat(t, client, student.ID).UUID), url.Values{"message": {"And oil?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_messages", db.Values{"user_id": student.ID, "role": "assistant", "content": "From Groq."})
	if n := sentTo(fake, "openai.com"); n != 1 {
		t.Fatalf("want 1 request on the site's key, got %d", n)
	}
}

func TestPhotoQuestionsAreClosedWhenNoServiceReadsPhotos(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	setAIServices(t, client, func(s *settings.Settings) {
		shareAdded(s)
		s.AddedAI[0].Photos = false
	})
	if _, err := actions.SnapOpen(client.Context(), student.ID); !errors.Is(err, actions.ErrNoPhotoAI) {
		t.Fatalf("got %v", err)
	}
}

func TestAnAdminSetsDailyAILimits(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	setAIServices(t, client, func(*settings.Settings) {})
	as := client.ActingAs(&admin).From("/admin/ai-services")
	form := map[string]string{
		"ai_limits[students]": "10", "ai_limits[plus]": "25", "ai_limits[teachers]": "40",
		"ai_limits[people][0][id]": fmt.Sprint(student.ID), "ai_limits[people][0][per_day]": "99",
		"ai_limits[people][1][id]": "999999", "ai_limits[people][1][per_day]": "5",
	}
	as.Put("/admin/ai-services", aiServicesForm(form)).AssertRedirectBackWithoutErrors()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(cfg.AILimits), fmt.Sprintf("{10 25 40 [{%d 99}]}", student.ID); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	form["ai_limits[people][0][per_day]"] = "-1"
	as.Put("/admin/ai-services", aiServicesForm(form)).AssertInvalid("ai_limits.people.0.per_day")
}

func TestFreeAIIsTextOnlyForStudentsWithoutTheirOwnKey(t *testing.T) {
	client := tests.New(t)
	student, teacher := client.Create(factories.Student), client.Create(factories.Staff(models.Teacher))
	ctx := client.Context()
	setAIServices(t, client, func(s *settings.Settings) {
		if !settings.Defaults().AITextOnly {
			t.Error("a new site must start with text only")
		}
		s.GroqKey, s.AITextOnly = "gsk_site", true
		s.AI.Groq.Students, s.AI.Groq.Teachers = true, true
		shareAdded(s)
	})
	if _, _, err := actions.Tutor(ctx, &student); err != nil {
		t.Fatalf("the tutor is closed: %v", err)
	}
	if _, err := actions.SnapOpen(ctx, student.ID); !errors.Is(err, actions.ErrNoPhotoAI) {
		t.Errorf("photo question: got %v", err)
	}
	if _, err := actions.SpeakingOpen(ctx, student.ID); !errors.Is(err, ai.ErrNoSpeechKey) {
		t.Errorf("speaking: got %v", err)
	}
	if _, photos, err := actions.CQMarkingOpen(ctx, student.ID); err != nil || photos {
		t.Errorf("written answers: photos %v (%v)", photos, err)
	}
	photo := []actions.CQInput{{Image: &ai.Image{MIME: "image/png", Data: []byte("x")}}}
	if _, err := actions.StartCQAnswer(ctx, &student, models.Question{}, photo); !errors.Is(err, actions.ErrNoPhotoAnswers) {
		t.Errorf("photo of an answer: got %v", err)
	}
	if _, err := actions.SnapOpen(ctx, teacher.ID); err != nil {
		t.Errorf("a teacher's photo: %v", err)
	}

	groq := crypt.Encrypted[string]{Value: "gsk_own"}
	if err := model.Create(ctx, &models.AIKey{UserID: student.ID, GroqKey: &groq}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.SnapOpen(ctx, student.ID); err != nil {
		t.Errorf("a photo on their own key: %v", err)
	}
	if _, err := actions.SpeakingOpen(ctx, student.ID); err != nil {
		t.Errorf("speaking on their own key: %v", err)
	}
}

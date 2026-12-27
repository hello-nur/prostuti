package feature_test

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"path"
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

// webmClip is a few bytes that start like a WebM recording, which is all the server checks before speech-to-text.
var webmClip = append([]byte("\x1a\x45\xdf\xa3"), []byte(strings.Repeat("recorded speech ", 64))...)

func whisperReply(text string, seconds float64) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"text": text, "duration": seconds, "segments": []map[string]any{{"avg_logprob": -0.2}}})
}

func speakingTest(t *testing.T, client *laraveltest.Client, user models.User) (models.IELTSSpeaking, []models.SpeakingAnswer) {
	t.Helper()
	test, err := model.Query[models.IELTSSpeaking]().WhereEq("user_id", user.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	answers, err := model.Query[models.SpeakingAnswer]().WhereEq("ielts_speaking_id", test.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return test, answers
}

func TestSpeakingPartnerTranscribesScoresAndDeletesRecordings(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)

	groq := httpclienttest.New(client).
		Respond("api.groq.com/openai/v1/audio/*", whisperReply("I live in a flat in Dhaka with my family and I like it because it is near my college.", 9)).
		Respond("api.groq.com/openai/v1/chat/*", groqReply(`{"fluency":6,"lexical":6,"grammar":7,"pronunciation":6,"feedback_en":"Clear answers; extend them with reasons.","feedback_bn":"উত্তর স্পষ্ট; কারণ যোগ করো।"}`))

	client.ActingAs(&student).Get("/ielts/speaking").AssertOK().AssertInertia("IELTS/Speaking").AssertProp("limit", 1)
	client.ActingAs(&student).Post("/ielts/speaking", url.Values{}).AssertRedirectContains("/ielts/speaking/")
	test, answers := speakingTest(t, client, student)
	if len(answers) != 8 || answers[0].Part != 1 || answers[4].Part != 2 || answers[7].Part != 3 {
		t.Fatalf("want 4 + 1 + 3 questions in order, got %+v", answers)
	}

	// Scoring needs a recording; anything that is not audio is refused; other students cannot touch the test.
	page := fmt.Sprintf("/ielts/speaking/%d", test.ID)
	client.ActingAs(&student).From(page).Post(page+"/submission", url.Values{}).AssertRedirectBackWithErrors("test")
	audio := fmt.Sprintf("%s/answers/%d/audio", page, answers[0].ID)
	client.ActingAs(&student).From(page).Upload(audio, nil, webtest.FakeImage("audio", "not-audio.png", 10, 10)).AssertRedirectBackWithErrors("audio")
	client.ActingAs(&other).From(page).Upload(audio, nil, webtest.File{Field: "audio", Name: "a.webm", Content: webmClip}).AssertNotFound()
	client.ActingAs(&student).From(page).Upload(audio, nil, webtest.File{Field: "audio", Name: "a.webm", Content: webmClip}).AssertRedirectBackWithoutErrors()

	// The app sends its recording as base64.
	app := tokenBrowser(t, client, &student)
	app.PostJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/answers/%d/audio", test.ID, answers[4].ID),
		map[string]any{"audio": "data:audio/webm;base64," + base64.StdEncoding.EncodeToString(webmClip)}).AssertOK()
	_, answers = speakingTest(t, client, student)
	paths := []string{*answers[0].AudioPath, *answers[4].AudioPath}
	client.Disk("local").AssertExists(paths[0]).AssertExists(paths[1])
	client.ActingAs(&student).Get(audio).AssertOK().AssertHeader("Content-Type", "audio/webm")
	client.ActingAs(&other).Get(audio).AssertNotFound()

	client.ActingAs(&student).Post(page+"/submission", url.Values{}).AssertRedirect(page)
	test, answers = speakingTest(t, client, student)
	if test.Status != models.SpeakingScored || test.Bands == nil {
		t.Fatalf("want a scored test, got %+v", test)
	}
	// 6, 6, 7, 6 average 6.25, which IELTS rounds up to 6.5.
	if b := test.Bands.V; b.Fluency != 6 || b.Grammar != 7 || b.Overall != 6.5 {
		t.Fatalf("bands = %+v", b)
	}
	if answers[0].Transcript == nil || !strings.Contains(*answers[0].Transcript, "flat in Dhaka") || answers[0].Seconds != 9 {
		t.Fatalf("transcript = %v, seconds %v", answers[0].Transcript, answers[0].Seconds)
	}
	groq.AssertSent(func(r *httpclienttest.Request) bool {
		return strings.Contains(r.URL, "/audio/transcriptions") && r.HasFile("file", path.Base(paths[0]))
	})
	groq.AssertSent(func(r *httpclienttest.Request) bool {
		body := string(r.Body)
		return strings.Contains(body, "Pronunciation") && strings.Contains(body, "flat in Dhaka")
	})

	// Recordings are gone after scoring because the student did not keep them; the transcript stays.
	client.Disk("local").AssertMissing(paths[0]).AssertMissing(paths[1])
	client.AssertDatabaseMissing("ielts_speaking_answers", db.Values{"ielts_speaking_id": test.ID, "audio_path": paths[0]})
	app.GetJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d", test.ID)).AssertOK().
		AssertJSONPath("test.bands.overall", 6.5).AssertJSONPath("test.answers.0.recorded", false).
		AssertJSONPath("test.feedback_bn", "উত্তর স্পষ্ট; কারণ যোগ করো।")

	// One test a day by default.
	client.ActingAs(&student).From("/ielts/speaking").Post("/ielts/speaking", url.Values{}).AssertRedirectBackWithErrors("test")
	app.PostJSON("/api/v1/ielts-speakings", map[string]any{}).AssertUnprocessable()
}

func TestSpeakingRecordingsAreKeptWhenTheStudentSavesThem(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	cfg := settings.Defaults()
	cfg.AITextOnly = false
	cfg.ShareSiteAI = true
	cfg.StaffTwoFactor, cfg.SpeakingPerDay = false, 3
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	httpclienttest.New(client).
		Respond("api.groq.com/openai/v1/audio/*", whisperReply("My favourite teacher taught me maths.", 60)).
		Respond("api.groq.com/openai/v1/chat/*", groqReply(`{"fluency":5,"lexical":5,"grammar":5,"pronunciation":5,"feedback_en":"Fine.","feedback_bn":"ভালো।"}`))

	app := tokenBrowser(t, client, &student)
	res := app.PostJSON("/api/v1/ielts-speakings", map[string]any{}).AssertCreated()
	test := res.JSON[struct {
		Test struct {
			ID      int64 `json:"id"`
			Answers []struct {
				ID int64 `json:"id"`
			} `json:"answers"`
		} `json:"test"`
	}]().Test
	clip := base64.StdEncoding.EncodeToString(webmClip)
	app.PostJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/answers/%d/audio", test.ID, test.Answers[0].ID), map[string]any{"audio": clip}).AssertOK()
	app.PostJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/submission", test.ID), map[string]any{"keep": true}).AssertOK().
		AssertJSONPath("test.status", "scored")

	saved, answers := speakingTest(t, client, student)
	if saved.Status != models.SpeakingScored || !saved.Keep || answers[0].AudioPath == nil {
		t.Fatalf("want the recording kept, got %+v %+v", saved, answers[0])
	}
	path := *answers[0].AudioPath
	client.Disk("local").AssertExists(path)

	// Recording again after scoring is refused; letting go of the recordings deletes them.
	app.PostJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/answers/%d/audio", test.ID, test.Answers[1].ID), map[string]any{"audio": clip}).
		AssertUnprocessable()
	app.PutJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/keep", test.ID), map[string]any{"keep": false}).AssertOK()
	client.Disk("local").AssertMissing(path)

	// Too long a recording is refused: the limit follows the longest-recording setting.
	cfg.SpeakingSeconds = 30
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	res = app.PostJSON("/api/v1/ielts-speakings", map[string]any{}).AssertCreated()
	next := res.JSON[struct {
		Test struct {
			ID      int64 `json:"id"`
			Answers []struct {
				ID int64 `json:"id"`
			} `json:"answers"`
		} `json:"test"`
	}]().Test
	long := append([]byte("\x1a\x45\xdf\xa3"), make([]byte, 400_000)...)
	app.PostJSON(fmt.Sprintf("/api/v1/ielts-speakings/%d/answers/%d/audio", next.ID, next.Answers[0].ID),
		map[string]any{"audio": base64.StdEncoding.EncodeToString(long)}).AssertUnprocessable()

	// Turning the partner off closes it.
	cfg.SpeakingPerDay = 0
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	app.PostJSON("/api/v1/ielts-speakings", map[string]any{}).AssertUnprocessable()
}

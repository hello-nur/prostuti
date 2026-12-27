package feature_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// photoText is what the photo model reads before a text model explains it.
var photoText = groqReply("A body moves 100 m in 20 s. Find its speed.")

func snapReply(chapterID int64) httpclienttest.Response {
	return groqReply(fmt.Sprintf(`{"read":"A body moves 100 m in 20 s. Find its speed.","steps":"1. Speed = distance ÷ time.\n2. 100 ÷ 20 = 5.","answer":"5 m/s","chapter_id":%d,
		"similar":[{"q":"A cyclist covers 60 m in 12 s. Speed?","options":["5 m/s","6 m/s","12 m/s","72 m/s"],"answer":0,"explanation":"60 ÷ 12 = 5"},
		{"q":"A car goes 300 m in 15 s. Speed?","options":["10 m/s","15 m/s","20 m/s","45 m/s"],"answer":2,"explanation":"300 ÷ 15 = 20"},
		{"q":"A runner covers 400 m in 50 s. Speed?","options":["4 m/s","8 m/s","10 m/s","50 m/s"],"answer":1,"explanation":"400 ÷ 50 = 8"}]}`, chapterID))
}

func publishedMCQ(t *testing.T, client *laraveltest.Client, chapter models.Chapter, stem string) models.Question {
	t.Helper()
	ctx := client.Context()
	q := models.Question{SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Type: models.MCQ, Stem: stem, Difficulty: 2, Language: "en", Status: models.Published}
	if err := model.Create(ctx, &q); err != nil {
		t.Fatal(err)
	}
	for i, text := range []string{"2 m/s", "4 m/s", "8 m/s", "16 m/s"} {
		o := models.QuestionOption{QuestionID: q.ID, Position: i, Text: text, IsCorrect: i == 1}
		if err := model.Create(ctx, &o); err != nil {
			t.Fatal(err)
		}
	}

	return q
}

func TestSnapsExplainAPhotoAndPreferBankQuestions(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	near := publishedMCQ(t, client, chapter, "A body moves 80 m in 20 s. Find its speed.")
	far := publishedMCQ(t, client, chapter, "What is the unit of displacement?")
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(photoText, snapReply(chapter.ID), photoText, snapReply(0)))

	client.ActingAs(&student).Get("/snap").AssertOK().AssertInertia("Snap/Index").AssertProp("limit", 5)
	client.ActingAs(&student).From("/snap").Upload("/snap", url.Values{"language": {"en"}}).AssertRedirectBackWithErrors("photo")
	client.ActingAs(&student).Upload("/snap", url.Values{"language": {"en"}}, webtest.FakeImage("photo", "page.png", 600, 400)).AssertRedirectContains("/snap/")

	snap, err := model.Query[models.Snap]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil || snap.Status != models.SnapDone || snap.Similar == nil {
		t.Fatalf("want an explained snap, got %+v (%v)", snap, err)
	}
	got := snap.Similar.V
	// The chapter has bank questions, so all three come from the bank, the closest in wording first.
	if len(got) != 3 || got[0].QuestionID == nil || *got[0].QuestionID != near.ID {
		t.Fatalf("want the closest bank question first, got %+v", got)
	}
	for _, it := range got {
		if it.QuestionID == nil || it.Unreviewed || *it.QuestionID == far.ID {
			t.Fatalf("want three reviewed bank questions, not the unrelated one, got %+v", got)
		}
	}
	if got[0].Answer != 1 || len(got[0].Options) != 4 {
		t.Fatalf("want the bank question's options and answer, got %+v", got[0])
	}
	client.ActingAs(&student).Get(fmt.Sprintf("/snap/%d", snap.ID)).AssertOK().AssertInertia("Snap/Show").
		AssertProp("snap.answer", "5 m/s").AssertProp("snap.chapter.number", 2.0).AssertProp("snap.similar.2.unreviewed", false)
	client.ActingAs(&student).Get(fmt.Sprintf("/snap/%d/photo", snap.ID)).AssertOK()
	client.ActingAs(&other).Get(fmt.Sprintf("/snap/%d/photo", snap.ID)).AssertNotFound()
	client.ActingAs(&other).Get(fmt.Sprintf("/snap/%d", snap.ID)).AssertNotFound()

	// From the app, with no chapter recognised: all three are the AI's own, marked unreviewed.
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	app := tokenBrowser(t, client, &student)
	res := app.PostJSON("/api/v1/snaps", map[string]string{"photo": base64.StdEncoding.EncodeToString(buf.Bytes()), "language": "bn"}).AssertCreated()
	made := res.JSON[struct {
		Snap struct {
			ID int64 `json:"id"`
		} `json:"snap"`
	}]()
	app.GetJSON(fmt.Sprintf("/api/v1/snaps/%d", made.Snap.ID)).AssertOK().
		AssertJSONPath("snap.status", "done").AssertJSONPath("snap.similar.0.unreviewed", true).AssertJSONPath("snap.similar.2.unreviewed", true)
}

func TestSnapsHaveADailyLimit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	student := client.Create(factories.Student)
	cfg := settings.Defaults()
	cfg.AITextOnly = false
	cfg.ShareSiteAI = true
	cfg.SnapPerDay = 1
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).Respond("api.groq.com/*", snapReply(0))
	photo := webtest.FakeImage("photo", "page.png", 300, 200)
	client.ActingAs(&student).Upload("/snap", url.Values{"language": {"bn"}}, photo).AssertRedirectContains("/snap/")
	client.ActingAs(&student).From("/snap").Upload("/snap", url.Values{"language": {"bn"}}, photo).AssertRedirectBackWithErrors("photo")
	client.ActingAs(&student).Get("/snap").AssertProp("used", 1).AssertProp("limit", 1)
}

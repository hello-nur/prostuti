package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// fakeMP3 starts like an MP3 file, which is all the upload check reads.
var fakeMP3 = append([]byte("ID3\x03\x00\x00\x00\x00\x00\x0a"), make([]byte, 2000)...)

func uploadMedia(t *testing.T, as *laraveltest.Client, kind string, file webtest.File) string {
	t.Helper()
	res := as.Upload("/admin/question-media", map[string][]string{"kind": {kind}}, file).AssertCreated()
	got := res.JSON[struct {
		Path string `json:"path"`
		URL  string `json:"url"`
	}]()
	if got.Path == "" || got.URL == "" {
		t.Fatalf("upload = %+v", got)
	}

	return got.Path
}

func typedQuestion(t *testing.T, client *laraveltest.Client, stem string) models.Question {
	t.Helper()
	q, err := model.Query[models.Question]().WhereEq("stem", stem).
		WithQuery("options", func(b *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return b.OrderBy("position")
		}).
		First(client.Context())
	if err != nil {
		t.Fatalf("question %q: %v", stem, err)
	}

	return q
}

func TestStaffWriteEveryNewQuestionTypeAndStudentsAnswerThemInPractice(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 3)
	topic := topicWithQuestions(t, client, chapter, "Kinds", 0)
	as := client.ActingAs(&admin).From("/admin/questions/create")

	pictures := []string{
		uploadMedia(t, as, "picture", webtest.FakeImage("file", "a.png", 1600, 900)),
		uploadMedia(t, as, "picture", webtest.FakeImage("file", "b.png", 300, 300)),
	}
	audio := uploadMedia(t, as, "audio", webtest.File{Field: "file", Name: "clip.mp3", Content: fakeMP3})
	as.Upload("/admin/question-media", map[string][]string{"kind": {"picture"}}, webtest.File{Field: "file", Name: "x.png", Content: []byte("not a picture")}).
		AssertRedirectBackWithErrors("file")

	base := func(kind, stem string) map[string]any {
		return map[string]any{
			"type": kind, "subject_id": chapter.SubjectID, "chapter_id": chapter.ID, "topic_id": topic.ID, "stem": stem,
			"difficulty": 2, "status": "published", "explanation": "Because.",
		}
	}
	with := func(m map[string]any, more map[string]any) map[string]any {
		for k, v := range more {
			m[k] = v
		}
		return m
	}
	as.PostJSON("/admin/questions", with(base("picture", "Which is a magnet?"), map[string]any{"options": []string{"Magnet", "Stone"}, "images": pictures, "correct": 0})).AssertOK()
	as.PostJSON("/admin/questions", with(base("truefalse", "Sound travels in a vacuum."), map[string]any{"correct": 1})).AssertOK()
	as.PostJSON("/admin/questions", with(base("listening", "What did you hear?"), map[string]any{"options": []string{"Bell", "Drum", "Horn", "Flute"}, "audio": audio, "correct": 2})).AssertOK()
	as.PostJSON("/admin/questions", with(base("fill", "The SI unit of force is ____."), map[string]any{"options": []string{"newton", "N"}})).AssertOK()
	as.PostJSON("/admin/questions", with(base("order", "Order the steps of an experiment."), map[string]any{"options": []string{"Question", "Guess", "Test", "Conclude"}})).AssertOK()
	as.PostJSON("/admin/questions", with(base("match", "Match each quantity with its unit."), map[string]any{"options": []string{"Force", "Work", "Power"}, "pairs": []string{"newton", "joule", "watt"}})).AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "question.created", "user_id": admin.ID})

	// The editor refuses broken questions of each kind, and paths that were not uploaded.
	as.PostJSON("/admin/questions", with(base("listening", "No sound"), map[string]any{"options": []string{"a", "b", "c", "d"}})).AssertUnprocessable().AssertJSONStructure(map[string]any{"errors": []any{"audio"}})
	as.PostJSON("/admin/questions", with(base("match", "Half pairs"), map[string]any{"options": []string{"a", "b", "c"}, "pairs": []string{"x", "y"}})).AssertUnprocessable().AssertJSONStructure(map[string]any{"errors": []any{"options"}})
	as.PostJSON("/admin/questions", with(base("picture", "Sneaky"), map[string]any{"options": []string{"a", "b"}, "images": []string{"../../.env", "x"}})).AssertUnprocessable().AssertJSONStructure(map[string]any{"errors": []any{"images.0"}})

	picture := typedQuestion(t, client, "Which is a magnet?")
	if picture.Options[0].ImagePath == nil || !strings.HasSuffix(*picture.Options[0].ImagePath, ".jpg") {
		t.Fatalf("picture options = %+v", picture.Options)
	}
	stored, err := storage.Use("public").Get(client.Context(), *picture.Options[0].ImagePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) == 0 || stored[0] != 0xFF {
		t.Fatal("pictures are stored as JPEG")
	}

	// Practice on the topic draws them all; MCQ-only tests do not.
	student := client.Create(factories.Student)
	client.ActingAs(&student).Post("/tests", map[string][]string{
		"mode": {"practice"}, "subject_ids[0]": {id(chapter.SubjectID)}, "topic_ids[0]": {id(topic.ID)}, "count": {"10"},
	}).AssertOK()
	attempt := latestAttempt(t, client, student.ID)
	if attempt.Total != 6 {
		t.Fatalf("practice has %d questions, want all 6 kinds", attempt.Total)
	}
	page := client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK()
	sheet := page.Prop[[]struct {
		ID      int64    `json:"id"`
		Type    string   `json:"type"`
		Audio   *string  `json:"audio"`
		Pairs   []string `json:"pairs"`
		Options []struct {
			ID    int64   `json:"id"`
			Text  string  `json:"text"`
			Image *string `json:"image"`
		} `json:"options"`
	}]("questions")
	byType := map[string]int{}
	for i, q := range sheet {
		byType[q.Type] = i
	}
	if q := sheet[byType["fill"]]; len(q.Options) != 0 {
		t.Fatal("the accepted answers of a fill-in question stay hidden until it is answered")
	}
	if q := sheet[byType["match"]]; len(q.Pairs) != 3 {
		t.Fatalf("match pairs = %v", q.Pairs)
	}
	if q := sheet[byType["listening"]]; q.Audio == nil {
		t.Fatal("listening questions carry their sound clip")
	}
	if q := sheet[byType["picture"]]; q.Options[0].Image == nil {
		t.Fatal("picture options carry their pictures")
	}
	if q := sheet[byType["order"]]; q.Options[0].Text == "Question" && q.Options[1].Text == "Guess" && q.Options[2].Text == "Test" {
		t.Fatal("order steps are shuffled before they are answered")
	}

	put := func(questionID int64, body map[string]any) {
		client.ActingAs(&student).From(fmt.Sprintf("/tests/%d", attempt.ID)).
			PutJSON(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, questionID), body).AssertOK()
	}
	answerOf := func(questionID int64) models.AttemptAnswer {
		a, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereEq("question_id", questionID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	tf := typedQuestion(t, client, "Sound travels in a vacuum.")
	fill := typedQuestion(t, client, "The SI unit of force is ____.")
	order := typedQuestion(t, client, "Order the steps of an experiment.")
	match := typedQuestion(t, client, "Match each quantity with its unit.")
	listening := typedQuestion(t, client, "What did you hear?")

	put(tf.ID, map[string]any{"option_id": tf.Options[1].ID})
	put(fill.ID, map[string]any{"response": map[string]any{"text": "  Newton. "}})
	put(order.ID, map[string]any{"response": map[string]any{"order": []int64{order.Options[1].ID, order.Options[0].ID, order.Options[2].ID, order.Options[3].ID}}})
	put(match.ID, map[string]any{"response": map[string]any{"pairs": []string{"Newton", "joule", "watt"}}})
	put(listening.ID, map[string]any{"option_id": listening.Options[0].ID})
	// A typed answer for a pick-one question is refused, and so is a second try in practice.
	client.ActingAs(&student).From(fmt.Sprintf("/tests/%d", attempt.ID)).
		PutJSON(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, picture.ID), map[string]any{"response": map[string]any{"text": "magnet"}}).
		AssertUnprocessable()
	client.ActingAs(&student).From(fmt.Sprintf("/tests/%d", attempt.ID)).
		PutJSON(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, fill.ID), map[string]any{"response": map[string]any{"text": "joule"}}).
		AssertUnprocessable()

	for _, c := range []struct {
		name string
		q    models.Question
		want bool
	}{{"true/false", tf, true}, {"fill", fill, true}, {"order", order, false}, {"match", match, true}, {"listening", listening, false}} {
		got := answerOf(c.q.ID)
		if got.IsCorrect == nil || *got.IsCorrect != c.want {
			t.Errorf("%s marked %v, want %v", c.name, got.IsCorrect, c.want)
		}
	}
	if got := answerOf(fill.ID); got.Response == nil || got.Response.V.Text != "Newton." {
		t.Fatalf("fill response = %+v", got.Response)
	}
	// Once answered, the fill-in question shows the accepted answers.
	page = client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK()
	after := page.Prop[[]struct {
		Type    string `json:"type"`
		Options []struct {
			Text string `json:"text"`
		} `json:"options"`
	}]("questions")
	if q := after[byType["fill"]]; len(q.Options) != 2 {
		t.Fatalf("fill options after answering = %+v", q.Options)
	}
	// Only MCQs come back for spaced review.
	client.AssertDatabaseMissing("review_items", db.Values{"user_id": student.ID, "question_id": order.ID})
}

func TestMarkingEachTypedQuestion(t *testing.T) {
	ptr := func(s string) *string { return &s }
	order := models.Question{Type: models.Order, Options: []models.QuestionOption{{ID: 1}, {ID: 2}, {ID: 3}}}
	match := models.Question{Type: models.Match, Options: []models.QuestionOption{{ID: 1, MatchText: ptr("নিউটন")}, {ID: 2, MatchText: ptr("Joule")}}}
	fill := models.Question{Type: models.Fill, Options: []models.QuestionOption{{Text: "৯.৮"}, {Text: "Nine point eight"}}}
	for _, c := range []struct {
		name         string
		q            models.Question
		r            models.Response
		right, valid bool
	}{
		{"order right", order, models.Response{Order: []int64{1, 2, 3}}, true, true},
		{"order wrong", order, models.Response{Order: []int64{2, 1, 3}}, false, true},
		{"order short", order, models.Response{Order: []int64{1, 2}}, false, false},
		{"order repeats", order, models.Response{Order: []int64{1, 1, 3}}, false, false},
		{"order stranger", order, models.Response{Order: []int64{1, 2, 9}}, false, false},
		{"match right", match, models.Response{Pairs: []string{" নিউটন ", "joule"}}, true, true},
		{"match swapped", match, models.Response{Pairs: []string{"Joule", "নিউটন"}}, false, true},
		{"match short", match, models.Response{Pairs: []string{"নিউটন"}}, false, false},
		{"fill bangla digits", fill, models.Response{Text: "9.8"}, true, true},
		{"fill spacing", fill, models.Response{Text: "nine  point eight।"}, true, true},
		{"fill wrong", fill, models.Response{Text: "10"}, false, true},
		{"fill empty", fill, models.Response{Text: "  "}, false, false},
	} {
		right, valid := actions.Mark(c.q, c.r)
		if right != c.right || valid != c.valid {
			t.Errorf("%s: got right=%v valid=%v", c.name, right, valid)
		}
	}
}

func TestPacksCarryNewTypesWithMediaOnlyToAppsThatAskAndSyncIsMarked(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	chapter := chapterOf(t, client, "ssc_phy", 3)
	ctx := client.Context()
	pic := "questions/options/aaaaaaaaaaaaaaaaaaaaaaaa.jpg"
	for _, in := range []actions.QuestionInput{
		{Type: models.Picture, Stem: "Pick the magnet", Options: []string{"", ""}, OptionImages: []string{pic, pic}, Correct: 1},
		{Type: models.Listening, Stem: "Listen", Options: []string{"a", "b", "c", "d"}, AudioPath: "questions/audio/bbbbbbbbbbbbbbbbbbbbbbbb.mp3"},
		{Type: models.Order, Stem: "Order these", Options: []string{"one", "two", "three"}},
		{Type: models.Fill, Stem: "Fill ____", Options: []string{"gap"}},
	} {
		in.SubjectID, in.ChapterID, in.Status, in.Origin = chapter.SubjectID, chapter.ID, models.Published, models.FromManual
		if _, err := actions.CreateQuestion(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	student := client.Create(factories.Student)
	app := tokenBrowser(t, client, &student)

	type packReply struct {
		Version   string `json:"version"`
		Questions []struct {
			ID        int64     `json:"id"`
			Type      string    `json:"type"`
			Options   []string  `json:"options"`
			OptionIDs []int64   `json:"option_ids"`
			Images    []*string `json:"images"`
			Audio     *string   `json:"audio"`
		} `json:"questions"`
	}
	// An app that does not ask gets MCQs only, as older versions expect.
	old := app.GetJSON("/api/v1/packs/ssc_phy").AssertOK().JSON[packReply]()
	for _, q := range old.Questions {
		if q.Type != "" {
			t.Fatalf("old apps got a %s question", q.Type)
		}
	}
	got := app.GetJSON("/api/v1/packs/ssc_phy?types=picture,listening,order,fill,hologram").AssertOK().JSON[packReply]()
	if got.Version == old.Version {
		t.Fatal("the pack with more types has its own version")
	}
	found := map[string]int{}
	for i, q := range got.Questions {
		if q.Type != "" {
			found[q.Type] = i
		}
	}
	if len(found) != 4 {
		t.Fatalf("pack types = %v", found)
	}
	p := got.Questions[found["picture"]]
	if len(p.Images) != 2 || p.Images[0] == nil || !strings.HasPrefix(*p.Images[0], "http") || !strings.HasSuffix(*p.Images[0], pic) {
		t.Fatalf("picture links = %v", p.Images)
	}
	if a := got.Questions[found["listening"]].Audio; a == nil || !strings.HasPrefix(*a, "http") {
		t.Fatal("listening questions carry an absolute link to their sound")
	}
	app.GetJSON("/api/v1/questions?subject=ssc_phy&chapter=3&count=50").AssertOK()

	// Offline answers sync and the server marks them itself.
	o := got.Questions[found["order"]]
	f := got.Questions[found["fill"]]
	app.PostJSON("/api/v1/sync", map[string]any{"ref": "types-1", "answers": []map[string]any{
		{"question_id": o.ID, "response": map[string]any{"order": o.OptionIDs}},
		{"question_id": f.ID, "response": map[string]any{"text": "wrong"}},
		{"question_id": p.ID, "choice": 1},
	}}).AssertOK().AssertJSONPath("answers_recorded", 3)
	client.AssertDatabaseHas("attempts", db.Values{"user_id": student.ID, "client_ref": "types-1", "correct": 2, "wrong": 1})
}

func TestImportReadsTheTypeColumn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	sheet := "subject,chapter,question,option_a,option_b,option_c,option_d,answer,explanation,difficulty,exam,board,year,type\n" +
		"ssc_phy,1,Light is faster than sound.,,,,,True,,1,,,,truefalse\n" +
		"ssc_phy,1,Unit of force is ____.,newton,N,,,,,2,,,,fill\n" +
		"ssc_phy,1,Order the steps.,ask,guess,test,,,,3,,,,order\n" +
		"ssc_phy,1,Match units.,force = newton,work = joule,power = watt,,,,3,,,,match\n" +
		"ssc_phy,1,Old style row?,a,b,c,d,B,,2,,,\n"
	client.ActingAs(&admin).From("/admin/imports/new").
		Upload("/admin/imports", map[string][]string{"publish": {"1"}}, webtest.File{Field: "file", Name: "q.csv", Content: []byte(sheet)}).
		AssertOK()
	for stem, kind := range map[string]models.QuestionType{
		"Light is faster than sound.": models.TrueFalse, "Unit of force is ____.": models.Fill, "Order the steps.": models.Order,
		"Match units.": models.Match, "Old style row?": models.MCQ,
	} {
		q := typedQuestion(t, client, stem)
		if q.Type != kind {
			t.Errorf("%q imported as %s, want %s", stem, q.Type, kind)
		}
	}
	if m := typedQuestion(t, client, "Match units."); m.Options[1].MatchText == nil || *m.Options[1].MatchText != "joule" {
		t.Fatalf("match options = %+v", m.Options)
	}
	bad := "ssc_phy,1,Picture row,a,b,,,A,,1,,,,picture\n"
	client.ActingAs(&admin).From("/admin/imports/new").
		Upload("/admin/imports", nil, webtest.File{Field: "file", Name: "q.csv", Content: []byte(bad)}).AssertOK()
	client.AssertDatabaseMissing("questions", db.Values{"stem": "Picture row"})
}

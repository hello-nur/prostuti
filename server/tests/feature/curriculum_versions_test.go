package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// questionsIn counts a chapter's questions, of one status when given.
func questionsIn(t *testing.T, client *laraveltest.Client, chapterID int64, status models.QuestionStatus) int {
	t.Helper()
	q := db.Table("questions").WhereEq("chapter_id", chapterID)
	if status != "" {
		q = q.WhereEq("status", status)
	}
	n, err := q.Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestContentManagersAddA2028VersionAndCopyQuestionsThatStillApply(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	track, err := model.Query[models.Track]().WhereEq("slug", "ssc-science").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/tracks/%d/versions", track.ID)

	client.ActingAs(&reviewer).From("/admin/curriculum").Post(path, url.Values{"curriculum": {"2028"}}).AssertForbidden()
	client.ActingAs(&manager).From("/admin/curriculum").Post(path, url.Values{"curriculum": {"1999"}}).AssertRedirectBackWithErrors("curriculum")
	client.ActingAs(&manager).From("/admin/curriculum").Post(path, url.Values{"curriculum": {"2028"}}).
		AssertRedirect("/admin/curriculum?track=ssc-science")
	client.ActingAs(&manager).From("/admin/curriculum").Post(path, url.Values{"curriculum": {"2028"}}).AssertRedirectBackWithErrors("curriculum")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "curriculum.version_added", "user_id": manager.ID})

	version, err := model.Query[models.Track]().WhereEq("slug", "ssc-science-2028").With("subjects").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if version.Active || version.Curriculum != "2028" || len(version.Subjects) == 0 {
		t.Fatalf("version = active %v, curriculum %q, %d subjects", version.Active, version.Curriculum, len(version.Subjects))
	}
	client.AssertDatabaseHas("subjects", db.Values{"slug": "ssc_phy_2028", "curriculum": "2028"})
	client.AssertDatabaseHas("tracks", db.Values{"id": track.ID, "replaced_by": version.ID, "moves_on": nil})

	// Old physics chapter 2 has three published questions and a card; they are copied into the new chapter 2.
	old := chapterOf(t, client, "ssc_phy", 2)
	topic := topicWithQuestions(t, client, old, "Velocity", 3)
	err = db.Table("concept_cards").Insert(ctx, db.Values{"topic_id": topic.ID, "body_en": "Velocity is speed in a direction.",
		"body_bn": "বেগ হলো নির্দিষ্ট দিকে দ্রুতি।", "created_at": client.Now(), "updated_at": client.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// One of them comes from a board paper, where an item belongs to one question.
	paper := client.Create(factories.QuestionPaper("ssc-phy-2024-dhaka", old.SubjectID, "Dhaka", 2024))
	linked, err := model.Query[models.Question]().WhereEq("topic_id", topic.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.QuestionSource{QuestionID: linked.ID, Exam: "SSC", PaperID: &paper.ID, PaperItem: new("1")}); err != nil {
		t.Fatal(err)
	}
	next := chapterOf(t, client, "ssc_phy_2028", 2)
	before := questionsIn(t, client, old.ID, models.Published)
	client.ActingAs(&manager).Get("/admin/curriculum?track=ssc-science").AssertOK().AssertInertia("Admin/Curriculum").
		AssertProp("chosen.version", "ssc-science-2028")

	wrong := chapterOf(t, client, "ssc_che", 1)
	client.ActingAs(&manager).From("/admin/curriculum").Post("/admin/chapter-maps", url.Values{
		"from_chapter_id": {id(wrong.ID)}, "to_chapter_id": {id(next.ID)}}).AssertRedirectBackWithErrors("to_chapter_id")
	mapIt := url.Values{"from_chapter_id": {id(old.ID)}, "to_chapter_id": {id(next.ID)}}
	client.ActingAs(&manager).From("/admin/curriculum").Post("/admin/chapter-maps", mapIt).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "curriculum.chapter_mapped", "user_id": manager.ID})

	copies, err := model.Query[models.Question]().WhereEq("chapter_id", next.ID).With("options").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != before {
		t.Fatalf("copied %d questions, want %d", len(copies), before)
	}
	client.AssertDatabaseHas("question_sources", db.Values{"paper_id": paper.ID, "paper_item": nil})
	var withTopic []models.Question
	for _, q := range copies {
		if q.Status != models.InReview || q.CopiedFrom == nil || q.SubjectID != next.SubjectID || len(q.Options) == 0 {
			t.Fatalf("copy = status %q, from %v, subject %d, %d options", q.Status, q.CopiedFrom, q.SubjectID, len(q.Options))
		}
		if q.TopicID != nil {
			withTopic = append(withTopic, q)
		}
	}
	if len(withTopic) != 3 {
		t.Fatalf("%d copies have a topic, want 3", len(withTopic))
	}
	newTopic, err := model.Query[models.Topic]().With("card").Find(ctx, *withTopic[0].TopicID)
	if err != nil {
		t.Fatal(err)
	}
	if newTopic.ChapterID != next.ID || newTopic.Card == nil || newTopic.Card.BodyEn != "Velocity is speed in a direction." {
		t.Fatalf("copied topic = %+v", newTopic)
	}
	if n := questionsIn(t, client, old.ID, models.Published); n != before {
		t.Fatalf("old chapter has %d published questions, want %d", n, before)
	}

	// Mapping again copies only what the old chapter gained since, here published straight away.
	topicWithQuestions(t, client, old, "Acceleration", 1)
	mapIt.Set("publish", "true")
	client.ActingAs(&manager).From("/admin/curriculum").Post("/admin/chapter-maps", mapIt).AssertRedirectBackWithoutErrors()
	if all, published := questionsIn(t, client, next.ID, ""), questionsIn(t, client, next.ID, models.Published); all != before+1 || published != 1 {
		t.Fatalf("new chapter has %d questions, %d published; want %d and 1", all, published, before+1)
	}
	client.AssertDatabaseHas("chapter_maps", db.Values{"from_chapter_id": old.ID, "to_chapter_id": next.ID, "copied": before + 1})
}

func TestEachClassMovesInTheYearItsStudentsStartIt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	track, err := model.Query[models.Track]().WhereEq("slug", "ssc-science").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).From("/admin/curriculum").Post(fmt.Sprintf("/admin/tracks/%d/versions", track.ID), url.Values{"curriculum": {"2028"}})
	staying := client.Create(factories.Student) // already in SSC Science
	newcomer := client.Create(factories.User)
	pick := url.Values{"track": {"ssc-science"}}

	// With no move day, everyone who picks the group joins the old version.
	client.ActingAs(&newcomer).From("/profile/class").Put("/profile/class", pick).AssertValid()
	client.AssertDatabaseHas("students", db.Values{"user_id": newcomer.ID, "track": "ssc-science"})

	// From the move day, students who start the group join the new version; those already in it stay.
	move := fmt.Sprintf("/admin/tracks/%d/move", track.ID)
	client.ActingAs(&manager).From("/admin/curriculum").Put(move, url.Values{"moves_on": {"2026-99-01"}}).AssertRedirectBackWithErrors("moves_on")
	client.ActingAs(&manager).From("/admin/curriculum").Put(move, url.Values{"moves_on": {client.Now().Format("2006-01-02")}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "curriculum.move_scheduled", "user_id": manager.ID})

	starter := client.Create(factories.User)
	client.ActingAs(&starter).From("/profile/class").Put("/profile/class", pick).AssertValid()
	client.AssertDatabaseHas("students", db.Values{"user_id": starter.ID, "track": "ssc-science-2028"})
	client.ActingAs(&staying).From("/profile/class").Put("/profile/class", pick).AssertValid()
	client.AssertDatabaseHas("students", db.Values{"user_id": staying.ID, "track": "ssc-science"})

	// Students only see their own version's subjects; the new version's student sees the group they picked.
	starter = reloadUser(t, client, starter.ID)
	client.ActingAs(&starter).From("/profile/class").Put("/profile/class", pick).AssertValid()
	client.AssertDatabaseHas("students", db.Values{"user_id": starter.ID, "track": "ssc-science-2028"})
	client.ActingAs(&starter).Get("/dashboard").AssertOK().AssertProp("subjects.0.curriculum", "2028")
	client.ActingAs(&starter).Get("/profile/class").AssertOK().AssertProp("picked", "ssc-science")
	staying = reloadUser(t, client, staying.ID)
	client.ActingAs(&staying).Get("/dashboard").AssertOK().AssertProp("subjects.0.curriculum", "2012")
	tokenBrowser(t, client, &starter).GetJSON("/api/v1/catalog").AssertOK()
}

package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func chapterMastery(t *testing.T, client *laraveltest.Client, userID, chapterID int64) models.Mastery {
	t.Helper()
	m, err := model.Query[models.Mastery]().WhereEq("user_id", userID).WhereEq("chapter_id", chapterID).WhereNull("topic_id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func practiseChapter(t *testing.T, client *laraveltest.Client, student *models.User, chapter models.Chapter, count int, right bool) {
	t.Helper()
	client.ActingAs(student).Post("/tests", url.Values{
		"mode": {"practice"}, "subject_ids[0]": {id(chapter.SubjectID)}, "chapter_ids[0]": {id(chapter.ID)}, "count": {fmt.Sprint(count)},
	})
	answerAll(t, client, student, latestAttempt(t, client, student.ID), right)
}

func TestChapterLevelsRiseWithPracticeOnDifferentDays(t *testing.T) {
	client := tests.New(t)
	day := time.Date(2026, 12, 20, 6, 0, 0, 0, time.UTC)
	client.TravelTo(day)
	chapter := chapterOf(t, client, "ssc_phy", 3)
	topic := topicWithQuestions(t, client, chapter, "Work", 40)
	student := client.Create(factories.Student)

	practiseChapter(t, client, &student, chapter, 5, true)
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Level != models.Started || m.Answered != 5 {
		t.Fatalf("want Started after 5 answers, got %+v", m)
	}
	practiseChapter(t, client, &student, chapter, 5, true)
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Level != models.Strong || m.Score != 100 || m.Days != 1 {
		t.Fatalf("want Strong (not Mastered) after one day of 10 right, got %+v", m)
	}
	client.AssertDatabaseHas("mastery", db.Values{"user_id": student.ID, "chapter_id": chapter.ID, "topic_id": topic.ID})

	client.TravelTo(day.Add(24 * time.Hour))
	practiseChapter(t, client, &student, chapter, 5, true)
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Level != models.Mastered || m.Days != 2 {
		t.Fatalf("want Mastered after a second day, got %+v", m)
	}
	if got := xpTotal(t, client, student.ID, models.XPLevel); got != 4*15 {
		t.Fatalf("want 15 XP for each of 4 levels, got %d", got)
	}

	// A mock counts once it is submitted: 10 wrong of the last 25 drops the chapter to Practised.
	client.ActingAs(&student).Post("/tests", url.Values{
		"mode": {"mock"}, "subject_ids[0]": {id(chapter.SubjectID)}, "chapter_ids[0]": {id(chapter.ID)}, "count": {"10"}, "minutes": {"10"},
	})
	mock := latestAttempt(t, client, student.ID)
	answerAll(t, client, &student, mock, false)
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Level != models.Mastered {
		t.Fatalf("want unsubmitted mock answers left out, got %+v", m)
	}
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", mock.ID), nil)
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Level != models.Practised || m.Accuracy != 60 {
		t.Fatalf("want Practised at 60%%, got %+v", m)
	}
	if got := xpTotal(t, client, student.ID, models.XPLevel); got != 4*15 {
		t.Fatalf("want no XP paid twice for a level, got %d", got)
	}
}

func TestScoresFallWhenAChapterIsLeftAlone(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	rules := settings.DefaultStudy()
	last := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		today time.Time
		want  float64
	}{
		{last.AddDate(0, 0, 21), 85},
		{last.AddDate(0, 0, 22), 80},
		{last.AddDate(0, 0, 28), 80},
		{last.AddDate(0, 0, 29), 75},
		{last.AddDate(0, 0, 400), 0},
	} {
		if got := actions.Decayed(rules, 85, &last, c.today); got != c.want {
			t.Fatalf("on %s want %v, got %v", c.today.Format(time.DateOnly), c.want, got)
		}
	}

	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 4)
	client.TravelTo(time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC))
	stale := models.Mastery{UserID: student.ID, ChapterID: chapter.ID, Answered: 40, Correct: 34, Accuracy: 85, Score: 85, Days: 3, Level: models.Mastered, LastOn: &last}
	if err := model.Create(ctx, &stale); err != nil {
		t.Fatal(err)
	}
	if err := actions.DecayMastery(ctx); err != nil {
		t.Fatal(err)
	}
	// 30 days alone: 9 past the 21-day grace is two weeks begun, so 10 points off.
	if m := chapterMastery(t, client, student.ID, chapter.ID); m.Score != 75 || m.Level != models.Strong || m.Accuracy != 85 {
		t.Fatalf("want 75 and Strong after the fall, got %+v", m)
	}
}

func TestTheChapterMapReachesTheWebsiteAndTheApp(t *testing.T) {
	client := tests.New(t)
	chapter := chapterOf(t, client, "ssc_phy", 3)
	topicWithQuestions(t, client, chapter, "Power", 12)
	student := client.Create(factories.Student)
	practiseChapter(t, client, &student, chapter, 10, true)

	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertInertia("Subjects/Show").
		AssertProp(fmt.Sprintf("mastery.%d.level", chapter.ID), models.Strong).
		AssertProp("levels.4.0", "Mastered")
	client.ActingAs(&student).Get("/progress").AssertOK().AssertInertia("Progress/Show")
	bySubject, err := actions.MasteryBySubject(client.Context(), &student)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(bySubject, func(m actions.SubjectMastery) bool { return m.Slug == "ssc_phy" })
	if i < 0 || bySubject[i].Strong != 1 || bySubject[i].Chapters == 0 {
		t.Fatalf("want one strong physics chapter on the progress page, got %+v", bySubject)
	}

	tokenBrowser(t, client, &student).GetJSON("/api/v1/mastery").AssertOK().
		AssertJSONPath("chapters.0.subject", "ssc_phy").
		AssertJSONPath("chapters.0.chapter", 3).
		AssertJSONPath("chapters.0.level", models.Strong).
		AssertJSONPath("levels.3.1", "দক্ষ")

	// The Daily Dose moves on from a Strong chapter.
	next, err := actions.NextChapters(client.Context(), student.ID, []int64{chapter.SubjectID})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(next, chapter.ID) || len(next) == 0 {
		t.Fatalf("want the next chapters without the strong one, got %v", next)
	}
}

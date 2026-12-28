package feature_test

import (
	"fmt"
	"math"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// sandbox adds a group with one subject and chapter of its own, so a test controls every question in it.
func sandbox(t *testing.T, client *laraveltest.Client, slug string) (models.Track, models.Chapter) {
	t.Helper()
	ctx := client.Context()
	level := models.Level{Slug: slug, NameEn: slug, NameBn: slug, Sort: 99}
	if err := model.Create(ctx, &level); err != nil {
		t.Fatal(err)
	}
	track := models.Track{LevelID: level.ID, Slug: slug, NameEn: slug, NameBn: slug, Active: true}
	if err := model.Create(ctx, &track); err != nil {
		t.Fatal(err)
	}
	subject := models.Subject{OneVersion: true, Slug: slug + "_subject", NameEn: slug, NameBn: slug}
	if err := model.Create(ctx, &subject); err != nil {
		t.Fatal(err)
	}
	if _, err := model.SyncWith(ctx, &track, "subjects", map[int64]db.Values{subject.ID: {"sort": 0}}); err != nil {
		t.Fatal(err)
	}
	chapter := models.Chapter{SubjectID: subject.ID, Number: 1, Name: "Only chapter"}
	if err := model.Create(ctx, &chapter); err != nil {
		t.Fatal(err)
	}

	return track, chapter
}

func mcqIn(t *testing.T, client *laraveltest.Client, chapter models.Chapter, stem string) models.Question {
	t.Helper()
	q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
		Stem: stem, Options: []string{"a", "b", "c", "d"}, Difficulty: 3, Status: models.Published, Origin: models.FromManual})
	if err != nil {
		t.Fatal(err)
	}

	return *q
}

func studentOn(client *laraveltest.Client, level, track string) models.User {
	return client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = new(level), new(track)
	})))
}

// answered records a finished practice answer for a student, as the server records them.
func answered(t *testing.T, client *laraveltest.Client, user models.User, answers map[int64]bool) {
	t.Helper()
	ctx := client.Context()
	attempt := models.Attempt{UserID: user.ID, Mode: models.Practice, Title: "Practice", StartedAt: time.Now(),
		Settings: db.JSON[models.AttemptSettings]{}}
	if err := model.Create(ctx, &attempt); err != nil {
		t.Fatal(err)
	}
	position := 0
	for question, right := range answers {
		position++
		_, err := db.Exec(ctx, `insert into attempt_answers (attempt_id, question_id, position, is_correct, answered_at) values (?, ?, ?, ?, ?)`,
			attempt.ID, question, position, right, time.Now())
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestNightlyEstimatesFlagDoubtfulQuestionsAndMeasureStudents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, chapter := sandbox(t, client, "adaptive-a")
	var anchors []models.Question
	for i := range 8 {
		anchors = append(anchors, mcqIn(t, client, chapter, fmt.Sprintf("Anchor %d?", i)))
	}
	easy, good, doubtful := mcqIn(t, client, chapter, "Easy?"), mcqIn(t, client, chapter, "Good?"), mcqIn(t, client, chapter, "Doubtful?")

	// Twenty strong students get the anchors and the good question right but miss the doubtful one; twenty weak
	// students do the opposite. Everyone gets the easy one right.
	var strong, weak []models.User
	for i := range 40 {
		s := client.Create(factories.Student)
		isStrong := i < 20
		answers := map[int64]bool{easy.ID: true, good.ID: isStrong, doubtful.ID: !isStrong}
		for k, a := range anchors {
			answers[a.ID] = isStrong || k < 2
		}
		answered(t, client, s, answers)
		if isStrong {
			strong = append(strong, s)
		} else {
			weak = append(weak, s)
		}
	}
	setCounts(t, client, easy, 40, 40)
	setCounts(t, client, good, 40, 20)
	setCounts(t, client, doubtful, 40, 20)

	if err := actions.AdaptiveNightly(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("questions", db.Values{"id": easy.ID, "stats_flag": models.TooEasy})
	client.AssertDatabaseHas("questions", db.Values{"id": good.ID, "stats_flag": nil})
	client.AssertDatabaseHas("questions", db.Values{"id": doubtful.ID, "stats_flag": models.StrongWrong})

	measured, err := model.Query[models.Question]().WhereIn("id", []int64{good.ID, doubtful.ID}).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if g := measured[0]; g.DifficultyLogit == nil || math.Abs(*g.DifficultyLogit) > 0.01 || g.Discrimination == nil || *g.Discrimination < 0.5 {
		t.Fatalf("good question: logit %v, discrimination %v", g.DifficultyLogit, g.Discrimination)
	}
	if d := measured[1]; d.Discrimination == nil || *d.Discrimination > -0.5 {
		t.Fatalf("doubtful question discrimination %v", d.Discrimination)
	}

	abilities := func(u models.User) float64 {
		got, err := actions.Abilities(ctx, u.ID)
		if err != nil || len(got) != 1 {
			t.Fatalf("abilities = %v (%v)", got, err)
		}
		return got[chapter.SubjectID]
	}
	if s, w := abilities(strong[0]), abilities(weak[0]); s <= 1 || w >= s || s > 4 {
		t.Fatalf("strong ability %v, weak %v", s, w)
	}

	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	client.ActingAs(&reviewer).Get("/admin/adaptive?flag=strong_wrong").AssertOK().AssertInertia("Admin/Adaptive").
		AssertProp("flagged.total", 1).AssertProp("canManage", false)
	client.ActingAs(&reviewer).Get("/admin/questions?flag=strong_wrong").AssertOK().AssertProp("questions.total", 1)
}

func TestTheAbilityEstimateFollowsTheAnswers(t *testing.T) {
	if got := actions.EstimateAbility(nil); got != 0 {
		t.Fatalf("no answers: %v", got)
	}
	var allRight, half []actions.Response
	for i := range 10 {
		allRight = append(allRight, actions.Response{Difficulty: 0, Right: true})
		half = append(half, actions.Response{Difficulty: 1, Right: i%2 == 0})
	}
	if got := actions.EstimateAbility(allRight); got <= 1 || got > 3 {
		t.Fatalf("all right on average questions: %v", got)
	}
	// Half right on questions of difficulty 1 puts the student near 1, pulled a little towards 0 by the prior.
	if got := actions.EstimateAbility(half); got < 0.5 || got >= 1 {
		t.Fatalf("half right at difficulty 1: %v", got)
	}
}

func TestAdaptiveDailyDosePicksQuestionsJustAboveTheStudent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	track, chapter := sandbox(t, client, "adaptive-b")
	for i := range 40 {
		q := mcqIn(t, client, chapter, fmt.Sprintf("Graded %d?", i))
		// Difficulties from -2 to 2.875 in steps of 0.125.
		if err := model.Update(ctx, &q, db.Values{"difficulty_logit": -2 + float64(i)*0.125}); err != nil {
			t.Fatal(err)
		}
	}
	student := studentOn(client, "adaptive-b", "adaptive-b")
	_, err := db.Exec(ctx, `insert into abilities (user_id, subject_id, theta, answered, created_at, updated_at) values (?, ?, 1, 50, now(), now())`,
		student.ID, chapter.SubjectID)
	if err != nil {
		t.Fatal(err)
	}

	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	path := fmt.Sprintf("/admin/tracks/%d/adaptive", track.ID)
	client.ActingAs(&reviewer).From("/admin/adaptive").Put(path, url.Values{"adaptive": {"true"}}).AssertForbidden()
	client.ActingAs(&admin).From("/admin/adaptive").Put(path, url.Values{"adaptive": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"id": track.ID, "adaptive": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "track.adaptive_on", "user_id": admin.ID})
	client.ActingAs(&admin).From("/admin/adaptive").Put("/admin/adaptive", url.Values{"min_answers": {"30"}, "too_easy": {"0.95"},
		"too_hard": {"0.2"}, "min_discrimination": {"0"}, "above": {"9"}, "ability_days": {"180"}}).AssertRedirectBackWithErrors("above")

	// Ability 1 and the default aim of 0.5 above it: ten questions around 1.5, with a little chance in the order.
	dose, err := actions.Dose(ctx, &student, actions.Today(ctx))
	if err != nil {
		t.Fatal(err)
	}
	picked, err := model.Query[models.Question]().WhereIn("id", dose.QuestionIDs.V).Get(ctx)
	if err != nil || len(picked) != 10 {
		t.Fatalf("dose = %v (%v)", dose.QuestionIDs.V, err)
	}
	for _, q := range picked {
		if math.Abs(*q.DifficultyLogit-1.5) > 1 {
			t.Fatalf("picked a question of difficulty %v for a student at 1", *q.DifficultyLogit)
		}
	}
}

func TestADifficultyShowsOnceEnoughStudentsAnsweredOrStaffChoseIt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, chapter := sandbox(t, client, "difficulty-a")
	other := mcqIn(t, client, chapter, "Other?")
	hard, chosen, few, corrected := mcqIn(t, client, chapter, "Hard?"), mcqIn(t, client, chapter, "Chosen?"),
		mcqIn(t, client, chapter, "Few?"), mcqIn(t, client, chapter, "Corrected?")
	if err := model.Update(ctx, &chosen, db.Values{"difficulty": 2, "difficulty_set": true}); err != nil {
		t.Fatal(err)
	}

	// Three in ten get the hard and the chosen question right. Only three students try the last one, many times over.
	var students []models.User
	for i := range 30 {
		s := client.Create(factories.Student)
		students = append(students, s)
		answered(t, client, s, map[int64]bool{other.ID: i%2 == 0, hard.ID: i < 9, chosen.ID: i < 9, corrected.ID: false})
	}
	for i := range 36 {
		answered(t, client, students[i%3], map[int64]bool{few.ID: false})
	}
	// Everyone picked the option that staff have since marked as the right one.
	if _, err := db.Exec(ctx, `update attempt_answers set option_id = (select id from question_options where question_id = ? and is_correct)
		where question_id = ?`, corrected.ID, corrected.ID); err != nil {
		t.Fatal(err)
	}
	if err := actions.FlagQuestionStats(ctx); err != nil {
		t.Fatal(err)
	}

	for _, want := range []struct {
		question     models.Question
		level, known int
	}{{hard, 4, 4}, {chosen, 2, 2}, {few, 3, 0}, {corrected, 1, 1}} {
		q, err := model.Find[models.Question](ctx, want.question.ID)
		if err != nil {
			t.Fatal(err)
		}
		if q.Difficulty != want.level || q.KnownDifficulty() != want.known {
			t.Errorf("%s difficulty %d, known %d: want %d, %d", q.Stem, q.Difficulty, q.KnownDifficulty(), want.level, want.known)
		}
	}
}

func TestStaffChooseADifficultyOrLeaveItToTheAnswers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, chapter := sandbox(t, client, "difficulty-b")
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	q := mcqIn(t, client, chapter, "Which one?")
	save := func(difficulty string) {
		t.Helper()
		client.ActingAs(&reviewer).From("/admin").Put(fmt.Sprintf("/admin/questions/%d", q.ID), url.Values{
			"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)}, "stem": {"Which one?"},
			"options[0]": {"a"}, "options[1]": {"b"}, "options[2]": {"c"}, "options[3]": {"d"}, "correct": {"0"},
			"difficulty": {difficulty}, "status": {"published"},
		}).AssertRedirectBackWithoutErrors()
	}

	save("0")
	client.AssertDatabaseHas("questions", db.Values{"id": q.ID, "difficulty": 3, "difficulty_set": false})
	save("5")
	client.AssertDatabaseHas("questions", db.Values{"id": q.ID, "difficulty": 5, "difficulty_set": true})
	save("0")
	client.AssertDatabaseHas("questions", db.Values{"id": q.ID, "difficulty": 3, "difficulty_set": false})
	if err := model.Update(ctx, &q, db.Values{"difficulty_logit": -0.9}); err != nil {
		t.Fatal(err)
	}
	save("0")
	client.AssertDatabaseHas("questions", db.Values{"id": q.ID, "difficulty": 2, "difficulty_set": false})

	student := studentOn(client, "difficulty-b", "difficulty-b")
	client.ActingAs(&student).Post("/tests", url.Values{"mode": {"practice"}, "chapter_ids[0]": {id(chapter.ID)}, "subject_ids[0]": {id(chapter.SubjectID)}, "count": {"5"}})
	attempt, err := model.Query[models.Attempt]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK().AssertProp("questions.0.known_difficulty", 2)
}

package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

type comingSoonList struct {
	Total    int `json:"total"`
	Subjects []struct {
		Slug    string `json:"slug"`
		Waiting int    `json:"waiting"`
		Need    string `json:"need"`
		Groups  []struct {
			Track string `json:"track"`
		} `json:"groups"`
	} `json:"subjects"`
}

// comingSoonNeeds maps each listed subject to what it needs, for the version at that place in the list.
func comingSoonNeeds(t *testing.T, client *laraveltest.Client, user *models.User, version int) (map[string]string, int) {
	t.Helper()
	lists := client.ActingAs(user).Get("/admin/coming-soon").AssertOK().AssertInertia("Admin/ComingSoon").Prop[[]comingSoonList]("lists")
	needs := map[string]string{}
	for _, s := range lists[version].Subjects {
		if _, twice := needs[s.Slug]; twice {
			t.Fatalf("%s is listed twice", s.Slug)
		}
		needs[s.Slug] = s.Need
	}

	return needs, lists[version].Total
}

func TestComingSoonListsWhatStudentsSeeAsComingSoon(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.SuperAdmin)

	needs, total := comingSoonNeeds(t, client, &admin, 0)
	tracks, err := model.Query[models.Track]().WhereEq("active", true).Pluck[string](ctx, "slug")
	if err != nil {
		t.Fatal(err)
	}
	seen, empty := map[string]bool{}, 0
	for _, slug := range tracks {
		_, subjects, err := catalog.TrackSubjects(ctx, slug)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range subjects {
			_, listed := needs[s.Slug]
			if soon := *s.QuestionsCount == 0; soon != listed {
				t.Errorf("%s: students see coming soon = %v, but listed = %v", s.Slug, soon, listed)
			} else if soon && !seen[s.Slug] {
				empty++
			}
			seen[s.Slug] = true
		}
	}
	if total != len(seen) || len(needs) != empty {
		t.Fatalf("want %d of %d subjects, got %d of %d", empty, len(seen), len(needs), total)
	}
}

func TestComingSoonSaysWhatASubjectNeedsNext(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.SuperAdmin)
	const slug = "ssc_ban1"
	want := func(version int, need string) {
		t.Helper()
		needs, _ := comingSoonNeeds(t, client, &admin, version)
		if needs[slug] != need {
			t.Fatalf("want %q, got %q", need, needs[slug])
		}
	}

	want(0, "ai")
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = []string{slug} })
	want(0, "writing")

	chapter := versionedChapter(t, client, slug, 1)
	question, err := actions.CreateQuestion(ctx, actions.QuestionInput{
		Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: "গল্পটির লেখক কে?",
		Options: []string{"ক", "খ", "গ", "ঘ"}, Difficulty: 2, Status: models.InReview, Origin: models.FromManual,
	})
	if err != nil {
		t.Fatal(err)
	}
	want(0, "review")
	if err := model.Update(ctx, question, db.Values{"status": models.Published}); err != nil {
		t.Fatal(err)
	}
	want(0, "")
}

func TestComingSoonCountsTheEnglishVersionApart(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	bio := subject(t, client, "ssc_bio")
	if _, err := db.Exec(client.Context(), "delete from question_translations where question_id in (select id from questions where subject_id = ?)", bio.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update questions set language = 'bn' where subject_id = ?", bio.ID); err != nil {
		t.Fatal(err)
	}

	bangla, _ := comingSoonNeeds(t, client, &admin, 0)
	english, _ := comingSoonNeeds(t, client, &admin, 1)
	if _, listed := bangla["ssc_bio"]; listed || english["ssc_bio"] != "translate" {
		t.Fatalf("want Biology missing only in English, got %q and %q", bangla["ssc_bio"], english["ssc_bio"])
	}
}

func TestComingSoonStaysInTheReviewersScope(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_ban1", "ssc_phy"}}))

	needs, total := comingSoonNeeds(t, client, &reviewer, 0)
	if total != 2 || len(needs) != 1 || needs["ssc_ban1"] == "" {
		t.Fatalf("want only Bangla 1st Paper of 2 subjects, got %v of %d", needs, total)
	}
}

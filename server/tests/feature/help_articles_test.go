package feature

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestStarterHelpArticlesAreSeededOnce(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := seeders.Help(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("help_articles", 10)
	client.AssertDatabaseHas("help_articles", db.Values{"slug": "daily-dose", "published": true})

	// An admin deletes one and edits another: the next deploy's seeding leaves both alone.
	if _, err := db.Table("help_articles").WhereEq("slug", "streak-freezes").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("help_articles").WhereEq("slug", "daily-dose").Update(ctx, db.Values{"title_en": "Our Daily Dose"}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Help(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("help_articles", 9)
	client.AssertDatabaseHas("help_articles", db.Values{"slug": "daily-dose", "title_en": "Our Daily Dose"})

	client.Get("/help").AssertOK().AssertInertia("Help").AssertProp("articles.0.slug", "what-is-prostuti")
}

func TestHelpLinksPointAtSeededArticles(t *testing.T) {
	client := tests.New(t)
	if err := seeders.Help(client.Context()); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"daily-dose", "mock-tests", "xp-and-leagues", "saving-questions"} {
		if _, err := model.Query[models.HelpArticle]().WhereEq("slug", slug).First(client.Context()); err != nil {
			t.Fatalf("the page links /help#%s, but there is no such article: %v", slug, err)
		}
	}
}

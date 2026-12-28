package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"

	"app/database/seeders"
	"app/tests"
)

// PostgreSQL takes at most 65,535 parameters in one query, and question packs brought the bank past that.
func TestABankOfMoreQuestionsThanOneQueryTakesStillSeedsAndDownloads(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	const many = 66_000
	chapter := versionedChapter(t, client, "ssc_phy", 2)
	_, err := db.Exec(ctx, `with q as (
			insert into questions (subject_id, chapter_id, type, stem, language, status, origin, created_at, updated_at)
			select ?, ?, 'mcq', 'Imported question ' || n, 'bn', 'published', 'import', now(), now() from generate_series(1, ?::integer) n
			returning id)
		insert into question_options (question_id, position, text, is_correct)
		select q.id, p, 'Option ' || p, p = 0 from q, generate_series(0, 3) p`, chapter.SubjectID, chapter.ID, many)
	if err != nil {
		t.Fatal(err)
	}

	translations := func() int {
		n, err := db.Table("question_translations").Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := translations()
	if _, err := db.Exec(ctx, `delete from question_translations where id in (select min(id) from question_translations)`); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Versions(ctx); err != nil {
		t.Fatal(err)
	}
	if after := translations(); after != before {
		t.Fatalf("the starter question got no other version back: %d, then %d", before, after)
	}

	var pack struct{ Questions []struct{ Options []string } }
	body := client.GetJSON("/api/v1/packs/ssc_phy").AssertOK().Body
	if err := json.Unmarshal([]byte(body), &pack); err != nil {
		t.Fatal(err)
	}
	if n := len(pack.Questions); n < many || len(pack.Questions[n-1].Options) != 4 {
		t.Fatalf("the app got %d questions", n)
	}
}

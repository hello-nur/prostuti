package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestAStudentReadsAChapterInTheirVersion(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	path := fmt.Sprintf("/read/%d", chapter.ID)

	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().
		AssertProp("chapters.0.has_reading", true).AssertProp("chapters.1.has_reading", false)
	client.ActingAs(&student).Get(path).AssertOK().
		AssertProp("text.version", "bn").AssertProp("chapter.name", *chapter.NameBn).
		AssertProp("before", nil).AssertProp("after.number", 2)

	student.StudyVersion = "en"
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("text.version", "en").AssertProp("chapter.name", chapter.Name)

	// With only the other version ready, the student still gets that one; a draft stays hidden.
	texts := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID)
	if _, err := texts.WhereEq("version", "en").Update(client.Context(), db.Values{"published": false}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("text.version", "bn")
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).Update(client.Context(), db.Values{"published": false}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("text", nil)
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("chapters.0.has_reading", false)
}

func TestAChapterWithoutATextOpensTheOfficialTextbook(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	bio := subject(t, client, "ssc_bio")
	if bio.BookBn == nil || !strings.HasPrefix(*bio.BookBn, "https://") || bio.BookEn == nil {
		t.Fatal("Biology has no textbook address")
	}
	path := fmt.Sprintf("/read/%d", versionedChapter(t, client, "ssc_bio", 2).ID)
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("text", nil).AssertProp("book", *bio.BookBn)
	student.StudyVersion = "en"
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("book", *bio.BookEn)
}

func TestSeedingReadingAgainKeepsWhatStaffWrote(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	bio := subject(t, client, "ssc_bio")
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).WhereEq("version", "bn").Update(ctx, db.Values{"body": "নতুন লেখা"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &bio, db.Values{"book_bn": "https://example.com/book.pdf"}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Reading(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "version": "bn", "body": "নতুন লেখা"})
	client.AssertDatabaseHas("subjects", db.Values{"id": bio.ID, "book_bn": "https://example.com/book.pdf"})
}

func TestStaffWriteAChapter(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 2)
	path := fmt.Sprintf("/admin/chapters/%d/reading", chapter.ID)

	client.ActingAs(&student).Get("/admin/reading").AssertForbidden()
	client.ActingAs(&student).Put(path, url.Values{"version": {"bn"}, "body": {"x"}}).AssertForbidden()

	client.ActingAs(&admin).Get("/admin/reading").AssertOK()
	client.ActingAs(&admin).Get(path).AssertOK().AssertProp("chapter.id", chapter.ID)
	client.ActingAs(&admin).From(path).Put(path, url.Values{"version": {"bn"}, "body": {"## ২.১ কোষ"}, "published": {"true"}}).
		AssertRedirect(path).AssertFlash("toast", "Chapter text saved.")
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "version": "bn", "body": "## ২.১ কোষ", "published": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.reading_updated"})
	client.ActingAs(&student).Get(fmt.Sprintf("/read/%d", chapter.ID)).AssertOK().AssertProp("text.body", "## ২.১ কোষ")

	client.ActingAs(&admin).From(path).Put(path, url.Values{"version": {"fr"}, "body": {"x"}}).AssertRedirectBackWithErrors("version")

	// An empty text removes the version.
	client.ActingAs(&admin).From(path).Put(path, url.Values{"version": {"bn"}, "body": {""}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("chapter_readings", db.Values{"chapter_id": chapter.ID, "version": "bn"})
}

func TestStaffSetATextbookAddress(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	bio := subject(t, client, "ssc_bio")
	path := fmt.Sprintf("/admin/subjects/%d", bio.ID)
	form := url.Values{"name_en": {bio.NameEn}, "name_bn": {bio.NameBn}, "book_bn": {""}, "book_en": {"https://example.com/b.pdf"}}

	client.ActingAs(&admin).From("/admin/syllabus").Put(path, form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("subjects", db.Values{"id": bio.ID, "book_bn": nil, "book_en": "https://example.com/b.pdf"})
	form.Set("book_en", "javascript:alert(1)")
	client.ActingAs(&admin).From("/admin/syllabus").Put(path, form).AssertRedirectBackWithErrors("book_en")
}

func TestEveryStarterChapterTextIsReadable(t *testing.T) {
	client := tests.New(t)
	texts, err := model.Query[models.ChapterReading]().Get(client.Context())
	if err != nil || len(texts) < 2 {
		t.Fatalf("%d starter texts, %v", len(texts), err)
	}
	for _, x := range texts {
		if banglaText.MatchString(x.Body) != (x.Version == "bn") {
			t.Errorf("text %d is not in its version, %s", x.ID, x.Version)
		}
	}
}

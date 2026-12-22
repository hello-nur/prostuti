package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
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

func TestTheBooksMenuHasTheTextbooksOfTheStudentsSubjects(t *testing.T) {
	client := tests.New(t)
	client.Get("/books").AssertRedirect("/login")
	student := client.Create(factories.Student)
	bio := subject(t, client, "ssc_bio")
	if bio.BookBn == nil || !strings.HasPrefix(*bio.BookBn, "https://") || bio.BookEn == nil || bio.BookBnMB == nil {
		t.Fatal("Biology has no textbook address or size")
	}

	client.ActingAs(&student).Get("/books").AssertOK().AssertProp("subjects.0.books.0.version", "bn")
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().
		AssertProp("subject.books.0.url", *bio.BookBn).AssertProp("subject.books.0.mb", *bio.BookBnMB).
		AssertProp("subject.books.1.url", *bio.BookEn)
	student.StudyVersion = "en"
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().AssertProp("subject.books.0.url", *bio.BookEn)

	// A book that both versions share is listed once.
	bangla := subject(t, client, "c6_ban")
	if n := len(bangla.Books("bn")); n != 1 {
		t.Fatalf("want one shared book, got %d", n)
	}
	client.ActingAs(&student).Get("/books/none").AssertNotFound()
	// A page that does not exist still knows who is signed in, so it keeps the student's header.
	client.ActingAs(&student).Get("/no-such-page").AssertNotFound().AssertProp("auth.user.id", student.ID)
}

func TestALargeTextbookIsReadInParts(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	http := httpclienttest.New(client)
	http.Respond("drive.usercontent.google.com/*", httpclienttest.NewSequence(
		httpclienttest.Text("").WithStatus(206).WithBody([]byte("%PDF")).
			WithHeader("Content-Type", "application/pdf").WithHeader("Content-Range", "bytes 0-3/107753405"),
		httpclienttest.Text("<html>Too many users have viewed this file</html>"),
	))

	path := "/books/ssc_bio/part?version=bn&from=0&to=3"
	client.ActingAs(&student).Get(path).AssertOK().AssertHeader("X-Book-Range", "bytes 0-3/107753405").AssertSee("%PDF")
	http.AssertSent(func(r *httpclienttest.Request) bool { return r.HasHeader("Range", "bytes=0-3") })
	client.ActingAs(&student).Get(path).AssertStatus(502)

	// The whole book cannot be taken at once, and a subject without a book has nothing to pass on.
	client.ActingAs(&student).Get("/books/ssc_bio/part?version=bn&from=0&to=107753404").AssertStatus(416)
	client.ActingAs(&student).Get("/books/job_bcs_none/part?version=bn&from=0&to=3").AssertNotFound()
	http.AssertSentCount(2)
}

func TestSeedingReadingAgainKeepsWhatStaffWrote(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	bio := subject(t, client, "ssc_bio")
	admin := client.Create(factories.SuperAdmin)
	// An older starter text that nobody changed is brought up to date.
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).WhereEq("version", "en").Update(ctx, db.Values{"body": "Old text"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).WhereEq("version", "bn").Update(ctx, db.Values{"body": "নতুন লেখা", "updated_by": admin.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &bio, db.Values{"book_bn": "https://example.com/book.pdf"}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Reading(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "version": "bn", "body": "নতুন লেখা"})
	client.AssertDatabaseMissing("chapter_readings", db.Values{"chapter_id": chapter.ID, "body": "Old text"})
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
	client.AssertDatabaseHas("subjects", db.Values{"id": bio.ID, "book_bn": nil, "book_en": "https://example.com/b.pdf", "book_en_mb": nil})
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

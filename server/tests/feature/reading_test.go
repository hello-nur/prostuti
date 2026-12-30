package feature_test

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/catalog"
	"app/database/factories"
	"app/database/seeders"
	"app/jobs"
	"app/models"
	"app/tests"
)

// noBookPages takes the textbook pages away from every chapter of a subject.
func noBookPages(t *testing.T, client interface{ Context() context.Context }, subjectID int64) {
	t.Helper()
	_, err := db.Table("chapters").WhereEq("subject_id", subjectID).Update(client.Context(),
		db.Values{"book_bn_from": nil, "book_bn_to": nil, "book_en_from": nil, "book_en_to": nil})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReadOpensOnlyTheChaptersPagesOfTheTextbook(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	bio := subject(t, client, "ssc_bio")
	cells := versionedChapter(t, client, "ssc_bio", 2)
	path := fmt.Sprintf("/read/%d", cells.ID)

	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().
		AssertProp("chapters.0.has_reading", true).AssertProp("chapters.13.has_reading", true)
	client.ActingAs(&student).Get(path).AssertOK().
		AssertProp("book.version", "bn").AssertProp("book.url", *bio.BookBn).
		AssertProp("book.from", 22).AssertProp("book.to", 54).AssertProp("after.has_reading", true).
		// Our own text of this chapter is only a draft.
		AssertProp("text", nil)
	student.StudyVersion = "en"
	client.ActingAs(&student).Get(path).AssertOK().
		AssertProp("book.version", "en").AssertProp("book.from", 21).AssertProp("book.to", 52)

	// With the pages known in one version only, the student still gets that book.
	if err := model.Update(client.Context(), &cells, db.Values{"book_en_from": nil, "book_en_to": nil}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("book.version", "bn").AssertProp("book.from", 22)
}

func TestChaptersFollowTheTextbookAndTheAppKeepsItsNumbers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	type reply struct {
		Questions []struct {
			Chapter int `json:"chapter"`
		} `json:"questions"`
	}

	// The book's chapter 16 was chapter 14 in the starter list, which is how the app knows it.
	mensuration := versionedChapter(t, client, "ssc_math", 16)
	if mensuration.Name != "Mensuration" || mensuration.ForApp() != 14 || mensuration.BookBnFrom == nil || *mensuration.BookBnFrom != 299 {
		t.Fatalf("got %+v", mensuration)
	}
	n, err := model.Query[models.Question]().WhereEq("chapter_id", mensuration.ID).Count(ctx)
	if err != nil || n == 0 {
		t.Fatalf("the chapter lost its questions: %d, %v", n, err)
	}
	for _, q := range client.GetJSON("/api/v1/questions?subject=ssc_math&chapter=14&count=5").AssertOK().JSON[reply]().Questions {
		if q.Chapter != 14 {
			t.Fatalf("the app got chapter %d for 14", q.Chapter)
		}
	}
	// A starter chapter that the book does not have comes after the book's.
	extra := versionedChapter(t, client, "ssc_phy", 14)
	if extra.Name != "Physics to Save Life" || extra.BookBnFrom != nil {
		t.Fatalf("got %+v", extra)
	}

	// Seeding again changes neither the list nor what staff set.
	before, _ := db.Table("chapters").Count(ctx)
	if err := model.Update(ctx, &mensuration, db.Values{"book_bn_from": 7, "book_pages_at": date.Now(ctx)}); err != nil {
		t.Fatal(err)
	}
	for _, seed := range []func(context.Context) error{seeders.Catalog, seeders.Bank, seeders.School, seeders.Versions, seeders.BookChapters} {
		if err := seed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if after, _ := db.Table("chapters").Count(ctx); after != before {
		t.Fatalf("seeding again went from %d to %d chapters", before, after)
	}
	client.AssertDatabaseHas("chapters", db.Values{"id": mensuration.ID, "number": 16, "app_number": 14, "book_bn_from": 7})
}

func TestEveryStarterChapterPageIsInOrder(t *testing.T) {
	client := tests.New(t)
	bad, err := db.Select[string](client.Context(), `select s.slug || ' ' || c.number from (
			select *, lag(book_bn_to) over w as bn_before, lag(book_en_to) over w as en_before
			from chapters window w as (partition by subject_id order by number)
		) c join subjects s on s.id = c.subject_id
		where c.book_bn_from > c.book_bn_to or c.book_bn_from <= c.bn_before
			or c.book_en_from > c.book_en_to or c.book_en_from <= c.en_before`)
	if err != nil || len(bad) > 0 {
		t.Fatalf("chapters with wrong pages: %v (%v)", bad, err)
	}
}

func TestEveryTextbookOpensByChapter(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	closed, err := db.Select[string](ctx, `select s.slug from subjects s
		where s.book_bn is not null and not exists (select 1 from chapters c where c.subject_id = s.id and c.book_bn_from is not null)
			or s.book_en <> s.book_bn and not exists (select 1 from chapters c where c.subject_id = s.id and c.book_en_from is not null)`)
	if err != nil || len(closed) > 0 {
		t.Fatalf("subjects whose book has no pages: %v (%v)", closed, err)
	}

	// A book that both versions share names its chapters once and opens at the same page for everyone.
	student := client.Create(factories.Student)
	for slug, name := range map[string]string{
		"c6_ban": "মিনু", "c7_eng": "My Study Guide", "ssc_ban1": "ফুলের বিবাহ", "hsc_soho": "সিরাজ-উ-দ্দৌলা (নাটক)",
	} {
		second := versionedChapter(t, client, slug, 2)
		if second.Name != name || second.NameBn != nil || second.NameEn != nil {
			t.Errorf("%s: got %+v", slug, second)
		}
		for _, version := range models.StudyVersions {
			student.StudyVersion = version
			client.ActingAs(&student).Get(fmt.Sprintf("/read/%d", second.ID)).AssertOK().
				AssertProp("chapter.name", name).AssertProp("book.from", *second.BookBnFrom)
		}
	}

	// The starter questions stay under a chapter of the same topic, or after the book's chapters when it has none.
	if last := versionedChapter(t, client, "c7_eng", 10); last.Name != "Parts of Speech" || last.ForApp() != 1 || last.BookBnFrom != nil {
		t.Errorf("got %+v", last)
	}
}

func TestStaffSetTheTextbookPagesOfASubject(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)
	bio := subject(t, client, "ssc_bio")
	first, second := versionedChapter(t, client, "ssc_bio", 1), versionedChapter(t, client, "ssc_bio", 2)
	path := fmt.Sprintf("/admin/subjects/%d/pages", bio.ID)
	row := func(id int64, from, to any) map[string]any {
		return map[string]any{"id": id, "bn_from": from, "bn_to": to, "en_from": nil, "en_to": nil}
	}
	body := func(rows ...map[string]any) map[string]any { return map[string]any{"chapters": rows} }

	client.ActingAs(&student).Get(path).AssertForbidden()
	client.ActingAs(&student).PutJSON(path, body(row(first.ID, 1, 2))).AssertForbidden()
	client.ActingAs(&admin).Get(path).AssertOK().AssertProp("chapters.1.bn_from", 22)

	client.ActingAs(&admin).From(path).PutJSON(path, body(row(first.ID, 8, 20), row(second.ID, nil, nil)))
	client.AssertDatabaseHas("chapters", db.Values{"id": first.ID, "book_bn_from": 8, "book_bn_to": 20, "book_en_from": nil})
	client.AssertDatabaseHas("chapters", db.Values{"id": second.ID, "book_bn_from": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.book_pages_updated"})
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("chapters.1.has_reading", false)
	// Seeding later does not bring back what staff took away.
	if err := seeders.BookChapters(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("chapters", db.Values{"id": second.ID, "book_bn_from": nil})

	// One page without the other, a chapter that ends before it starts and another subject's chapter change nothing.
	other := versionedChapter(t, client, "ssc_phy", 1)
	for _, wrong := range []map[string]any{row(first.ID, 9, nil), row(first.ID, 9, 3), row(first.ID, 0, 3), row(other.ID, 1, 2)} {
		client.ActingAs(&admin).From(path).PutJSON(path, body(wrong)).AssertUnprocessable()
	}
	client.AssertDatabaseHas("chapters", db.Values{"id": first.ID, "book_bn_from": 8, "book_bn_to": 20})
}

func TestAStudentReadsOurTextWhenThereAreNoBookPages(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	noBookPages(t, client, chapter.SubjectID)
	path := fmt.Sprintf("/read/%d", chapter.ID)

	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().
		AssertProp("chapters.0.has_reading", true).AssertProp("chapters.1.has_reading", false)
	client.ActingAs(&student).Get(path).AssertOK().
		AssertProp("book", nil).AssertProp("text.version", "bn").AssertProp("chapter.name", *chapter.NameBn).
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

	client.ActingAs(&student).Get("/books").AssertOK().AssertProp("subjects.0.books.0.version", "bn").
		AssertProp("level.name_en", "Class 9–10 (SSC)")
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().
		AssertInertia("Books/Show").AssertProp("subject.books.0.url", *bio.BookBn).AssertProp("subject.books.0.mb", *bio.BookBnMB).
		AssertProp("subject.books.1.url", *bio.BookEn)
	// A subject without page numbers still leads to its whole book.
	noBookPages(t, client, subject(t, client, "c6_sci").ID)
	client.ActingAs(&student).Get("/subjects/c6_sci").AssertOK().
		AssertProp("subject.book_bn", *subject(t, client, "c6_sci").BookBn).AssertProp("chapters.0.has_reading", false)
	client.ActingAs(&student).Get("/books/c6_sci").AssertOK().AssertProp("subject.books.0.version", "bn").AssertProp("level", nil)
	// The other subjects are beside the open one, to switch without going back.
	client.ActingAs(&student).Get("/books/ssc_bio").AssertProp("subjects.0.slug", "ssc_ban1")
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("subjects.0.slug", "ssc_ban1")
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

func TestABookOpensAtItsChaptersAndLessons(t *testing.T) {
	client := tests.New(t)
	client.Get("/books/ssc_bio").AssertRedirect("/login")
	client.Get("/books/ssc_bio/whole").AssertRedirect("/login")
	student := client.Create(factories.Student)
	first := versionedChapter(t, client, "ssc_bio", 1)
	path := fmt.Sprintf("/read/%d", first.ID)

	client.ActingAs(&student).Get("/books").AssertOK().AssertProp("subjects.0.chapters", 53)
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().
		AssertProp("subject.chapters", 14).AssertProp("chapters.0.name", *first.NameBn).
		AssertProp("chapters.0.lessons.0", "১.১ জীববিজ্ঞানের ধারণা").AssertProp("chapters.0.has_reading", true).
		// The text of the second chapter is only a draft, so it opens as pages of the textbook.
		AssertProp("chapters.1.lessons", []any{}).AssertProp("chapters.1.has_reading", true)
	// ICT has two chapters that hold only questions: they are not in the book.
	client.ActingAs(&student).Get("/books/ssc_ict").AssertOK().AssertProp("subject.chapters", 6)
	client.ActingAs(&student).Get("/books").AssertProp("subjects.10.slug", "ssc_ict").AssertProp("subjects.10.chapters", 6)
	client.ActingAs(&student).Get(path+"?lesson=2").AssertOK().AssertProp("textFirst", true).AssertProp("text.version", "bn")
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertInertia("Books/Whole")
	client.ActingAs(&student).Get("/books/none/whole").AssertNotFound()

	// The textbook in the student's version comes before a text in the other one.
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", first.ID).WhereEq("version", "bn").Update(client.Context(), db.Values{"published": false}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("textFirst", false).AssertProp("text.version", "en")
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().AssertProp("chapters.0.lessons", []any{})
	student.StudyVersion = "en"
	client.ActingAs(&student).Get(path).AssertOK().AssertProp("textFirst", true)

	noBookPages(t, client, first.SubjectID)
	client.ActingAs(&student).Get("/books/ssc_bio").AssertOK().
		AssertProp("chapters.0.has_reading", true).AssertProp("chapters.1.has_reading", false)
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

func TestABookKeptOnTheServerOpensWithoutGoogleDrive(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	disk := client.Disk("local")
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)
	bio := subject(t, client, "ssc_bio")
	http := httpclienttest.New(client)
	address := fmt.Sprintf("/admin/textbooks/%d/bn", bio.ID)
	pdf := "%PDF-1.7 the whole book"

	client.ActingAs(&student).Get("/admin/textbooks").AssertForbidden()
	client.ActingAs(&student).Upload(address, nil, webtest.File{Field: "file", Name: "bio.pdf", Content: []byte(pdf)}).AssertForbidden()
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertProp("subject.books.0.copy", "")

	page := client.ActingAs(&admin).From("/admin/textbooks")
	page.Upload(address, nil, webtest.File{Field: "file", Name: "bio.pdf", Content: []byte("not a book")}).AssertRedirectBackWithErrors("file")
	client.ActingAs(&admin).From("/admin/textbooks").Upload(address, nil, webtest.File{Field: "file", Name: "Secondary Biology.pdf", Content: []byte(pdf)}).
		AssertRedirectBackWithoutErrors()
	disk.AssertExists("books/ssc_bio-bn.pdf")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.textbook_copied", "user_id": admin.ID})
	client.ActingAs(&admin).Get("/admin/textbooks").AssertOK().AssertInertia("Admin/Reading/Textbooks")
	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/textbooks/%d/fr", bio.ID), nil).AssertNotFound()

	path := "/books/ssc_bio/part?version=bn"
	client.ActingAs(&student).Get(path+"&from=0&to=4").AssertOK().AssertHeader("X-Book-Range", fmt.Sprintf("bytes 0-4/%d", len(pdf))).AssertSee("%PDF-")
	client.ActingAs(&student).Get(path+"&from=19&to=65535").AssertOK().
		AssertHeader("X-Book-Range", fmt.Sprintf("bytes 19-%d/%d", len(pdf)-1, len(pdf))).AssertSee("book")
	client.ActingAs(&student).Get(path + "&from=500&to=600").AssertStatus(416)
	http.AssertNothingSent()
	kept := func(name string) bool { return name != "" }
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("subject.books.0.copy", kept).Etc()
	})
	client.ActingAs(&student).Get(fmt.Sprintf("/read/%d", versionedChapter(t, client, "ssc_bio", 2).ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("book.copy", kept).Etc()
	})

	// A copy of an old file is not shown under a new address, and staff can remove one.
	client.ActingAs(&admin).From("/admin/textbooks").Delete(address).AssertRedirectBackWithoutErrors()
	disk.AssertMissing("books/ssc_bio-bn.pdf")
	for _, file := range []string{"books/ssc_bio-bn.pdf", "books/ssc_bio-en.pdf"} {
		if err := storage.Put(client.Context(), file, []byte(pdf)); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&admin).From("/admin/syllabus").Put(fmt.Sprintf("/admin/subjects/%d", bio.ID), url.Values{
		"name_en": {bio.NameEn}, "name_bn": {bio.NameBn}, "sort": {fmt.Sprint(bio.Sort)}, "book_bn": {"https://drive.google.com/file/d/new/view"}, "book_en": {*bio.BookEn},
	}).AssertRedirectBackWithoutErrors()
	disk.AssertMissing("books/ssc_bio-bn.pdf")
	disk.AssertExists("books/ssc_bio-en.pdf")

	// Both versions of a shared book open the one file.
	if name := subject(t, client, "c6_ban").BookFile("en"); name != "c6_ban-bn.pdf" {
		t.Fatalf("want one file for the shared book, got %s", name)
	}
}

func TestReadLoadsOnlyTheSinglePagesOfOurCopy(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	disk := client.Disk("local")
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)
	bio := subject(t, client, "ssc_bio")
	http := httpclienttest.New(client)
	copyOf := func() string {
		t.Helper()
		copy, err := catalog.BookCopy(ctx, bio, "bn")
		if err != nil {
			t.Fatal(err)
		}
		return copy
	}
	path := func(page int, copy string) string {
		return fmt.Sprintf("/books/ssc_bio/pages/%d?version=bn&copy=%s", page, copy)
	}

	// A file that staff put on the server by hand is cut by the scheduler.
	if err := storage.Put(ctx, bio.BookCopy("bn"), blankBook(5)); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertProp("subject.books.0.cut", 0)
	if err := jobs.QueueCutBooks(ctx); err != nil {
		t.Fatal(err)
	}
	first := copyOf()
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertProp("subject.books.0.cut", 5)
	client.ActingAs(&student).Get(fmt.Sprintf("/read/%d", versionedChapter(t, client, "ssc_bio", 2).ID)).AssertOK().AssertProp("book.cut", 5)
	client.ActingAs(&student).Get(path(5, first)).AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Cache-Control", "private, max-age=2592000, immutable").
		AssertSee("%PDF-")
	client.ActingAs(&student).Get(path(0, first)).AssertNotFound()
	client.ActingAs(&student).Get(path(6, first)).AssertNotFound()
	client.ActingAs(&student).Get(path(1, "other")).AssertNotFound()
	client.ActingAs(&student).Get("/books/ssc_bio/pages/one?version=bn&copy=" + first).AssertNotFound()
	client.ActingAs(&student).Get("/books/ssc_bio/pages/1?version=en&copy=" + first).AssertNotFound()

	// A new file takes the place of the old one's pages.
	address := fmt.Sprintf("/admin/textbooks/%d/bn", bio.ID)
	client.ActingAs(&admin).From("/admin/textbooks").Upload(address, nil, webtest.File{Field: "file", Name: "bio.pdf", Content: blankBook(3)}).
		AssertRedirectBackWithoutErrors()
	second := copyOf()
	client.ActingAs(&student).Get(path(1, first)).AssertNotFound()
	client.ActingAs(&student).Get(path(3, second)).AssertOK()
	disk.AssertMissing(catalog.BookPage(bio, "bn", first, 1))

	// A file that cannot be cut opens whole, staff see why, and it is not tried again.
	client.ActingAs(&admin).From("/admin/textbooks").Upload(address, nil, webtest.File{Field: "file", Name: "bio.pdf", Content: []byte("%PDF-1.7 broken")}).
		AssertRedirectBackWithoutErrors()
	cut, err := catalog.BookCut(ctx, bio, "bn", copyOf())
	if err != nil || cut == nil || cut.Pages != 0 || cut.Error == "" {
		t.Fatalf("want the reason noted, got %+v (%v)", cut, err)
	}
	client.ActingAs(&student).Get("/books/ssc_bio/whole").AssertOK().AssertProp("subject.books.0.cut", 0)
	queued := queuetest.New(client)
	if err := jobs.QueueCutBooks(ctx); err != nil {
		t.Fatal(err)
	}
	if n := len(queued.Pushed[jobs.CutBooks]()); n != 0 {
		t.Fatalf("want nothing left to cut, got %d jobs", n)
	}

	client.ActingAs(&admin).From("/admin/textbooks").Delete(address).AssertRedirectBackWithoutErrors()
	for file, err := range storage.AllFiles(ctx, "book-pages") {
		t.Fatalf("want no pages left behind, got %s (%v)", file, err)
	}
	http.AssertNothingSent()
}

func TestStaffSeeWhyTheServerCouldNotCutABook(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write to every folder")
	}
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	admin := client.Create(factories.SuperAdmin)
	bio := subject(t, client, "ssc_bio")
	if err := storage.Put(ctx, bio.BookCopy("bn"), blankBook(2)); err != nil {
		t.Fatal(err)
	}
	folder := config.From(ctx).Filesystems.Disks["local"].(config.LocalDisk).Root
	allow := func(mode os.FileMode) {
		t.Helper()
		if err := os.Chmod(folder, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })

	allow(0o555)
	if err := jobs.QueueCutBooks(ctx); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/textbooks").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("cutProblem", func(why string) bool {
			return strings.HasPrefix(why, "ssc_bio-bn.pdf: ") && strings.Contains(why, "permission denied")
		}).Etc()
	})

	allow(0o755)
	if err := jobs.QueueCutBooks(ctx); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/textbooks").AssertOK().AssertProp("cutProblem", "")
	if found, err := catalog.Books(ctx, bio, "bn"); err != nil || found[0].Cut != 2 {
		t.Fatalf("want the book cut on the next try, got %+v (%v)", found, err)
	}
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

// A chapter that staff only published goes on following its file, and one they wrote in is left alone.
func TestAPublishedChapterFollowsItsFileUntilStaffWriteInIt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapter := versionedChapter(t, client, "ssc_che", 12)
	admin := client.Create(factories.SuperAdmin)
	path := fmt.Sprintf("/admin/chapters/%d/reading", chapter.ID)
	file := seeders.ChapterFile("ssc_che", 12, "bn")
	if file == "" || seeders.ChapterFile("ssc_che", 99, "bn") != "" {
		t.Fatal("want the text of chapter 12's file and none for a chapter without one")
	}
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "version": "bn", "by_ai": true, "published": false})
	save := func(body string) {
		t.Helper()
		client.ActingAs(&admin).From(path).Put(path, url.Values{"version": {"bn"}, "body": {body}, "published": {"true"}}).AssertRedirectBackWithoutErrors()
	}
	saved := func() models.ChapterReading {
		t.Helper()
		text, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).WhereEq("version", "bn").First(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return text
	}

	save(file)
	client.ActingAs(&admin).Get(path).AssertOK().AssertProp("files.bn", file)
	if text := saved(); !text.FollowsFile() || !text.Published || text.ByAI {
		t.Fatalf("want a published text that follows its file, got %v", text.FollowsFile())
	}
	const old = "## আগের লেখা"
	if err := model.Update(ctx, new(saved()), db.Values{"body": old, "file_sum": models.FileSum(old)}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Reading(ctx); err != nil {
		t.Fatal(err)
	}
	if text := saved(); text.Body != file || !text.Published || !text.FollowsFile() {
		t.Fatal("want the new text of the file, still published")
	}

	save(file + "\n\nশিক্ষকের কথা")
	if err := seeders.Reading(ctx); err != nil {
		t.Fatal(err)
	}
	if text := saved(); text.Body == file || text.FollowsFile() {
		t.Fatal("want what staff wrote kept")
	}
}

func TestStaffWriteAChapter(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 2)
	noBookPages(t, client, chapter.SubjectID)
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
	// The page numbers belonged to the old files.
	client.AssertDatabaseMissing("chapters", db.Values{"subject_id": bio.ID, "book_bn_from": 6})
	client.AssertDatabaseMissing("chapters", db.Values{"subject_id": bio.ID, "book_en_from": 6})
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

var (
	tapPicture = regexp.MustCompile("(?s)\n```tap\n.*?\n```")
	tapMark    = regexp.MustCompile(`(?m)^# ([\d.]+) ([\d.]+) \|.*$`)
)

// The pictures of a starter text are files of this site, and a draft does not open for students.
func TestStarterTextsHaveTheirPictures(t *testing.T) {
	client := tests.New(t)
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": versionedChapter(t, client, "ssc_che", 12).ID, "version": "bn", "published": false})
	texts, err := model.Query[models.ChapterReading]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	picture := regexp.MustCompile(`\]\((/images/[^)]+)\)`)
	for _, text := range texts {
		for _, found := range picture.FindAllStringSubmatch(text.Body, -1) {
			if _, err := os.Stat("../../public" + found[1]); err != nil {
				t.Errorf("chapter %d (%s) has no picture %s", text.ChapterID, text.Version, found[1])
			}
		}
		if fences := strings.Count(text.Body, "\n```"); fences%2 != 0 {
			t.Errorf("chapter %d (%s) leaves an activity open", text.ChapterID, text.Version)
		}
		// On a small phone a picture is about 288 by 180, and a finger needs 44 for each mark on it.
		for _, picture := range tapPicture.FindAllString(text.Body, -1) {
			marks := tapMark.FindAllStringSubmatch(picture, -1)
			for i, a := range marks {
				for _, b := range marks[:i] {
					ax, _ := strconv.ParseFloat(a[1], 64)
					ay, _ := strconv.ParseFloat(a[2], 64)
					bx, _ := strconv.ParseFloat(b[1], 64)
					by, _ := strconv.ParseFloat(b[2], 64)
					if math.Hypot((ax-bx)*2.88, (ay-by)*1.8) < 42 {
						t.Errorf("chapter %d (%s): the marks %q and %q cover each other on a phone", text.ChapterID, text.Version, b[0], a[0])
					}
				}
			}
		}
	}
}

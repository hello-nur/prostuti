package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/tests"
)

func TestStaffPreviewBooksDownToAChapterAsStudentsSeeThem(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	cells := versionedChapter(t, client, "ssc_bio", 2)

	client.ActingAs(&admin).Get("/admin/preview/books?group=ssc-science").AssertOK().
		AssertInertia("Admin/Preview/Books").AssertProp("group", "ssc-science")
	client.ActingAs(&admin).Get("/admin/preview/books/ssc_bio?group=ssc-science").AssertOK().
		AssertInertia("Admin/Preview/Book")
	client.ActingAs(&admin).Get("/admin/preview/subjects/ssc_bio?group=ssc-science").AssertOK().
		AssertInertia("Admin/Preview/Subject")
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/preview/chapter/%d?group=ssc-science&subject=ssc_bio&lesson=1", cells.ID)).
		AssertOK().AssertInertia("Admin/Preview/Chapter").
		AssertProp("chapter.name", cells.In(models.BanglaVersion).Name).AssertProp("book.version", "bn").AssertProp("group", "ssc-science")

	// Once the chapter has its own text, the preview opens it first, just as a student's reading does.
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/chapters/%d/reading", cells.ID),
		url.Values{"version": {"bn"}, "body": {"## কোষ\nকোষ জীবের একক।"}, "published": {"true"}})
	student := client.Create(factories.Student)
	read := client.ActingAs(&student).Get(fmt.Sprintf("/read/%d", cells.ID)).AssertOK()
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/preview/chapter/%d?group=ssc-science&subject=ssc_bio", cells.ID)).
		AssertOK().AssertProp("textFirst", true).AssertProp("text.version", "bn").
		AssertProp("text.body", read.Prop[string]("text.body")).AssertProp("book.from", read.Prop[float64]("book.from"))

	reviewer := staffWith(t, client, models.Scope{}, permissions.QuestionsView)
	client.ActingAs(reviewer).Get(fmt.Sprintf("/admin/preview/chapter/%d", cells.ID)).AssertForbidden()
}

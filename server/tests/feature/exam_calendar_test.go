package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/portal"
	"app/settings"
	"app/tests"
)

func examCircular(title, deadline, examOn string, tracks ...string) url.Values {
	v := postCircular(title, "admission", deadline, tracks...)
	v.Set("exam_on", examOn)

	return v
}

func circularNamed(t *testing.T, client *laraveltest.Client, title string) models.Circular {
	t.Helper()
	c, err := model.Query[models.Circular]().WhereEq("title_en", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestStudentsSeeTheExamsAheadAndFollowTheirOwn(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	science := client.Create(studentFrom("hsc-science", "Dhaka"))
	as := client.ActingAs(&admin).From("/admin/circulars")
	for _, v := range []url.Values{
		examCircular("Later exam", "2027-01-20T17:00", "2027-03-01", "hsc-science"),
		examCircular("Closed but not sat", "2027-01-05T17:00", "2027-01-25", "hsc-science"),
		examCircular("No date yet", "2027-02-01T17:00", ""),
		examCircular("Waiting for the result", "2026-12-01T17:00", "2026-12-20", "hsc-science"),
		examCircular("Long over", "2026-09-01T17:00", "2026-10-01", "hsc-science"),
		examCircular("Other group", "2027-01-20T17:00", "2027-02-01", "job-bcs"),
	} {
		as.Post("/admin/circulars", v).AssertRedirectBackWithoutErrors()
	}

	page := client.ActingAs(&science).Get("/exam-calendar").AssertOK().AssertInertia("ExamCalendar")
	for i, title := range []string{"Waiting for the result", "Closed but not sat", "Later exam", "No date yet"} {
		page.AssertProp(fmt.Sprintf("exams.%d.title_en", i), title)
	}
	page.AssertProp("exams.0.following", false).AssertProp("today", "2027-01-10").AssertDontSee("Long over").AssertDontSee("Other group")
	client.ActingAs(&science).Get("/exam-calendar?groups=all").AssertOK().AssertSee("Other group")
	client.ActingAs(&science).Get("/dashboard").AssertOK().AssertProp("exam", nil)

	// Following twice keeps one row, and Home counts down to the nearest followed exam.
	other := circularNamed(t, client, "Other group")
	path := fmt.Sprintf("/exam-calendar/%d/follow", other.ID)
	client.ActingAs(&science).From("/exam-calendar").Post(path, url.Values{}).AssertRedirect("/exam-calendar")
	client.ActingAs(&science).From("/exam-calendar").Post(path, url.Values{}).AssertRedirect("/exam-calendar")
	client.AssertDatabaseCount("circular_follows", 1)
	client.ActingAs(&science).Get("/dashboard").AssertProp("exam.title_en", "Other group")
	// A followed exam stays on the list even when it is for another group.
	client.ActingAs(&science).Get("/exam-calendar").AssertSee("Other group")
	client.ActingAs(&admin).Get("/admin/circulars").AssertOK().AssertProp(fmt.Sprintf("followers.%d", other.ID), 1)

	client.ActingAs(&science).From("/exam-calendar").Delete(path).AssertRedirect("/exam-calendar")
	client.AssertDatabaseCount("circular_follows", 0)

	// Drafts cannot be followed, and the public pages show the dates.
	draft := examCircular("Draft exam", "2027-01-20T17:00", "2027-02-01")
	draft.Set("published", "false")
	as.Post("/admin/circulars", draft).AssertRedirectBackWithoutErrors()
	client.ActingAs(&science).Post(fmt.Sprintf("/exam-calendar/%d/follow", circularNamed(t, client, "Draft exam").ID), url.Values{}).AssertNotFound()
	client.Get("/circulars?track=hsc-science").AssertOK().AssertSee("Closed but not sat").AssertSee("Mon 25 Jan 2027").AssertDontSee("Draft exam")
	closed := circularNamed(t, client, "Closed but not sat")
	client.Get(closed.Path()).AssertOK().AssertSee("সোমবার, ২৫ জানুয়ারি ২০২৭")
}

func TestExamDatesMustBeInOrder(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	as := client.ActingAs(&admin).From("/admin/circulars")
	for field, change := range map[string]url.Values{
		"exam_on":       {"exam_on": {"2027-01-15"}},
		"exam_time":     {"exam_on": {""}, "exam_time": {"10:00"}},
		"admit_card_on": {"admit_card_on": {"2027-02-10"}},
		"result_on":     {"result_on": {"2027-01-30"}},
	} {
		v := examCircular("Wrong", "2027-01-20T17:00", "2027-02-01")
		for key, value := range change {
			v[key] = value
		}
		as.Post("/admin/circulars", v).AssertRedirectBackWithErrors(field)
	}
	client.AssertDatabaseCount("circulars", 0)

	v := examCircular("Right", "2027-01-20T17:00", "2027-02-01")
	v.Set("exam_time", "10:00")
	v.Set("admit_card_on", "2027-01-25")
	v.Set("result_on", "2027-02-15")
	as.Post("/admin/circulars", v).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("circulars", db.Values{"title_en": "Right", "exam_time": "10:00", "exam_on": "2027-02-01"})
}

func TestFollowersAreRemindedOnceForEachDate(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor, s.Notifications.CircularDays = false, 0 })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	follower := client.Create(studentFrom("hsc-science", "Dhaka"))
	other := client.Create(studentFrom("hsc-science", "Dhaka"))
	form := examCircular("DU Ka", "2027-01-20T17:00", "2027-02-10", "hsc-science")
	form.Set("exam_time", "10:00")
	form.Set("admit_card_on", "2027-01-28")
	form.Set("result_on", "2027-02-25")
	client.ActingAs(&admin).From("/admin/circulars").Post("/admin/circulars", form).AssertRedirectBackWithoutErrors()
	du := circularNamed(t, client, "DU Ka")
	client.ActingAs(&follower).From("/exam-calendar").Post(fmt.Sprintf("/exam-calendar/%d/follow", du.ID), url.Values{})

	want := func(titles ...string) {
		t.Helper()
		tick(t, client)
		tick(t, client)
		got := []string{}
		for _, m := range messagesOf(t, client, follower.ID) {
			got = append(got, m.TitleEn)
		}
		if !slices.Equal(got, titles) {
			t.Fatalf("messages = %q, want %q", got, titles)
		}
	}
	want()
	client.TravelTo(dhakaTime(2027, 1, 28, 9, 0))
	want("Admit card: DU Ka")
	client.TravelTo(dhakaTime(2027, 2, 3, 9, 0))
	want("Admit card: DU Ka", "7 days left: DU Ka")

	// Moving the exam tells followers at once, and the reminders follow the new day.
	form.Set("exam_on", "2027-02-20")
	client.ActingAs(&admin).From("/admin/circulars").Put(fmt.Sprintf("/admin/circulars/%d", du.ID), form).AssertRedirectBackWithoutErrors()
	want("Admit card: DU Ka", "7 days left: DU Ka", "Exam date changed: DU Ka")
	if m := messagesOf(t, client, follower.ID)[2]; !strings.Contains(m.BodyEn, "20 February, 10:00 AM") || !strings.Contains(m.BodyBn, "20 ফেব্রুয়ারি") {
		t.Fatalf("moved message = %+v", m)
	}
	// Saving again without a change says nothing.
	client.ActingAs(&admin).From("/admin/circulars").Put(fmt.Sprintf("/admin/circulars/%d", du.ID), form).AssertRedirectBackWithoutErrors()
	client.TravelTo(dhakaTime(2027, 2, 19, 9, 0))
	want("Admit card: DU Ka", "7 days left: DU Ka", "Exam date changed: DU Ka", "Exam tomorrow: DU Ka")
	client.TravelTo(dhakaTime(2027, 2, 25, 9, 0))
	want("Admit card: DU Ka", "7 days left: DU Ka", "Exam date changed: DU Ka", "Exam tomorrow: DU Ka", "Result due today: DU Ka")
	if n := len(messagesOf(t, client, other.ID)); n != 0 {
		t.Fatalf("a student who does not follow the exam got %d messages", n)
	}
}

func TestTheExamCalendarIsInTheMenuOnceTheGroupHasAnExam(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/circulars").
		Post("/admin/circulars", examCircular("DU Ka", "2027-01-20T17:00", "2027-02-10", "hsc-science")).AssertRedirectBackWithoutErrors()
	for track, hidden := range map[string]bool{"hsc-science": false, "job-bcs": true} {
		list, err := portal.Hidden(client.Context(), track)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(list, "/exam-calendar") != hidden {
			t.Fatalf("%s: want hidden = %v, got %v", track, hidden, list)
		}
	}
}

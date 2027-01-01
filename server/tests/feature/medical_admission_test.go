package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/portal"
)

func TestTheMedicalTestFollowsItsCircular(t *testing.T) {
	client := withAdmission(t)
	units, err := model.Query[models.AdmissionUnit]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units {
		total := 0
		for slug, n := range u.Split.V {
			total += n
			if !slices.Contains(u.Subjects.V, slug) {
				t.Errorf("%s: the split has %s, which the unit does not test", u.Slug, slug)
			}
		}
		if len(u.Split.V) > 0 && total != u.Questions {
			t.Errorf("%s: the split has %d questions of %d", u.Slug, total, u.Questions)
		}
	}

	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	client.ActingAs(&student).Get("/admission/medical").AssertOK().AssertProp("unit.minutes", 75).AssertProp("unit.split.hsc_bio", 30).
		AssertProp("exams.0.title_en", "MBBS and BDS admission test, 2026-27").AssertProp("sessions.0.session", "2026-27")

	// The likely test has the circular's parts, also the one that only the latest paper asked, and a past year has its own.
	open := func(session string) map[int64]int {
		client.ActingAs(&student).From("/admission/medical").Post("/admission/medical/patterns", url.Values{"session": {session}}).AssertRedirectContains("/tests/")
		count := map[int64]int{}
		for _, part := range latestSet(t, client).Settings.V.Parts {
			count[part.SubjectID] += part.Count
		}
		return count
	}
	now, before := open(""), open("2023-24")
	for slug, want := range admissionUnit(t, client, "medical").Split.V {
		if got := now[subject(t, client, slug).ID]; got != want {
			t.Errorf("the likely test has %d of %s, want %d", got, slug, want)
		}
	}
	if before[subject(t, client, "hsc_phy").ID] != 19 || before[subject(t, client, "med_hum").ID] != 0 {
		t.Errorf("2023-24 has %v", before)
	}

	_, subjects, err := catalog.TrackSubjects(client.Context(), "med")
	if err != nil {
		t.Fatal(err)
	}
	if last := subjects[len(subjects)-1].Slug; last != "med_hum" || len(subjects) != 7 {
		t.Errorf("the medical group studies %d subjects up to %s", len(subjects), last)
	}
}

func TestRealAdmissionQuestionsOpenByExamAndYear(t *testing.T) {
	client := withAdmission(t)
	chapter := versionedChapter(t, client, "hsc_bio", 15)
	add := func(stem string, origin models.Origin, sources ...actions.SourceInput) int64 {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"ক", "খ", "গ", "ঘ"}, Correct: 1,
			Explanation: "কারণ", Difficulty: 3, Status: models.Published, Origin: origin, Sources: sources,
		})
		if err != nil {
			t.Fatal(err)
		}
		return q.ID
	}
	from := func(exam string, year int) actions.SourceInput {
		return actions.SourceInput{Exam: "Admission", Institution: exam, Year: year}
	}
	both := add("দুই পরীক্ষায় আসা প্রশ্ন", models.FromImport, from("MBBS", 2020), from("BDS", 2017))
	add("আগের বছরের প্রশ্ন", models.FromImport, from("MBBS", 2019))
	add("AI-এর লেখা প্রশ্ন", models.FromAI, from("MBBS", 2020))
	add("অন্য বিশ্ববিদ্যালয়ের প্রশ্ন", models.FromImport, from("DU", 2020))

	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	as := client.ActingAs(&student).From("/admission/medical")
	page := client.ActingAs(&student).Get("/admission/medical").AssertOK()
	for i, want := range []string{"MBBS 2020", "MBBS 2019", "BDS 2017"} {
		var exam string
		var year int
		_, _ = fmt.Sscan(want, &exam, &year)
		page.AssertProp(fmt.Sprintf("past.%d.exam", i), exam).AssertProp(fmt.Sprintf("past.%d.year", i), year).AssertProp(fmt.Sprintf("past.%d.count", i), 1)
	}
	page.AssertPropMissing("past.3")

	for _, c := range []struct {
		exam, year, title string
		questions         int
	}{
		{"MBBS", "2020", "মেডিকেল এমবিবিএস ও বিডিএস: MBBS 2020-21 এর আসল প্রশ্ন", 1},
		{"BDS", "2017", "মেডিকেল এমবিবিএস ও বিডিএস: BDS 2017-18 এর আসল প্রশ্ন", 1},
		{"MBBS", "0", "মেডিকেল এমবিবিএস ও বিডিএস: MBBS এর আসল প্রশ্ন", 2},
	} {
		as.Post("/admission/medical/past", url.Values{"exam": {c.exam}, "year": {c.year}}).AssertRedirectContains("/tests/")
		set := latestSet(t, client)
		if set.Mode != models.Practice || set.Total != c.questions || set.Title != c.title || c.questions == 1 && set.Answers[0].QuestionID != both {
			t.Errorf("%s %s: %+v", c.exam, c.year, set)
		}
	}
	// BDS 2020 is not a test that this question came in, though it came in BDS and in a test of 2020.
	as.Post("/admission/medical/past", url.Values{"exam": {"BDS"}, "year": {"2020"}}).AssertRedirectBackWithErrors("parts")
	as.Post("/admission/medical/past", url.Values{"exam": {"DU"}, "year": {"2020"}}).AssertRedirectBackWithErrors("parts")
}

func TestTheMedicalPageIsInTheMenuOfScienceStudentsOnly(t *testing.T) {
	client := withAdmission(t)
	for track, hidden := range map[string]bool{"hsc-science": false, "med": false, "hsc-humanities": true, "du-b": true, "ssc-science": true} {
		list, err := portal.Hidden(client.Context(), track)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(list, "/admission/medical") != hidden {
			t.Errorf("%s: hidden %v", track, !hidden)
		}
	}
}

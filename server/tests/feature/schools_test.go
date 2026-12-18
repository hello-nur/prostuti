package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSchoolsAreRankedByAverageXPAndExcludeClassOneToFive(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(midWeek)
	ctx := client.Context()
	big := models.School{NameEn: "Big High School", NameBn: "বড় উচ্চ বিদ্যালয়", District: "Dhaka"}
	small := models.School{NameEn: "Small Village School", NameBn: "ছোট গ্রাম বিদ্যালয়", District: "Sylhet"}
	tiny := models.School{NameEn: "Tiny School", NameBn: "ক্ষুদ্র বিদ্যালয়", District: "Sylhet"}
	for _, s := range []*models.School{&big, &small, &tiny} {
		if err := model.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	at := func(s models.School, level, track string) models.User {
		return client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, st *models.Student) {
			st.Level, st.Track, st.SchoolID = new(level), new(track), &s.ID
		})))
	}

	// Big school: six students averaging 20 XP. Small school: three business students on 40 and one HSC student on 10.
	for i := range 6 {
		earn(t, ctx, at(big, "ssc", "ssc-science").ID, 20, fmt.Sprint("big", i))
	}
	var mine models.User
	for i := range 3 {
		mine = at(small, "ssc", "ssc-business")
		earn(t, ctx, mine.ID, 40, fmt.Sprint("small", i))
	}
	earn(t, ctx, at(small, "hsc", "hsc-science").ID, 10, "hsc")
	// A Class 3 child at the big school earns a lot, but never counts and never shows.
	earn(t, ctx, at(big, "primary", "class-3").ID, 1000, "child")
	// Two active students are too few for the tiny school to be ranked.
	for i := range 2 {
		earn(t, ctx, at(tiny, "ssc", "ssc-science").ID, 90, fmt.Sprint("tiny", i))
	}

	// The small school's average, (3×40 + 10) ÷ 4 = 32.5, beats the big school's 20.
	client.ActingAs(&mine).Get("/school-battle").AssertOK().AssertInertia("SchoolBattle").
		AssertProp("ranks.0.school_id", small.ID).
		AssertProp("ranks.0.avg_xp", 32.5).
		AssertProp("ranks.1.school_id", big.ID).
		AssertProp("ranks.1.avg_xp", 20.0).
		AssertProp("ranks.1.active", 6).
		AssertPropMissing("ranks.2").
		AssertProp("mine.rank", 1).
		AssertProp("classes.0.track", "ssc-business").
		AssertProp("classes.1.track", "hsc-science")
	tokenBrowser(t, client, &mine).GetJSON("/api/v1/school-battle").AssertOK().AssertJSONPath("ranks.0.name_en", "Small Village School")
}

func TestStudentsPickTheirSchoolAndAdminsMergeDuplicates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	form := url.Values{"name_en": {"Motijheel Model School"}, "name_bn": {"মতিঝিল মডেল স্কুল"}, "eiin": {"108259"}, "type": {"school"}, "district": {"Dhaka"}}

	client.ActingAs(&reviewer).From("/admin/schools").Post("/admin/schools", form).AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/schools")
	as.Post("/admin/schools", form).AssertRedirectBackWithoutErrors()
	as.Post("/admin/schools", form).AssertRedirectBackWithErrors("eiin")
	dup := url.Values{"name_en": {"Motijheel Model Schl"}, "name_bn": {"মতিঝিল মডেল"}, "type": {"school"}, "district": {"Dhaka"}}
	as.Post("/admin/schools", dup).AssertRedirectBackWithoutErrors()
	as.Post("/admin/schools", url.Values{"name_en": {"x"}, "name_bn": {"x"}, "type": {"castle"}, "district": {"Atlantis"}}).
		AssertRedirectBackWithErrors("type", "district")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "school.created", "user_id": admin.ID})

	keep, _ := model.Query[models.School]().WhereEq("eiin", "108259").First(ctx)
	drop, _ := model.Query[models.School]().WhereEq("name_en", "Motijheel Model Schl").First(ctx)

	student := client.Create(factories.Student)
	client.ActingAs(&student).GetJSON("/school-search?q=motijheel").AssertOK().AssertJSONCount("schools", 2)
	client.ActingAs(&student).GetJSON("/school-search?q=108259").AssertOK().AssertJSONPath("schools.0.id", keep.ID)
	client.ActingAs(&student).From("/profile").Put("/profile/school", url.Values{"school_id": {id(drop.ID)}}).AssertRedirectBackWithoutErrors()
	app := client.Create(factories.Student)
	tokenBrowser(t, client, &app).PutJSON("/api/v1/me/school", map[string]int64{"school_id": drop.ID}).AssertNoContent()
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "school_id": drop.ID})

	as.Post(fmt.Sprintf("/admin/schools/%d/merge", drop.ID), url.Values{"into_id": {id(drop.ID)}}).AssertRedirectBackWithErrors("into_id")
	as.Post(fmt.Sprintf("/admin/schools/%d/merge", drop.ID), url.Values{"into_id": {id(keep.ID)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "school_id": keep.ID})
	client.AssertDatabaseHas("students", db.Values{"user_id": app.ID, "school_id": keep.ID})
	client.AssertDatabaseMissing("schools", db.Values{"id": drop.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "school.merged", "user_id": admin.ID})
	client.ActingAs(&admin).Get("/admin/schools?q=motijheel").AssertOK().AssertInertia("Admin/Schools").AssertProp("schools.data.0.students_count", 2)
}

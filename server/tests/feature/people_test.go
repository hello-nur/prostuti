package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestTheMigrationMovesStudyDetailsIntoStudents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Put users back the way it was before the students table, inside this test's transaction.
	_, err := db.Unprepared(ctx, `
		drop table students;
		alter table users
			drop column phone_verified_at, drop column must_change_password, drop column last_login_at,
			add column level varchar(30), add column track varchar(40), add column class_no smallint,
			add column target_exam varchar(100), add column institution varchar(255), add column district varchar(60);
		insert into users (name, email, phone, role, level, track, class_no, institution, district, created_at, updated_at) values
			('Rahim', 'rahim@old.test', '+8801711111111', 'student', 'ssc', 'ssc-science', 10, 'Dhaka College', 'Dhaka', now(), now()),
			('Teacher', 'teacher@old.test', null, 'teacher', null, null, null, null, null, now(), now());
	`)
	if err != nil {
		t.Fatal(err)
	}

	for _, m := range migrations.All {
		if m.Name == "2026_12_11_000001_create_students_table" {
			if err := m.Run(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}

	rahim, err := model.Query[models.User]().With("student").WhereEq("email", "rahim@old.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rahim.TrackSlug() != "ssc-science" || rahim.LevelSlug() != "ssc" || *rahim.Student.ClassNo != 10 || *rahim.Student.District != "Dhaka" {
		t.Fatalf("Rahim's details did not move: %+v", rahim.Student)
	}
	if rahim.PhoneVerifiedAt == nil {
		t.Fatal("a phone added by a texted code should count as verified")
	}
	client.AssertDatabaseCount("students", 1)
}

func TestStaffSignInWithEmailAndPassword(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	student := client.Create(factories.Student)
	blocked := client.Create(factories.Staff(models.Teacher), func(u *models.User) { u.BlockedAt = new(time.Now()) })

	client.Get("/staff/login").AssertOK().AssertInertia("Auth/StaffLogin")

	client.From("/staff/login").Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.sign_in_failed"})

	// Students and blocked staff cannot use the password form.
	client.From("/staff/login").Post("/staff/login", url.Values{"email": {*student.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email")
	client.From("/staff/login").Post("/staff/login", url.Values{"email": {*blocked.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email")

	client.Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"password"}}).
		AssertRedirect("/admin").
		AssertAuthenticatedAs(&reviewer)
	client.AssertDatabaseMissing("users", db.Values{"id": reviewer.ID, "last_login_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.signed_in", "user_id": reviewer.ID})

	// Staff without a study profile land in the admin panel instead of the profile form.
	client.Get("/dashboard").AssertRedirect("/admin")
}

func TestStaffPasswordTriesAreLimited(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	wrong := url.Values{"email": {*admin.Email}, "password": {"not-it"}}

	for range 5 {
		client.From("/staff/login").Post("/staff/login", wrong).AssertRedirectBackWithErrors("email")
	}
	client.From("/staff/login").Post("/staff/login", url.Values{"email": {*admin.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestAdminsAddStaffWhoMustChooseTheirOwnPassword(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	student := client.Create(factories.Student)

	as := client.ActingAs(&admin)
	as.Get("/admin/staff").AssertOK().AssertInertia("Admin/Staff").AssertProp("staff.total", 1)
	as.From("/admin/staff").Post("/admin/staff", url.Values{"name": {"Nadia"}, "email": {*student.Email}, "role": {"teacher"}, "password": {"temporary-1"}}).
		AssertRedirectBackWithErrors("email")
	as.From("/admin/staff").Post("/admin/staff", url.Values{"name": {"Nadia"}, "email": {"nadia@prostuti.test"}, "role": {"student"}, "password": {"short"}}).
		AssertRedirectBackWithErrors("role", "password")
	as.Post("/admin/staff", url.Values{"name": {"Nadia"}, "email": {"Nadia@Prostuti.test"}, "role": {"teacher"}, "password": {"temporary-1"}}).
		AssertRedirect("/admin/staff")
	client.AssertDatabaseHas("users", db.Values{"email": "nadia@prostuti.test", "role": "teacher", "must_change_password": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.created", "user_id": admin.ID})

	nadia := client.NewBrowser()
	nadia.Post("/staff/login", url.Values{"email": {"nadia@prostuti.test"}, "password": {"temporary-1"}}).AssertRedirect("/admin")
	nadia.Get("/admin").AssertRedirect("/password")
	nadia.Get("/profile").AssertRedirect("/password")
	nadia.Get("/password").AssertOK().AssertInertia("Password/Edit").AssertProp("mustChange", true)

	nadia.From("/password").Put("/password", url.Values{"current_password": {"temporary-1"}, "password": {"temporary-1"}, "password_confirmation": {"temporary-1"}}).
		AssertRedirectBackWithErrors("password")
	nadia.From("/password").Put("/password", url.Values{"current_password": {"wrong"}, "password": {"my-own-password"}, "password_confirmation": {"my-own-password"}}).
		AssertRedirectBackWithErrors("current_password")
	nadia.Put("/password", url.Values{"current_password": {"temporary-1"}, "password": {"my-own-password"}, "password_confirmation": {"my-own-password"}}).
		AssertRedirect("/admin")
	nadia.Get("/admin").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "nadia@prostuti.test", "must_change_password": false})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "password.changed"})
}

func TestStaffWhoSignedInWithGoogleCanAddAPassword(t *testing.T) {
	client := tests.New(t)
	teacher := client.Create(factories.Staff(models.Teacher), func(u *models.User) { u.Password = nil })

	as := client.ActingAs(&teacher)
	as.Get("/password").AssertOK().AssertProp("hasPassword", false)
	as.Put("/password", url.Values{"password": {"a-new-password"}, "password_confirmation": {"a-new-password"}}).AssertRedirect("/admin")

	client.NewBrowser().Post("/staff/login", url.Values{"email": {*teacher.Email}, "password": {"a-new-password"}}).AssertRedirect("/admin")

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/password").AssertForbidden()
}

func TestAdminsGiveStaffATemporaryPassword(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	reviewer := client.Create(factories.Staff(models.Reviewer))
	student := client.Create(factories.Student)

	as := client.ActingAs(&admin)
	as.From("/admin/staff").Post(fmt.Sprintf("/admin/staff/%d/password", reviewer.ID), url.Values{"password": {"temporary-2"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": reviewer.ID, "must_change_password": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.password_reset", "subject_id": reviewer.ID})

	client.NewBrowser().From("/staff/login").Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"password"}}).AssertRedirectBackWithErrors("email")
	client.NewBrowser().Post("/staff/login", url.Values{"email": {*reviewer.Email}, "password": {"temporary-2"}}).AssertRedirect("/admin")

	as.From("/admin/staff").Post(fmt.Sprintf("/admin/staff/%d/password", admin.ID), url.Values{"password": {"temporary-3"}}).
		AssertRedirectBackWithErrors("password")
	as.Post(fmt.Sprintf("/admin/staff/%d/password", student.ID), url.Values{"password": {"temporary-3"}}).AssertNotFound()
	client.ActingAs(&reviewer).Post(fmt.Sprintf("/admin/staff/%d/password", admin.ID), url.Values{"password": {"temporary-3"}}).AssertForbidden()
}

func TestTheAdminCreateCommandMakesTheFirstAdmin(t *testing.T) {
	client := tests.New(t)

	client.Command("admin:create",
		laraveltest.Answer("Email address", "Boss@Prostuti.test"),
		laraveltest.Answer("Name", "Boss"),
		laraveltest.Answer("Password (at least 10 characters)", "first-admin-pass"),
	).AssertSuccessful().AssertErrorOutputContains("Admin boss@prostuti.test created.")
	client.AssertDatabaseHas("users", db.Values{"email": "boss@prostuti.test", "role": "admin", "must_change_password": false})
	client.Post("/staff/login", url.Values{"email": {"boss@prostuti.test"}, "password": {"first-admin-pass"}}).AssertRedirect("/admin")

	student := client.Create(factories.Student)
	client.Command("admin:create --email="+*student.Email,
		laraveltest.Answer("Password (at least 10 characters)", "promoted-pass-1"),
	).AssertSuccessful().AssertErrorOutputContains("is now an admin")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "role": "admin"})
}

func TestAdminsFindStudentsByGroupAndDistrict(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	client.Create(factories.Student)
	client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track, s.District = new("hsc"), new("hsc-science"), new("Sylhet")
	})))
	client.Create(factories.User) // signed up, has not picked a group yet

	as := client.ActingAs(&admin)
	as.Get("/admin/students").AssertOK().AssertInertia("Admin/Students").AssertProp("students.total", 3)
	as.Get("/admin/students?level=hsc").AssertProp("students.total", 1)
	as.Get("/admin/students?district=Sylhet").AssertProp("students.total", 1).AssertProp("students.data.0.student.track", "hsc-science")
	as.Get("/admin/students?track=ssc-science").AssertProp("students.total", 1)
	as.Get("/admin/staff").AssertProp("staff.total", 1)
}

func TestStudentsSaveAGuardianPhone(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.User)
	admin := client.Create(factories.Staff(models.Admin))

	as := client.ActingAs(&student)
	as.Get("/dashboard").AssertRedirect("/profile")
	as.From("/profile").Put("/profile", url.Values{"name": {"Mim"}, "track": {"ssc-science"}, "guardian_phone": {"12345"}}).
		AssertRedirectBackWithErrors("guardian_phone")
	as.Put("/profile", url.Values{"name": {"Mim"}, "track": {"ssc-science"}, "guardian_phone": {"01812-345678"}}).AssertRedirect("/placement")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science", "guardian_phone": "+8801812345678"})
	client.AssertDatabaseCount("students", 1)

	// Saving again updates the same row.
	as.From("/profile").Put("/profile", url.Values{
		"name": {"Mim"}, "track": {"hsc-science"}, "reason": {"I moved to a school that follows the HSC curriculum."},
	}).AssertRedirect("/profile")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "ssc", "track": "ssc-science"})
	change, err := model.Query[models.StudentProfileChange]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/student-profile-changes/%d", change.ID), url.Values{
		"status": {"approved"},
	}).AssertRedirect("/admin/student-profile-changes")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "hsc", "track": "hsc-science"})
	client.AssertDatabaseCount("students", 1)
}

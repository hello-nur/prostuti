package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
	"app/twofactor"
)

// loggedInAs is the browser of an admin who signed in with a password and then logged in as the user.
func loggedInAs(t *testing.T, client *laraveltest.Client, admin, user *models.User) *laraveltest.Client {
	t.Helper()
	browser := staffBrowser(client, admin)
	browser.WithoutRedirects().Post(fmt.Sprintf("/admin/users/%d/login", user.ID), nil).AssertStatus(302)

	return browser
}

func staffBrowser(client *laraveltest.Client, admin *models.User) *laraveltest.Client {
	browser := client.NewBrowser()
	browser.Post("/staff/login", url.Values{"email": {*admin.Email}, "password": {"password"}}).AssertRedirect("/admin")

	return browser
}

func TestASuperAdminLogsInAsAStudentAndComesBack(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	browser := staffBrowser(client, &admin)

	browser.Post(fmt.Sprintf("/admin/users/%d/login", student.ID), nil).AssertRedirect("/dashboard")
	browser.Get("/dashboard").AssertOK().AssertProp("auth.user.id", student.ID).AssertProp("loginAs.admin", admin.Name)
	browser.Get("/admin").AssertForbidden()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.login_as", "user_id": admin.ID, "subject_id": student.ID})

	browser.Delete("/login-as").AssertRedirect("/admin/users")
	browser.Get("/admin/users").AssertOK().AssertProp("auth.user.id", admin.ID).AssertPropMissing("loginAs")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.login_as_ended", "user_id": admin.ID, "subject_id": student.ID})
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "last_login_at": nil})
}

func TestWhoMayLogInAsWhom(t *testing.T) {
	client := tests.New(t)
	super, other := client.Create(factories.SuperAdmin), client.Create(factories.SuperAdmin)
	admin, teacher := client.Create(factories.Staff(models.Admin)), client.Create(factories.Staff(models.Teacher))
	student := client.Create(factories.Student)
	at := func(u *models.User) string { return fmt.Sprintf("/admin/users/%d/login", u.ID) }

	client.ActingAs(&admin).Post(at(&student), nil).AssertForbidden()
	client.ActingAs(&teacher).Post(at(&student), nil).AssertForbidden()
	client.ActingAs(&student).Post(at(&teacher), nil).AssertForbidden()
	for _, u := range []*models.User{&super, &other, &admin} {
		client.ActingAs(&super).From("/admin/users").Post(at(u), nil).AssertRedirectBackWithErrors("login_as")
	}
	if err := model.Update(client.Context(), &student, db.Values{"blocked_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&super).From("/admin/users").Post(at(&student), nil).AssertRedirectBackWithErrors("login_as")
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "user.login_as"})

	// Nobody gets an admin's account by asking for the way back.
	client.ActingAs(&teacher).Delete("/login-as").AssertRedirect("/")
}

func TestALookOnlyVisitLeavesNoTraceOnTheStudent(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.Activity.Pages, s.StaffTwoFactor, s.LoginAsFull = true, false, false })
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	client.ActingAs(&student).PostJSON("/tests", map[string]any{"mode": "practice", "subject_ids": []int64{chapter.SubjectID}, "count": 5}).AssertOK()
	attempt := latestAttempt(t, client, student.ID)
	if _, err := db.Exec(client.Context(), `delete from page_visits`); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"users", "students"} {
		if _, err := db.Exec(client.Context(), `update `+table+` set last_seen_at = null`); err != nil {
			t.Fatal(err)
		}
	}

	browser := loggedInAs(t, client, &admin, &student)
	for _, page := range []string{"/dashboard", "/today", "/quests", "/leaderboard", "/progress", "/notices", "/inbox", "/tests", "/friends", "/groups", "/profile"} {
		browser.Get(page).AssertOK()
	}
	browser.Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertRedirect("/tests")
	browser.From("/today").Post("/today", nil).AssertStatus(403)
	browser.PostJSON("/tests", map[string]any{"mode": "practice", "subject_ids": []int64{chapter.SubjectID}, "count": 5}).AssertStatus(403)
	browser.WithHeader("Accept", "text/html").From("/profile").Put("/profile", url.Values{"name": {"Changed"}}).AssertRedirect("/profile")

	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "name": student.Name, "last_seen_at": nil, "notices_seen_at": nil})
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "last_seen_at": nil})
	client.AssertDatabaseCount("page_visits", 0)
	client.AssertDatabaseMissing("quest_progress", db.Values{"user_id": student.ID})
	client.AssertDatabaseMissing("league_members", db.Values{"user_id": student.ID})
	client.AssertDatabaseMissing("streaks", db.Values{"user_id": student.ID})
	client.AssertDatabaseMissing("xp_events", db.Values{"user_id": student.ID})
	client.AssertDatabaseHas("attempts", db.Values{"id": attempt.ID, "submitted_at": nil})
}

func TestWithFullAccessAnAdminUsesEverythingAsTheStudent(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)

	browser := loggedInAs(t, client, &admin, &student)
	browser.Get("/dashboard").AssertOK().AssertProp("loginAs.full", true)
	browser.PostJSON("/tests", map[string]any{"mode": "practice", "subject_ids": []int64{chapter.SubjectID}, "count": 5}).AssertOK()
	attempt := latestAttempt(t, client, student.ID)
	browser.Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK()
	browser.Post(fmt.Sprintf("/tests/%d/submission", attempt.ID), nil).AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))
	client.AssertDatabaseMissing("attempts", db.Values{"id": attempt.ID, "submitted_at": nil})

	// Turning the setting off ends that at once, also for a visit that is under way.
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor, s.LoginAsFull = false, false })
	browser.PostJSON("/tests", map[string]any{"mode": "practice", "subject_ids": []int64{chapter.SubjectID}, "count": 5}).AssertForbidden()
	browser.Get("/dashboard").AssertOK().AssertProp("loginAs.full", false)
	// The people they chat with never see them online because of a visit.
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "last_seen_at": nil})
}

func TestSignInPagesStayClosedDuringAVisit(t *testing.T) {
	client := tests.New(t)
	admin, a := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))

	browser := loggedInAs(t, client, &admin, &a)
	browser.WithHeader("Accept", "text/html").From("/profile").Put("/profile/password", url.Values{"password": {"new-password-1"}}).AssertRedirect("/profile")
	browser.PostJSON("/account/deletion", nil).AssertForbidden()
	browser.PostJSON("/push-subscriptions", nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": a.ID, "password": a.Password, "delete_requested_at": nil})

	browser = loggedInAs(t, client, &admin, &teacher)
	for _, page := range []string{"/two-factor", "/password"} {
		browser.WithHeader("Accept", "text/html").Get(page).AssertRedirect("/admin")
	}
}

func TestLoggingInAsStaffSkipsTheirCodeAndPassword(t *testing.T) {
	client := tests.New(t)
	admin, teacher := client.Create(factories.SuperAdmin), client.Create(factories.Staff(models.Teacher))
	secret, _ := twofactor.NewSecret()
	if err := model.Update(client.Context(), &teacher, db.Values{
		"two_factor_secret": secret, "two_factor_confirmed_at": time.Now(), "must_change_password": true,
	}); err != nil {
		t.Fatal(err)
	}

	loggedInAs(t, client, &admin, &teacher).Get("/teacher").AssertOK().AssertProp("loginAs.admin", admin.Name)
	client.ActingAs(&teacher).Get("/teacher").AssertRedirect("/password")
}

func TestAVisitEndsWithTheAdminsAccess(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.StaffSessionMinutes, s.StaffTwoFactor = 30, false })
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)

	quiet := loggedInAs(t, client, &admin, &student)
	client.Travel(31 * time.Minute)
	quiet.Get("/dashboard").AssertRedirect("/staff/login")
	quiet.Get("/dashboard").AssertRedirect("/login")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "staff.session_expired", "user_id": admin.ID})

	out := loggedInAs(t, client, &admin, &student)
	out.Post("/logout", nil).AssertRedirect("/")
	out.Get("/dashboard").AssertRedirect("/login")
	// The student's own remembered sign-ins go on.
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "remember_token": student.RememberToken})

	blocked := loggedInAs(t, client, &admin, &student)
	if err := model.Update(client.Context(), &admin, db.Values{"blocked_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	blocked.Get("/dashboard").AssertRedirect("/staff/login")
	blocked.Get("/dashboard").AssertRedirect("/login")
}

func TestTheUsersListTurnsPages(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	for range 16 {
		client.Create(factories.Student)
	}

	as := client.ActingAs(&admin)
	as.Get("/admin/users").AssertOK().AssertProp("users.last_page", 2).AssertProp("filters.per_page", 15)
	as.Get("/admin/users?per_page=30").AssertOK().AssertProp("users.last_page", 1)
	as.Get("/admin/users?per_page=9999").AssertOK().AssertProp("filters.per_page", 15)
}

func TestOnlyASuperAdminSwitchesFullAccess(t *testing.T) {
	client := tests.New(t)
	super, admin := client.Create(factories.SuperAdmin), client.Create(factories.Staff(models.Admin))
	full := func() bool {
		cfg, err := settings.Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return cfg.LoginAsFull
	}
	save := func(u *models.User, value string) {
		client.ActingAs(u).From("/admin/settings").Put("/admin/settings", settingsForm(map[string]string{"login_as_full": value})).AssertRedirectBackWithoutErrors()
	}

	save(&admin, "false")
	if !full() {
		t.Fatal("an admin who is not a super admin turned full access off")
	}
	save(&super, "false")
	if full() {
		t.Fatal("full access is still on")
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.updated", "user_id": super.ID})
}

func TestAVisitIsNotHeldUpByAStudentsUnconfirmedPhoneOrEmail(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.EmailVerify, s.StaffTwoFactor = true, false })
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	if err := model.Update(client.Context(), &student, db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).Get("/dashboard").AssertRedirect("/email/verify")
	loggedInAs(t, client, &admin, &student).Get("/dashboard").AssertOK().AssertProp("loginAs.full", true)
}

func TestPrivateChatsOpenOnlyWithFullAccess(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))
	classOf(t, client, &teacher, &student)
	chat := chatWith(t, client, &teacher, &student)

	asTeacher := loggedInAs(t, client, &admin, &teacher)
	for _, page := range []string{"/teacher/chats", "/admin/chats", fmt.Sprintf("/teacher/chats/%d", chat.ID)} {
		asTeacher.Get(page).AssertOK()
	}
	asStudent := loggedInAs(t, client, &admin, &student)
	asStudent.Get(fmt.Sprintf("/chats/%d", chat.ID)).AssertOK()
	asStudent.GetJSON("/unread-chats").AssertOK()
	asStudent.GetJSON("/account/export").AssertOK()
	asStudent.PostJSON(fmt.Sprintf("/chats/%d/messages", chat.ID), map[string]any{"ready": 0}).AssertSuccessful()
	client.AssertDatabaseHas("chat_messages", db.Values{"chat_id": chat.ID, "user_id": student.ID})

	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor, s.LoginAsFull = false, false })
	asStudent.WithHeader("Accept", "text/html").Get("/chats").AssertRedirect("/dashboard")
	asStudent.WithHeader("Accept", "text/html").Get(fmt.Sprintf("/chats/%d", chat.ID)).AssertRedirect("/dashboard")
	asStudent.GetJSON("/unread-chats").AssertForbidden()
	asStudent.GetJSON("/account/export").AssertForbidden()
	asTeacher.WithHeader("Accept", "text/html").Get(fmt.Sprintf("/teacher/chats/%d", chat.ID)).AssertRedirect("/admin")
	asTeacher.WithHeader("Accept", "text/html").Get("/admin/chats").AssertRedirect("/admin")
}

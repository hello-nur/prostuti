package feature_test

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func chatWith(t *testing.T, client *laraveltest.Client, a, b *models.User) models.Chat {
	t.Helper()
	chat, err := actions.OpenChat(client.Context(), a, b.ID)
	if err != nil {
		t.Fatalf("open a chat between %d and %d: %v", a.ID, b.ID, err)
	}

	return chat
}

func refuseChat(t *testing.T, client *laraveltest.Client, a, b *models.User, why string) {
	t.Helper()
	if _, err := actions.OpenChat(client.Context(), a, b.ID); err != actions.ErrChatPerson {
		t.Fatalf("%s: want the chat refused, got %v", why, err)
	}
}

func moveTo(t *testing.T, client *laraveltest.Client, u *models.User, level, track string) {
	t.Helper()
	if _, err := db.Table("students").WhereEq("user_id", u.ID).Update(client.Context(), db.Values{"level": level, "track": track}); err != nil {
		t.Fatal(err)
	}
}

func lastChat(t *testing.T, client *laraveltest.Client) models.ChatMessage {
	t.Helper()
	m, err := model.Query[models.ChatMessage]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return m
}

// classOf opens a class for the teacher with these students in it.
func classOf(t *testing.T, client *laraveltest.Client, teacher *models.User, students ...*models.User) *models.Classroom {
	t.Helper()
	class, err := actions.CreateClassroom(client.Context(), teacher.ID, "Class 9 A")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range students {
		if _, err := actions.JoinClassroom(client.Context(), s.ID, class.InviteCode); err != nil {
			t.Fatal(err)
		}
	}

	return class
}

// studyToo gives a staff member a class of their own, as those who try the student pages have.
func studyToo(t *testing.T, client *laraveltest.Client, u *models.User) {
	t.Helper()
	level, track := "primary", "class-3"
	u.Student = &models.Student{UserID: u.ID, Level: &level, Track: &track}
	if err := model.Create(client.Context(), u.Student); err != nil {
		t.Fatal(err)
	}
}

func say(text string) url.Values { return url.Values{"body": {text}} }

func TestStudentsWriteOnlyToFriendsOfTheirAge(t *testing.T) {
	client := tests.New(t)
	a, b, stranger := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	refuseChat(t, client, &a, &stranger, "strangers")
	client.ActingAs(&a).From("/chats").Post("/chats", url.Values{"user_id": {id(stranger.ID)}}).AssertRedirectBackWithErrors("chat")
	makeFriends(t, client, &a, &b)

	for _, c := range []struct {
		mine, mineTrack, theirs, theirTrack string
		ok                                  bool
	}{
		{"ssc", "ssc-science", "junior", "class-8", true},
		{"ssc", "ssc-science", "hsc", "hsc-science", true},
		{"hsc", "hsc-science", "admission", "du-a", true},
		{"primary", "class-3", "primary", "class-5", true},
		{"primary", "class-5", "junior", "class-6", false},
		{"ssc", "ssc-science", "jobs", "job-bcs", false},
		{"hsc", "hsc-science", "jobs", "job-bcs", false},
		{"junior", "class-6", "admission", "du-a", false},
		{"new-level", "x", "ssc", "ssc-science", false},
	} {
		moveTo(t, client, &a, c.mine, c.mineTrack)
		moveTo(t, client, &b, c.theirs, c.theirTrack)
		_, err := actions.OpenChat(client.Context(), &a, b.ID)
		if (err == nil) != c.ok {
			t.Errorf("%s with %s: want allowed %v, got %v", c.mine, c.theirs, c.ok, err)
		}
	}
	moveTo(t, client, &a, "ssc", "ssc-science")
	moveTo(t, client, &b, "ssc", "ssc-science")

	chat := chatWith(t, client, &a, &b)
	page := fmt.Sprintf("/chats/%d", chat.ID)
	client.ActingAs(&stranger).Get(page).AssertNotFound()
	client.ActingAs(&stranger).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertNotFound()

	// Typing starts switched off, so friends send ready-made messages.
	client.ActingAs(&a).From(page).Post(page+"/messages", say("hello")).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&a).From(page).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).From(page).Post(page+"/messages", url.Values{"ready": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&b).Get("/chats").AssertOK().AssertInertia("Chats").AssertProp("chats.0.unread", 2).AssertProp("auth.user.unread_chats", 1)
	client.ActingAs(&b).GetJSON("/unread-chats").AssertOK().AssertJSONPath("unread", 1)
	// Two messages before they look ring once.
	n, err := db.Table("inbox_messages").WhereEq("user_id", b.ID).WhereEq("kind", models.NoteChat).WhereEq("url", page).Count(client.Context())
	if err != nil || n != 1 {
		t.Fatalf("want one notification, got %d (%v)", n, err)
	}
	client.ActingAs(&b).Get(page).AssertOK().AssertProp("auth.user.unread_chats", 0).AssertProp("chat.typed", false)
	client.AssertDatabaseMissing("inbox_messages", db.Values{"user_id": b.ID, "url": page, "read_at": nil})
	client.ActingAs(&a).Get(page).AssertProp("chat.seen_id", lastChat(t, client).ID).AssertProp("chat.messages.1.seen", true)

	// Once they are no longer friends the messages stay but nobody can write.
	if _, err := db.Table("friendships").WhereEq("user_id", a.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&b).Get(page).AssertOK().AssertProp("chat.open", false)
	client.ActingAs(&b).From(page).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithErrors("chat")
}

func TestTypedChatIsKeptSafe(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	admin, plain := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	makeFriends(t, client, &a, &b)
	changeGroups(t, client, func(s *settings.Settings) {
		s.Chats.TypedFriends = true
		s.Chats.Free.PerDay = 4
		s.Community.BlockedWords = []string{"stupid"}
	})
	chat := chatWith(t, client, &a, &b)
	page := fmt.Sprintf("/chats/%d", chat.ID)
	for _, bad := range []string{"call me 01712-345678", "you are stupid", "see www.example.com", "  "} {
		client.ActingAs(&a).From(page).Post(page+"/messages", say(bad)).AssertRedirectBackWithErrors("chat")
	}
	client.ActingAs(&a).From(page).Post(page+"/messages", say("Did you finish chapter 3?")).AssertRedirectBackWithoutErrors()
	first := lastChat(t, client)

	// Words about self-harm stay with the writer, who sees where to get help, and staff are called.
	client.ActingAs(&a).From(page).Post(page+"/messages", say("I want to die")).AssertRedirectBackWithoutErrors()
	worry := lastChat(t, client)
	client.ActingAs(&a).Get(page).AssertProp("chat.messages.1.hidden", true).AssertProp("chat.help_en", settings.DefaultGroups().HelpEn)
	wantCount(t, client.ActingAs(&b).Get(page), "chat.messages", 1)
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "url": "/admin/chat-checks"})
	client.AssertDatabaseMissing("inbox_messages", db.Values{"user_id": plain.ID, "url": "/admin/chat-checks"})

	// A private message nobody reported is not for staff to touch.
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/chat-checks/%d", first.ID), url.Values{"action": {"delete"}}).AssertNotFound()
	client.ActingAs(&plain).Get("/admin/chat-checks").AssertForbidden()

	// A report hides the message from the reporter, stops the chat and reaches staff.
	client.ActingAs(&a).Post(fmt.Sprintf("%s/messages/%d/reports", page, first.ID), url.Values{}).AssertNotFound()
	client.ActingAs(&b).From(page).Post(fmt.Sprintf("%s/messages/%d/reports", page, first.ID), url.Values{"reason": {"rude"}}).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&b).Get(page).AssertProp("chat.stopped", true), "chat.messages", 0)
	client.ActingAs(&a).Get(page).AssertProp("chat.open", false).AssertProp("chat.stopped", false)
	res := client.ActingAs(&admin).Get("/admin/chat-checks").AssertOK().AssertInertia("Admin/ChatChecks").
		AssertProp("checks.data.0.id", worry.ID).AssertProp("checks.data.1.reasons", "rude")
	wantCount(t, res, "checks.data", 2)

	client.ActingAs(&admin).From("/admin/chat-checks").Put(fmt.Sprintf("/admin/chat-checks/%d", first.ID), url.Values{"action": {"warn"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/chat-checks").Put(fmt.Sprintf("/admin/chat-checks/%d", worry.ID), url.Values{"action": {"delete"}}).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&admin).Get("/admin/chat-checks"), "checks.data", 0)
	wantCount(t, client.ActingAs(&a).Get(page), "chat.messages", 0)
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": a.ID, "kind": models.NoteAccount})
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "action": "chat_message.warn"})

	// Allowed again, up to the day's limit.
	client.ActingAs(&b).From(page).Put(page, url.Values{"stopped": {"false"}}).AssertRedirectBackWithoutErrors()
	for range 2 {
		client.ActingAs(&a).From(page).Post(page+"/messages", say("Hello")).AssertRedirectBackWithoutErrors()
	}
	client.ActingAs(&a).From(page).Post(page+"/messages", say("Hello")).AssertRedirectBackWithErrors("chat")

	// Only the writer deletes a message, and it goes for both.
	last := fmt.Sprintf("%s/messages/%d", page, lastChat(t, client).ID)
	client.ActingAs(&b).Delete(last).AssertNotFound()
	client.ActingAs(&a).From(page).Delete(last).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&b).Get(page), "chat.messages", 1)

	// Class 1–5 students never type, even with typing on.
	moveTo(t, client, &a, "primary", "class-4")
	moveTo(t, client, &b, "primary", "class-4")
	client.ActingAs(&b).From(page).Post(page+"/messages", say("Hello")).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&b).From(page).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
}

func TestATeacherAndTheirStudentsWriteToEachOther(t *testing.T) {
	client := tests.New(t)
	teacher, other := client.Create(factories.WithRole(models.TeacherRole, models.Scope{})), client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student, outside := client.Create(factories.Student), client.Create(factories.Student)
	class := classOf(t, client, &teacher, &student)
	refuseChat(t, client, &outside, &teacher, "a student outside the class")
	refuseChat(t, client, &student, &other, "a teacher of another class")
	refuseChat(t, client, &student, &admin, "a student and an admin")
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.TypedTeachers = true })

	client.ActingAs(&student).Get("/chats").AssertProp("contacts.0.user_id", teacher.ID).AssertProp("contacts.0.about", class.Name)
	client.ActingAs(&student).Get("/classes").AssertProp("classes.0.teacher_id", teacher.ID)
	client.ActingAs(&teacher).Get(fmt.Sprintf("/teacher/classes/%d", class.ID)).AssertProp("chat_on", true)
	chat := chatWith(t, client, &student, &teacher)
	at, panel := fmt.Sprintf("/chats/%d", chat.ID), fmt.Sprintf("/teacher/chats/%d", chat.ID)

	// The teacher sees a worrying message, and staff are called too.
	client.ActingAs(&student).From(at).Post(at+"/messages", say("I want to die")).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": teacher.ID, "url": panel})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "url": "/admin/chat-checks"})
	studyToo(t, client, &teacher)
	client.ActingAs(&teacher).Get(at).AssertRedirect("/teacher/chats")
	client.ActingAs(&teacher).Get(panel).AssertOK().AssertInertia("Chats").AssertProp("base", "/teacher/chats").
		AssertProp("chat.messages.0.body", "I want to die").AssertProp("chat.messages.0.worry", false)
	client.ActingAs(&teacher).From(panel).Post(panel+"/messages", say("Write to me on teacher@example.com")).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&teacher).From(panel).Post(panel+"/messages", say("I am here. Let's talk after class.")).AssertRedirectBackWithoutErrors()

	// Staff who check chats can read it, and the audit log says so.
	client.ActingAs(&admin).Get("/admin/chat-checks?q="+url.QueryEscape(student.Name)).AssertProp("chats.data.0.id", chat.ID).AssertProp("chats.data.0.one", teacher.Name)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/class-chats/%d", chat.ID)).AssertOK().AssertInertia("Admin/ClassChat")
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "action": "chat.read", "subject_id": chat.ID})
	client.ActingAs(&other).Get(fmt.Sprintf("/admin/class-chats/%d", chat.ID)).AssertForbidden()

	// A student who leaves the class, or a closed class, ends the chat.
	if err := model.Delete(client.Context(), class); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teacher).Get(panel).AssertProp("chat.open", false)
}

func TestStaffWriteToAdminsAndEachOther(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	support, reviewer := client.Create(factories.WithRole(models.SupportRole, models.Scope{})), client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	teacher, other := client.Create(factories.WithRole(models.TeacherRole, models.Scope{})), client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	student := client.Create(factories.Student)
	withAdmin := chatWith(t, client, &teacher, &admin)
	chatWith(t, client, &support, &reviewer)
	chatWith(t, client, &support, &admin)
	refuseChat(t, client, &teacher, &support, "a teacher and other staff")
	refuseChat(t, client, &teacher, &other, "teachers of different schools")
	refuseChat(t, client, &student, &support, "a student and support")

	school := model.Query[models.School]()
	one, err := school.First(client.Context())
	if db.IsNotFound(err) {
		one = models.School{NameEn: "Test School"}
		err = model.Create(client.Context(), &one)
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []*models.User{&teacher, &other} {
		if err := model.Create(client.Context(), &models.TeacherApplication{UserID: u.ID, SchoolID: one.ID, Status: models.Approved}); err != nil {
			t.Fatal(err)
		}
	}
	chatWith(t, client, &teacher, &other)

	// Staff share links and numbers freely, and read their chats in their own panel only.
	panel, desk := fmt.Sprintf("/teacher/chats/%d", withAdmin.ID), fmt.Sprintf("/admin/chats/%d", withAdmin.ID)
	client.ActingAs(&teacher).From(panel).Post(panel+"/messages", say("My number is 01712345678")).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get(desk).AssertOK().AssertProp("chat.messages.0.body", "My number is 01712345678")
	client.ActingAs(&support).Get(desk).AssertNotFound()
	studyToo(t, client, &admin)
	client.ActingAs(&admin).Post(fmt.Sprintf("/chats/%d/messages", withAdmin.ID), say("x")).AssertForbidden()
	client.ActingAs(&admin).Post(fmt.Sprintf("%s/messages/%d/reports", desk, lastChat(t, client).ID), url.Values{}).AssertNotFound()
	names := fmt.Sprint(client.ActingAs(&support).Get("/admin/chats").Prop[[]map[string]any]("contacts"))
	if !strings.Contains(names, reviewer.Name) || strings.Contains(names, teacher.Name) {
		t.Fatalf("support should be offered the reviewer and not the teacher, got %s", names)
	}
}

func TestAnAdminFindsAndWritesToAnyStudent(t *testing.T) {
	client := tests.New(t)
	admin, checker := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	student := client.Create(factories.Student)
	moveTo(t, client, &student, "ssc", "ssc-science")
	if _, err := db.Table("users").WhereEq("id", student.ID).Update(client.Context(), db.Values{"name": "Miftahul Jannat"}); err != nil {
		t.Fatal(err)
	}
	found := func(u *models.User, text string) bool {
		t.Helper()
		page := client.ActingAs(u).Get("/admin/chats?q=" + url.QueryEscape(text)).AssertOK()
		return strings.Contains(fmt.Sprint(page.Prop[[]map[string]any]("contacts")), "Miftahul Jannat")
	}
	if !found(&admin, "mifta") || found(&admin, "") || found(&admin, "nobody") || found(&support, "mifta") {
		t.Fatal("only an admin who searches should find the student")
	}

	// The student cannot start the chat, and can answer in it.
	refuseChat(t, client, &student, &admin, "a student who was not written to")
	chat := chatWith(t, client, &admin, &student)
	desk, at := fmt.Sprintf("/admin/chats/%d", chat.ID), fmt.Sprintf("/chats/%d", chat.ID)
	client.ActingAs(&admin).From(desk).Post(desk+"/messages", say("Your report was fixed. Thank you!")).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(at).AssertProp("chat.open", true).AssertProp("chat.team", true).AssertProp("chat.typed", false)
	client.ActingAs(&student).From(at).Post(at+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&checker).Get(fmt.Sprintf("/admin/class-chats/%d", chat.ID)).AssertOK()

	// Class 1–5 students get ready-made messages only, from an admin too.
	moveTo(t, client, &student, "primary", "class-3")
	client.ActingAs(&admin).From(desk).Post(desk+"/messages", say("Hello")).AssertRedirectBackWithErrors("chat")

	changeGroups(t, client, func(s *settings.Settings) { s.Chats.Students = false })
	client.ActingAs(&student).Get(at).AssertProp("chat.open", false)
	if found(&admin, "mifta") {
		t.Fatal("the switch is off, so the student should not be found")
	}
}

func TestStaffTurnEachKindOfChatOnAndOff(t *testing.T) {
	client := tests.New(t)
	admin, support, reviewer := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.SupportRole, models.Scope{})), client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	classOf(t, client, &teacher, &a)
	pairs := map[string][2]*models.User{"friends": {&a, &b}, "teachers": {&a, &teacher}, "admins": {&support, &admin}, "staff": {&support, &reviewer}}

	rules := settings.DefaultChats()
	save := func() {
		t.Helper()
		client.ActingAs(&admin).From("/admin/chat-checks").PutJSON("/admin/chat-rules", rules).AssertRedirectBackWithoutErrors()
	}
	for name, off := range map[string]*bool{"friends": &rules.Friends, "teachers": &rules.Teachers, "admins": &rules.Admins, "staff": &rules.Staff} {
		*off = false
		save()
		for other, pair := range pairs {
			if other == name {
				refuseChat(t, client, pair[0], pair[1], name+" switched off")
			} else {
				chatWith(t, client, pair[0], pair[1])
			}
		}
		*off = true
	}
	client.ActingAs(&admin).Get("/admin/chat-settings").AssertOK().AssertInertia("Admin/ChatSettings").AssertProp("rules.free.file_hours", 24)
	client.ActingAs(&support).Get("/admin/chat-settings").AssertForbidden()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.chats_updated"})
	client.ActingAs(&support).PutJSON("/admin/chat-rules", rules).AssertForbidden()
}

func TestTheAppHasTheSameChats(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	makeFriends(t, client, &a, &b)
	app := tokenBrowser(t, client, &a)
	app.GetJSON("/api/v1/chats").AssertOK().AssertJSONCount("chats", 0).AssertJSONPath("contacts.0.user_id", b.ID)
	app.PostJSON("/api/v1/chats", map[string]any{"user_id": admin.ID}).AssertStatus(422)
	app.PostJSON("/api/v1/chats", map[string]any{"user_id": b.ID}).AssertStatus(201)
	chat := chatWith(t, client, &a, &b)
	at := fmt.Sprintf("/api/v1/chats/%d", chat.ID)
	app.PostJSON(at+"/messages", map[string]any{"ready": 0}).AssertStatus(201)

	other := tokenBrowser(t, client, &b)
	other.GetJSON("/api/v1/me").AssertOK().AssertJSONPath("unread_chats", 1)
	other.GetJSON(at).AssertOK().AssertJSONPath("chat.name", a.Name).AssertJSONCount("chat.messages", 1)
	other.GetJSON("/api/v1/me").AssertJSONPath("unread_chats", 0)
	other.PostJSON(fmt.Sprintf("%s/messages/%d/reports", at, lastChat(t, client).ID), map[string]any{"reason": "rude"}).AssertNoContent()
	other.GetJSON(at).AssertJSONPath("chat.stopped", true).AssertJSONCount("chat.messages", 0)
	other.PutJSON(at, map[string]any{"stopped": false}).AssertNoContent()
	app.GetJSON(at).AssertJSONPath("chat.open", true)
	tokenBrowser(t, client, &admin).GetJSON("/api/v1/chats").AssertForbidden()
}

func TestFriendsSeeWhoIsHereAndWriting(t *testing.T) {
	client := tests.New(t)
	a, b, stranger := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	chat := chatWith(t, client, &a, &b)
	page := fmt.Sprintf("/chats/%d", chat.ID)
	listed := func(on bool) {
		t.Helper()
		if _, err := db.Exec(client.Context(), `update students set listed = ? where user_id = ?`, on, b.ID); err != nil {
			t.Fatal(err)
		}
	}
	listed(true)
	client.ActingAs(&b).From(page).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(page).AssertProp("chat.online", true).AssertProp("chat.typing", false).AssertProp("chats.0.online", true)

	client.ActingAs(&stranger).Post(page+"/typing", nil).AssertNotFound()
	client.ActingAs(&b).Post(page+"/typing", nil).AssertNoContent()
	client.ActingAs(&a).Get(page).AssertProp("chat.typing", true)
	client.ActingAs(&b).Get(page).AssertProp("chat.typing", false)
	client.ActingAs(&b).From(page).Post(page+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(page).AssertProp("chat.typing", false)

	// Someone who hid themselves from other students is never shown as online, and nobody is in a stopped chat.
	listed(false)
	client.ActingAs(&a).Get(page).AssertProp("chat.online", false).AssertProp("chats.0.online", false)
	listed(true)
	tokenBrowser(t, client, &b).PostJSON("/api/v1"+page+"/typing", map[string]any{}).AssertNoContent()
	tokenBrowser(t, client, &a).GetJSON("/api/v1"+page).AssertJSONPath("chat.typing", true).AssertJSONPath("chat.online", true)
	client.ActingAs(&b).Put(page, url.Values{"stopped": {"1"}})
	client.ActingAs(&a).Get(page).AssertProp("chat.online", false).AssertProp("chat.typing", false)
}

// showing sets what someone shows and allows in chats, on their own chat page.
func showing(t *testing.T, client *laraveltest.Client, u *models.User, home, what, on string) {
	t.Helper()
	client.ActingAs(u).From(home+"/chats").Put(home+"/chat-privacy", url.Values{what: {on}}).AssertRedirectBackWithoutErrors()
}

func TestEveryChatShowsWhoIsOnlineAndWhenTheyWereLastHere(t *testing.T) {
	client := tests.New(t)
	admin, student := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.Student)
	moveTo(t, client, &student, "ssc", "ssc-science")
	chat := chatWith(t, client, &admin, &student)
	desk, at := fmt.Sprintf("/admin/chats/%d", chat.ID), fmt.Sprintf("/chats/%d", chat.ID)
	client.ActingAs(&admin).Get(desk).AssertProp("chat.shown", true).AssertProp("chat.online", false).AssertProp("chat.last_seen_at", nil)
	client.ActingAs(&student).From(at).Post(at+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get(desk).AssertProp("chat.online", true).AssertProp("chats.0.online", true)
	client.ActingAs(&student).Get(at).AssertProp("chat.online", true).AssertProp("chat.messages.0.seen", true)

	if _, err := db.Exec(client.Context(), `update users set last_seen_at = now() - interval '2 hours' where id = ?`, student.ID); err != nil {
		t.Fatal(err)
	}
	page := client.ActingAs(&admin).Get(desk).AssertProp("chat.online", false).AssertProp("chats.0.shown", true)
	if page.Prop[*string]("chat.last_seen_at") == nil {
		t.Fatal("the admin should see when the student was last here")
	}

	// What an admin hides, students do not see. What a student hides, an admin still sees.
	showing(t, client, &admin, "/admin", "presence", "0")
	showing(t, client, &admin, "/admin", "receipts", "0")
	client.ActingAs(&student).Get(at).AssertProp("chat.shown", false).AssertProp("chat.online", false).AssertProp("chat.last_seen_at", nil).
		AssertProp("chats.0.shown", false).AssertProp("chats.0.last_seen_at", nil).AssertProp("chat.messages.0.seen", false).AssertProp("chat.seen_id", 0)
	client.ActingAs(&admin).From(desk).Post(desk+"/messages", say("Hello")).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(at)
	showing(t, client, &student, "", "presence", "0")
	showing(t, client, &student, "", "receipts", "0")
	client.ActingAs(&admin).Get(desk).AssertProp("chat.shown", true).AssertProp("chat.online", true).AssertProp("chat.messages.1.seen", true)
}

func TestPeopleChooseWhoWritesToThem(t *testing.T) {
	client := tests.New(t)
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	classOf(t, client, &teacher, &a)
	friends, class := chatWith(t, client, &a, &b), chatWith(t, client, &a, &teacher)
	client.ActingAs(&a).Get("/chats").AssertProp("privacy.whom", "friends").AssertProp("privacy.writes", true)
	client.ActingAs(&teacher).Get("/teacher/chats").AssertProp("privacy.whom", "students")

	tokenBrowser(t, client, &b).PutJSON("/api/v1/chat-privacy", map[string]any{"writes": false}).AssertNoContent()
	client.ActingAs(&a).Get(fmt.Sprintf("/chats/%d", friends.ID)).AssertProp("chat.open", false)
	client.ActingAs(&a).Get(fmt.Sprintf("/chats/%d", class.ID)).AssertProp("chat.open", true)
	showing(t, client, &teacher, "/teacher", "writes", "0")
	client.ActingAs(&a).Get(fmt.Sprintf("/chats/%d", class.ID)).AssertProp("chat.open", false)
	tokenBrowser(t, client, &b).GetJSON("/api/v1/chats").AssertJSONPath("privacy.writes", false).AssertJSONPath("privacy.presence", true)
}

func TestAdminsReadEveryChatThatSaysSo(t *testing.T) {
	client := tests.New(t)
	admin, support := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	chat := chatWith(t, client, &a, &b)
	at, read := fmt.Sprintf("/chats/%d", chat.ID), fmt.Sprintf("/admin/class-chats/%d", chat.ID)
	listed := func(want int) {
		t.Helper()
		page := client.ActingAs(&admin).Get("/admin/chat-checks?q=" + url.QueryEscape(a.Name)).AssertOK()
		if got := len(page.Prop[[]map[string]any]("chats.data")); got != want {
			t.Fatalf("want %d chats on the list, got %d", want, got)
		}
	}

	// An older app does not tell its reader, so what it sends stays between the two.
	app := tokenBrowser(t, client, &a)
	app.PostJSON("/api/v1"+at+"/messages", map[string]any{"ready": 0}).AssertCreated()
	listed(0)
	client.ActingAs(&admin).Get(read).AssertNotFound()

	app.PostJSON("/api/v1"+at+"/messages", map[string]any{"ready": 1, "told": true}).AssertCreated()
	client.ActingAs(&b).Get(at).AssertProp("chat.team_reads", true)
	client.ActingAs(&b).From(at).Post(at+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	listed(1)
	page := client.ActingAs(&admin).Get(read).AssertOK()
	if got := len(page.Prop[[]map[string]any]("lines")); got != 2 {
		t.Fatalf("want the two messages sent after the chat said so, got %d", got)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "action": "chat.read", "subject_id": chat.ID})
	client.ActingAs(&support).Get(read).AssertForbidden()

	changeGroups(t, client, func(s *settings.Settings) { s.Chats.ReadAll = false })
	client.ActingAs(&b).Get(at).AssertProp("chat.team_reads", false)
	listed(0)
	client.ActingAs(&admin).Get(read).AssertNotFound()
}

func TestAMessageStaysInTheLanguageItWasSentIn(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	chat := chatWith(t, client, &a, &b)
	at, ready := fmt.Sprintf("/chats/%d", chat.ID), settings.DefaultChats().ReadyFriends[0]
	for i, language := range []string{"bn", "en"} {
		tokenBrowser(t, client, &a).PostJSON("/api/v1"+at+"/messages", map[string]any{"ready": 0, "lang": language}).AssertCreated()
		client.ActingAs(&b).Get(at).AssertProp(fmt.Sprintf("chat.messages.%d.body", i), map[string]string{"bn": ready.Bn, "en": ready.En}[language]).
			AssertProp(fmt.Sprintf("chat.messages.%d.body_bn", i), nil)
	}
	if _, err := db.Table("users").WhereEq("id", b.ID).Update(client.Context(), db.Values{"language": "bn"}); err != nil {
		t.Fatal(err)
	}
	b.Language = new("bn")
	client.ActingAs(&b).From(at).Post(at+"/messages", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	if got := lastChat(t, client); got.Body != ready.Bn || got.BodyBn != nil {
		t.Fatalf("want the message in Bangla only, got %q", got.Body)
	}
}

func TestAnAdminSendsFilesThatAnyoneCanOpen(t *testing.T) {
	client := tests.New(t)
	admin, teacher := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	student := client.Create(factories.Student)
	moveTo(t, client, &student, "ssc", "ssc-science")
	photo := webtest.FakeImage("file", "notice.png", 800, 400)
	// Files are off for students, and here for teachers too. Neither can send, and both open what the admin sends.
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.Team.Files = false })
	for _, c := range []struct {
		user *models.User
		home string
	}{{&student, ""}, {&teacher, "/teacher"}} {
		chat := chatWith(t, client, &admin, c.user)
		desk, at := fmt.Sprintf("/admin/chats/%d", chat.ID), fmt.Sprintf("%s/chats/%d", c.home, chat.ID)
		client.ActingAs(&admin).Get(desk).AssertProp("chat.files.mb", settings.ChatMaxMB)
		client.ActingAs(&admin).From(desk).Upload(desk+"/messages", nil, photo).AssertRedirectBackWithoutErrors()
		client.ActingAs(c.user).Get(at).AssertProp("chat.files", nil).AssertProp("chat.messages.0.file.name", "notice.jpg")
		client.ActingAs(c.user).Get(fmt.Sprintf("%s/messages/%d/file", at, lastChat(t, client).ID)).AssertOK().AssertHeader("Content-Type", "image/jpeg")
		client.ActingAs(c.user).From(at).Upload(at+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
	}

	// Class 1–5 students get an admin's own words and files only when that switch is on, and never send them.
	moveTo(t, client, &student, "primary", "class-3")
	chat := chatWith(t, client, &admin, &student)
	desk, at := fmt.Sprintf("/admin/chats/%d", chat.ID), fmt.Sprintf("/chats/%d", chat.ID)
	client.ActingAs(&admin).From(desk).Upload(desk+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.AdminYoung = true })
	client.ActingAs(&admin).From(desk).Upload(desk+"/messages", nil, photo).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(fmt.Sprintf("%s/messages/%d/file", at, lastChat(t, client).ID)).AssertOK()
	client.ActingAs(&student).Get(at).AssertProp("chat.typed", false).AssertProp("chat.files", nil)

	changeGroups(t, client, func(s *settings.Settings) { s.Chats.Admin.Files = false })
	client.ActingAs(&admin).From(desk).Upload(desk+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
}

func TestAnAdminChoosesWhoSendsFiles(t *testing.T) {
	client := tests.New(t)
	admin, support := client.Create(factories.WithRole(models.AdminRole, models.Scope{})), client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	moveTo(t, client, &a, "ssc", "ssc-science")
	moveTo(t, client, &b, "ssc", "ssc-science")
	chat := chatWith(t, client, &a, &b)
	at, person := fmt.Sprintf("/chats/%d", chat.ID), fmt.Sprintf("/admin/chat-people/%d", a.ID)
	photo := webtest.FakeImage("file", "notes.png", 800, 400)
	decide := func(decision map[string]any) *webtest.Response {
		return client.ActingAs(&admin).From("/admin/chat-settings").PutJSON(person, decision)
	}

	client.ActingAs(&support).PutJSON(person, map[string]any{"files": true}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/chat-settings?q="+url.QueryEscape(a.Name)).AssertProp("found.0.user_id", a.ID).AssertProp("found.0.files", nil)
	decide(map[string]any{"files": true, "file_mb": 500}).AssertUnprocessable()
	decide(map[string]any{"files": true, "file_mb": 2, "files_per_day": 1}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "action": "chat_person.updated", "subject_id": a.ID})
	client.ActingAs(&admin).Get("/admin/chat-settings").AssertProp("people.data.0.user_id", a.ID).AssertProp("people.data.0.file_mb", 2)

	// Typing and files are off for everyone else.
	client.ActingAs(&a).Get(at).AssertProp("chat.typed", true).AssertProp("chat.files.mb", 2).AssertProp("chat.files.hours", 24)
	client.ActingAs(&b).Get(at).AssertProp("chat.typed", false).AssertProp("chat.files", nil)
	client.ActingAs(&a).From(at).Upload(at+"/messages", nil, photo).AssertRedirectBackWithoutErrors()
	client.ActingAs(&b).Get(fmt.Sprintf("%s/messages/%d/file", at, lastChat(t, client).ID)).AssertOK()
	client.ActingAs(&a).From(at).Upload(at+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")

	// Never, though everyone else can.
	changeGroups(t, client, func(s *settings.Settings) {
		s.Chats.TypedFriends, s.Chats.FilesFriends, s.Chats.TypesStudents = true, true, []string{settings.ChatPDF}
	})
	decide(map[string]any{"files": false}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(at).AssertProp("chat.typed", true).AssertProp("chat.files", nil)
	client.ActingAs(&b).Get(at).AssertProp("chat.files.types", []any{"pdf"})
	client.ActingAs(&b).From(at).Upload(at+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&admin).From("/admin/chat-settings").Delete(person).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(at).AssertProp("chat.files.mb", 5)

	// Nobody can choose a Class 1–5 student, and one chosen before does not send after moving there.
	decide(map[string]any{"files": true}).AssertRedirectBackWithoutErrors()
	moveTo(t, client, &a, "primary", "class-3")
	client.ActingAs(&a).Get(at).AssertProp("chat.files", nil)
	decide(map[string]any{"files": true}).AssertUnprocessable()
}

func TestAMessageIsEditedUntilItIsSeen(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	moveTo(t, client, &a, "ssc", "ssc-science")
	moveTo(t, client, &b, "ssc", "ssc-science")
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.TypedFriends = true })
	chat := chatWith(t, client, &a, &b)
	at := fmt.Sprintf("/chats/%d", chat.ID)
	client.ActingAs(&a).From(at).Post(at+"/messages", say("Chapter tow")).AssertRedirectBackWithoutErrors()
	message := fmt.Sprintf("%s/messages/%d", at, lastChat(t, client).ID)
	client.ActingAs(&a).Get(at).AssertProp("chat.messages.0.editable", true).AssertProp("chat.messages.0.edited", false)

	client.ActingAs(&b).From(at).Put(message, say("Not mine")).AssertNotFound()
	client.ActingAs(&a).From(at).Put(message, say("Call 01712345678")).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&a).From(at).Put(message, say("  ")).AssertRedirectBackWithErrors("chat")
	client.ActingAs(&a).From(at).Put(message, say("Chapter two")).AssertRedirectBackWithoutErrors()
	tokenBrowser(t, client, &a).PutJSON("/api/v1"+message, map[string]any{"body": "Chapter 2"}).AssertNoContent()

	// Staff see what it said at first, and the other person that it was changed.
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/class-chats/%d", chat.ID)).AssertProp("lines.0.body", "Chapter 2").AssertProp("lines.0.first", "Chapter tow")
	client.ActingAs(&b).Get(at).AssertProp("chat.messages.0.body", "Chapter 2").AssertProp("chat.messages.0.edited", true).AssertProp("chat.messages.0.editable", false)
	client.ActingAs(&a).Get(at).AssertProp("chat.messages.0.editable", false)
	client.ActingAs(&a).From(at).Put(message, say("Too late")).AssertRedirectBackWithErrors("chat")

	// Someone who hides what they read does not give it away: nothing sent to them can be changed.
	b.ChatReceipts = false
	showing(t, client, &b, "", "receipts", "0")
	client.ActingAs(&a).From(at).Post(at+"/messages", say("Hello")).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(at).AssertProp("chat.messages.1.editable", false)
	client.ActingAs(&a).From(at).Put(fmt.Sprintf("%s/messages/%d", at, lastChat(t, client).ID), say("Hi")).AssertRedirectBackWithErrors("chat")
	showing(t, client, &b, "", "receipts", "1")

	// Worrying words call staff in an edit too, and then stay as they are.
	client.ActingAs(&a).From(at).Put(fmt.Sprintf("%s/messages/%d", at, lastChat(t, client).ID), say("I want to die")).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "url": "/admin/chat-checks"})
	wantCount(t, client.ActingAs(&b).Get(at), "chat.messages", 1)
	client.ActingAs(&a).Get(at).AssertProp("chat.messages.1.hidden", true).AssertProp("chat.messages.1.editable", false)
}

// aged moves the times of a message and its file into the past, as if they were sent long ago.
func aged(t *testing.T, client *laraveltest.Client, message int64, days int) {
	t.Helper()
	for table, column := range map[string]string{"chat_files": "chat_message_id", "chat_messages": "id"} {
		if _, err := db.Exec(client.Context(), `update `+table+` set expires_at = expires_at - make_interval(days => ?) where `+column+` = ?`, days, message); err != nil {
			t.Fatal(err)
		}
	}
}

func sweepChats(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := actions.SweepChats(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func chatBytes(t *testing.T, client *laraveltest.Client, message int64) bool {
	t.Helper()
	file, err := model.Query[models.ChatFile]().WhereEq("chat_message_id", message).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	there, err := storage.Use(actions.CQDisk).Exists(client.Context(), file.Path)
	if err != nil {
		t.Fatal(err)
	}

	return there
}

func TestChatFilesAreDeletedAfterADay(t *testing.T) {
	client := tests.New(t)
	a, b, stranger := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	makeFriends(t, client, &a, &b)
	chat := chatWith(t, client, &a, &b)
	page := fmt.Sprintf("/chats/%d", chat.ID)
	photo := webtest.FakeImage("file", "homework.png", 2400, 1200)

	// Files start switched off, and turning them on does nothing while typing is off.
	client.ActingAs(&a).From(page).Upload(page+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.FilesFriends = true })
	client.ActingAs(&a).From(page).Upload(page+"/messages", nil, photo).AssertRedirectBackWithErrors("chat")
	changeGroups(t, client, func(s *settings.Settings) {
		s.Chats.TypedFriends = true
		s.Chats.Free.FilesPerDay, s.Chats.Premium.FilesPerDay = 2, 4
	})
	client.ActingAs(&a).Get(page).AssertProp("chat.files.hours", 24).AssertProp("chat.files.mb", 5)

	client.ActingAs(&a).From(page).Upload(page+"/messages", url.Values{"body": {"My answer"}}, photo).AssertRedirectBackWithoutErrors()
	first := lastChat(t, client)
	file := fmt.Sprintf("%s/messages/%d/file", page, first.ID)
	client.ActingAs(&b).Get(page).AssertProp("chat.messages.0.body", "My answer").AssertProp("chat.messages.0.file.name", "homework.jpg").
		AssertProp("chat.messages.0.file.width", 1600).AssertProp("chat.messages.0.file.gone", false)
	client.ActingAs(&b).Get(file).AssertOK().AssertHeader("Content-Type", "image/jpeg").AssertHeader("X-Content-Type-Options", "nosniff")
	client.ActingAs(&stranger).Get(file).AssertNotFound()
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/chat-files/%d", first.ID)).AssertOK()
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.ReadAll = false }) // only what is reported from here on
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/chat-files/%d", first.ID)).AssertNotFound()

	// A page or a program with another name is refused, and so are Office files from students.
	for name, body := range map[string]string{"a.pdf": "<html>", "a.html": "<html>", "a.apk": "PK\x03\x04", "a.docx": "PK\x03\x04", "a.jpg": "no"} {
		client.ActingAs(&a).From(page).Upload(page+"/messages", nil, webtest.File{Field: "file", Name: name, Content: []byte(body)}).AssertRedirectBackWithErrors("chat")
	}
	pdf := webtest.File{Field: "file", Name: "অধ্যায় ৩.pdf", Content: []byte("%PDF-1.4 notes")}
	client.ActingAs(&a).From(page).Upload(page+"/messages", nil, pdf).AssertRedirectBackWithoutErrors()
	second := lastChat(t, client)
	if got := client.ActingAs(&b).Get(fmt.Sprintf("%s/messages/%d/file", page, second.ID)).AssertOK().Header.Get("Content-Disposition"); !strings.HasPrefix(got, "attachment") {
		t.Fatalf("a PDF should be downloaded, got %q", got)
	}
	client.ActingAs(&a).From(page).Upload(page+"/messages", nil, pdf).AssertRedirectBackWithErrors("chat")

	// Premium has its own limits.
	if _, err := db.Exec(client.Context(), `update users set premium_until = now() + interval '1 day' where id = ?`, a.ID); err != nil {
		t.Fatal(err)
	}
	premium, err := model.Find[models.User](client.Context(), a.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&premium).Get("/chats")
	client.ActingAs(&premium).From(page).Get(page)
	if _, err := actions.SendChat(client.Context(), &premium, &chat, actions.ChatInput{File: &actions.ChatUpload{Name: "b.pdf", Data: pdf.Content}}); err != nil {
		t.Fatalf("premium should send a third file: %v", err)
	}
	third := lastChat(t, client)

	// A reported file outlives its day only until staff decide, and only for them.
	client.ActingAs(&b).From(page).Post(fmt.Sprintf("%s/messages/%d/reports", page, first.ID), url.Values{}).AssertRedirectBackWithoutErrors()
	aged(t, client, first.ID, 1)
	aged(t, client, second.ID, 1)
	client.ActingAs(&a).Get(file).AssertNotFound()
	client.ActingAs(&a).Get(page).AssertProp("chat.messages.1.file.gone", true).AssertProp("chat.messages.2.file.gone", false)
	sweepChats(t, client)
	if !chatBytes(t, client, first.ID) || chatBytes(t, client, second.ID) || !chatBytes(t, client, third.ID) {
		t.Fatal("only the reported and the new file should still be there")
	}
	client.ActingAs(&admin).Get("/admin/chat-checks").AssertProp("checks.data.0.around.0.openable", true).AssertProp("checks.data.0.around.0.file.gone", false).
		AssertProp("checks.data.0.around.1.openable", false)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/chat-files/%d", first.ID)).AssertOK()
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/chat-files/%d", third.ID)).AssertNotFound()
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "action": "chat_file.read", "subject_id": first.ID})
	client.ActingAs(&admin).From("/admin/chat-checks").Put(fmt.Sprintf("/admin/chat-checks/%d", first.ID), url.Values{"action": {"restore"}}).AssertRedirectBackWithoutErrors()
	sweepChats(t, client)
	if chatBytes(t, client, first.ID) {
		t.Fatal("a checked file should be deleted")
	}

	// Without the switch, or after a week, a report does not keep it.
	for _, c := range []struct {
		keep bool
		days int
		want bool
	}{{true, 1, true}, {false, 0, false}} {
		changeGroups(t, client, func(s *settings.Settings) { s.Chats.KeepReported = c.keep })
		if c.days == 1 {
			client.ActingAs(&b).From(page).Post(fmt.Sprintf("%s/messages/%d/reports", page, third.ID), url.Values{}).AssertRedirectBackWithoutErrors()
		}
		aged(t, client, third.ID, c.days)
		sweepChats(t, client)
		if chatBytes(t, client, third.ID) != c.want {
			t.Fatalf("keep %v: want the file there %v", c.keep, c.want)
		}
	}
}

func TestChatMessagesStayAsLongAsThePlanSays(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	chat := chatWith(t, client, &a, &b)
	page := fmt.Sprintf("/chats/%d", chat.ID)
	ready := url.Values{"ready": {"0"}}
	client.ActingAs(&a).From(page).Post(page+"/messages", ready).AssertRedirectBackWithoutErrors()
	kept := lastChat(t, client)
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.Free.MessageDays = 7 })
	client.ActingAs(&a).From(page).Post(page+"/messages", ready).AssertRedirectBackWithoutErrors()
	short := lastChat(t, client)
	if kept.ExpiresAt != nil || short.ExpiresAt == nil {
		t.Fatal("only a message sent after the change should have an end")
	}
	aged(t, client, short.ID, 8)
	wantCount(t, client.ActingAs(&b).Get(page), "chat.messages", 1)
	sweepChats(t, client)
	client.AssertDatabaseMissing("chat_messages", db.Values{"id": short.ID})
	client.AssertDatabaseHas("chat_messages", db.Values{"id": kept.ID})
}

func TestTheAppSendsAndOpensChatFiles(t *testing.T) {
	client := tests.New(t)
	a, b := client.Create(factories.Student), client.Create(factories.Student)
	makeFriends(t, client, &a, &b)
	changeGroups(t, client, func(s *settings.Settings) { s.Chats.TypedFriends, s.Chats.FilesFriends = true, true })
	chat := chatWith(t, client, &a, &b)
	at := fmt.Sprintf("/api/v1/chats/%d", chat.ID)
	app := tokenBrowser(t, client, &a)
	big := "%PDF-" + strings.Repeat("x", 4<<20)
	app.PostJSON(at+"/messages", map[string]any{"name": "notes.pdf", "data": "data:application/pdf;base64," + base64.StdEncoding.EncodeToString([]byte(big))}).AssertStatus(201)
	link := ""
	tokenBrowser(t, client, &b).GetJSON(at).AssertOK().AssertJSONPathWhere("chat.messages.0.file.url", func(v string) bool { link = v; return v != "" })
	at2, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(at2.RequestURI()).AssertOK().AssertHeader("Content-Type", "application/pdf")
	client.Get(strings.Replace(at2.RequestURI(), fmt.Sprintf("/%d?", b.ID), fmt.Sprintf("/%d?", a.ID), 1)).AssertForbidden()
	aged(t, client, lastChat(t, client).ID, 1)
	client.Get(at2.RequestURI()).AssertNotFound()
}

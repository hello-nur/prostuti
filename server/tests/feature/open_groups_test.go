package feature_test

import (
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

func lastGroup(t *testing.T, client *laraveltest.Client) *models.StudyGroup {
	t.Helper()
	g, err := model.Query[models.StudyGroup]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return &g
}

func isMember(t *testing.T, client *laraveltest.Client, group *models.StudyGroup, user *models.User) bool {
	t.Helper()
	in, err := actions.InGroup(client.Context(), group.ID, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return in
}

// setGroup posts the settings form with some of its fields changed.
func setGroup(client *laraveltest.Client, leader *models.User, group *models.StudyGroup, change url.Values) *webtest.Response {
	form := url.Values{"name": {group.Name}, "weekly_goal": {"100"}}
	for k, v := range change {
		form[k] = v
	}

	return client.ActingAs(leader).From(groupPath(group, "")).Put(groupPath(group, ""), form)
}

func TestPublicGroupsAreFoundAndJoined(t *testing.T) {
	client := tests.New(t)
	leader, member, adult := client.Create(factories.Student), client.Create(factories.Student), client.Create(studentOf("jobs", "job-bcs"))
	child := client.Create(studentOf("primary", "class-5"))
	form := url.Values{"name": {"Physics gang"}, "weekly_goal": {"100"}, "public": {"true"}, "about": {"We solve one chapter a week"}, "rules": {"Be kind\n\n Study talk only "}, "cover": {"sky"}, "emblem": {"atom"}}
	client.ActingAs(&leader).Post("/groups", form).AssertRedirectContains("/groups/")
	group := lastGroup(t, client)
	if group.Rules != "Be kind\nStudy talk only" || len(group.Key) != 8 || group.Key == group.InviteCode {
		t.Fatalf("unexpected group: %+v", group)
	}

	// Two groups can have one name; the key tells them apart.
	client.ActingAs(&leader).Post("/groups", form)
	twin := lastGroup(t, client)
	if twin.Key == group.Key {
		t.Fatal("two groups have the same key")
	}
	wantCount(t, client.ActingAs(&member).Get("/groups?q=physics"), "open.data", 2)
	res := client.ActingAs(&member).Get("/groups?q="+strings.ToLower(group.Key)).AssertProp("open.data.0.id", group.ID).AssertProp("open.data.0.members", 1)
	wantCount(t, res, "open.data", 1)

	// The page of a public group shows its rules, not its posts or members, until the student joins.
	client.ActingAs(&member).Get(groupPath(group, "")).AssertInertia("Groups/Door").AssertProp("group.rules", group.Rules)
	client.ActingAs(&member).Post(groupPath(group, "/membership"), nil).AssertRedirectContains(groupPath(group, ""))
	client.ActingAs(&member).Get(groupPath(group, "")).AssertInertia("Groups/Show").AssertProp("group.agreed", true).AssertProp("group.runs", false)
	wantCount(t, client.ActingAs(&member).Get("/groups"), "open.data", 1)

	// Children and grown-ups do not meet school students in a public group.
	for _, other := range []*models.User{&adult, &child} {
		wantCount(t, client.ActingAs(other).Get("/groups"), "open.data", 0)
		client.ActingAs(other).Get(groupPath(group, "")).AssertNotFound()
		client.ActingAs(other).From("/groups").Post(groupPath(group, "/membership"), nil).AssertRedirectBackWithErrors("group")
		client.ActingAs(other).From("/groups").Post("/group-members", url.Values{"code": {group.Key}}).AssertRedirectBackWithErrors("code")
	}
	client.ActingAs(&child).From("/groups").Post("/groups", form).AssertRedirectBackWithErrors("name")

	// Someone the leader removed cannot walk back in.
	client.ActingAs(&leader).From("/groups").Delete(groupPath(group, "/members/%d", member.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&member).From("/groups").Post(groupPath(group, "/membership"), nil).AssertRedirectBackWithErrors("group")

	// Staff can switch public groups off: nobody finds or joins one, and members stay.
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.Public = false })
	newcomer := client.Create(factories.Student)
	wantCount(t, client.ActingAs(&newcomer).Get("/groups").AssertProp("can_open", false), "open.data", 0)
	client.ActingAs(&newcomer).From("/groups").Post(groupPath(group, "/membership"), nil).AssertRedirectBackWithErrors("group")
}

func TestAPrivateGroupIsNotFoundByItsKey(t *testing.T) {
	client := tests.New(t)
	leader, student := client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader)

	wantCount(t, client.ActingAs(&student).Get("/groups?q="+group.Key), "open.data", 0)
	client.ActingAs(&student).Get(groupPath(group, "")).AssertNotFound()
	client.ActingAs(&student).From("/groups").Post("/group-members", url.Values{"code": {group.Key}}).AssertRedirectBackWithErrors("code")

	// The leader can open it later, and an app that does not know public groups does not close it again.
	setGroup(client, &leader, group, url.Values{"public": {"true"}}).AssertRedirectBackWithoutErrors()
	setGroup(client, &leader, group, nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).From("/groups").Post("/group-members", url.Values{"code": {group.Key}}).AssertRedirectBackWithoutErrors()
	if !isMember(t, client, group, &student) {
		t.Fatal("a public group should let the student in by its key")
	}
}

func TestMembersAgreeToTheLeadersRules(t *testing.T) {
	client := tests.New(t)
	leader, member := client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &member)
	page := groupPath(group, "")
	hello := url.Values{"ready": {"0"}}

	client.ActingAs(&member).From(page).Post(page+"/posts", hello).AssertRedirectBackWithoutErrors()
	setGroup(client, &leader, group, url.Values{"rules": {"Call me on 01712345678"}}).AssertRedirectBackWithErrors("rules")
	setGroup(client, &leader, group, url.Values{"rules": {"Study talk only"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&member).Get(page).AssertProp("group.agreed", false)
	client.ActingAs(&member).From(page).Post(page+"/posts", hello).AssertRedirectBackWithErrors("group")
	client.ActingAs(&leader).From(page).Post(page+"/posts", hello).AssertRedirectBackWithoutErrors()
	client.ActingAs(&member).From(page).Put(page+"/agreement", nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&member).From(page).Post(page+"/posts", hello).AssertRedirectBackWithoutErrors()

	// The same rules do not ask again; new ones do.
	setGroup(client, &leader, group, url.Values{"rules": {"Study talk only"}})
	client.ActingAs(&member).Get(page).AssertProp("group.agreed", true)
	setGroup(client, &leader, group, url.Values{"rules": {"Study talk only\nBe kind"}})
	client.ActingAs(&member).Get(page).AssertProp("group.agreed", false)
}

func TestPostsWaitForTheLeaderOrAModerator(t *testing.T) {
	client := tests.New(t)
	leader, moderator, writer, reader := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &moderator, &writer, &reader)
	page := groupPath(group, "")
	allowTyping(t, client)
	setGroup(client, &leader, group, url.Values{"approve_posts": {"true"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&writer).From(page).Post(groupPath(group, "/moderators/%d", moderator.ID), nil).AssertNotFound()
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/moderators/%d", moderator.ID), nil).AssertRedirectBackWithoutErrors()

	client.ActingAs(&writer).From(page).Post(page+"/posts", url.Values{"body": {"Is friction a force?"}}).AssertRedirectBackWithoutErrors()
	post := latestPost(t, client)
	client.ActingAs(&writer).Get(page).AssertProp("group.feed.posts.0.waiting", true)
	res := client.ActingAs(&reader).Get(page)
	wantCount(t, res, "group.feed.posts", 0)
	wantCount(t, res, "group.queue", 0)
	client.ActingAs(&reader).From(page).Post(groupPath(group, "/posts/%d/approval", post.ID), nil).AssertNotFound()
	client.ActingAs(&reader).From(page).Post(page+"/posts", url.Values{"ready": {"0"}, "parent_id": {fmt.Sprint(post.ID)}}).AssertRedirectBackWithErrors("group")

	client.ActingAs(&moderator).Get(page).AssertProp("group.queue.0.id", post.ID)
	client.ActingAs(&moderator).From(page).Post(groupPath(group, "/posts/%d/approval", post.ID), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&reader).Get(page).AssertProp("group.feed.posts.0.id", post.ID)

	// Changing an approved post sends it back, and a post turned down is gone.
	client.ActingAs(&writer).From(page).Put(groupPath(group, "/posts/%d", post.ID), url.Values{"body": {"Something else"}}).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&reader).Get(page), "group.feed.posts", 0)
	client.ActingAs(&leader).From(page).Delete(groupPath(group, "/posts/%d/approval", post.ID)).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&writer).Get(page), "group.feed.posts", 0)

	// Those who run the group, and ready-made messages, do not wait. Words about self-harm go to staff, not to the leader.
	client.ActingAs(&moderator).From(page).Post(page+"/posts", url.Values{"body": {"Practice at 8"}})
	client.ActingAs(&writer).From(page).Post(page+"/posts", url.Values{"ready": {"0"}})
	wantCount(t, client.ActingAs(&reader).Get(page), "group.feed.posts", 2)
	client.ActingAs(&writer).From(page).Post(page+"/posts", url.Values{"body": {"I want to die"}})
	wantCount(t, client.ActingAs(&leader).Get(page), "group.queue", 0)

	// A moderator quiets members, not the leader or another moderator, and does not change the group.
	client.ActingAs(&moderator).From(page).Put(groupPath(group, "/members/%d", writer.ID), url.Values{"silent": {"true"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&moderator).From(page).Delete(groupPath(group, "/members/%d", leader.ID)).AssertRedirectBackWithErrors("group")
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/moderators/%d", reader.ID), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&moderator).From(page).Delete(groupPath(group, "/members/%d", reader.ID)).AssertRedirectBackWithErrors("group")
	setGroup(client, &moderator, group, url.Values{"name": {"Mine now"}}).AssertNotFound()
}

func TestStaffBanAGroup(t *testing.T) {
	client := tests.New(t)
	leader, member := client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	group := groupOf(t, client, &leader, &member)
	page, ban := groupPath(group, ""), fmt.Sprintf("/admin/study-groups/%d/ban", group.ID)

	client.ActingAs(&leader).Post(ban, url.Values{"reason": {"No"}}).AssertForbidden()
	client.ActingAs(&admin).From("/admin/study-groups").Post(ban, url.Values{}).AssertRedirectBackWithErrors("reason")
	client.ActingAs(&admin).From("/admin/study-groups").Post(ban, url.Values{"reason": {"Bullying"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/study-groups?q="+group.Key).AssertProp("groups.data.0.ban_reason", "Bullying")
	client.ActingAs(&member).Get(page).AssertInertia("Groups/Door").AssertProp("banned.reason", "Bullying")
	client.ActingAs(&member).From("/groups").Post(page+"/posts", url.Values{"ready": {"0"}}).AssertRedirectBackWithErrors("group")
	setGroup(client, &leader, group, nil).AssertRedirectBackWithErrors("group")

	client.ActingAs(&admin).From("/admin/study-groups").Delete(ban).AssertRedirectBackWithoutErrors()
	client.ActingAs(&member).Get(page).AssertInertia("Groups/Show")
}

func TestGroupPostsWithPhotosAndFiles(t *testing.T) {
	client := tests.New(t)
	leader, member, stranger := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	group := groupOf(t, client, &leader, &member)
	page := groupPath(group, "")
	photo := webtest.FakeImage("files", "notes.png", 2400, 1200)
	pdf := webtest.File{Field: "files", Name: "chapter.pdf", Content: []byte("%PDF-1.4 notes")}
	send := func(files ...webtest.File) *webtest.Response {
		return client.ActingAs(&member).From(page).Upload(page+"/posts", url.Values{"body": {"My notes"}}, files...)
	}
	allow := func(files string) {
		client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/study-groups/%d/files", group.ID), url.Values{"files": {files}}).AssertRedirectBackWithoutErrors()
	}

	// Files start off. Staff turn them on for everyone or for one group, and nothing helps while typing is off.
	allow("on")
	send(photo).AssertRedirectBackWithErrors("group")
	allowTyping(t, client)
	allow("auto")
	send(photo).AssertRedirectBackWithErrors("group")
	allow("on")
	client.ActingAs(&member).Get(page).AssertProp("group.feed.attach.most", 4).AssertProp("group.feed.attach.days", 30)
	send(photo, pdf).AssertRedirectBackWithoutErrors()
	allow("off")
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.Files = true })
	send(photo).AssertRedirectBackWithErrors("group")
	allow("auto")

	res := client.ActingAs(&leader).Get(page).AssertProp("group.feed.posts.0.files.0.name", "notes.jpg").AssertProp("group.feed.posts.0.files.0.width", 1600)
	wantCount(t, res, "group.files", 2)
	file := fmt.Sprintf("/group-files/%d", int64(res.Prop[float64]("group.feed.posts.0.files.0.id")))
	client.ActingAs(&leader).Get(file).AssertOK().AssertHeader("Content-Type", "image/jpeg")
	client.ActingAs(&stranger).Get(file).AssertNotFound()
	client.ActingAs(&admin).Get("/admin" + file).AssertNotFound()

	// Only real pictures and PDFs, only so many on a post, and only so many a day.
	send(webtest.File{Field: "files", Name: "a.pdf", Content: []byte("<html>")}).AssertRedirectBackWithErrors("group")
	send(pdf, pdf, pdf, pdf, pdf).AssertRedirectBackWithErrors("group")
	send(pdf, pdf, pdf).AssertRedirectBackWithoutErrors()
	send(pdf).AssertRedirectBackWithErrors("group")

	// A reported post takes its files out of the group; staff can open them.
	first := latestPost(t, client).ID - 1
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.HideAfter = 1 })
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/posts/%d/reports", first), url.Values{}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).Get(file).AssertNotFound()
	client.ActingAs(&admin).Get("/admin" + file).AssertOK()

	// In a public group a member's file waits for the leader even when posts do not.
	setGroup(client, &leader, group, url.Values{"public": {"true"}}).AssertRedirectBackWithoutErrors()
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.FilesFree = 9 })
	send(pdf).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).Get(page).AssertProp("group.queue.0.files.0.name", "chapter.pdf")

	// The bytes are deleted when their time is over, or with the post.
	if err := model.Delete(client.Context(), new(latestPost(t, client))); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `update study_group_files set expires_at = expires_at - interval '60 days'`); err != nil {
		t.Fatal(err)
	}
	client.Travel(20 * 60 * 1e9)
	if err := actions.SweepGroupFiles(client.Context()); err != nil {
		t.Fatal(err)
	}
	for at, err := range storage.Use(actions.CQDisk).Files(client.Context(), "groups") {
		t.Fatalf("a file is left: %s %v", at, err)
	}
	client.ActingAs(&leader).Get(page).AssertProp("group.feed.posts.0.files.0.gone", true)
}

func TestAGroupPostStaysInTheLanguageItWasSentIn(t *testing.T) {
	client := tests.New(t)
	leader, member := client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &member)
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.Typed = true })
	page, ready := groupPath(group, ""), settings.DefaultGroups().Ready[0]
	app := tokenBrowser(t, client, &member)
	newest := func(field string, want any) {
		t.Helper()
		for _, reader := range []string{"bn", "en"} {
			leader.Language = &reader
			client.ActingAs(&leader).Get(page).AssertProp("group.feed.posts.0."+field, want)
		}
	}

	for language, want := range map[string]string{"bn": ready.Bn, "en": ready.En} {
		app.PostJSON("/api/v1"+page+"/posts", map[string]any{"ready": 0, "lang": language}).AssertCreated()
		newest("body", want)
		newest("body_bn", nil)
	}
	member.Language = new("bn")
	client.ActingAs(&member).From(page).Post(page+"/posts", url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	newest("body", ready.Bn)

	// What a student types is never changed, whatever language they or the reader use.
	member.Language = new("en")
	client.ActingAs(&member).From(page).Post(page+"/posts", url.Values{"body": {"এই অঙ্কটা কে পারো?"}}).AssertRedirectBackWithoutErrors()
	newest("body", "এই অঙ্কটা কে পারো?")
	post, err := model.Query[models.StudyGroupPost]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&member).From(page).Post(page+"/posts", url.Values{"body": {"আমি পারি, try it"}, "parent_id": {id(post.ID)}}).AssertRedirectBackWithoutErrors()
	newest("comments.0.body", "আমি পারি, try it")
}

package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func groupPath(g *models.StudyGroup, rest string, args ...any) string {
	return fmt.Sprintf("/groups/%d", g.ID) + fmt.Sprintf(rest, args...)
}

// groupOf starts a group with its leader and members already in.
func groupOf(t *testing.T, client *laraveltest.Client, leader *models.User, members ...*models.User) *models.StudyGroup {
	t.Helper()
	group, err := actions.CreateGroup(client.Context(), leader.ID, "Physics gang", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range members {
		if err := model.Create(client.Context(), &models.StudyGroupMember{StudyGroupID: group.ID, UserID: m.ID}); err != nil {
			t.Fatal(err)
		}
	}

	return group
}

func changeGroups(t *testing.T, client *laraveltest.Client, change func(*settings.Settings)) {
	t.Helper()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	change(&cfg)
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

// wantCount asserts how many items a list prop holds.
func wantCount(t *testing.T, res *webtest.Response, path string, want int) {
	t.Helper()
	if got := len(res.Prop[[]any](path)); got != want {
		t.Fatalf("want %d in %s, got %d", want, path, got)
	}
}

func allowTyping(t *testing.T, client *laraveltest.Client) {
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.Typed = true })
}

func latestPost(t *testing.T, client *laraveltest.Client) models.StudyGroupPost {
	t.Helper()
	p, err := model.Query[models.StudyGroupPost]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func TestALeaderDecidesWhoComesIntoAGroup(t *testing.T) {
	client := tests.New(t)
	leader, friend, asker, reported := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader)
	page := groupPath(group, "")
	join := func(u *models.User) url.Values { return url.Values{"code": {group.InviteCode}} }

	// The code only asks. The student is outside until the leader lets them in.
	client.ActingAs(&asker).From("/friends").Post("/group-members", join(&asker)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&asker).Get(page).AssertNotFound()
	client.ActingAs(&asker).Get("/friends").AssertProp("group_invites.0.invited", false).AssertProp("group_invites.0.name", group.Name)
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": leader.ID, "url": page})
	client.ActingAs(&asker).Put(groupPath(group, "/requests/%d", asker.ID), nil).AssertNotFound()
	client.ActingAs(&leader).Get(page).AssertOK().AssertInertia("Groups/Show").AssertProp("group.asking.0.id", asker.ID)
	client.ActingAs(&leader).From(page).Put(groupPath(group, "/requests/%d", asker.ID), nil).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&asker).Get(page).AssertOK().AssertProp("group.is_owner", false), "group.asking", 0)

	// Only friends can be invited, and they say yes themselves.
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/invites"), url.Values{"user_id": {id(friend.ID)}}).AssertRedirectBackWithErrors("group")
	makeFriends(t, client, &leader, &friend)
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/invites"), url.Values{"user_id": {id(friend.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Get(page).AssertNotFound()
	client.ActingAs(&friend).Put(fmt.Sprintf("/group-invites/%d", group.ID), nil).AssertRedirect(page)

	// Someone a member reported gets the answer of a wrong code.
	if err := actions.ReportUser(client.Context(), friend.ID, &reported, "", ""); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&reported).From("/friends").Post("/group-members", join(&reported)).AssertRedirectBackWithErrors("code")
	client.AssertDatabaseMissing("study_group_requests", db.Values{"user_id": reported.ID})

	// A removed student cannot come back with the code, only by a new invitation.
	client.ActingAs(&friend).Delete(groupPath(group, "/members/%d", asker.ID)).AssertNotFound()
	client.ActingAs(&leader).From(page).Delete(groupPath(group, "/members/%d", asker.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&asker).Get(page).AssertNotFound()
	client.ActingAs(&asker).From("/friends").Post("/group-members", join(&asker)).AssertRedirectBackWithErrors("code")

	// A new code ends the old one, and another member can take over.
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/code"), nil).AssertRedirectBackWithoutErrors()
	late := client.Create(factories.Student)
	client.ActingAs(&late).From("/friends").Post("/group-members", join(&late)).AssertRedirectBackWithErrors("code")
	client.ActingAs(&leader).From(page).Put(groupPath(group, "/leader"), url.Values{"user_id": {id(late.ID)}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&leader).From(page).Put(groupPath(group, "/leader"), url.Values{"user_id": {id(friend.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).Post(groupPath(group, "/closure"), nil).AssertNotFound()
	client.ActingAs(&friend).Post(groupPath(group, "/closure"), nil).AssertRedirect("/groups")
	client.AssertDatabaseMissing("study_groups", db.Values{"id": group.ID})
}

func TestClassOneToFiveStudentsAreOnlyInGroupsOfTheirFriends(t *testing.T) {
	client := tests.New(t)
	allowTyping(t, client)
	child, pal, stranger := client.Create(studentOf("primary", "class-5")), client.Create(studentOf("primary", "class-5")), client.Create(studentOf("primary", "class-4"))
	teen := client.Create(factories.Student)
	young, old := groupOf(t, client, &child), groupOf(t, client, &teen)
	makeFriends(t, client, &child, &pal)
	makeFriends(t, client, &child, &teen)
	join := func(u *models.User, g *models.StudyGroup) url.Values { return url.Values{"code": {g.InviteCode}} }

	client.ActingAs(&stranger).From("/friends").Post("/group-members", join(&stranger, young)).AssertRedirectBackWithErrors("code")
	client.ActingAs(&teen).From("/friends").Post("/group-members", join(&teen, young)).AssertRedirectBackWithErrors("code")
	client.ActingAs(&child).From("/friends").Post("/group-members", join(&child, old)).AssertRedirectBackWithErrors("code")
	client.ActingAs(&child).From(groupPath(young, "")).Post(groupPath(young, "/invites"), url.Values{"user_id": {id(teen.ID)}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&pal).From("/friends").Post("/group-members", join(&pal, young)).AssertRedirectBackWithoutErrors()

	// Children tap ready-made messages and never type, whatever the switch says.
	posts := groupPath(young, "/posts")
	client.ActingAs(&child).From(groupPath(young, "")).Post(posts, url.Values{"body": {"Hello everyone"}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&child).From(groupPath(young, "")).Post(posts, url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&child).Get(groupPath(young, "")).AssertProp("group.feed.typed", false).AssertProp("group.feed.posts.0.body", settings.DefaultGroups().Ready[0].Bn)

	// A group from before this rule that mixes ages loses typing for everyone, and staff see it first.
	typed := groupPath(old, "/posts")
	client.ActingAs(&teen).From(groupPath(old, "")).Post(typed, url.Values{"body": {"Who can explain chapter 2?"}}).AssertRedirectBackWithoutErrors()
	if err := model.Create(client.Context(), &models.StudyGroupMember{StudyGroupID: old.ID, UserID: child.ID}); err != nil {
		t.Fatal(err)
	}
	wantCount(t, client.ActingAs(&child).Get(groupPath(old, "")).AssertOK(), "group.feed.posts", 0)
	client.ActingAs(&teen).From(groupPath(old, "")).Post(typed, url.Values{"body": {"Anyone there?"}}).AssertRedirectBackWithErrors("group")
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).Get("/admin/study-groups").AssertOK().AssertProp("groups.data.0.id", old.ID).AssertProp("groups.data.0.mixed", true).AssertProp("groups.data.1.mixed", false)
	client.ActingAs(&admin).From("/admin/study-groups").Delete(fmt.Sprintf("/admin/study-groups/%d/members/%d", old.ID, child.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&teen).Get(groupPath(old, "")).AssertProp("group.feed.typed", true)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "study_group.member_removed", "subject_id": old.ID})
}

func TestAGroupPracticeGivesEveryoneTheSameQuestionsAndHidesTheLastPlace(t *testing.T) {
	client := tests.New(t)
	a, b, c := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &a, &b, &c)
	page := groupPath(group, "")
	chemistry, chapter := subject(t, client, "ssc_che"), chapterOf(t, client, "ssc_che", 3)

	client.ActingAs(&b).Post(groupPath(group, "/practices"), url.Values{"subject_id": {id(chemistry.ID)}}).AssertNotFound()
	client.ActingAs(&a).From(page).Post(groupPath(group, "/practices"), url.Values{"subject_id": {"999999"}}).AssertRedirectBackWithErrors("subject_id")
	client.ActingAs(&a).From(page).Post(groupPath(group, "/practices"), url.Values{"subject_id": {id(chemistry.ID)}, "chapter_id": {id(chapter.ID)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": b.ID, "title_en": "New group practice"})
	practice := client.ActingAs(&b).Get(page).AssertProp("group.practices.0.questions", 4).AssertProp("group.practices.0.finished", false).Prop[int64]("group.practices.0.id")
	sit := groupPath(group, "/practices/%d/attempt", practice)

	var first []int64
	for i, u := range []*models.User{&a, &b, &c} {
		client.ActingAs(u).Post(sit, nil).AssertRedirectContains("/tests/")
		attempt := latestAttempt(t, client, u.ID)
		client.ActingAs(u).Post(sit, nil).AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))
		order := questionOrder(t, client, attempt.ID)
		if first == nil {
			first = order
		} else if fmt.Sprint(first) != fmt.Sprint(order) {
			t.Fatal("want everyone to get the same questions")
		}
		wantCount(t, client.ActingAs(u).Get(page), "group.practices.0.top", 0)
		answerAll(t, client, u, attempt, i != 2)
	}
	// The first two see each other but not who came last, who sees their own place.
	wantCount(t, client.ActingAs(&a).Get(page).AssertProp("group.practices.0.done", 3), "group.practices.0.top", 2)
	wantCount(t, client.ActingAs(&c).Get(page).AssertProp("group.practices.0.top.2.me", true), "group.practices.0.top", 3)

	// One of three members got everything wrong, so the chapter shows as hard, without a name.
	client.ActingAs(&a).Get(page).AssertProp("group.weak.0.chapter_id", chapter.ID).AssertProp("group.weak.0.wrong", 33)
	outsider := client.Create(factories.Student)
	client.ActingAs(&outsider).Post(sit, nil).AssertNotFound()
	tokenBrowser(t, client, &b).PostJSON("/api/v1"+sit, nil).AssertOK().AssertJSONCount("questions", 4)

	// Without a chapter, the questions come from the whole subject.
	client.ActingAs(&a).From(page).Post(groupPath(group, "/practices"), url.Values{"subject_id": {id(chemistry.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&a).Get(page).AssertProp("group.practices.0.questions", 10)
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.PracticesPerDay = 2 })
	client.ActingAs(&a).From(page).Post(groupPath(group, "/practices"), url.Values{"subject_id": {id(chemistry.ID)}}).AssertRedirectBackWithErrors("group")
}

func TestMembersPostCommentAndPickTheBestAnswer(t *testing.T) {
	client := tests.New(t)
	leader, friend, outsider := client.Create(named("Rafi Hasan")), client.Create(named("Mitu Akter")), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &friend)
	page, posts := groupPath(group, ""), groupPath(group, "/posts")
	chapter := chapterOf(t, client, "ssc_phy", 2)

	// Typing is off until staff turn it on. Sharing a chapter without words is not typing.
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"body": {"How do vectors add?"}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"chapter_id": {id(chapter.ID)}}).AssertRedirectBackWithoutErrors()
	allowTyping(t, client)
	client.ActingAs(&outsider).Post(posts, url.Values{"body": {"Hello"}}).AssertNotFound()
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"body": {"How do vectors add?"}, "chapter_id": {id(chapter.ID)}}).AssertRedirectBackWithoutErrors()
	question := latestPost(t, client)
	path := groupPath(group, "/posts/%d", question.ID)

	client.ActingAs(&leader).From(page).Post(posts, url.Values{"body": {"Put them head to tail"}, "parent_id": {id(question.ID)}}).AssertRedirectBackWithoutErrors()
	comment := latestPost(t, client)
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": friend.ID, "title_en": "New comment on your post"})
	client.ActingAs(&leader).From(page).Post(posts, url.Values{"body": {"Deeper"}, "parent_id": {id(comment.ID)}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&leader).From(page).Put(path+"/reaction", url.Values{"kind": {"helpful"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).From(page).Put(path+"/reaction", url.Values{"kind": {"angry"}}).AssertRedirectBackWithErrors("kind")
	client.ActingAs(&leader).Put(path+"/answer", url.Values{"comment_id": {id(comment.ID)}}).AssertForbidden()
	client.ActingAs(&friend).From(page).Put(path+"/answer", url.Values{"comment_id": {id(comment.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Put(path+"/pin", url.Values{"pinned": {"1"}}).AssertForbidden()
	client.ActingAs(&leader).From(page).Put(path+"/pin", url.Values{"pinned": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Get(page).AssertProp("group.feed.posts.0.id", question.ID).AssertProp("group.feed.posts.0.helpful", 1).
		AssertProp("group.feed.posts.0.best_id", comment.ID).AssertProp("group.feed.posts.0.comments.0.name", "Rafi Hasan").AssertProp("group.feed.posts.0.pinned", true)

	// A post shows a question's answer, so the questions of a live exam wait until it is over.
	q, err := actions.PublishedMCQs().OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	exam, err := db.SelectOne[int64](client.Context(), `insert into exams (title, kind, track_id, duration_minutes, starts_at, ends_at, created_at, updated_at)
		select 'Live', 'live', min(id), 30, now(), now() + interval '1 hour', now(), now() from tracks returning id`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), `insert into exam_questions (exam_id, question_id, position) values (?, ?, 0)`, exam, q.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&leader).From(page).Post(posts, url.Values{"question_id": {id(q.ID)}}).AssertRedirectBackWithErrors("question_id")
	client.Travel(2 * time.Hour)
	client.ActingAs(&leader).From(page).Post(posts, url.Values{"question_id": {id(q.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Get(page).AssertProp("group.feed.posts.1.question.stem", q.Stem)

	// The question goes to the Ask a teacher board once.
	client.ActingAs(&friend).From(page).Post(path+"/question", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("board_questions", db.Values{"user_id": friend.ID, "body": "How do vectors add?", "chapter_id": chapter.ID})
	client.ActingAs(&friend).From(page).Post(path+"/question", nil).AssertRedirectBackWithErrors("group")

	// Only the writer edits; the writer and the leader delete.
	client.ActingAs(&leader).Put(path, url.Values{"body": {"Changed"}}).AssertForbidden()
	client.ActingAs(&friend).From(page).Put(path, url.Values{"body": {"Call 01712-345678"}}).AssertRedirectBackWithErrors("group")
	client.ActingAs(&friend).From(page).Put(path, url.Values{"body": {"How do two vectors add?"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Delete(groupPath(group, "/posts/%d", comment.ID)).AssertForbidden()
	client.ActingAs(&leader).From(page).Delete(path).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("study_group_posts", db.Values{"id": comment.ID})

	// A member the leader stopped writes nothing for a week.
	client.ActingAs(&leader).From(page).Put(groupPath(group, "/members/%d", friend.ID), url.Values{"silent": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"ready": {"0"}}).AssertRedirectBackWithErrors("group")
	client.Travel(8 * 24 * time.Hour)
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"ready": {"0"}}).AssertRedirectBackWithoutErrors()

	changeGroups(t, client, func(s *settings.Settings) { s.Groups.PostsPerDay = 1 })
	client.ActingAs(&friend).From(page).Post(posts, url.Values{"ready": {"0"}}).AssertRedirectBackWithErrors("group")
}

func TestUnsafePostsAreRefusedOrHiddenUntilStaffLook(t *testing.T) {
	client := tests.New(t)
	allowTyping(t, client)
	leader, writer, other := client.Create(factories.Student), client.Create(withPhone("01711000009")), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &writer, &other)
	page, posts := groupPath(group, ""), groupPath(group, "/posts")
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))

	for _, bad := range []string{"you are a b i t c h", "Call me 01712345678", "আমার নম্বর ০১৭১২ ৩৪৫৬৭৮", "write to rafi@mail.com", "see fb.com/rafi", "https://x.y", "0 1 7 1 2 3 4 5 6 7 8", " "} {
		client.ActingAs(&writer).From(page).Post(posts, url.Values{"body": {bad}}).AssertRedirectBackWithErrors("group")
	}
	for _, fine := range []string{"The answer is 3.14159265, see page 120.", "x = 1200000, y = 45.6"} {
		if actions.HasContact(fine) {
			t.Fatalf("want %q allowed", fine)
		}
	}

	// Two reports hide a post from the members, and its writer cannot remove the evidence.
	client.ActingAs(&writer).From(page).Post(posts, url.Values{"body": {"Nobody likes you"}}).AssertRedirectBackWithoutErrors()
	post := latestPost(t, client)
	path := groupPath(group, "/posts/%d", post.ID)
	client.ActingAs(&writer).Post(path+"/reports", nil).AssertForbidden()
	client.ActingAs(&leader).From(page).Post(path+"/reports", url.Values{"reason": {"unkind"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).From(page).Post(path+"/reports", nil).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&other).Get(page), "group.feed.posts", 1)
	client.ActingAs(&other).From(page).Post(path+"/reports", nil).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&leader).Get(page), "group.feed.posts", 0)
	client.ActingAs(&writer).Get(page).AssertProp("group.feed.posts.0.hidden", true)
	client.ActingAs(&writer).From(page).Delete(path).AssertRedirectBackWithErrors("group")
	client.ActingAs(&leader).Delete(path).AssertNotFound()

	client.ActingAs(&support).Put(fmt.Sprintf("/admin/group-posts/%d", post.ID), url.Values{"action": {"restore"}}).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/study-groups").AssertProp("posts.data.0.reasons", "unkind").AssertProp("posts.data.0.reports", 2).AssertProp("posts.data.0.phone", nil)
	client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/group-posts/%d", post.ID), url.Values{"action": {"restore"}}).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&leader).Get(page), "group.feed.posts", 1)
	wantCount(t, client.ActingAs(&admin).Get("/admin/study-groups"), "posts.data", 0)

	// Words about self-harm hide the post at once, give the writer help, and call staff even at night.
	client.TravelTo(time.Now().UTC().Truncate(24 * time.Hour).Add(42 * time.Hour)) // midnight in Bangladesh, always ahead of now
	client.ActingAs(&writer).From(page).Post(posts, url.Values{"body": {"I want to die"}}).AssertRedirectBackWithoutErrors()
	wantCount(t, client.ActingAs(&leader).Get(page), "group.feed.posts", 1)
	if help := client.ActingAs(&writer).Get(page).AssertProp("group.feed.posts.0.worry", true).Prop[string]("group.feed.help_en"); !strings.Contains(help, "1098") {
		t.Fatalf("want the helpline, got %q", help)
	}
	urgent, err := db.SelectOne[bool](client.Context(), `select deliver_at <= created_at from inbox_messages where user_id = ? and title_en = 'A student may need help now'`, admin.ID)
	if err != nil || !urgent {
		t.Fatalf("want staff told at once (%v)", err)
	}
	worry := latestPost(t, client)
	client.ActingAs(&admin).Get("/admin/study-groups").AssertProp("posts.data.0.worry", true).AssertProp("posts.data.0.phone", "01711000009")
	client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/group-posts/%d", worry.ID), url.Values{"action": {"delete"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "study_group_post.delete", "subject_id": worry.ID})

	// Three reports about the group stop new members until staff close them.
	for _, u := range []*models.User{&leader, &writer, &other} {
		if err := actions.ReportGroup(client.Context(), u.ID, group, ""); err != nil {
			t.Fatal(err)
		}
	}
	late := client.Create(factories.Student)
	client.ActingAs(&late).From("/friends").Post("/group-members", url.Values{"code": {group.InviteCode}}).AssertRedirectBackWithErrors("code")
	client.ActingAs(&admin).From("/admin/study-groups").Put(fmt.Sprintf("/admin/study-groups/%d", group.ID), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&late).From("/friends").Post("/group-members", url.Values{"code": {group.InviteCode}}).AssertRedirectBackWithoutErrors()
}

func TestAGroupPlansItsWeekAndEarnsABadge(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 31, 6, 0, 0, 0, time.UTC)) // a Thursday
	ctx := client.Context()
	leader, friend := client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &leader, &friend)
	page := groupPath(group, "")
	chapter := chapterOf(t, client, "ssc_phy", 2)

	client.ActingAs(&friend).Post(groupPath(group, "/tasks"), url.Values{"chapter_id": {id(chapter.ID)}}).AssertNotFound()
	client.ActingAs(&leader).From(page).Post(groupPath(group, "/tasks"), url.Values{"chapter_id": {id(chapter.ID)}}).AssertRedirectBackWithoutErrors()
	task := client.ActingAs(&friend).Get(page).AssertProp("group.tasks.0.mine", false).Prop[int64]("group.tasks.0.id")
	client.ActingAs(&friend).From(page).Put(groupPath(group, "/tasks/%d", task), url.Values{"done": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Get(page).AssertProp("group.tasks.0.mine", true).AssertProp("group.tasks.0.done", 1)

	client.ActingAs(&leader).From(page).Put(page, url.Values{"name": {"Exam crew"}, "weekly_goal": {"100"}, "exam_name": {"SSC 2027"}, "exam_on": {"2027-01-10"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).Get(page).AssertProp("group.name", "Exam crew").AssertProp("group.exam_days", 10)
	client.ActingAs(&leader).From(page).Put(page, url.Values{"name": {"Call 01712345678"}, "weekly_goal": {"100"}}).AssertRedirectBackWithErrors("name")

	earn(t, ctx, leader.ID, 60, "w1")
	if err := actions.AwardGroupBadges(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("user_badges", db.Values{"user_id": leader.ID})
	earn(t, ctx, friend.ID, 45, "w2")
	client.ActingAs(&friend).From(page).Put(groupPath(group, "/notifications"), url.Values{"muted": {"1"}}).AssertRedirectBackWithoutErrors()
	for range 2 {
		if err := actions.AwardGroupBadges(ctx); err != nil {
			t.Fatal(err)
		}
		if err := actions.SendGroupSummaries(ctx); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("user_badges", db.Values{"user_id": leader.ID})
	client.AssertDatabaseHas("user_badges", db.Values{"user_id": friend.ID})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": leader.ID, "title_en": "Exam crew: this week"})
	client.AssertDatabaseMissing("inbox_messages", db.Values{"user_id": friend.ID, "title_en": "Exam crew: this week"})

	// Next week starts with an empty plan.
	client.Travel(3 * 24 * time.Hour)
	wantCount(t, client.ActingAs(&friend).Get(page), "group.tasks", 0)
}

func TestAGroupBattleInvitesItsMembersAndTheAppSeesTheSameGroup(t *testing.T) {
	client := tests.New(t)
	leader, shy, outsider := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	// Someone hidden from the list of students can still be invited by their own group.
	for _, u := range []models.User{shy, outsider} {
		if _, err := db.Table("students").WhereEq("user_id", u.ID).Update(client.Context(), db.Values{"listed": false}); err != nil {
			t.Fatal(err)
		}
	}
	group := groupOf(t, client, &leader, &shy)
	chemistry := subject(t, client, "ssc_che")

	client.ActingAs(&leader).Post(groupPath(group, "/battles"), url.Values{"subject_id": {id(chemistry.ID)}}).AssertRedirectContains("/battles/")
	battle, err := model.Query[models.Battle]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&leader).Get(battlePath(battle, "")).AssertProp("battle.group.0.user_id", shy.ID)
	client.ActingAs(&leader).From(battlePath(battle, "")).Post(battlePath(battle, "/invites"), url.Values{"user_id": {id(shy.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&leader).From(battlePath(battle, "")).Post(battlePath(battle, "/invites"), url.Values{"user_id": {id(outsider.ID)}}).AssertRedirectBackWithErrors("battle")

	app := tokenBrowser(t, client, &shy)
	app.GetJSON("/api/v1"+groupPath(group, "")).AssertOK().AssertJSONPath("group.name", group.Name).AssertJSONPath("group.is_owner", false)
	app.PostJSON("/api/v1"+groupPath(group, "/posts"), map[string]any{"ready": 1}).AssertStatus(201)
	app.PostJSON("/api/v1"+groupPath(group, "/code"), nil).AssertNotFound()
	tokenBrowser(t, client, &outsider).PostJSON("/api/v1/groups/join", map[string]string{"code": group.InviteCode}).AssertOK().
		AssertJSONPath("group.id", group.ID).AssertJSONPath("pending", true)

	// The staff switch closes groups for everyone.
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	changeGroups(t, client, func(s *settings.Settings) { s.Groups.On = false })
	client.ActingAs(&leader).Get(groupPath(group, "")).AssertNotFound()
	wantCount(t, client.ActingAs(&leader).Get("/friends").AssertProp("groups_on", false), "groups", 0)
	client.ActingAs(&leader).From("/friends").Post("/groups", url.Values{"name": {"Another"}, "weekly_goal": {"100"}}).AssertRedirectBackWithErrors("name")
	rules := map[string]any{"on": true, "max": 3, "typed": true, "posts_per_day": 4, "comments_per_day": 20, "hide_after": 2, "pause_after": 3,
		"practice_questions": 10, "practices_per_day": 2, "public": true, "public_size": 50, "files": false, "files_per_post": 4, "files_free": 5,
		"files_premium": 20, "file_mb_free": 5, "file_mb_premium": 10, "file_days": 30, "ready": []map[string]string{{"en": "Hi", "bn": "হাই"}}, "worry_words": []string{"suicide"}, "help_en": "Call 1098", "help_bn": "১০৯৮"}
	client.ActingAs(&leader).PutJSON("/admin/group-rules", rules).AssertForbidden()
	client.ActingAs(&admin).From("/admin/study-groups").PutJSON("/admin/group-rules", rules).AssertRedirectBackWithoutErrors()
	cfg, err := settings.Get(client.Context())
	if err != nil || !cfg.Groups.On || cfg.Groups.Max != 3 || len(cfg.Groups.Ready) != 1 {
		t.Fatalf("want the rules saved, got %+v (%v)", cfg.Groups, err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.groups_updated"})
}

package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/tests"
)

var adminPages = []string{
	"/admin", "/admin/questions", "/admin/coverage", "/admin/coming-soon", "/admin/reports", "/admin/ai", "/admin/imports/new", "/admin/syllabus", "/admin/exams",
	"/admin/notices", "/admin/results", "/admin/users", "/admin/students", "/admin/staff", "/admin/roles", "/admin/settings", "/admin/audit",
	"/teacher",
}

func TestEachDefaultRoleReachesExactlyItsPages(t *testing.T) {
	without := func(left ...string) []string {
		return slices.DeleteFunc(slices.Clone(adminPages), func(p string) bool { return slices.Contains(left, p) })
	}
	reach := map[string][]string{
		models.SuperAdminRole:     adminPages,
		models.AdminRole:          without("/admin/roles"),
		models.ContentManagerRole: {"/admin", "/admin/questions", "/admin/coverage", "/admin/coming-soon", "/admin/reports", "/admin/ai", "/admin/imports/new", "/admin/syllabus"},
		models.ReviewerRole:       {"/admin", "/admin/questions", "/admin/coverage", "/admin/coming-soon", "/admin/reports", "/admin/ai"},
		models.ExamManagerRole:    {"/admin", "/admin/questions", "/admin/exams", "/admin/notices", "/admin/results"},
		models.TeacherRole:        {"/admin", "/admin/questions", "/teacher"},
		models.SupportRole:        {"/admin", "/admin/users", "/admin/students"},
		models.AnalystRole:        {"/admin"},
		models.StudentRoleSlug:    {},
	}

	for slug, pages := range reach {
		t.Run(slug, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.WithRole(slug, models.Scope{}))
			as := client.ActingAs(&user)
			for _, page := range adminPages {
				if slices.Contains(pages, page) {
					if page == "/admin" && slug == models.TeacherRole {
						as.Get(page).AssertRedirect("/teacher")
						continue
					}
					as.Get(page).AssertOK()
				} else {
					as.Get(page).AssertForbidden()
				}
			}
		})
	}
}

func TestOldRolesMoveToTheMatchingNamedRole(t *testing.T) {
	client := tests.New(t)
	for _, legacy := range models.LegacyRoles {
		user := client.Create(factories.Staff(legacy))
		client.AssertDatabaseHas("user_roles", db.Values{"user_id": user.ID})
		role, err := model.Query[models.Role]().WhereRaw("id in (select role_id from user_roles where user_id = ?)", user.ID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if role.Slug != string(legacy) {
			t.Fatalf("legacy role %s got named role %s", legacy, role.Slug)
		}
	}
}

func TestAReviewerScopedToOneSubjectSeesOnlyItsQuestions(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))
	physics := chapterOf(t, client, "ssc_phy", 1)
	chemistry := chapterOf(t, client, "ssc_che", 1)

	inPhysics, err := model.Query[models.Question]().WhereEq("subject_id", physics.SubjectID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&reviewer)
	as.Get("/admin/questions").AssertOK().AssertProp("questions.total", inPhysics)

	other, err := model.Query[models.Question]().WhereEq("subject_id", chemistry.SubjectID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	mine, err := model.Query[models.Question]().WhereEq("subject_id", physics.SubjectID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.Get(fmt.Sprintf("/admin/questions/%d/edit", other.ID)).AssertForbidden()
	as.Get(fmt.Sprintf("/admin/questions/%d/edit", mine.ID)).AssertOK()

	// Hiding both at once changes only the one in their subject.
	as.From("/admin/questions").Put("/admin/question-statuses", url.Values{"status": {"hidden"}, "ids[0]": {id(other.ID)}, "ids[1]": {id(mine.ID)}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("questions", db.Values{"id": mine.ID, "status": "hidden"})
	client.AssertDatabaseHas("questions", db.Values{"id": other.ID, "status": "published"})

	// They cannot write a question for another subject either.
	as.From("/admin/questions/create").Post("/admin/questions", url.Values{
		"subject_id": {id(chemistry.SubjectID)}, "chapter_id": {id(chemistry.ID)}, "stem": {"Outside my subject"},
		"options[0]": {"a"}, "options[1]": {"b"}, "options[2]": {"c"}, "options[3]": {"d"},
		"correct": {"0"}, "difficulty": {"2"}, "status": {"draft"},
	}).AssertRedirectBackWithErrors("subject_id")
}

func TestATrackScopeCoversEverySubjectInTheTrack(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Tracks: []string{"ssc-science"}}))
	physics := chapterOf(t, client, "ssc_phy", 1)
	hscPhysics := chapterOf(t, client, "hsc_phy", 1)

	ssc, err := model.Query[models.Question]().WhereEq("subject_id", physics.SubjectID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	hsc, err := model.Query[models.Question]().WhereEq("subject_id", hscPhysics.SubjectID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&reviewer).Get(fmt.Sprintf("/admin/questions/%d/edit", ssc.ID)).AssertOK()
	client.ActingAs(&reviewer).Get(fmt.Sprintf("/admin/questions/%d/edit", hsc.ID)).AssertForbidden()
}

func TestTheOwnerCreatesARoleAndGivesItForOneSubject(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	helper := client.Create(factories.Student)
	physics := chapterOf(t, client, "ssc_phy", 1)

	as := client.ActingAs(&owner)
	as.Get("/admin/roles").AssertOK().AssertInertia("Admin/Roles").AssertProp("canEdit", true)
	as.From("/admin/roles").Post("/admin/roles", url.Values{
		"name_en": {"Physics checker"}, "name_bn": {"পদার্থবিজ্ঞান যাচাইকারী"},
		"permissions[0]": {permissions.DashboardView}, "permissions[1]": {permissions.QuestionsView}, "permissions[2]": {permissions.QuestionsPublish},
	}).AssertRedirectBackWithoutErrors()
	role, err := model.Query[models.Role]().WhereEq("slug", "physics_checker").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("role_permissions", db.Values{"role_id": role.ID, "permission": permissions.QuestionsPublish})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "role.created", "subject_id": role.ID, "user_id": owner.ID})

	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", helper.ID), url.Values{
		"role_id": {id(role.ID)}, "scope[subjects][0]": {"ssc_phy"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": helper.ID, "role": "teacher"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.roles_changed", "subject_id": helper.ID, "user_id": owner.ID})

	inPhysics, err := model.Query[models.Question]().WhereEq("subject_id", physics.SubjectID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&helper).Get("/admin/questions").AssertOK().AssertProp("questions.total", inPhysics)
	client.ActingAs(&helper).Get("/admin/reports").AssertForbidden()

	// A typo in a scope is refused rather than saved as a scope that matches nothing.
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", helper.ID), url.Values{
		"role_id": {id(role.ID)}, "scope[subjects][0]": {"physiks"},
	}).AssertRedirectBackWithErrors("scope.subjects")

	// Renaming keeps the holders; deleting takes the role away from them.
	as.From("/admin/roles").Put(fmt.Sprintf("/admin/roles/%d", role.ID), url.Values{
		"name_en": {"Physics reviewer"}, "name_bn": {"পদার্থবিজ্ঞান রিভিউয়ার"}, "permissions[0]": {permissions.DashboardView}, "permissions[1]": {permissions.QuestionsView},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("role_permissions", db.Values{"role_id": role.ID, "permission": permissions.QuestionsPublish})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "role.updated", "subject_id": role.ID})

	as.Delete(fmt.Sprintf("/admin/roles/%d", role.ID)).AssertRedirect("/admin/roles")
	client.AssertDatabaseMissing("user_roles", db.Values{"user_id": helper.ID, "role_id": role.ID})
	client.AssertDatabaseHas("users", db.Values{"id": helper.ID, "role": "student"})
	client.ActingAs(&helper).Get("/admin").AssertForbidden()

	system, err := model.Query[models.Role]().WhereEq("slug", models.ReviewerRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.From("/admin/roles").Delete(fmt.Sprintf("/admin/roles/%d", system.ID)).AssertRedirectBackWithErrors("name_en")
}

func TestOnlyASuperAdminEditsRolesOrGivesSuperAdmin(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	owner := client.Create(factories.SuperAdmin)
	student := client.Create(factories.Student)

	as := client.ActingAs(&admin)
	as.Get("/admin/roles").AssertForbidden()
	as.Post("/admin/roles", url.Values{"name_en": {"Sneaky"}, "name_bn": {"x"}}).AssertForbidden()

	super, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", student.ID), url.Values{"role_id": {id(super.ID)}}).
		AssertRedirectBackWithErrors("role_id")
	client.AssertDatabaseMissing("user_roles", db.Values{"user_id": student.ID, "role_id": super.ID})

	// An admin cannot block a Super admin, reset their password or demote them on the Staff page.
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/block", owner.ID), nil).AssertRedirectBackWithErrors("blocked")
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/password", owner.ID), url.Values{"password": {"temporary-9"}}).
		AssertRedirectBackWithErrors("password")
	as.From("/admin/staff").Put(fmt.Sprintf("/admin/staff/%d", owner.ID), url.Values{"role": {"teacher"}}).AssertRedirectBackWithErrors("role")
	client.AssertDatabaseHas("user_roles", db.Values{"user_id": owner.ID, "role_id": super.ID})

	// A custom role with roles.manage still cannot change roles: that stays with Super admins.
	roleEditor := client.Create(factories.SuperAdmin)
	client.ActingAs(&roleEditor).From("/admin/roles").Post("/admin/roles", url.Values{
		"name_en": {"Role editor"}, "name_bn": {"রোল সম্পাদক"}, "permissions[0]": {permissions.DashboardView}, "permissions[1]": {permissions.RolesManage},
	}).AssertRedirectBackWithoutErrors()
	editor := client.Create(factories.WithRole("role_editor", models.Scope{}))
	client.ActingAs(&editor).Get("/admin/roles").AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&editor).From("/admin/roles").Post("/admin/roles", url.Values{"name_en": {"Mine"}, "name_bn": {"আমার"}}).
		AssertRedirectBackWithErrors("name_en")

	// The owner can.
	client.ActingAs(&owner).From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", student.ID), url.Values{"role_id": {id(super.ID)}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("user_roles", db.Values{"user_id": student.ID, "role_id": super.ID})
}

func TestAdminsCannotGiveMoreThanTheyHold(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)

	// Admin lacks ai.settings, so they cannot hand out a role that has it.
	owner := client.Create(factories.SuperAdmin)
	client.ActingAs(&owner).From("/admin/roles").Post("/admin/roles", url.Values{
		"name_en": {"AI keeper"}, "name_bn": {"এআই"}, "permissions[0]": {permissions.DashboardView}, "permissions[1]": {permissions.AISettings},
	}).AssertRedirectBackWithoutErrors()
	keeper, err := model.Query[models.Role]().WhereEq("slug", "ai_keeper").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reviewer, err := model.Query[models.Role]().WhereEq("slug", models.ReviewerRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&manager)
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", student.ID), url.Values{"role_id": {id(keeper.ID)}}).
		AssertRedirectBackWithErrors("role_id")
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/roles", student.ID), url.Values{"role_id": {id(reviewer.ID)}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "role": "reviewer"})
}

func TestTheLastSuperAdminKeepsTheirAccess(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	super, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminRole).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&owner)
	as.From("/admin/users").Delete(fmt.Sprintf("/admin/users/%d/roles/%d", owner.ID, super.ID)).AssertRedirectBackWithErrors("role_id")
	as.From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/block", owner.ID), nil).AssertRedirectBackWithErrors("blocked")
	client.AssertDatabaseHas("user_roles", db.Values{"user_id": owner.ID, "role_id": super.ID})
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "blocked_at": nil})

	// With a second Super admin, one can step the other down, but not the last one left.
	second := client.Create(factories.SuperAdmin)
	as.From("/admin/users").Delete(fmt.Sprintf("/admin/users/%d/roles/%d", second.ID, super.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("user_roles", db.Values{"user_id": second.ID, "role_id": super.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.roles_changed", "subject_id": second.ID})
}

func TestOwnerEmailsBecomeSuperAdminWhenTheySignIn(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.Staff(models.Teacher), func(u *models.User) { u.Email = new("owner@prostuti.test") })

	client.Post("/staff/login", url.Values{"email": {"owner@prostuti.test"}, "password": {"password"}}).AssertRedirect("/admin")
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "role": "admin"})
	client.Get("/admin/roles").AssertOK().AssertProp("canEdit", true)

	// Nobody can take Super admin from an owner email.
	other := client.Create(factories.SuperAdmin)
	client.ActingAs(&other).From("/admin/staff").Put(fmt.Sprintf("/admin/staff/%d", owner.ID), url.Values{"role": {"teacher"}}).
		AssertRedirectBackWithErrors("role")
}

func TestUsersListIsLimitedToTheStudentsInScope(t *testing.T) {
	client := tests.New(t)
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{Districts: []string{"Sylhet"}}))
	sylhet := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.District = new("Sylhet")
	})))
	dhaka := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.District = new("Dhaka")
	})))
	client.Create(factories.Staff(models.Reviewer))

	as := client.ActingAs(&support)
	as.Get("/admin/users").AssertOK().AssertInertia("Admin/Users").AssertProp("users.total", 1).AssertProp("users.data.0.id", sylhet.ID)

	// Support may not block, give roles or reset passwords by default.
	as.Post(fmt.Sprintf("/admin/users/%d/block", sylhet.ID), nil).AssertForbidden()
	as.Post(fmt.Sprintf("/admin/users/%d/roles", sylhet.ID), url.Values{"role_id": {"1"}}).AssertForbidden()

	// An admin sees everyone and can block the student outside the support's district.
	admin := client.Create(factories.Staff(models.Admin))
	client.ActingAs(&admin).Get("/admin/users").AssertOK().AssertProp("users.total", 5)
	client.ActingAs(&admin).From("/admin/users").Post(fmt.Sprintf("/admin/users/%d/block", dhaka.ID), nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "user.blocked", "subject_id": dhaka.ID})
	client.ActingAs(&admin).From("/admin/users").Delete(fmt.Sprintf("/admin/users/%d/block", dhaka.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": dhaka.ID, "blocked_at": nil})
}

func TestAdminsWithoutAISettingsKeepTheAIKeys(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))

	client.ActingAs(&admin).Get("/admin/settings").AssertOK().AssertProp("aiEditable", false)
	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"groq_key": "gsk_not_allowed"})).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("audit_logs", db.Values{"action": "settings.updated", "changes": `{"groq_key":"changed"}`})
	client.ActingAs(&admin).Get("/admin/settings").AssertProp("secrets.groq_key", "")
}

func TestSharedPropsListThePermissions(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))

	client.ActingAs(&reviewer).Get("/admin").AssertOK().
		AssertProp("auth.user.can_review", true).
		AssertProp("auth.user.is_admin", false).
		AssertProp("auth.user.is_super_admin", false)
}

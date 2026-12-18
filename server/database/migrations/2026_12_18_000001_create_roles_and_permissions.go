package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// defaultRole is a role as first seeded. Later edits happen on the Roles screen, so this list is a snapshot, not the source of truth.
type defaultRole struct {
	slug, en, bn string
	permissions  []string
}

var allPermissionsAtLaunch = []string{
	"dashboard.view", "questions.view", "questions.edit", "questions.publish", "questions.import", "reports.handle", "ai.drafts",
	"syllabus.edit", "exams.manage", "notices.manage", "results.manage", "students.view", "students.edit", "students.block",
	"staff.manage", "roles.manage", "settings.edit", "ai.settings", "audit.view", "help.manage", "support.handle", "analytics.view",
}

func without(keys []string, left ...string) []string {
	out := []string{}
	for _, k := range keys {
		keep := true
		for _, l := range left {
			if k == l {
				keep = false
			}
		}
		if keep {
			out = append(out, k)
		}
	}

	return out
}

// defaultRoles match what each old role could do, so nobody gains or loses access in the move.
var defaultRoles = []defaultRole{
	{"super_admin", "Super admin", "সুপার অ্যাডমিন", allPermissionsAtLaunch},
	{"admin", "Admin", "অ্যাডমিন", without(allPermissionsAtLaunch, "roles.manage", "ai.settings")},
	{"content_manager", "Content manager", "কনটেন্ট ম্যানেজার", []string{
		"dashboard.view", "questions.view", "questions.edit", "questions.publish", "questions.import", "reports.handle", "ai.drafts", "syllabus.edit",
	}},
	{"reviewer", "Reviewer", "রিভিউয়ার", []string{
		"dashboard.view", "questions.view", "questions.edit", "questions.publish", "reports.handle", "ai.drafts",
	}},
	{"exam_manager", "Exam manager", "পরীক্ষা ব্যবস্থাপক", []string{
		"dashboard.view", "questions.edit", "exams.manage", "notices.manage", "results.manage",
	}},
	// Teachers already write questions for review in the admin panel; that stays.
	{"teacher", "Teacher", "শিক্ষক", []string{"dashboard.view", "questions.edit"}},
	{"support", "Support", "সাপোর্ট", []string{"dashboard.view", "students.view", "help.manage", "support.handle"}},
	{"analyst", "Analyst", "অ্যানালিস্ট", []string{"dashboard.view", "analytics.view"}},
	{"student", "Student", "শিক্ষার্থী", []string{}},
}

func createRolesAndPermissions(ctx context.Context) error {
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(40).Unique()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(100)
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.String("permission").Length(60)

		table.Unique("role_id", "permission")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.JSONB("scope").Default("{}")
		table.Timestamps()

		table.Unique("user_id", "role_id")
		table.Index("role_id")
	})
	if err != nil {
		return err
	}

	for _, r := range defaultRoles {
		rows, err := db.Select[struct {
			ID int64 `db:"id"`
		}](ctx, `insert into roles (slug, name_en, name_bn, is_system, created_at, updated_at)
			values (?, ?, ?, true, now(), now()) returning id`, r.slug, r.en, r.bn)
		if err != nil {
			return err
		}
		for _, p := range r.permissions {
			if _, err := db.Exec(ctx, "insert into role_permissions (role_id, permission) values (?, ?)", rows[0].ID, p); err != nil {
				return err
			}
		}
	}

	// Each user keeps the access their old role gave them.
	_, err = db.Exec(ctx, `insert into user_roles (user_id, role_id, scope, created_at, updated_at)
		select u.id, r.id, '{}', now(), now() from users u join roles r on r.slug = coalesce(nullif(u.role, ''), 'student')`)
	if err != nil {
		return err
	}

	// The longest-serving admin becomes Super admin so someone can manage roles. Owner emails in ADMIN_EMAILS
	// are made Super admin at their next sign-in (actions.Login).
	_, err = db.Exec(ctx, `insert into user_roles (user_id, role_id, scope, created_at, updated_at)
		select u.id, (select id from roles where slug = 'super_admin'), '{}', now(), now()
		from users u
		where u.role = 'admin' and u.blocked_at is null
		order by u.created_at, u.id limit 1`)

	return err
}

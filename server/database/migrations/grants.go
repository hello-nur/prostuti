package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grant gives a permission added after launch to the named system roles, so admins can use a new area at once. Super
// admin needs no grant: it holds every permission.
func grant(ctx context.Context, permission string, roles ...string) error {
	for _, role := range roles {
		if _, err := db.Exec(ctx, `insert into role_permissions (role_id, permission)
			select id, ? from roles where slug = ? on conflict do nothing`, permission, role); err != nil {
			return err
		}
	}

	return nil
}

package migrations

import (
	"context"

	"go.laravel.com/db"
)

// keepGroupMessagesInOneLanguage leaves a ready-made group message in the language its writer uses, for every reader.
// Students read the site in Bangla until they choose.
func keepGroupMessagesInOneLanguage(ctx context.Context) error {
	_, err := db.Exec(ctx, `update study_group_posts p set body_bn = null,
			body = case when coalesce(u.language, 'bn') = 'bn' then p.body_bn else p.body end
		from users u where u.id = p.user_id and p.kind = 'ready' and p.body_bn is not null`)

	return err
}

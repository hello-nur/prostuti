package migrations

import (
	"context"

	"go.laravel.com/db"
)

// nameSecondPapers renames the shared Bangla and English subjects, which hold grammar and writing, now that the first
// papers have subjects of their own. A name that staff changed stays.
func nameSecondPapers(ctx context.Context) error {
	if _, err := db.Exec(ctx, `update subjects set name_en = 'Bangla 2nd Paper (Grammar)', name_bn = 'বাংলা ২য় পত্র (ব্যাকরণ)'
		where slug = 'ban' and name_en = 'Bangla' and name_bn = 'বাংলা'`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update subjects set name_en = 'English 2nd Paper (Grammar)', name_bn = 'ইংরেজি ২য় পত্র (গ্রামার)'
		where slug = 'eng' and name_en = 'English' and name_bn = 'ইংরেজি'`)

	return err
}

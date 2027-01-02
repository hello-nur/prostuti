package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addSplitToAdmissionUnits keeps how many questions a unit's test asks from each subject, when its circular says so, and
// brings the medical unit to the 2026-27 circular: 75 minutes, and a part on aptitude and human qualities. What staff
// changed stays. A new install has no rows here yet and gets them from the seeders.
func addSplitToAdmissionUnits(ctx context.Context) error {
	err := schema.Alter(ctx, "admission_units", func(table *schema.Blueprint) {
		table.JSONB("split").Default("{}")
	})
	if err != nil {
		return err
	}
	for _, query := range []string{
		`update admission_units set minutes = 75 where slug = 'medical' and minutes = 60`,
		`update admission_units set split = '{"hsc_bio": 30, "hsc_che": 25, "hsc_phy": 15, "eng": 15, "gk_bd": 6, "gk_int": 4, "med_hum": 5}',
				subjects = '["hsc_bio", "hsc_che", "hsc_phy", "eng", "gk_bd", "gk_int", "med_hum"]'
			where slug = 'medical' and subjects = '["hsc_bio", "hsc_che", "hsc_phy", "eng", "gk_bd", "gk_int"]'::jsonb`,
		// The medical group gets international general knowledge, which its test asks too. The seeders add the new subject.
		`insert into subject_track (track_id, subject_id, sort)
			select t.id, s.id, (select coalesce(max(sort), 0) + 1 from subject_track where track_id = t.id)
			from tracks t, subjects s where t.slug = 'med' and s.slug = 'gk_int'
				and not exists (select 1 from subject_track st where st.track_id = t.id and st.subject_id = s.id)`,
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}

	return nil
}

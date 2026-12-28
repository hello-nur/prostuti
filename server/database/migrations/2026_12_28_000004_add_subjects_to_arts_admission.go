package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addSubjectsToArtsAdmission gives the Arts admission groups and units Bangla 1st Paper, Bangla and
// English language and literature, and the detailed Bangladesh and international affairs. A group or unit whose subjects staff changed keeps their order and
// gets the new ones last. A new install has no rows here yet and gets them from the seeders.
func addSubjectsToArtsAdmission(ctx context.Context) error {
	_, err := db.Exec(ctx, `insert into subject_track (track_id, subject_id, sort)
		select t.id, s.id, 100 + n.place from tracks t
		cross join (values ('hsc_ban1', 1), ('job_ban', 2), ('job_eng', 3), ('job_bd', 4), ('job_int', 5)) n(slug, place)
		join subjects s on s.slug = n.slug
		where t.slug in ('du-b', 'gst-arts')
			and not exists (select 1 from subject_track st where st.track_id = t.id and st.subject_id = s.id)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update subject_track st set sort = n.place
		from tracks t, subjects s,
			(values ('hsc_ban1', 0), ('ban', 1), ('job_ban', 2), ('eng', 3), ('job_eng', 4), ('gk_bd', 5), ('job_bd', 6), ('gk_int', 7), ('job_int', 8)) n(slug, place)
		where t.id = st.track_id and s.id = st.subject_id and s.slug = n.slug and t.slug in ('du-b', 'gst-arts')
			and (select array_agg(x.slug order by o.sort, x.slug) from subject_track o join subjects x on x.id = o.subject_id
				where o.track_id = t.id and o.sort < 100) = array['ban', 'eng', 'gk_bd', 'gk_int']::varchar[]`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update admission_units set subjects = case
			when subjects = '["ban", "eng", "gk_bd", "gk_int"]'::jsonb
				then '["hsc_ban1", "ban", "job_ban", "eng", "job_eng", "gk_bd", "job_bd", "gk_int", "job_int"]'::jsonb
			else subjects || (select coalesce(jsonb_agg(n.slug order by n.place), '[]'::jsonb)
				from (values ('hsc_ban1', 1), ('job_ban', 2), ('job_eng', 3), ('job_bd', 4), ('job_int', 5)) n(slug, place)
				where not jsonb_exists(subjects, n.slug)) end
		where slug in ('du-b', 'ru-a', 'cu-b', 'jnu-b', 'gst-b')`)

	return err
}

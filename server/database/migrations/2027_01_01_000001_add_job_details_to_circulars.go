package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addJobDetailsToCirculars gives job circulars their own section: a category to filter by, and the facts a job seeker
// looks for, such as how many posts there are, the pay, the age limit, the fee and how to apply.
func addJobDetailsToCirculars(ctx context.Context) error {
	err := schema.Create(ctx, "job_categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(60).Unique()
		table.String("name_en").Length(100)
		table.String("name_bn").Length(150)
		// Track is the group that prepares for these jobs, for a link from a circular to its practice.
		table.String("track").Length(60).Nullable()
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	for i, c := range [][4]string{
		{"bcs-psc", "BCS and PSC", "বিসিএস ও পিএসসি", "job-bcs"},
		{"bank", "Bank", "ব্যাংক", "job-bank"},
		{"primary", "Primary teacher", "প্রাথমিক শিক্ষক", "job-primary"},
		{"ntrca", "NTRCA", "এনটিআরসিএ", "job-ntrca"},
		{"ministry", "Ministries and offices", "মন্ত্রণালয় ও দপ্তর", "job-govt"},
		{"university", "Universities and colleges", "বিশ্ববিদ্যালয় ও কলেজ", "job-govt"},
		{"railway", "Railway", "রেলওয়ে", "job-govt"},
		{"defence-police", "Defence and police", "প্রতিরক্ষা ও পুলিশ", "job-govt"},
		{"private", "Private", "বেসরকারি", ""},
	} {
		if _, err := db.Exec(ctx, `insert into job_categories (slug, name_en, name_bn, track, sort, created_at, updated_at)
			values (?, ?, ?, nullif(?, ''), ?, now(), now())`, c[0], c[1], c[2], c[3], (i+1)*10); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "circulars", func(table *schema.Blueprint) {
		table.ForeignID("job_category_id").Nullable().References("job_categories").NullOnDelete()
		table.Integer("vacancies").Nullable()
		table.String("pay").Length(200).Nullable()
		table.String("age_limit").Length(300).Nullable()
		table.Text("qualification").Nullable()
		table.String("fee").Length(300).Nullable()
		// Posts are the jobs in one circular, each with its own number of places, grade and requirements.
		table.JSONB("posts").Default("[]")
		// How to apply has one step on each line.
		table.Text("how_to_apply").Nullable()
		table.String("apply_link").Length(500).Nullable()
		table.String("notice_no").Length(150).Nullable()
		table.Date("noticed_on").Nullable()
		// Checked on is the day staff last compared the page with the official notice.
		table.Date("checked_on").Nullable()
	})
}

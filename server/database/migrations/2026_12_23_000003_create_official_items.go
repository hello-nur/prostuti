package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createOfficialItems keeps the notices, routines and question papers that the education boards and NCTB publish: only
// their titles and addresses, as the files stay on the official sites.
func createOfficialItems(ctx context.Context) error {
	err := schema.Create(ctx, "official_sources", func(table *schema.Blueprint) {
		table.ID()
		table.String("name_en").Length(150)
		table.String("name_bn").Length(150)
		table.String("url").Length(500).Unique()
		// Kind is what every item of the page is, or empty when its titles decide.
		table.String("kind").Length(10).Default("")
		// Collect is off for sites that programs cannot read; students get a link to them instead.
		table.Boolean("collect").Default(true)
		table.Boolean("active").Default(true)
		table.Integer("sort").Default(0)
		table.Timestamp("checked_at").Nullable()
		table.String("problem").Length(300).Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "official_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("source_id").References("official_sources").CascadeOnDelete()
		table.String("kind").Length(10)
		table.Text("title")
		table.Text("link")
		// LinkHash finds an item again; the addresses are too long to index.
		table.String("link_hash").Length(64).Unique()
		// Levels are the level slugs it is about; empty means every student.
		table.JSONB("levels").Default("[]")
		table.Integer("year").Nullable()
		table.Date("published_on").Nullable()
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		table.Index("kind", "published_on")
	})
	if err != nil {
		return err
	}

	now := time.Now()
	rows := []db.Values{}
	for i, s := range officialSources {
		rows = append(rows, db.Values{
			"name_en": s.en, "name_bn": s.bn, "url": s.url, "kind": s.kind, "collect": s.collect, "sort": i + 1,
			"created_at": now, "updated_at": now,
		})
	}

	return db.Table("official_sources").Insert(ctx, rows...)
}

var officialSources = []struct {
	en, bn, url, kind string
	collect           bool
}{
	{"NCTB", "এনসিটিবি", "https://nctb.gov.bd/pages/notices", "", false},
	{"Rajshahi Board", "রাজশাহী বোর্ড", "https://rajshahieducationboard.gov.bd/pages/notices", "", true},
	{"Dinajpur Board", "দিনাজপুর বোর্ড", "https://dinajpureducationboard.gov.bd/pages/notices", "", true},
	{"Technical Board", "কারিগরি বোর্ড", "https://bteb.gov.bd/pages/notices", "", true},
	{"Jashore Board, SSC", "যশোর বোর্ড, এসএসসি", "https://www.jessoreboard.gov.bd/index.php/site/notice/5/SSC%20Corner", "", true},
	{"Jashore Board, HSC", "যশোর বোর্ড, এইচএসসি", "https://www.jessoreboard.gov.bd/index.php/site/notice/6", "", true},
	{"Chattogram Board", "চট্টগ্রাম বোর্ড", "https://web.bise-ctg.gov.bd/bisectg/notice", "", true},
	{"Barishal Board, SSC question papers", "বরিশাল বোর্ড, এসএসসি প্রশ্নপত্র", "https://www.barisalboard.gov.bd/home/sscquestion_details", "question", false},
	{"Barishal Board, HSC question papers", "বরিশাল বোর্ড, এইচএসসি প্রশ্নপত্র", "https://www.barisalboard.gov.bd/home/hscquestion_details", "question", false},
	{"Dhaka Board", "ঢাকা বোর্ড", "https://dhakaeducationboard.gov.bd/", "", false},
	{"Mymensingh Board", "ময়মনসিংহ বোর্ড", "https://www.mymensingheducationboard.gov.bd/", "", false},
}

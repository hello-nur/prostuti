package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type part struct {
	subject string
	count   int
}

type template struct {
	slug, track, nameEn, nameBn string
	minutes                     int
	negative                    float64
	parts                       []part
}

// templates are the ready-made mock tests. Admins can change them; the numbers follow each exam's recent pattern and
// should be checked against the latest circular.
var templates = []template{
	// The 50th BCS preliminary: 200 marks in 2 hours, with 0.5 cut for each wrong answer.
	{"bcs-50-preliminary", "job-bcs", "BCS preliminary (50th BCS pattern)", "বিসিএস প্রিলিমিনারি (৫০তম বিসিএসের ধরন)", 120, 0.5, []part{
		{"job_ban", 30}, {"job_eng", 30}, {"job_bd", 25}, {"job_int", 25}, {"job_geo", 10},
		{"job_sci", 15}, {"job_ict", 15}, {"job_math", 20}, {"job_mental", 15}, {"job_ethics", 15},
	}},
	{"ielts-reading", "ielts-academic", "IELTS Reading practice test", "আইইএলটিএস রিডিং প্র্যাকটিস টেস্ট", 60, 0, []part{{"ielts_reading", 40}}},
	{"ielts-listening", "ielts-academic", "IELTS Listening practice test", "আইইএলটিএস লিসেনিং প্র্যাকটিস টেস্ট", 30, 0, []part{{"ielts_listening", 40}}},
	{"agri-cluster", "agri", "Agriculture cluster admission (practice pattern)", "কৃষি গুচ্ছ ভর্তি (অনুশীলনের ধরন)", 60, 0.25, []part{
		{"hsc_phy", 20}, {"hsc_che", 20}, {"hsc_bio", 20}, {"hsc_hmath", 20}, {"eng", 20},
	}},
	{"du-science-english", "du-science-english", "DU Science unit, English version (practice pattern)", "ঢাবি বিজ্ঞান ইউনিট, ইংরেজি ভার্সন (অনুশীলনের ধরন)", 45, 0.25, []part{
		{"al_phy", 15}, {"al_che", 15}, {"al_math", 15}, {"al_bio", 15},
	}},
	{"iba-bba", "iba", "IBA BBA admission MCQ (practice pattern)", "আইবিএ বিবিএ ভর্তি এমসিকিউ (অনুশীলনের ধরন)", 60, 0.25, []part{
		{"eng", 30}, {"job_math", 30}, {"job_mental", 20},
	}},
}

// Templates adds the ready-made mock templates that are missing. It never changes one an admin edited.
func Templates(ctx context.Context) error {
	for _, t := range templates {
		track, err := model.Query[models.Track]().WhereEq("slug", t.track).First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}
		parts := make([]models.TemplatePart, 0, len(t.parts))
		for _, p := range t.parts {
			subject, err := model.Query[models.Subject]().WhereEq("slug", p.subject).First(ctx)
			if err != nil {
				return fmt.Errorf("%s template subject %s: %w", t.slug, p.subject, err)
			}
			parts = append(parts, models.TemplatePart{SubjectID: subject.ID, Count: p.count})
		}
		_, _, err = model.FirstOrCreate[models.MockTemplate](ctx,
			db.Values{"slug": t.slug},
			db.Values{
				"track_id": track.ID, "name_en": t.nameEn, "name_bn": t.nameBn,
				"duration_minutes": t.minutes, "negative_mark": t.negative, "distribution": db.JSON[[]models.TemplatePart]{V: parts}, "active": true,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

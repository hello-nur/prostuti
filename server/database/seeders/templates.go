package seeders

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type part struct {
	subject string
	count   int
	// from and to are the first and last chapter the paper covers; 0 and 0 mean the whole subject.
	from, to int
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
		{"job_ban", 30, 0, 0}, {"job_eng", 30, 0, 0}, {"job_bd", 25, 0, 0}, {"job_int", 25, 0, 0}, {"job_geo", 10, 0, 0},
		{"job_sci", 15, 0, 0}, {"job_ict", 15, 0, 0}, {"job_math", 20, 0, 0}, {"job_mental", 15, 0, 0}, {"job_ethics", 15, 0, 0},
	}},
	{"ielts-reading", "ielts-academic", "IELTS Reading practice test", "আইইএলটিএস রিডিং প্র্যাকটিস টেস্ট", 60, 0, []part{{"ielts_reading", 40, 0, 0}}},
	{"ielts-listening", "ielts-academic", "IELTS Listening practice test", "আইইএলটিএস লিসেনিং প্র্যাকটিস টেস্ট", 30, 0, []part{{"ielts_listening", 40, 0, 0}}},
	// The 2026-27 circular gives general knowledge, aptitude and human qualities 15 together; how it divides them is a guess.
	{"med-mbbs-bds", "med", "MBBS and BDS admission (2026-27 pattern)", "এমবিবিএস ও বিডিএস ভর্তি (২০২৬-২৭ এর ধরন)", 75, 0.25, []part{
		{"hsc_bio", 30, 0, 0}, {"hsc_che", 25, 0, 0}, {"hsc_phy", 15, 0, 0}, {"eng", 15, 0, 0}, {"gk_bd", 6, 0, 0}, {"gk_int", 4, 0, 0}, {"med_hum", 5, 0, 0},
	}},
	{"agri-cluster", "agri", "Agriculture cluster admission (practice pattern)", "কৃষি গুচ্ছ ভর্তি (অনুশীলনের ধরন)", 60, 0.25, []part{
		{"hsc_phy", 20, 0, 0}, {"hsc_che", 20, 0, 0}, {"hsc_bio", 20, 0, 0}, {"hsc_hmath", 20, 0, 0}, {"eng", 20, 0, 0},
	}},
	{"du-science-english", "du-science-english", "DU Science unit, English version (practice pattern)", "ঢাবি বিজ্ঞান ইউনিট, ইংরেজি ভার্সন (অনুশীলনের ধরন)", 45, 0.25, []part{
		{"al_phy", 15, 0, 0}, {"al_che", 15, 0, 0}, {"al_math", 15, 0, 0}, {"al_bio", 15, 0, 0},
	}},
	{"iba-bba", "iba", "IBA BBA admission MCQ (practice pattern)", "আইবিএ বিবিএ ভর্তি এমসিকিউ (অনুশীলনের ধরন)", 60, 0.25, []part{
		{"eng", 30, 0, 0}, {"job_math", 30, 0, 0}, {"job_mental", 20, 0, 0},
	}},
}

// boardPaper is the multiple-choice half of one SSC or HSC paper.
type boardPaper struct {
	slug, nameEn, nameBn string
	parts                []part
}

// The boards give 25 questions in 25 minutes for a subject with a practical and 30 in 30 minutes for the others, with
// nothing cut for a wrong answer. History, sociology and English have no paper here: the first two have too few questions
// and the English papers have no multiple choice.
var (
	sscCommon = []boardPaper{
		{"bangla-1", "Bangla 1st paper MCQ", "বাংলা ১ম পত্র বহুনির্বাচনি", []part{{"ssc_ban1", 24, 0, 0}, {"ssc_soho", 6, 0, 0}}},
		{"bangla-2", "Bangla 2nd paper MCQ", "বাংলা ২য় পত্র বহুনির্বাচনি", []part{{"ban", 30, 0, 0}}},
		{"math", "Mathematics MCQ", "গণিত বহুনির্বাচনি", []part{{"ssc_math", 30, 0, 0}}},
		{"ict", "ICT MCQ", "আইসিটি বহুনির্বাচনি", []part{{"ssc_ict", 25, 0, 0}}},
		{"bgs", "Bangladesh & Global Studies MCQ", "বাংলাদেশ ও বিশ্বপরিচয় বহুনির্বাচনি", []part{{"ssc_bgs", 30, 0, 0}}},
	}
	hscCommon = []boardPaper{
		{"bangla-1", "Bangla 1st paper MCQ", "বাংলা ১ম পত্র বহুনির্বাচনি", []part{{"hsc_ban1", 24, 0, 0}, {"hsc_soho", 6, 0, 0}}},
		{"ict", "ICT MCQ", "আইসিটি বহুনির্বাচনি", []part{{"hsc_ict", 25, 0, 0}}},
	}
	hscEconomics = []boardPaper{
		{"economics-1", "Economics 1st paper MCQ", "অর্থনীতি ১ম পত্র বহুনির্বাচনি", []part{{"hsc_eco", 30, 1, 6}}},
		{"economics-2", "Economics 2nd paper MCQ", "অর্থনীতি ২য় পত্র বহুনির্বাচনি", []part{{"hsc_eco", 30, 7, 8}}},
	}
	boardPapers = []struct {
		track  string
		papers []boardPaper
	}{
		{"ssc-science", slices.Concat([]boardPaper{
			{"physics", "Physics MCQ", "পদার্থবিজ্ঞান বহুনির্বাচনি", []part{{"ssc_phy", 25, 0, 0}}},
			{"chemistry", "Chemistry MCQ", "রসায়ন বহুনির্বাচনি", []part{{"ssc_che", 25, 0, 0}}},
			{"biology", "Biology MCQ", "জীববিজ্ঞান বহুনির্বাচনি", []part{{"ssc_bio", 25, 0, 0}}},
			{"higher-math", "Higher Mathematics MCQ", "উচ্চতর গণিত বহুনির্বাচনি", []part{{"ssc_hmath", 25, 0, 0}}},
		}, sscCommon)},
		{"ssc-business", slices.Concat([]boardPaper{
			{"accounting", "Accounting MCQ", "হিসাববিজ্ঞান বহুনির্বাচনি", []part{{"ssc_acc", 30, 0, 0}}},
			{"finance", "Finance & Banking MCQ", "ফিন্যান্স ও ব্যাংকিং বহুনির্বাচনি", []part{{"ssc_fin", 30, 0, 0}}},
			{"business", "Business Entrepreneurship MCQ", "ব্যবসায় উদ্যোগ বহুনির্বাচনি", []part{{"ssc_bus", 30, 0, 0}}},
		}, sscCommon)},
		{"ssc-humanities", slices.Concat([]boardPaper{
			{"civics", "Civics & Citizenship MCQ", "পৌরনীতি ও নাগরিকতা বহুনির্বাচনি", []part{{"ssc_civ", 30, 0, 0}}},
			{"economics", "Economics MCQ", "অর্থনীতি বহুনির্বাচনি", []part{{"ssc_eco", 30, 0, 0}}},
			{"geography", "Geography & Environment MCQ", "ভূগোল ও পরিবেশ বহুনির্বাচনি", []part{{"ssc_geo", 30, 0, 0}}},
		}, sscCommon)},
		{"hsc-science", slices.Concat([]boardPaper{
			{"physics-1", "Physics 1st paper MCQ", "পদার্থবিজ্ঞান ১ম পত্র বহুনির্বাচনি", []part{{"hsc_phy", 25, 1, 10}}},
			{"physics-2", "Physics 2nd paper MCQ", "পদার্থবিজ্ঞান ২য় পত্র বহুনির্বাচনি", []part{{"hsc_phy", 25, 11, 21}}},
			{"chemistry-1", "Chemistry 1st paper MCQ", "রসায়ন ১ম পত্র বহুনির্বাচনি", []part{{"hsc_che", 25, 1, 5}}},
			{"chemistry-2", "Chemistry 2nd paper MCQ", "রসায়ন ২য় পত্র বহুনির্বাচনি", []part{{"hsc_che", 25, 6, 10}}},
			{"biology-1", "Biology 1st paper (Botany) MCQ", "জীববিজ্ঞান ১ম পত্র (উদ্ভিদবিজ্ঞান) বহুনির্বাচনি", []part{{"hsc_bio", 25, 1, 12}}},
			{"biology-2", "Biology 2nd paper (Zoology) MCQ", "জীববিজ্ঞান ২য় পত্র (প্রাণিবিজ্ঞান) বহুনির্বাচনি", []part{{"hsc_bio", 25, 13, 24}}},
			{"higher-math-1", "Higher Mathematics 1st paper MCQ", "উচ্চতর গণিত ১ম পত্র বহুনির্বাচনি", []part{{"hsc_hmath", 25, 1, 10}}},
			{"higher-math-2", "Higher Mathematics 2nd paper MCQ", "উচ্চতর গণিত ২য় পত্র বহুনির্বাচনি", []part{{"hsc_hmath", 25, 11, 20}}},
		}, hscCommon)},
		{"hsc-business", slices.Concat([]boardPaper{
			{"accounting-1", "Accounting 1st paper MCQ", "হিসাববিজ্ঞান ১ম পত্র বহুনির্বাচনি", []part{{"hsc_acc", 30, 1, 7}}},
			{"accounting-2", "Accounting 2nd paper MCQ", "হিসাববিজ্ঞান ২য় পত্র বহুনির্বাচনি", []part{{"hsc_acc", 30, 8, 11}}},
			{"management-1", "Business Organization & Management 1st paper MCQ", "ব্যবসায় সংগঠন ও ব্যবস্থাপনা ১ম পত্র বহুনির্বাচনি", []part{{"hsc_bom", 30, 1, 2}}},
			{"management-2", "Business Organization & Management 2nd paper MCQ", "ব্যবসায় সংগঠন ও ব্যবস্থাপনা ২য় পত্র বহুনির্বাচনি", []part{{"hsc_bom", 30, 3, 8}}},
			{"finance-1", "Finance, Banking & Insurance 1st paper MCQ", "ফিন্যান্স, ব্যাংকিং ও বীমা ১ম পত্র বহুনির্বাচনি", []part{{"hsc_fin", 30, 1, 5}}},
			{"finance-2", "Finance, Banking & Insurance 2nd paper MCQ", "ফিন্যান্স, ব্যাংকিং ও বীমা ২য় পত্র বহুনির্বাচনি", []part{{"hsc_fin", 30, 6, 7}}},
			{"marketing-1", "Production Management & Marketing 1st paper MCQ", "উৎপাদন ব্যবস্থাপনা ও বিপণন ১ম পত্র বহুনির্বাচনি", []part{{"hsc_mkt", 30, 1, 2}}},
			{"marketing-2", "Production Management & Marketing 2nd paper MCQ", "উৎপাদন ব্যবস্থাপনা ও বিপণন ২য় পত্র বহুনির্বাচনি", []part{{"hsc_mkt", 30, 3, 6}}},
		}, hscEconomics, hscCommon)},
		{"hsc-humanities", slices.Concat(hscEconomics, []boardPaper{
			{"civics-1", "Civics & Good Governance 1st paper MCQ", "পৌরনীতি ও সুশাসন ১ম পত্র বহুনির্বাচনি", []part{{"hsc_civ", 30, 1, 4}}},
			{"civics-2", "Civics & Good Governance 2nd paper MCQ", "পৌরনীতি ও সুশাসন ২য় পত্র বহুনির্বাচনি", []part{{"hsc_civ", 30, 5, 6}}},
			{"logic-1", "Logic 1st paper MCQ", "যুক্তিবিদ্যা ১ম পত্র বহুনির্বাচনি", []part{{"hsc_log", 30, 1, 3}}},
			{"logic-2", "Logic 2nd paper MCQ", "যুক্তিবিদ্যা ২য় পত্র বহুনির্বাচনি", []part{{"hsc_log", 30, 4, 5}}},
		}, hscCommon)},
	}
)

// allTemplates is the job and admission mocks followed by every board paper. A paper has a minute for each question.
func allTemplates() []template {
	all := slices.Clone(templates)
	for _, group := range boardPapers {
		for _, p := range group.papers {
			minutes := 0
			for _, x := range p.parts {
				minutes += x.count
			}
			all = append(all, template{group.track + "-" + p.slug, group.track, p.nameEn, p.nameBn, minutes, 0, p.parts})
		}
	}

	return all
}

// Templates adds the ready-made mock templates that are missing. It never changes one an admin edited.
func Templates(ctx context.Context) error {
	for _, t := range allTemplates() {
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
			item := models.TemplatePart{SubjectID: subject.ID, Count: p.count}
			if p.to > 0 {
				item.ChapterIDs, err = model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).
					WhereBetween("number", p.from, p.to).OrderBy("number").Pluck[int64](ctx, "id")
				if err != nil {
					return fmt.Errorf("%s template chapters: %w", t.slug, err)
				}
			}
			parts = append(parts, item)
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

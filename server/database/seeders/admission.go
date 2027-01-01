package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

//go:embed data/admission.json
var admissionJSON []byte

// admissionPatternsJSON has, for each past paper's address, how many questions it asked from each chapter number of each
// subject. Chapter 0 is the whole subject.
//
//go:embed data/admission_patterns.json
var admissionPatternsJSON []byte

// admissionDateAdded marks an exam date that was added, so a later deploy never brings back one that staff removed.
const admissionDateAdded = "admission_date.seeded"

type admissionFile struct {
	Units     []admissionUnitSeed     `json:"units"`
	Circulars []admissionCircularSeed `json:"circulars"`
}

type admissionUnitSeed struct {
	Slug         string   `json:"slug"`
	University   string   `json:"university"`
	Short        string   `json:"short"`
	Name         string   `json:"name"`
	Institution  string   `json:"institution"`
	Unit         *string  `json:"unit"`
	Subjects     []string `json:"subjects"`
	Tracks       []string `json:"tracks"`
	Questions    int      `json:"questions"`
	Minutes      int      `json:"minutes"`
	NegativeMark float64  `json:"negative_mark"`
	// Split is each subject's questions in the circular, left out when it does not say.
	Split      map[string]int `json:"split"`
	Link       string         `json:"link"`
	SourceName *string        `json:"source_name"`
	SourceLink *string        `json:"source_link"`
	Papers     []struct {
		Session    *string `json:"session"`
		Title      *string `json:"title"`
		Questions  *int    `json:"questions"`
		SourceName string  `json:"source_name"`
		Link       string  `json:"link"`
	} `json:"papers"`
}

// admissionCircularSeed is an exam's dates, read from the university's own admission site.
type admissionCircularSeed struct {
	Key            string   `json:"key"`
	Unit           string   `json:"unit"`
	TitleEn        string   `json:"title_en"`
	TitleBn        string   `json:"title_bn"`
	Organisation   string   `json:"organisation"`
	Details        string   `json:"details"`
	ApplyFrom      string   `json:"apply_from"`
	Deadline       string   `json:"deadline"`
	AdmitCardOn    string   `json:"admit_card_on"`
	ExamOn         string   `json:"exam_on"`
	ExamTime       *string  `json:"exam_time"`
	ResultOn       string   `json:"result_on"`
	DatesTentative bool     `json:"dates_tentative"`
	Link           string   `json:"link"`
	Tracks         []string `json:"tracks"`
}

// Admission adds the university units, the pages with their past papers and the exam dates that the site does not have
// yet. It never changes a row that is there, so staff can edit, hide and switch off any of them.
func Admission(ctx context.Context) error {
	var file admissionFile
	if err := json.Unmarshal(admissionJSON, &file); err != nil {
		return fmt.Errorf("read admission seeds: %w", err)
	}
	now := date.Now(ctx)
	units := map[string]int64{}
	for i, s := range file.Units {
		split := map[string]int{}
		maps.Copy(split, s.Split)
		unit, _, err := model.FirstOrCreate[models.AdmissionUnit](ctx, db.Values{"slug": s.Slug}, db.Values{
			"university": s.University, "short": s.Short, "name": s.Name, "institution": s.Institution, "unit": s.Unit,
			"subjects": db.JSON[[]string]{V: s.Subjects}, "tracks": db.JSON[[]string]{V: s.Tracks},
			"questions": s.Questions, "minutes": s.Minutes, "negative_mark": s.NegativeMark, "link": s.Link,
			"split":       db.JSON[map[string]int]{V: split},
			"source_name": s.SourceName, "source_link": s.SourceLink, "sort": i, "active": true,
		})
		if err != nil {
			return fmt.Errorf("admission unit %s: %w", s.Slug, err)
		}
		units[s.Slug] = unit.ID
		rows := make([]db.Values, len(s.Papers))
		for j, p := range s.Papers {
			rows[j] = db.Values{
				"admission_unit_id": unit.ID, "session": p.Session, "title": p.Title, "questions": p.Questions,
				"source_name": p.SourceName, "link": p.Link, "seed": s.Slug + " " + p.Link, "created_at": now, "updated_at": now,
			}
		}
		if len(rows) == 0 {
			continue
		}
		if _, err := db.Table("admission_papers").InsertOrIgnore(ctx, rows...); err != nil {
			return fmt.Errorf("admission papers of %s: %w", s.Slug, err)
		}
	}
	if err := seedAdmissionPatterns(ctx); err != nil {
		return err
	}
	for _, s := range file.Circulars {
		unit, ok := units[s.Unit]
		if s.Unit != "" && !ok {
			return fmt.Errorf("%s: no admission unit %q", s.Key, s.Unit)
		}
		err := db.Transaction(ctx, func(ctx context.Context) error { return seedAdmissionDate(ctx, s, unit) })
		if err != nil {
			return fmt.Errorf("admission date %s: %w", s.Key, err)
		}
	}

	return nil
}

// seedAdmissionPatterns fills in the chapter counts of the seeded papers that have none yet.
func seedAdmissionPatterns(ctx context.Context) error {
	var patterns map[string]map[string]map[int]int
	if err := json.Unmarshal(admissionPatternsJSON, &patterns); err != nil {
		return fmt.Errorf("read admission patterns: %w", err)
	}
	papers, err := model.Query[models.AdmissionPaper]().WhereNotNull("seed").WhereRaw("pattern = '[]'").Get(ctx)
	if err != nil {
		return err
	}
	chapters, err := db.Select[struct {
		Slug      string
		SubjectID int64
		Number    int
		ID        int64
	}](ctx, `select s.slug, s.id as subject_id, coalesce(c.number, 0) as number, coalesce(c.id, 0) as id
		from subjects s left join chapters c on c.subject_id = s.id order by s.id, c.number`)
	if err != nil {
		return err
	}
	for _, paper := range papers {
		_, link, _ := strings.Cut(*paper.Seed, " ")
		counts := patterns[link]
		if len(counts) == 0 {
			continue
		}
		var parts []models.TemplatePart
		whole := map[string]bool{}
		for _, c := range chapters {
			if n := counts[c.Slug][c.Number]; n > 0 && c.ID != 0 {
				parts = append(parts, models.TemplatePart{SubjectID: c.SubjectID, Count: n, ChapterIDs: []int64{c.ID}})
			}
			if n := counts[c.Slug][0]; n > 0 && !whole[c.Slug] {
				parts = append(parts, models.TemplatePart{SubjectID: c.SubjectID, Count: n})
				whole[c.Slug] = true
			}
		}
		if err := model.Update(ctx, &paper, db.Values{"pattern": db.JSON[[]models.TemplatePart]{V: parts}}); err != nil {
			return fmt.Errorf("admission pattern of %s: %w", *paper.Seed, err)
		}
	}

	return nil
}

// seedAdmissionDate adds one exam's dates once, unless staff already typed that exam from the same site.
func seedAdmissionDate(ctx context.Context, s admissionCircularSeed, unitID int64) error {
	done, err := model.Query[models.AuditLog]().WhereEq("action", admissionDateAdded).WhereRaw("changes->>'key' = ?", s.Key).Exists(ctx)
	if err != nil || done {
		return err
	}
	link, err := url.Parse(s.Link)
	if err != nil {
		return err
	}
	c := models.Circular{
		Kind: models.CircularAdmission, TitleEn: s.TitleEn, TitleBn: s.TitleBn, Organisation: s.Organisation,
		Slug: actions.Slugify(s.TitleEn, 80), Details: &s.Details, ExamTime: s.ExamTime, DatesTentative: s.DatesTentative,
		Link: s.Link, Tracks: db.JSON[[]string]{V: s.Tracks}, Published: true,
	}
	if unitID != 0 {
		c.AdmissionUnitID = &unitID
	}
	if c.Deadline, err = time.ParseInLocation("2006-01-02T15:04", s.Deadline, actions.Dhaka); err != nil {
		return err
	}
	for _, d := range []struct {
		to   **time.Time
		from string
	}{{&c.ApplyFrom, s.ApplyFrom}, {&c.AdmitCardOn, s.AdmitCardOn}, {&c.ExamOn, s.ExamOn}, {&c.ResultOn, s.ResultOn}} {
		if d.from == "" {
			continue
		}
		day, err := time.Parse(time.DateOnly, d.from)
		if err != nil {
			return err
		}
		*d.to = &day
	}
	if c.ExamOn == nil {
		return errors.New("an exam date is required")
	}
	typed, err := model.Query[models.Circular]().WhereEq("kind", models.CircularAdmission).WhereEq("exam_on", s.ExamOn).
		WhereLike("link", "%"+link.Host+"%", false).Exists(ctx)
	if err != nil {
		return err
	}
	if !typed {
		if err := model.Create(ctx, &c); err != nil {
			return err
		}
	}

	return model.Create(ctx, &models.AuditLog{
		Action: admissionDateAdded, Changes: &db.JSON[map[string]any]{V: map[string]any{"key": s.Key, "added": !typed}},
	})
}

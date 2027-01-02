package trials

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/models"
)

// byGroup are the levels whose groups are school classes, so a visitor picks Class 4 and not Primary.
var byGroup = map[string]bool{"primary": true, "junior": true}

// Subject is a subject a class studies, with its public page.
type Subject struct {
	Slug      string  `json:"slug"`
	Icon      *string `json:"icon"`
	Name      Name    `json:"name"`
	Questions int     `json:"questions"`
	Href      string  `json:"href"`
}

// Class is one choice on the front page: a school class, or an exam with all its groups.
type Class struct {
	Slug      string    `json:"slug"`
	Level     string    `json:"level"`
	Name      Name      `json:"name"`
	TrackIDs  []int64   `json:"-"`
	Subjects  []Subject `json:"subjects"`
	Questions int       `json:"questions"`
	Chapters  int       `json:"chapters"`
}

type classRow struct {
	Level     string  `db:"level"`
	LevelEn   string  `db:"level_en"`
	LevelBn   string  `db:"level_bn"`
	TrackID   int64   `db:"track_id"`
	Track     string  `db:"track"`
	TrackEn   string  `db:"track_en"`
	TrackBn   string  `db:"track_bn"`
	Subject   string  `db:"subject"`
	SubjectEn string  `db:"subject_en"`
	SubjectBn string  `db:"subject_bn"`
	Icon      *string `db:"icon"`
	Questions int     `db:"questions"`
	Chapters  int     `db:"chapters"`
}

// saved is a class as the cache holds it, with the groups the page does not need.
type saved struct {
	Class
	Tracks []int64 `json:"tracks"`
}

// Classes are the classes and exams with enough published questions to try, youngest first.
func Classes(ctx context.Context) ([]Class, error) {
	list, err := cache.Flexible(ctx, "home:classes", 10*time.Minute, 24*time.Hour, loadClasses)
	if err != nil {
		return nil, fmt.Errorf("load the front page's classes: %w", err)
	}
	classes := make([]Class, len(list))
	for i, s := range list {
		classes[i] = s.Class
		classes[i].TrackIDs = s.Tracks
	}

	return classes, nil
}

// FindClass is the class with this slug, or nil.
func FindClass(ctx context.Context, slug string) (*Class, error) {
	classes, err := Classes(ctx)
	if err != nil {
		return nil, err
	}
	for i := range classes {
		if classes[i].Slug == slug {
			return &classes[i], nil
		}
	}

	return nil, nil
}

func loadClasses(ctx context.Context) ([]saved, error) {
	rows, err := db.Select[classRow](ctx, `select l.slug as level, l.name_en as level_en, l.name_bn as level_bn,
			t.id as track_id, t.slug as track, t.name_en as track_en, t.name_bn as track_bn,
			s.slug as subject, s.name_en as subject_en, s.name_bn as subject_bn, s.icon,
			cast((select count(*) from questions q where q.subject_id = s.id and q.status = ?) as integer) as questions,
			cast((select count(*) from chapters c where c.subject_id = s.id) as integer) as chapters
		from tracks t join levels l on l.id = t.level_id
		join subject_track st on st.track_id = t.id join subjects s on s.id = st.subject_id
		where t.active
		order by case l.slug when 'primary' then 0 when 'junior' then 1 when 'ssc' then 2 when 'hsc' then 3
			when 'admission' then 4 when 'jobs' then 5 else 6 end, l.sort, t.sort, t.id, st.sort`, models.Published)
	if err != nil {
		return nil, err
	}

	var list []saved
	seen := map[string]bool{}
	for _, row := range rows {
		slug, name := row.Level, Name{row.LevelEn, row.LevelBn}
		if byGroup[row.Level] {
			slug, name = row.Track, Name{row.TrackEn, row.TrackBn}
		}
		if len(list) == 0 || list[len(list)-1].Slug != slug {
			list = append(list, saved{Class: Class{Slug: slug, Level: row.Level, Name: name, Subjects: []Subject{}}})
		}
		class := &list[len(list)-1]
		if n := len(class.Tracks); n == 0 || class.Tracks[n-1] != row.TrackID {
			class.Tracks = append(class.Tracks, row.TrackID)
		}
		if key := slug + ":" + row.Subject; row.Questions == 0 || seen[key] {
			continue
		} else {
			seen[key] = true
		}
		class.Questions += row.Questions
		class.Chapters += row.Chapters
		class.Subjects = append(class.Subjects, Subject{
			Slug: row.Subject, Icon: row.Icon, Name: Name{row.SubjectEn, row.SubjectBn}, Questions: row.Questions,
			Href: "/learn/" + row.Level + "/" + row.Track + "/" + row.Subject,
		})
	}

	// A class with a handful of questions would show the same round again and again.
	enough := []saved{}
	for _, class := range list {
		if class.Questions >= 20 {
			enough = append(enough, class)
		}
	}

	return enough, nil
}

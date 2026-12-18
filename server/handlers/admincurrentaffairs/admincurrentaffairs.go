// Package admincurrentaffairs lets the content team open each month's current affairs topic in a job-exam subject;
// they then add its questions in the question editor like any other topic.
package admincurrentaffairs

import (
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Chapter is the name of the chapter that holds a subject's monthly topics.
const Chapter = "Current affairs · সাম্প্রতিক বিষয়াবলি"

var monthsBn = []string{"জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"}

// jobSubjects are the subjects of the job-exam groups, where current affairs belong.
func jobSubjects(r *web.Request) ([]models.Subject, error) {
	return model.Query[models.Subject]().WhereIn("id", db.Table("subject_track").
		Join("tracks", "tracks.id", "=", "subject_track.track_id").
		Join("levels", "levels.id", "=", "tracks.level_id").
		WhereEq("levels.slug", "jobs").Select("subject_track.subject_id")).OrderBy("name_en").Get(r)
}

func Index(r *web.Request) *web.Response {
	subjects, err := jobSubjects(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}
	topics, err := actions.CurrentAffairs(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/CurrentAffairs", inertia.Props{"subjects": subjects, "topics": topics})
}

type Form struct {
	SubjectID int64  `json:"subject_id"`
	Month     string `json:"month"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
		rule.Field(&f.Month, rule.Required, rule.DateFormat("2006-01")),
	)
}

// Store opens the month's topic in the subject, adding the current affairs chapter the first time.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	month, _ := time.Parse("2006-01", form.Month)
	exists, err := model.Query[models.Topic]().WhereEq("month", month).
		WhereIn("chapter_id", model.Query[models.Chapter]().WhereEq("subject_id", form.SubjectID).Select("id")).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("month", "That month is already open in this subject.")
	}

	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", form.SubjectID).WhereEq("name", Chapter).First(r)
	if db.IsNotFound(err) {
		last, err := db.Select[int](r, `select cast(coalesce(max(number), 0) as integer) from chapters where subject_id = ?`, form.SubjectID)
		if err != nil {
			return web.Fail(err)
		}
		chapter = models.Chapter{SubjectID: form.SubjectID, Number: last[0] + 1, Name: Chapter}
		err = model.Create(r, &chapter)
		if err != nil {
			return web.Fail(err)
		}
	} else if err != nil {
		return web.Fail(err)
	}

	topic := models.Topic{ChapterID: chapter.ID, Month: &month, Name: fmt.Sprintf("%s · %s %s", month.Format("January 2006"), monthsBn[month.Month()-1], bnDigits(month.Year()))}
	if err := model.Create(r, &topic); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.current_affairs_added", "topic", topic.ID, map[string]any{"subject_id": form.SubjectID, "month": form.Month}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Month opened. Add its questions in the question editor under "+topic.Name+".")

	return web.Back()
}

func bnDigits(n int) string {
	out := []rune{}
	for _, c := range fmt.Sprint(n) {
		out = append(out, '০'+(c-'0'))
	}

	return string(out)
}

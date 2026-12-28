package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

const (
	// planPerDay is the most new chapters the exam plan puts on one day.
	planPerDay = 4
	// planRest is how many days a chapter that is not strong yet waits before it comes back.
	planRest = 2
	// weakAnswered is how many answers a topic needs before it can be called weak.
	weakAnswered = 5
)

// PlanChapter is a chapter in the exam plan.
type PlanChapter struct {
	ID         int64      `json:"id" db:"id"`
	Name       string     `json:"name" db:"name"`
	SubjectID  int64      `json:"subject_id" db:"subject_id"`
	SubjectEn  string     `json:"subject_en" db:"subject_en"`
	SubjectBn  string     `json:"subject_bn" db:"subject_bn"`
	Importance int        `json:"importance" db:"importance"`
	Level      int        `json:"level" db:"level"`
	LastOn     *time.Time `json:"-" db:"last_on"`
}

// PlanDay is one of the next seven days. Kind is study, revise or exam. Mock adds a mock test, on Fridays.
type PlanDay struct {
	Date     string        `json:"date"`
	Kind     string        `json:"kind"`
	Chapters []PlanChapter `json:"chapters"`
	Mock     bool          `json:"mock"`
}

// WeakTopic is a topic the student gets wrong most.
type WeakTopic struct {
	ID        int64   `json:"id" db:"id"`
	Name      string  `json:"name" db:"name"`
	Chapter   string  `json:"chapter" db:"chapter"`
	SubjectID int64   `json:"subject_id" db:"subject_id"`
	SubjectEn string  `json:"subject_en" db:"subject_en"`
	SubjectBn string  `json:"subject_bn" db:"subject_bn"`
	Score     float64 `json:"score" db:"score"`
}

// ExamPlan is what to study each day until the exam. It is worked out again from the student's own answers every time, so
// a missed day never piles up: what is left spreads over the days that are left.
type ExamPlan struct {
	// ExamOn is empty until there is a date to plan for.
	ExamOn string `json:"exam_on"`
	// Own is true when the student set the date, and else it is the group's first paper, named by PaperEn and PaperBn.
	Own     bool   `json:"own"`
	PaperEn string `json:"paper_en"`
	PaperBn string `json:"paper_bn"`

	DaysLeft int `json:"days_left"`
	Chapters int `json:"chapters"`
	Strong   int `json:"strong"`
	PerDay   int `json:"per_day"`
	// Beyond is how many chapters do not fit before the exam, the least important ones.
	Beyond int `json:"beyond"`

	DoneToday []PlanChapter `json:"done_today"`
	Days      []PlanDay     `json:"days"`
	Weak      []WeakTopic   `json:"weak"`
}

// HasExamPlan reports whether the person may use the exam plan now. Staff need no Plus, as it is not sold to them.
func HasExamPlan(ctx context.Context, cfg settings.Settings, user *models.User) bool {
	paid := user.IsPremium(date.Now(ctx)) || user.IsStaff()

	return cfg.Plans.Student.On && user.LevelSlug() != YoungLevel && settings.Allowed(cfg.Plans.Student.ExamPlan, paid)
}

// ExamPlanOf works out the plan for today and the six days after.
func ExamPlanOf(ctx context.Context, user *models.User) (ExamPlan, error) {
	plan := ExamPlan{DoneToday: []PlanChapter{}, Days: []PlanDay{}, Weak: []WeakTopic{}}
	today := Today(ctx)
	exam, err := planExamDay(ctx, user, today, &plan)
	if err != nil {
		return plan, err
	}
	version := user.Version()
	chapters, err := db.Select[PlanChapter](ctx, `select c.id, `+models.ChapterNameSQL(version, "c")+` as name, s.id as subject_id,
			s.name_en as subject_en, s.name_bn as subject_bn, c.importance, coalesce(m.level, 0) as level, m.last_on
		from subject_track st join tracks t on t.id = st.track_id join subjects s on s.id = st.subject_id
		join chapters c on c.subject_id = s.id
		left join mastery m on m.chapter_id = c.id and m.user_id = ? and m.topic_id is null
		where t.slug = ? and exists (select 1 from questions q where q.chapter_id = c.id and q.status = ? and q.type = ? and `+models.VersionSQL("q")+`)
		order by st.sort, s.id, c.importance desc, c.number, c.id`, user.ID, user.TrackSlug(), models.Published, models.MCQ, version)
	if err != nil {
		return plan, fmt.Errorf("load chapters for exam plan: %w", err)
	}
	plan.Weak, err = db.Select[WeakTopic](ctx, `select tp.id, tp.name, `+models.ChapterNameSQL(version, "c")+` as chapter,
			s.id as subject_id, s.name_en as subject_en, s.name_bn as subject_bn, m.score
		from mastery m join topics tp on tp.id = m.topic_id join chapters c on c.id = m.chapter_id join subjects s on s.id = c.subject_id
		join subject_track st on st.subject_id = s.id join tracks t on t.id = st.track_id and t.slug = ?
		where m.user_id = ? and m.answered >= ? and m.score < 70
			and exists (select 1 from questions q where q.topic_id = tp.id and q.status = ? and q.type = ? and `+models.VersionSQL("q")+`)
		order by m.score, m.answered desc, tp.id limit 5`, user.TrackSlug(), user.ID, weakAnswered, models.Published, models.MCQ, version)
	if err != nil {
		return plan, fmt.Errorf("load weak topics: %w", err)
	}

	plan.Chapters = len(chapters)
	todo := []PlanChapter{}
	for _, c := range chapters {
		if c.Level >= models.Strong {
			plan.Strong++
		} else {
			todo = append(todo, c)
		}
		if c.LastOn != nil && daysBetween(*c.LastOn, today) == 0 {
			plan.DoneToday = append(plan.DoneToday, c)
		}
	}
	if !exam.IsZero() {
		plan.ExamOn, plan.DaysLeft = exam.Format(time.DateOnly), daysBetween(today, exam)
		plan.spread(studyOrder(todo, today), today)
	}

	return plan, nil
}

// planExamDay is the student's own date, or the first paper on the group's routine.
func planExamDay(ctx context.Context, user *models.User, today time.Time, plan *ExamPlan) (time.Time, error) {
	if own := user.Student.ExamOn; own != nil && !own.Before(today) {
		plan.Own = true
		return *own, nil
	}
	papers, err := Routine(ctx, user.TrackSlug())
	if err != nil || len(papers) == 0 {
		return time.Time{}, err
	}
	plan.PaperEn, plan.PaperBn = papers[0].PaperNameEn, papers[0].PaperNameBn

	return DayOf(papers[0].StartsAt), nil
}

// studyOrder mixes the subjects, one chapter from each in turn, the most important chapters of each first. Chapters
// practised in the last days come after the others, and those done today are left for another day.
func studyOrder(todo []PlanChapter, today time.Time) []PlanChapter {
	turn := map[int64]int{}
	type placed struct {
		PlanChapter
		rested bool
		turn   int
	}
	list := []placed{}
	for _, c := range todo {
		idle := planRest + 1
		if c.LastOn != nil {
			idle = daysBetween(*c.LastOn, today)
		}
		if idle == 0 {
			continue
		}
		p := placed{PlanChapter: c, rested: idle > planRest}
		if p.rested {
			p.turn = turn[c.SubjectID]
			turn[c.SubjectID]++
		}
		list = append(list, p)
	}
	slices.SortStableFunc(list, func(a, b placed) int {
		if a.rested != b.rested {
			if a.rested {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.turn, b.turn)
	})
	out := make([]PlanChapter, len(list))
	for i, p := range list {
		out[i] = p.PlanChapter
	}

	return out
}

// spread puts the chapters on the days before the exam and keeps the last seventh, two weeks at most, for revision.
func (p *ExamPlan) spread(queue []PlanChapter, today time.Time) {
	revise := min(p.DaysLeft/7, 14)
	study := max(p.DaysLeft-revise, 0)
	done := len(p.DoneToday)
	if study > 0 && len(queue) > 0 {
		p.PerDay = min((len(queue)+done+study-1)/study, planPerDay)
	}
	// What the student did today counts for today, so finishing early does not bring more work.
	first := max(p.PerDay-done, 0)
	p.Beyond = max(len(queue)-first-p.PerDay*max(study-1, 0), 0)
	for i := range min(p.DaysLeft+1, 7) {
		at := today.AddDate(0, 0, i)
		day := PlanDay{Date: at.Format(time.DateOnly), Kind: "revise", Chapters: []PlanChapter{}, Mock: at.Weekday() == time.Friday}
		from, to := 0, min(first, len(queue))
		if i > 0 {
			from, to = min(first+(i-1)*p.PerDay, len(queue)), min(first+i*p.PerDay, len(queue))
		}
		switch {
		case i == p.DaysLeft:
			day.Kind, day.Mock = "exam", false
		case i < study && (from < to || i == 0 && done > 0):
			day.Kind, day.Chapters = "study", queue[from:to]
		}
		p.Days = append(p.Days, day)
	}
}

// SetExamDay saves the date a student studies for; nil goes back to the group's routine.
func SetExamDay(ctx context.Context, user *models.User, day *time.Time) error {
	return model.Update(ctx, user.Student, db.Values{"exam_on": day})
}

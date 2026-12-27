package actions

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// ActivityDay is one Bangladesh day of a student. Minutes is an estimate, see studyMinutes.
type ActivityDay struct {
	Day     time.Time `json:"day" db:"day"`
	Answers int       `json:"answers" db:"answers"`
	Right   int       `json:"right" db:"right_ones"`
	Wrong   int       `json:"wrong" db:"wrong_ones"`
	Minutes int       `json:"minutes" db:"-"`
	XP      int       `json:"xp" db:"-"`
}

// ActivityPart is how a student did in one subject or chapter. Marked leaves out answers of tests that are not over.
type ActivityPart struct {
	NameEn  string  `json:"name_en" db:"name_en"`
	NameBn  string  `json:"name_bn" db:"name_bn"`
	Chapter *string `json:"chapter" db:"chapter"`
	Answers int     `json:"answers" db:"answers"`
	Marked  int     `json:"marked" db:"marked"`
	Right   int     `json:"right" db:"right_ones"`
}

// ActivityArea is a district or division a student was in, by their internet address.
type ActivityArea struct {
	Area   string    `json:"area" db:"area"`
	Days   int       `json:"days" db:"days"`
	LastAt time.Time `json:"last_at" db:"last_at"`
}

// Activity is what a student did between two Bangladesh days, both included.
type Activity struct {
	Days []ActivityDay `json:"days"`
	// Hours are the answers given in each hour of the day, from midnight in Bangladesh.
	Hours    [24]int        `json:"hours"`
	Subjects []ActivityPart `json:"subjects"`
	// Weak are the chapters with the lowest share of right answers.
	Weak  []ActivityPart `json:"weak"`
	Areas []ActivityArea `json:"areas"`
}

const (
	// restAfter is the longest pause between two things a student did that still counts as studying.
	restAfter = 10 * time.Minute
	// weakAfter is how many marked answers a chapter needs before it can count as weak.
	weakAfter = 5
	weakMost  = 5
)

// momentsSQL is every moment the student is known to have done something. Each of its six parts takes the student, the start and the end.
const momentsSQL = `select aa.answered_at as at from attempt_answers aa join attempts a on a.id = aa.attempt_id
		where a.user_id = ? and aa.answered_at >= ? and aa.answered_at < ?
	union all select started_at from attempts where user_id = ? and started_at >= ? and started_at < ?
	union all select submitted_at from attempts where user_id = ? and submitted_at >= ? and submitted_at < ?
	union all select created_at from tutor_messages where role = 'user' and user_id = ? and created_at >= ? and created_at < ?
	union all select created_at from cq_answers where user_id = ? and created_at >= ? and created_at < ?
	union all select visited_at from page_visits where user_id = ? and visited_at >= ? and visited_at < ?`

// ActivityOf gathers a student's days, hours, subjects and areas from one Bangladesh day to another.
func ActivityOf(ctx context.Context, userID int64, from, to time.Time) (Activity, error) {
	start, end := startOf(from), startOf(to.AddDate(0, 0, 1))
	out := Activity{Days: []ActivityDay{}}

	byDay, err := db.Select[ActivityDay](ctx, `select cast(aa.answered_at + interval '6 hours' as date) as day,
			cast(count(*) as integer) as answers, cast(count(*) filter (where aa.is_correct) as integer) as right_ones,
			cast(count(*) filter (where not aa.is_correct) as integer) as wrong_ones
		from attempt_answers aa join attempts a on a.id = aa.attempt_id
		where a.user_id = ? and aa.answered_at >= ? and aa.answered_at < ? group by 1`, userID, start, end)
	if err != nil {
		return out, fmt.Errorf("activity days: %w", err)
	}
	xp, err := db.Select[struct {
		Day    time.Time `db:"day"`
		Points int       `db:"points"`
	}](ctx, `select day, cast(sum(points) as integer) as points from xp_events where user_id = ? and day >= ? and day <= ? group by day`,
		userID, from, to)
	if err != nil {
		return out, fmt.Errorf("activity xp: %w", err)
	}
	var args []any
	for range 6 {
		args = append(args, userID, start, end)
	}
	moments, err := db.Select[time.Time](ctx, momentsSQL+" order by at", args...)
	if err != nil {
		return out, fmt.Errorf("activity moments: %w", err)
	}

	days := map[time.Time]ActivityDay{}
	for _, d := range byDay {
		days[DayOf(d.Day)] = d
	}
	for _, x := range xp {
		d := days[DayOf(x.Day)]
		d.XP = x.Points
		days[DayOf(x.Day)] = d
	}
	for day, minutes := range studyMinutes(moments) {
		d := days[day]
		d.Minutes = minutes
		days[day] = d
	}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		d := days[day]
		d.Day = day
		out.Days = append(out.Days, d)
	}

	hours, err := db.Select[struct {
		Hour    int `db:"hour"`
		Answers int `db:"answers"`
	}](ctx, `select cast(extract(hour from aa.answered_at + interval '6 hours') as integer) as hour, cast(count(*) as integer) as answers
		from attempt_answers aa join attempts a on a.id = aa.attempt_id
		where a.user_id = ? and aa.answered_at >= ? and aa.answered_at < ? group by 1`, userID, start, end)
	if err != nil {
		return out, fmt.Errorf("activity hours: %w", err)
	}
	for _, h := range hours {
		out.Hours[h.Hour] = h.Answers
	}

	const parts = `cast(count(*) as integer) as answers, cast(count(aa.is_correct) as integer) as marked,
			cast(count(*) filter (where aa.is_correct) as integer) as right_ones
		from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
		join subjects s on s.id = q.subject_id`
	const within = ` where a.user_id = ? and aa.answered_at >= ? and aa.answered_at < ?`
	out.Subjects, err = db.Select[ActivityPart](ctx, `select s.name_en, s.name_bn, null as chapter, `+parts+within+`
		group by s.id order by answers desc, s.id`, userID, start, end)
	if err != nil {
		return out, fmt.Errorf("activity subjects: %w", err)
	}
	out.Weak, err = db.Select[ActivityPart](ctx, `select s.name_en, s.name_bn, c.name as chapter, `+parts+`
		join chapters c on c.id = q.chapter_id`+within+` group by s.id, c.id
		having count(aa.is_correct) >= ? and count(*) filter (where aa.is_correct) < count(aa.is_correct)
		order by cast(count(*) filter (where aa.is_correct) as float) / count(aa.is_correct), answers desc, c.id limit ?`,
		userID, start, end, weakAfter, weakMost)
	if err != nil {
		return out, fmt.Errorf("activity chapters: %w", err)
	}
	out.Areas, err = db.Select[ActivityArea](ctx, `select area, cast(count(distinct cast(visited_at + interval '6 hours' as date)) as integer) as days,
			max(visited_at) as last_at
		from page_visits where area is not null and user_id = ? and visited_at >= ? and visited_at < ?
		group by area order by days desc, last_at desc`, userID, start, end)
	if err != nil {
		return out, fmt.Errorf("activity areas: %w", err)
	}

	return out, nil
}

// studyMinutes estimates the minutes studied on each Bangladesh day from moments in order: the time between two of them
// counts unless the student rested longer than restAfter, and every sitting counts for a minute at least.
func studyMinutes(moments []time.Time) map[time.Time]int {
	studied := map[time.Time]time.Duration{}
	for i, at := range moments {
		day := DayOf(at)
		if i > 0 && DayOf(moments[i-1]).Equal(day) {
			if gap := at.Sub(moments[i-1]); gap <= restAfter {
				studied[day] += gap
				continue
			}
		}
		studied[day] += time.Minute
	}
	minutes := map[time.Time]int{}
	for day, d := range studied {
		minutes[day] = int(d.Round(time.Minute) / time.Minute)
	}

	return minutes
}

// The kinds of log line whose title is a code that needs a name.
const (
	LogLevel = "level"
	LogPage  = "page"
)

// LogLine is one thing a student did. What they wrote, to the AI, a teacher or support, is not in it.
type LogLine struct {
	At time.Time `json:"at" db:"at"`
	// Until is when the last of several things on one line happened.
	Until   *time.Time `json:"until" db:"until"`
	Kind    string     `json:"kind" db:"kind"`
	Title   *string    `json:"title" db:"title"`
	NameEn  *string    `json:"name_en" db:"name_en"`
	NameBn  *string    `json:"name_bn" db:"name_bn"`
	Chapter *string    `json:"chapter" db:"chapter"`
	// Count is how many questions, Marked how many of them are marked, and Right how many are right.
	Count  int     `json:"count" db:"n"`
	Marked int     `json:"marked" db:"marked"`
	Right  int     `json:"right" db:"right_ones"`
	Area   *string `json:"area" db:"area"`
	// LabelEn and LabelBn name the page that was opened or the level that was reached.
	LabelEn string `json:"label_en" db:"-"`
	LabelBn string `json:"label_bn" db:"-"`
}

// logQueries each take the student and the start and end of the time asked for. Their columns are those of LogLine.
var logQueries = []string{
	`select started_at as at, null as until, 'started' as kind, title, null as name_en, null as name_bn, null as chapter,
		total as n, 0 as marked, 0 as right_ones, null as area
		from attempts where user_id = ? and started_at >= ? and started_at < ?`,
	`select min(aa.answered_at) as at, max(aa.answered_at) as until, 'answered' as kind, a.title, s.name_en, s.name_bn,
		case when count(distinct q.chapter_id) = 1 then max(c.name) end as chapter, cast(count(*) as integer) as n,
		cast(count(aa.is_correct) as integer) as marked, cast(count(*) filter (where aa.is_correct) as integer) as right_ones, null as area
		from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
		join subjects s on s.id = q.subject_id left join chapters c on c.id = q.chapter_id
		where a.user_id = ? and aa.answered_at >= ? and aa.answered_at < ?
		group by a.id, s.id, cast(aa.answered_at + interval '6 hours' as date)`,
	`select submitted_at as at, null as until, 'submitted' as kind, title, null as name_en, null as name_bn, null as chapter,
		total as n, total as marked, correct as right_ones, null as area
		from attempts where user_id = ? and submitted_at >= ? and submitted_at < ?`,
	simpleLog("finished_at", "dose", "daily_sessions", ""),
	`select min(created_at) as at, max(created_at) as until, 'tutor' as kind, null as title, null as name_en, null as name_bn,
		null as chapter, cast(count(*) as integer) as n, 0 as marked, 0 as right_ones, null as area
		from tutor_messages where role = 'user' and user_id = ? and created_at >= ? and created_at < ?
		group by chat_id, date_trunc('hour', created_at)`,
	simpleLog("created_at", "written", "cq_answers", "question_id"),
	simpleLog("created_at", "photo", "snaps", ""),
	simpleLog("created_at", "ielts_writing", "ielts_writings", ""),
	simpleLog("created_at", "ielts_speaking", "ielts_speakings", ""),
	simpleLog("created_at", "asked", "board_questions", ""),
	simpleLog("created_at", "bookmark", "bookmarks", "question_id"),
	simpleLog("created_at", "report", "reports", "question_id"),
	simpleLog("created_at", "support", "support_tickets", ""),
	`select x.created_at as at, null as until, 'level' as kind, split_part(x.ref, ':', 3) as title, s.name_en, s.name_bn, c.name as chapter,
		0 as n, 0 as marked, 0 as right_ones, null as area
		from xp_events x join chapters c on cast(c.id as text) = split_part(x.ref, ':', 2) join subjects s on s.id = c.subject_id
		where x.kind = 'level' and x.user_id = ? and x.created_at >= ? and x.created_at < ?`,
	`select v.visited_at as at, null as until, 'page' as kind, v.page as title, s.name_en, s.name_bn, c.name as chapter,
		0 as n, 0 as marked, 0 as right_ones, v.area
		from page_visits v left join subjects s on s.id = v.subject_id left join chapters c on c.id = v.chapter_id
		where v.page is not null and v.user_id = ? and v.visited_at >= ? and v.visited_at < ?`,
	`select created_at as at, null as until, 'joined' as kind, null as title, null as name_en, null as name_bn, null as chapter,
		0 as n, 0 as marked, 0 as right_ones, null as area
		from users where id = ? and created_at >= ? and created_at < ?`,
}

// simpleLog is a query for things that need no words of their own, with the subject and chapter of their question.
func simpleLog(at, kind, table, question string) string {
	names, join := "null as name_en, null as name_bn, null as chapter", ""
	if question != "" {
		names = "s.name_en, s.name_bn, c.name as chapter"
		join = " left join questions q on q.id = x." + question + " left join subjects s on s.id = q.subject_id left join chapters c on c.id = q.chapter_id"
	}

	return `select x.` + at + ` as at, null as until, '` + kind + `' as kind, null as title, ` + names + `,
		0 as n, 0 as marked, 0 as right_ones, null as area from ` + table + ` x` + join + `
		where x.user_id = ? and x.` + at + ` >= ? and x.` + at + ` < ?`
}

// ActivityLog lists what a student did between two Bangladesh days, both included, in the order it happened.
func ActivityLog(ctx context.Context, userID int64, from, to time.Time) ([]LogLine, error) {
	start, end := startOf(from), startOf(to.AddDate(0, 0, 1))
	log := []LogLine{}
	for _, query := range logQueries {
		lines, err := db.Select[LogLine](ctx, query, userID, start, end)
		if err != nil {
			return nil, fmt.Errorf("activity log: %w", err)
		}
		log = append(log, lines...)
	}
	for i, line := range log {
		var label [2]string
		switch {
		case line.Title == nil:
		case line.Kind == LogPage:
			label = PageNames[*line.Title]
		case line.Kind == LogLevel:
			label = levelName(*line.Title)
		}
		log[i].LabelEn, log[i].LabelBn = label[0], label[1]
	}
	slices.SortStableFunc(log, func(a, b LogLine) int { return a.At.Compare(b.At) })

	return log, nil
}

// StudentTotals is one student's line in the list of active students.
type StudentTotals struct {
	UserID  int64   `json:"-" db:"user_id"`
	Days    int     `json:"days" db:"days"`
	Answers int     `json:"answers" db:"answers"`
	Marked  int     `json:"marked" db:"marked"`
	Right   int     `json:"right" db:"right_ones"`
	Area    *string `json:"area" db:"area"`
}

// ActiveSQL is the condition that a user in column answered a question or opened a page in a time. It takes the start and
// the end twice.
func ActiveSQL(column string) string {
	return "(exists (select 1 from attempts a join attempt_answers aa on aa.attempt_id = a.id where a.user_id = " + column +
		" and aa.answered_at >= ? and aa.answered_at < ?) or exists (select 1 from page_visits v where v.user_id = " + column +
		" and v.visited_at >= ? and v.visited_at < ?))"
}

// Span is the time from the start of one Bangladesh day to the end of another, as the database stores it.
func Span(from, to time.Time) (time.Time, time.Time) {
	return startOf(from), startOf(to.AddDate(0, 0, 1))
}

// TotalsOf counts what each of these students did between two Bangladesh days, both included.
func TotalsOf(ctx context.Context, userIDs []int64, from, to time.Time) (map[int64]StudentTotals, error) {
	out := map[int64]StudentTotals{}
	if len(userIDs) == 0 {
		return out, nil
	}
	start, end := Span(from, to)
	rows, err := db.Select[StudentTotals](ctx, `select u.id as user_id,
			(select cast(count(distinct cast(t.at + interval '6 hours' as date)) as integer) from (
				select aa.answered_at as at from attempts a join attempt_answers aa on aa.attempt_id = a.id
					where a.user_id = u.id and aa.answered_at >= ? and aa.answered_at < ?
				union all select v.visited_at from page_visits v where v.user_id = u.id and v.visited_at >= ? and v.visited_at < ?) t) as days,
			coalesce(x.answers, 0) as answers, coalesce(x.marked, 0) as marked, coalesce(x.right_ones, 0) as right_ones,
			(select v.area from page_visits v where v.user_id = u.id and v.area is not null and v.visited_at >= ? and v.visited_at < ?
				order by v.visited_at desc limit 1) as area
		from users u left join lateral (select cast(count(*) as integer) as answers, cast(count(aa.is_correct) as integer) as marked,
				cast(count(*) filter (where aa.is_correct) as integer) as right_ones
			from attempts a join attempt_answers aa on aa.attempt_id = a.id
			where a.user_id = u.id and aa.answered_at >= ? and aa.answered_at < ?) x on true
		where u.id = any(?)`, start, end, start, end, start, end, start, end, userIDs)
	if err != nil {
		return nil, fmt.Errorf("student totals: %w", err)
	}
	for _, row := range rows {
		out[row.UserID] = row
	}

	return out, nil
}

// levelName is a mastery level in English and Bangla, by the number at the end of an XP event's ref.
func levelName(level string) [2]string {
	if n, err := strconv.Atoi(level); err == nil && n >= 0 && n < len(models.LevelNames) {
		return models.LevelNames[n]
	}

	return [2]string{}
}

package actions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// PoolChapter is how well stocked one chapter is.
type PoolChapter struct {
	ID        int64  `json:"id" db:"id"`
	SubjectID int64  `json:"subject_id" db:"subject_id"`
	Subject   string `json:"subject" db:"subject"`
	Number    int    `json:"number" db:"number"`
	Name      string `json:"name" db:"name"`
	// MCQ and CQ are the questions students can get; the Waiting ones are with a reviewer.
	MCQ        int `json:"mcq" db:"mcq"`
	MCQWaiting int `json:"mcq_waiting" db:"mcq_waiting"`
	CQ         int `json:"cq" db:"cq"`
	CQWaiting  int `json:"cq_waiting" db:"cq_waiting"`
	// Seen is the most questions that one recent student of the chapter has met.
	Seen int `json:"seen" db:"seen"`
	// Students is how many students have the subject in their class or group.
	Students int `json:"students" db:"students"`
	// Text tells whether the chapter has a saved text, which the AI asks from first.
	Text bool `json:"text" db:"text"`
	// Pages tells whether the chapter's pages in the textbook are known, so the AI can read them when there is no text.
	Pages bool `json:"pages" db:"pages"`
	// Book is how far the AI is with reading those pages: queued, running, done, failed, or empty when it never began.
	Book string `json:"book" db:"book"`
	// BookError is why the last reading failed.
	BookError string `json:"book_error" db:"book_error"`
	// MCQGoal and CQGoal are how many the chapter should have now.
	MCQGoal int `json:"mcq_goal" db:"-"`
	CQGoal  int `json:"cq_goal" db:"-"`
}

// MissingMCQ and MissingCQ are the questions still to write; ones waiting for a reviewer count as written.
func (c PoolChapter) MissingMCQ() int { return max(0, c.MCQGoal-c.MCQ-c.MCQWaiting) }
func (c PoolChapter) MissingCQ() int  { return max(0, c.CQGoal-c.CQ-c.CQWaiting) }

// Facts reports whether there is anything for the AI to ask from.
func (c PoolChapter) Facts() bool { return c.Text || c.Book == string(models.BatchDone) }

// recentDays is how long a student's practice in a chapter keeps its pool growing ahead of them.
const recentDays = 14

// PoolChapters reports the stock of every chapter of the subjects with these slugs. A question counts when students
// of the Bangla version, the default, see it.
func PoolChapters(ctx context.Context, slugs []string, p settings.Pool) ([]PoolChapter, error) {
	if len(slugs) == 0 {
		return []PoolChapter{}, nil
	}
	rows, err := db.Select[PoolChapter](ctx, `with wanted as (select id from subjects where slug = any(cast(? as text[]))
		), counts as (
			select q.chapter_id,
				count(*) filter (where q.type = 'mcq' and q.status = 'published') as mcq,
				count(*) filter (where q.type = 'mcq' and q.status = 'review') as mcq_waiting,
				count(*) filter (where q.type = 'cq' and q.status = 'published') as cq,
				count(*) filter (where q.type = 'cq' and q.status = 'review') as cq_waiting
			from questions q where q.subject_id in (select id from wanted) and q.merged_into is null and `+models.VersionSQL("q")+` group by q.chapter_id
		), met as (
			select q.chapter_id, a.user_id, count(distinct q.id) as n
			from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
			where q.subject_id in (select id from wanted) and q.type = 'mcq' and q.status = 'published'
			group by q.chapter_id, a.user_id having max(a.created_at) >= ?
		), keenest as (select chapter_id, max(n) as n from met group by chapter_id
		), learners as (
			select st.subject_id, count(*) as n
			from students p join tracks t on t.slug = p.track join subject_track st on st.track_id = t.id
			group by st.subject_id)
		select c.id, c.subject_id, s.slug as subject, c.number, `+models.ChapterNameSQL(models.BanglaVersion, "c")+` as name,
			cast(coalesce(n.mcq, 0) as integer) as mcq, cast(coalesce(n.mcq_waiting, 0) as integer) as mcq_waiting,
			cast(coalesce(n.cq, 0) as integer) as cq, cast(coalesce(n.cq_waiting, 0) as integer) as cq_waiting,
			cast(coalesce(k.n, 0) as integer) as seen, cast(coalesce(l.n, 0) as integer) as students,
			exists (select 1 from chapter_readings r where r.chapter_id = c.id and not r.by_ai) as text,
			(coalesce(s.book_bn, '') like ? and c.book_bn_to is not null
				or s.one_version and coalesce(s.book_en, '') like ? and coalesce(c.book_en_to, c.book_bn_to) is not null) as pages,
			coalesce(b.status, '') as book, coalesce(b.error, '') as book_error
		from chapters c join subjects s on s.id = c.subject_id
		left join counts n on n.chapter_id = c.id left join keenest k on k.chapter_id = c.id
		left join chapter_notes b on b.chapter_id = c.id left join learners l on l.subject_id = s.id
		where s.id in (select id from wanted) order by s.sort, s.id, c.number`,
		slugs, models.BanglaVersion, date.Now(ctx).AddDate(0, 0, -recentDays), driveBook, driveBook)
	if err != nil {
		return nil, fmt.Errorf("load question pools: %w", err)
	}
	for i := range rows {
		rows[i].MCQGoal = PoolGoal(p, rows[i].Seen)
		// A maths paper's creative questions have three parts full of formulas, which the pools cannot write yet.
		if !strings.Contains(rows[i].Subject, "math") {
			rows[i].CQGoal = p.CQ
		}
	}

	return rows, nil
}

// lostAfter is how long work may stay unfinished before its job counts as lost.
const lostAfter = 2 * time.Hour

// PoolWork is what the AI is doing for one chapter, or how that ended.
type PoolWork struct {
	ChapterID int64 `json:"chapter_id" db:"chapter_id"`
	// Subject, Number and Chapter name the chapter.
	Subject string `json:"subject" db:"subject"`
	Number  int    `json:"number" db:"number"`
	Chapter string `json:"chapter" db:"chapter"`
	// Kind is "book" for reading the chapter's pages, else the type of question being written.
	Kind   string               `json:"kind" db:"kind"`
	Status models.AIBatchStatus `json:"status" db:"status"`
	// Done of Total counts the pages read or the questions saved.
	Done  int       `json:"done" db:"done"`
	Total int       `json:"total" db:"total"`
	Error string    `json:"error" db:"error"`
	At    time.Time `json:"at" db:"at"`
}

// PoolWorkToday is the last reading and the last writing of each type for every chapter that had one within a day, the
// newest first. It is cheap enough to ask for every few seconds.
func PoolWorkToday(ctx context.Context) ([]PoolWork, error) {
	now := date.Now(ctx)
	day := now.AddDate(0, 0, -1)
	work, err := db.Select[PoolWork](ctx, `select w.*, s.name_en as subject, c.number, `+models.ChapterNameSQL(models.BanglaVersion, "c")+` as chapter from (
		select chapter_id, 'book' as kind, status,
			greatest(read_to - from_page + 1, 0) as done, to_page - from_page + 1 as total, coalesce(error, '') as error, updated_at as at
		from chapter_notes where updated_at >= ?
		union all
		select * from (select distinct on (chapter_id, type) chapter_id, type as kind, status, saved as done, count as total,
				coalesce(error, '') as error, coalesce(finished_at, started_at, created_at) as at
			from ai_batches where created_at >= ? order by chapter_id, type, id desc) b
		) w join chapters c on c.id = w.chapter_id join subjects s on s.id = c.subject_id
		order by at desc, chapter_id, kind`, day, day)
	if err != nil {
		return nil, fmt.Errorf("load the pools' work: %w", err)
	}
	for i, w := range work {
		if (w.Status == models.BatchQueued || w.Status == models.BatchRunning) && w.At.Before(now.Add(-lostAfter)) {
			work[i].Status, work[i].Error = models.BatchFailed, "It stopped before it was finished."
		}
	}

	return work, nil
}

// driveBook matches the address of a textbook whose pages can be read.
const driveBook = "https://drive.google.com/file/d/%"

// PoolGoal is how many multiple-choice questions a chapter should have when its keenest student has met seen of them.
func PoolGoal(p settings.Pool, seen int) int {
	return min(max(p.MCQ, seen+p.Ahead), max(p.Most, p.MCQ))
}

// PoolOrder asks for some questions of one type for a chapter.
type PoolOrder struct {
	ChapterID int64
	Type      models.QuestionType
	Count     int
}

// Largest orders: each stays well inside a job's time limit, and a later one asks for the rest.
const (
	poolMCQs = 20
	poolCQs  = 5
)

// scarce is the number of questions under which a chapter counts as empty: too few for one set.
const scarce = 10

// neededFirst puts chapters that have students before ones that have none, and among each, ones too short for a single set
// before the rest, by how many students they have. The others follow by how few questions they hold.
func neededFirst(a, b PoolChapter) int {
	short := func(c PoolChapter) bool { return c.MCQ+c.MCQWaiting < scarce }
	first := func(x, y bool) int {
		switch {
		case x == y:
			return 0
		case x:
			return -1
		}

		return 1
	}
	if c := cmp.Or(first(a.Students > 0, b.Students > 0), first(short(a), short(b))); c != 0 {
		return c
	}
	if short(a) {
		return cmp.Or(b.Students-a.Students, a.MCQ+a.MCQWaiting-b.MCQ-b.MCQWaiting)
	}

	return cmp.Or(a.MCQ+a.MCQWaiting-b.MCQ-b.MCQWaiting, b.Students-a.Students)
}

// PlanPools lists what the subjects switched on still need, the chapters students need most first. A chapter that is being
// written now, or whose last try failed within six hours, waits. One the AI has nothing to ask from is left out: asked from
// its name alone, it strays from the book.
func PlanPools(ctx context.Context, limit int) ([]PoolOrder, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(cfg.Pool.Subjects) == 0 || limit <= 0 {
		return nil, nil
	}
	client, err := services.AI(ctx)
	if err != nil || !client.Can(ai.PartPoolWrite, ai.PartPoolCheck) {
		return nil, err
	}
	if over, err := PoolOverBudget(ctx, client, cfg.Pool, ai.PartPoolWrite, ai.PartPoolCheck); err != nil || over {
		return nil, err
	}
	if client.Uses(onGroq, ai.PartPoolWrite, ai.PartPoolCheck) {
		if spent, err := PoolDaySpent(ctx, cfg.Pool); err != nil || spent {
			return nil, err
		}
	}
	chapters, err := PoolChapters(ctx, cfg.Pool.Subjects, cfg.Pool)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	busy, err := db.Select[string](ctx, `select distinct chapter_id || ':' || type from ai_batches
		where (status in ('queued', 'running') and created_at >= ?) or (status = 'failed' and created_at >= ?)`,
		now.Add(-lostAfter), now.Add(-6*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("load running batches: %w", err)
	}

	var orders []PoolOrder
	slices.SortStableFunc(chapters, neededFirst)
	add := func(c PoolChapter, t models.QuestionType, count int) {
		if count > 0 && len(orders) < limit && !slices.Contains(busy, fmt.Sprintf("%d:%s", c.ID, t)) {
			orders = append(orders, PoolOrder{c.ID, t, count})
		}
	}
	for _, c := range chapters {
		if !c.Facts() {
			continue
		}
		add(c, models.MCQ, min(c.MissingMCQ(), poolMCQs))
		add(c, models.CQ, min(c.MissingCQ(), poolCQs))
	}

	return orders, nil
}

// NextBookChapter is the next chapter of the subjects switched on whose textbook pages the AI should read, or nil. One is
// read at a time, a book's chapters after each other, so each book is downloaded once. One that failed waits six hours,
// and one whose job was lost two.
func NextBookChapter(ctx context.Context) (*models.Chapter, error) {
	cfg, err := settings.Get(ctx)
	if err != nil || len(cfg.Pool.Subjects) == 0 {
		return nil, err
	}
	client, err := services.AI(ctx)
	if err != nil || !client.ReadsBooks() {
		return nil, err
	}
	if over, err := PoolOverBudget(ctx, client, cfg.Pool); err != nil || over {
		return nil, err
	}
	now := date.Now(ctx)
	notes, err := db.Select[struct {
		ChapterID int64 `db:"chapter_id"`
		Failed    bool  `db:"failed"`
	}](ctx, `select chapter_id, status = 'failed' as failed from chapter_notes
		where (status in ('queued', 'running') and updated_at >= ?) or (status = 'failed' and updated_at >= ?)`,
		now.Add(-lostAfter), now.Add(-6*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("load chapters being read: %w", err)
	}
	wait := map[int64]bool{}
	for _, n := range notes {
		if !n.Failed {
			return nil, nil
		}
		wait[n.ChapterID] = true
	}
	chapters, err := PoolChapters(ctx, cfg.Pool.Subjects, cfg.Pool)
	if err != nil {
		return nil, err
	}
	// The subjects with the most students are read first, each book's chapters after each other.
	slices.SortStableFunc(chapters, func(a, b PoolChapter) int { return b.Students - a.Students })
	for _, c := range chapters {
		if c.Facts() || !c.Pages || wait[c.ID] || c.MissingMCQ()+c.MissingCQ() == 0 {
			continue
		}
		chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		if chapter.QuestionPages(*chapter.Subject) != nil {
			return &chapter, nil
		}
	}

	return nil, nil
}

// PoolMonthTokens is what filling pools and writing lessons used this month.
func PoolMonthTokens(ctx context.Context) (int, error) {
	now := date.Now(ctx)

	return poolTokensSince(ctx, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), ai.PoolRead, ai.PoolWrite, ai.PoolExamine, ai.PackCheck, ai.PackExplain, ai.LessonWrite)
}

// The providers whose limits pools share with students. What pools use of another service does not count there.
var (
	onGroq   = []string{settings.Groq}
	onTokens = []string{settings.Groq, settings.Gemini}
)

func poolTokensSince(ctx context.Context, start time.Time, purposes ...string) (int, error) {
	used, err := model.Query[models.AIRequest]().WhereIn("purpose", purposes).WhereIn("provider", onTokens).
		WhereGe("created_at", start).Sum[*int64](ctx, "tokens")
	if err != nil || used == nil {
		return 0, err
	}

	return int(*used), nil
}

// PoolOverBudget reports whether pools must stop for this month, by their own cap or the site's. With parts, it is about
// the services that do those.
func PoolOverBudget(ctx context.Context, client *ai.Client, p settings.Pool, parts ...string) (bool, error) {
	if len(parts) == 0 {
		if over, err := client.OverBudget(ctx); err != nil || over {
			return over, err
		}
	}
	for _, part := range parts {
		if open, err := client.OpenFor(ctx, part); err != nil || !open {
			return true, err
		}
	}
	if p.MonthlyTokens <= 0 || len(parts) > 0 && !client.Uses(onTokens, parts...) {
		return false, nil
	}
	used, err := PoolMonthTokens(ctx)

	return used >= p.MonthlyTokens, err
}

// ErrPoolDay means pools have used their share of the day.
var ErrPoolDay = errors.New("the pools' share of today's AI tokens is used up: they go on when it frees up")

// dayPurposes count towards the tokens a day of pools. Reading textbooks is left out: Gemini does it, and the limit a day
// that students share is Groq's.
var dayPurposes = []string{ai.PoolWrite, ai.PoolExamine, ai.PackCheck, ai.PackExplain, ai.PaperRead}

// PoolDaySpent reports whether the work done ahead of time must stop for today, looking up board papers included. While
// questions wait that staff sent to the AI, it leaves them the last quarter of the day's tokens, or they would hardly get a
// turn.
func PoolDaySpent(ctx context.Context, p settings.Pool) (bool, error) {
	if p.DailyTokens <= 0 {
		return false, nil
	}
	waiting, err := AnswersWait(ctx)
	if err != nil {
		return false, err
	}
	share := p.DailyTokens
	if waiting {
		share -= share / 4
	}

	return daySpent(ctx, share)
}

func daySpent(ctx context.Context, share int) (bool, error) {
	used, err := poolTokensSince(ctx, date.Now(ctx).Add(-24*time.Hour), dayPurposes...)

	return used >= share, err
}

// CheckDaySpent reports whether checking the questions of packs has used its share of the day: half of what pools may use, so
// the AI still writes for chapters that have nothing, or all of it when it writes for no subject.
func CheckDaySpent(ctx context.Context, client *ai.Client, p settings.Pool) (bool, error) {
	if p.DailyTokens <= 0 || !client.Uses(onGroq, ai.PartPacks) {
		return false, nil
	}
	share := p.DailyTokens
	if len(p.Subjects) > 0 {
		share /= 2
	}
	used, err := poolTokensSince(ctx, date.Now(ctx).Add(-24*time.Hour), ai.PackCheck)

	return used >= share, err
}

// ExplainDaySpent reports whether explaining the questions of packs has used its share of the day: a quarter of what pools
// may use.
func ExplainDaySpent(ctx context.Context, client *ai.Client, p settings.Pool) (bool, error) {
	if p.DailyTokens <= 0 || !client.Uses(onGroq, ai.PartExplain) {
		return false, nil
	}
	used, err := poolTokensSince(ctx, date.Now(ctx).Add(-24*time.Hour), ai.PackExplain)

	return used >= p.DailyTokens/4, err
}

// studentsFirst is the longest one round of a pool holds back for students, who share its AI limit.
const studentsFirst = 2 * time.Minute

// PoolTurn returns once a pool may ask the AI for its next questions: while a student waits for an AI set, it holds back.
// It stops for an hour once Groq's own limit for the day is used up, so what frees up goes to students.
func PoolTurn(ctx context.Context, p settings.Pool) error {
	if full, err := GroqDayFull(ctx); err != nil || full {
		return cmp.Or(err, ErrPoolDay)
	}
	if spent, err := PoolDaySpent(ctx, p); err != nil || spent {
		return cmp.Or(err, ErrPoolDay)
	}

	return letStudentsFirst(ctx)
}

// PartTurn is PoolTurn for some parts of the site. Work that Groq has no share in does not wait for Groq's limits.
func PartTurn(ctx context.Context, client *ai.Client, p settings.Pool, parts ...string) error {
	if client.Uses(onGroq, parts...) {
		return PoolTurn(ctx, p)
	}

	return letStudentsFirst(ctx)
}

// GroqDayFull reports whether Groq refused a request in the last hour because its own limit for a day is used up. All that
// uses the same Groq account counts there, also outside this site.
func GroqDayFull(ctx context.Context) (bool, error) {
	return model.Query[models.AIRequest]().WhereEq("provider", "groq").WhereEq("ok", false).
		WhereGe("created_at", date.Now(ctx).Add(-time.Hour)).WhereRaw("purpose not like ?", "%_own_key").
		WhereRaw("error like ?", "%per day%").Exists(ctx)
}

// AnswerTurn is PoolTurn for the questions staff sent to the AI, which may use all of the day's tokens.
func AnswerTurn(ctx context.Context, client *ai.Client, p settings.Pool) error {
	if p.DailyTokens > 0 && client.Uses(onGroq, ai.PartFixFirst, ai.PartFixSecond) {
		if spent, err := daySpent(ctx, p.DailyTokens); err != nil || spent {
			return cmp.Or(err, ErrPoolDay)
		}
	}

	return letStudentsFirst(ctx)
}

func letStudentsFirst(ctx context.Context) error {
	for waited := time.Duration(0); waited < studentsFirst; waited += 5 * time.Second {
		busy, err := model.Query[models.Attempt]().WhereEq("ai_status", models.AIPending).
			WhereGe("created_at", date.Now(ctx).Add(-SetLongest)).Exists(ctx)
		if err != nil || !busy {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}

	return nil
}

// PoolCost is the tokens one saved question costs, by type, with the ones that failed the check included.
type PoolCost struct {
	MCQ int `json:"mcq"`
	CQ  int `json:"cq"`
	// Measured is false until enough questions were written here to know; the numbers then come from our trial.
	Measured bool `json:"measured"`
}

// trialCost comes from the SSC Biology trials, on the high side: they saved 22 multiple-choice questions at 2,700 to 7,300
// tokens each and one creative question at 17,000.
var trialCost = PoolCost{MCQ: 4500, CQ: 15000}

// MeasurePoolCost works out the cost of a saved question from the last 90 days.
func MeasurePoolCost(ctx context.Context) (PoolCost, error) {
	rows, err := db.Select[struct {
		Type   string `db:"type"`
		Saved  int64  `db:"saved"`
		Tokens int64  `db:"tokens"`
	}](ctx, `select b.type, cast(sum(b.saved) as bigint) as saved, cast(sum(r.tokens) as bigint) as tokens
		from ai_batches b join (select ai_batch_id, sum(tokens) as tokens from ai_requests where purpose in (?, ?)
			group by ai_batch_id) r on r.ai_batch_id = b.id
		where b.created_at >= ? group by b.type`, ai.PoolWrite, ai.PoolExamine, date.Now(ctx).AddDate(0, 0, -90))
	if err != nil {
		return PoolCost{}, fmt.Errorf("measure pool cost: %w", err)
	}
	cost := trialCost
	for _, r := range rows {
		each := 0
		if r.Saved > 0 {
			each = int(math.Round(float64(r.Tokens) / float64(r.Saved)))
		}
		switch {
		case r.Type == string(models.MCQ) && r.Saved >= 40:
			cost.MCQ, cost.Measured = each, true
		case r.Type == string(models.CQ) && r.Saved >= 10:
			cost.CQ = each
		}
	}

	return cost, nil
}

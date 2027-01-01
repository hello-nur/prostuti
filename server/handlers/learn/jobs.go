package learn

import (
	"cmp"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/seo"
	"app/settings"
)

const jobsPerPage = 20

// jobStatuses are the tabs above the job circulars. The one with an empty key opens first.
var jobStatuses = []struct{ key, en, bn string }{
	{"", "Open now", "আবেদন চলছে"},
	{"upcoming", "Opening soon", "শিগগির শুরু"},
	{"closed", "Closed", "সময় শেষ"},
	{"all", "All", "সব"},
}

// jobChoice is a link that narrows the list: a category or a tab.
type jobChoice struct {
	Name   string
	Path   string
	Count  string
	Chosen bool
}

// jobRow is a circular in the list of jobs, its dates and numbers written in the visitor's language.
type jobRow struct {
	models.Circular
	Title    string
	Places   string
	Deadline string
	// Left is how long there is to apply, and Tone its color: bad, warn, pri or mute.
	Left string
	Tone string
	Exam string
}

// number writes a count with its commas, in the visitor's digits.
func number(r *web.Request, n int) string { return digits(r, seo.Count(n)) }

func digits(r *web.Request, s string) string {
	if lang.Of(r) == lang.Bangla {
		return actions.BanglaDigits(s)
	}

	return s
}

// dayOf writes a day such as "4 January 2027" or "৪ জানুয়ারি ২০২৭", and nothing for no day.
func dayOf(r *web.Request, at *time.Time) string {
	if at == nil {
		return ""
	}

	return digits(r, lang.Day(r, *at)+at.In(actions.Dhaka).Format(" 2006"))
}

var banglaWeekdays = [...]string{"রবিবার", "সোমবার", "মঙ্গলবার", "বুধবার", "বৃহস্পতিবার", "শুক্রবার", "শনিবার"}

// weekdayOf writes a day with its weekday before it, and nothing for no day.
func weekdayOf(r *web.Request, at *time.Time) string {
	if at == nil {
		return ""
	}
	day := at.In(actions.Dhaka).Weekday()

	return nameOf(r, day.String(), banglaWeekdays[day]) + ", " + dayOf(r, at)
}

// clockOf writes a time of day, such as "5:00 PM" or "বিকাল ৫:০০".
func clockOf(r *web.Request, at time.Time) string {
	if lang.Of(r) != lang.Bangla {
		return at.Format("3:04 PM")
	}
	part := "রাত"
	switch h := at.Hour(); {
	case h >= 4 && h < 6:
		part = "ভোর"
	case h >= 6 && h < 12:
		part = "সকাল"
	case h >= 12 && h < 15:
		part = "দুপুর"
	case h >= 15 && h < 18:
		part = "বিকাল"
	case h >= 18 && h < 20:
		part = "সন্ধ্যা"
	}

	return part + " " + actions.BanglaDigits(at.Format("3:04"))
}

// timeLeft is how long there is to apply for c, and its color. It counts days by the calendar, as people do.
func timeLeft(r *web.Request, c models.Circular) (left, tone string) {
	now, today := date.Now(r), actions.Today(r)
	if !c.Deadline.After(now) {
		return nameOf(r, "Closed", "সময় শেষ"), "mute"
	}
	if c.ApplyFrom != nil && today.Before(*c.ApplyFrom) {
		days := number(r, daysBetween(today, *c.ApplyFrom))
		return nameOf(r, "Opens in "+days+" days", days+" দিন পর শুরু"), "sky"
	}
	last := c.Deadline.In(actions.Dhaka)
	days := daysBetween(today, time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC))
	switch {
	case days == 0:
		return nameOf(r, "Last day today", "আজ শেষ দিন"), "bad"
	case days == 1:
		return nameOf(r, "1 day left", "১ দিন বাকি"), "bad"
	case days <= 3:
		tone = "bad"
	case days <= 7:
		tone = "warn"
	default:
		tone = "pri"
	}

	return nameOf(r, number(r, days)+" days left", number(r, days)+" দিন বাকি"), tone
}

func daysBetween(from, to time.Time) int { return int(to.Sub(from).Hours() / 24) }

func jobRowOf(r *web.Request, c models.Circular) jobRow {
	row := jobRow{Circular: c, Title: nameOf(r, c.TitleEn, c.TitleBn), Deadline: dayOf(r, &c.Deadline), Exam: dayOf(r, c.ExamOn)}
	row.Left, row.Tone = timeLeft(r, c)
	if c.Vacancies != nil {
		row.Places = number(r, *c.Vacancies)
	}

	return row
}

// jobsPath is the address of the list with these choices, without the empty ones.
func jobsPath(category, status, search string) string {
	q := url.Values{}
	for key, value := range map[string]string{"category": category, "status": status, "q": search} {
		if value != "" {
			q.Set(key, value)
		}
	}
	if len(q) == 0 {
		return "/jobs"
	}

	return "/jobs?" + q.Encode()
}

// Jobs lists the job circulars by category and by whether they are open, with a search.
func Jobs(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Circulars.On {
		return web.Abort(404)
	}
	categories, err := model.Query[models.JobCategory]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var category *models.JobCategory
	for i, c := range categories {
		if c.Slug == r.URL.Query().Get("category") {
			category = &categories[i]
		}
	}
	status := jobStatuses[0]
	for _, s := range jobStatuses {
		if s.key == r.URL.Query().Get("status") {
			status = s
		}
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if runes := []rune(search); len(runes) > 100 {
		search = string(runes[:100])
	}

	now, today := date.Now(r), actions.Today(r)
	matching := func() *model.Builder[models.Circular] {
		q := model.Query[models.Circular]().WhereEq("published", true).WhereEq("kind", models.CircularJob)
		switch status.key {
		case "":
			q = q.WhereGt("deadline", now).WhereRaw("(apply_from is null or apply_from <= ?)", today)
		case "upcoming":
			q = q.WhereGt("deadline", now).WhereGt("apply_from", today)
		case "closed":
			q = q.WhereLe("deadline", now)
		}
		if search != "" {
			like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
			q = q.WhereRaw("(title_en ilike ? or title_bn ilike ? or organisation ilike ? or cast(posts as text) ilike ?)", like, like, like, like)
		}

		return q
	}
	list := matching()
	if category != nil {
		list = list.WhereEq("job_category_id", category.ID)
	}
	// Open circulars come first, the one closing soonest on top, then the closed ones, the latest on top.
	found, err := list.OrderByRaw("deadline <= ?, case when deadline > ? then deadline end, deadline desc, id", now, now).
		Paginate(r, r.Page(jobsPerPage))
	if err != nil {
		return web.Fail(err)
	}

	counts, total := map[int64]int{}, 0
	shown, err := matching().Select("job_category_id").Get[struct{ JobCategoryID *int64 }](r)
	if err != nil {
		return web.Fail(err)
	}
	for _, c := range shown {
		total++
		if c.JobCategoryID != nil {
			counts[*c.JobCategoryID]++
		}
	}
	slug := ""
	if category != nil {
		slug = category.Slug
	}
	chips := []jobChoice{{Name: nameOf(r, "All", "সব"), Path: jobsPath("", status.key, search), Count: number(r, total), Chosen: category == nil}}
	for _, c := range categories {
		// An empty category is left out, unless it is the one being looked at.
		if counts[c.ID] > 0 || c.Slug == slug {
			chips = append(chips, jobChoice{nameOf(r, c.NameEn, c.NameBn), jobsPath(c.Slug, status.key, search), number(r, counts[c.ID]), c.Slug == slug})
		}
	}
	tabs := make([]jobChoice, len(jobStatuses))
	for i, s := range jobStatuses {
		tabs[i] = jobChoice{Name: nameOf(r, s.en, s.bn), Path: jobsPath(slug, s.key, search), Chosen: s.key == status.key}
	}

	exams, err := model.Query[models.Circular]().WhereEq("published", true).WhereEq("kind", models.CircularJob).
		WhereGe("exam_on", today).OrderBy("exam_on").OrderBy("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	upcoming := make([]jobRow, len(exams))
	for i, c := range exams {
		upcoming[i] = jobRowOf(r, c)
	}
	practice, err := jobPractice(r, cfg, "")
	if err != nil {
		return web.Fail(err)
	}
	words := seo.Describe(r, "jobs", seo.About{Path: "/jobs"})

	return show(r, "learn.jobs", words, struct {
		page
		Intro    seo.Text
		Jobs     *pagination.Paginator[jobRow]
		Found    string
		Pages    string
		Chips    []jobChoice
		Tabs     []jobChoice
		Category string
		Status   string
		Search   string
		Clear    string
		Exams    []jobRow
		Practice []seo.Crumb
	}{
		page: pageOf(r), Intro: words.Intro,
		Jobs:  found.WithQueryString().Map(func(c models.Circular) jobRow { return jobRowOf(r, c) }),
		Found: number(r, found.Total()), Pages: digits(r, seo.Count(found.CurrentPage())+" / "+seo.Count(found.LastPage())),
		Chips: chips, Tabs: tabs, Category: slug, Status: status.key, Search: search, Clear: jobsPath(slug, status.key, ""),
		Exams: upcoming, Practice: practice,
	})
}

// jobPractice are the study pages of the groups that prepare for jobs, or only of the group with this slug.
func jobPractice(r *web.Request, cfg settings.Settings, slug string) ([]seo.Crumb, error) {
	if !cfg.Public.Learn.On {
		return nil, nil
	}
	tracks, err := db.Select[struct {
		Level  string
		Slug   string
		NameEn string
		NameBn string
	}](r, `select l.slug as level, t.slug, t.name_en, t.name_bn from tracks t join levels l on l.id = t.level_id
		where t.active and (t.slug = ? or (? = '' and l.slug = 'jobs')) order by t.sort, t.id`, slug, slug)
	if err != nil {
		return nil, err
	}
	links := make([]seo.Crumb, len(tracks))
	for i, t := range tracks {
		links[i] = seo.Crumb{Name: nameOf(r, t.NameEn, t.NameBn), Path: "/learn/" + t.Level + "/" + t.Slug}
	}

	return links, nil
}

// fact is a line of a circular's "At a glance" box.
type fact struct{ Name, Value string }

// jobPost is one job in a circular, as its page shows it.
type jobPost struct {
	models.JobPost
	Count string
}

// circularDetails is what a circular's page shows besides its title, in the visitor's language.
type circularDetails struct {
	jobRow
	Category *models.JobCategory
	// Back is the list the circular is in.
	Back  seo.Crumb
	Facts []fact
	Dates []fact
	Posts []jobPost
	Steps []string
	// Apply is where to apply, and Notice the official notice.
	Apply   string
	Notice  string
	Checked string
	Closed  bool
	// Related are more open circulars of the same category.
	Related []jobRow
}

func detailsOf(r *web.Request, c models.Circular) (circularDetails, error) {
	d := circularDetails{
		jobRow: jobRowOf(r, c), Notice: c.Link, Apply: cmp.Or(deref(c.ApplyLink), c.Link), Checked: dayOf(r, c.CheckedOn),
		Closed: !c.Deadline.After(date.Now(r)), Back: seo.Crumb{Name: nameOf(r, "Circulars", "বিজ্ঞপ্তি"), Path: "/circulars"},
	}
	if c.Kind == models.CircularJob {
		d.Back = seo.Crumb{Name: nameOf(r, "Job circulars", "চাকরির বিজ্ঞপ্তি"), Path: "/jobs"}
	}
	add := func(list *[]fact, en, bn, value string) {
		if value != "" {
			*list = append(*list, fact{nameOf(r, en, bn), value})
		}
	}
	add(&d.Facts, "Vacancies", "পদসংখ্যা", d.Places)
	add(&d.Facts, "Grade and pay", "গ্রেড ও বেতন", deref(c.Pay))
	add(&d.Facts, "Qualification", "শিক্ষাগত যোগ্যতা", deref(c.Qualification))
	add(&d.Facts, "Age", "বয়স", deref(c.AgeLimit))
	add(&d.Facts, "Application fee", "আবেদন ফি", deref(c.Fee))
	add(&d.Facts, "Notice number", "স্মারক নম্বর", deref(c.NoticeNo))

	add(&d.Dates, "Notice published", "বিজ্ঞপ্তি প্রকাশ", dayOf(r, c.NoticedOn))
	add(&d.Dates, "Applications open", "আবেদন শুরু", dayOf(r, c.ApplyFrom))
	add(&d.Dates, "Last date to apply", "আবেদনের শেষ সময়", weekdayOf(r, &c.Deadline)+", "+clockOf(r, c.Deadline.In(actions.Dhaka)))
	add(&d.Dates, "Admit card", "প্রবেশপত্র", dayOf(r, c.AdmitCardOn))
	exam := weekdayOf(r, c.ExamOn)
	if c.ExamTime != nil {
		if at, err := time.Parse("15:04", *c.ExamTime); err == nil {
			exam += ", " + clockOf(r, at)
		}
	}
	add(&d.Dates, "Exam", "পরীক্ষা", exam)
	add(&d.Dates, "Result", "ফলাফল", dayOf(r, c.ResultOn))

	for _, p := range c.Posts.V {
		post := jobPost{JobPost: p}
		if p.Places > 0 {
			post.Count = number(r, p.Places)
		}
		d.Posts = append(d.Posts, post)
	}
	for line := range strings.Lines(deref(c.HowToApply)) {
		if line = strings.TrimSpace(line); line != "" {
			d.Steps = append(d.Steps, line)
		}
	}
	if c.JobCategoryID == nil {
		return d, nil
	}

	category, err := model.Find[models.JobCategory](r, *c.JobCategoryID)
	if err != nil {
		return d, err
	}
	d.Category = &category
	more, err := model.Query[models.Circular]().WhereEq("published", true).WhereEq("job_category_id", category.ID).
		WhereNe("id", c.ID).WhereGt("deadline", date.Now(r)).OrderBy("deadline").Limit(4).Get(r)
	if err != nil {
		return d, err
	}
	for _, m := range more {
		d.Related = append(d.Related, jobRowOf(r, m))
	}

	return d, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

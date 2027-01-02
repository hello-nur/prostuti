// Package papers lets students open past papers: board papers on other sites by subject and year, and whole papers on
// this site to read, practise, or sit against the clock.
package papers

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/models"
	"app/official"
)

const perPage = 24

// Filters are the choices that narrow the list, each offered from what the ones before it leave.
type Filters struct {
	Exam string `json:"exam"`
	// Place is a board or a university.
	Place   string `json:"place"`
	Year    int    `json:"year"`
	Subject string `json:"subject"`
	// Groups is "all" to list every group's papers.
	Groups string `json:"groups"`
	// Level is whose board papers on other sites to list: ssc or hsc. Empty is the student's own.
	Level string `json:"level"`
	Page  int    `json:"page"`
}

type counts struct {
	MCQ     int `json:"mcq"`
	Written int `json:"written"`
}

// listed is a paper as the list and its own page show it.
type listed struct {
	ID           int64           `json:"id"`
	TitleEn      string          `json:"title_en"`
	TitleBn      string          `json:"title_bn"`
	Exam         string          `json:"exam"`
	Board        *string         `json:"board"`
	Institution  *string         `json:"institution"`
	Unit         *string         `json:"unit"`
	Year         *int            `json:"year"`
	Subject      *models.Subject `json:"subject"`
	Minutes      int             `json:"minutes"`
	NegativeMark float64         `json:"negative_mark"`
	Counts       counts          `json:"counts"`
	// Best is the student's highest finished timed score.
	Best *best `json:"best"`
}

type best struct {
	Score float64 `json:"score"`
	Total int     `json:"total"`
}

type examChoice struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

func place(p models.QuestionPaper) string {
	switch {
	case p.Institution != nil:
		return *p.Institution
	case p.Board != nil:
		return *p.Board
	}

	return ""
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	track := user.TrackSlug()
	if filters.Groups == "all" {
		track = ""
	}
	papers, err := actions.OpenPapers(track).With("subject").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	exams := []examChoice{}
	for _, exam := range choices(papers, func(p models.QuestionPaper) string { return p.Exam }) {
		exams = append(exams, examChoice{exam, actions.ExamNameBn(exam)})
	}
	papers = keep(papers, filters.Exam == "", func(p models.QuestionPaper) bool { return p.Exam == filters.Exam })
	places := choices(papers, place)
	papers = keep(papers, filters.Place == "", func(p models.QuestionPaper) bool { return place(p) == filters.Place })
	years := choices(papers, func(p models.QuestionPaper) int {
		if p.Year == nil {
			return 0
		}
		return *p.Year
	})
	slices.Reverse(years)
	papers = keep(papers, filters.Year == 0, func(p models.QuestionPaper) bool { return p.Year != nil && *p.Year == filters.Year })
	subjects := []models.Subject{}
	for _, p := range papers {
		if p.Subject != nil && !slices.ContainsFunc(subjects, func(s models.Subject) bool { return s.ID == p.Subject.ID }) {
			subjects = append(subjects, *p.Subject)
		}
	}
	slices.SortFunc(subjects, func(a, b models.Subject) int { return cmp.Or(cmp.Compare(a.Sort, b.Sort), cmp.Compare(a.ID, b.ID)) })
	papers = keep(papers, filters.Subject == "", func(p models.QuestionPaper) bool { return p.Subject != nil && p.Subject.Slug == filters.Subject })

	slices.SortFunc(papers, func(a, b models.QuestionPaper) int {
		ya, yb := 0, 0
		if a.Year != nil {
			ya = *a.Year
		}
		if b.Year != nil {
			yb = *b.Year
		}
		return cmp.Or(cmp.Compare(yb, ya), cmp.Compare(a.Exam, b.Exam), cmp.Compare(place(a), place(b)), cmp.Compare(a.ID, b.ID))
	})
	total := len(papers)
	pages := max(1, (total+perPage-1)/perPage)
	page := min(max(1, filters.Page), pages)
	shown, err := list(r, user.ID, papers[(page-1)*perPage:min(total, page*perPage)])
	if err != nil {
		return web.Fail(err)
	}

	level, group := actions.PaperLinksFor(user.LevelSlug(), user.TrackSlug())
	if filters.Level != level && (filters.Level == official.SSC || filters.Level == official.HSC) {
		level, group = filters.Level, ""
	}
	if filters.Groups == "all" {
		group = ""
	}
	links := []models.PaperLink{}
	if level != "" {
		if links, err = actions.PaperLinks(r, level, group); err != nil {
			return web.Fail(err)
		}
	}
	filters.Level = level

	return inertia.Render("Papers/Index", inertia.Props{
		"links": append([]models.PaperLink{}, links...), "link_subjects": linkSubjects(links),
		"papers": shown, "total": total, "page": page, "pages": pages, "filters": filters,
		"exams": exams, "places": places, "years": years, "subjects": subjects,
	})
}

// linkSubjects are the subjects of papers on other sites. Those were added in syllabus order, so a subject's first paper
// says where it belongs.
func linkSubjects(links []models.PaperLink) []string {
	names := []string{}
	for _, l := range slices.SortedFunc(slices.Values(links), func(a, b models.PaperLink) int { return cmp.Compare(a.ID, b.ID) }) {
		if !slices.Contains(names, l.SubjectEn) {
			names = append(names, l.SubjectEn)
		}
	}

	return names
}

// choices lists the different values papers have, in order, without the empty one.
func choices[T cmp.Ordered](papers []models.QuestionPaper, of func(models.QuestionPaper) T) []T {
	var zero T
	out := []T{}
	for _, p := range papers {
		if v := of(p); v != zero && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)

	return out
}

func keep(papers []models.QuestionPaper, all bool, ok func(models.QuestionPaper) bool) []models.QuestionPaper {
	if all {
		return papers
	}

	return slices.DeleteFunc(papers, func(p models.QuestionPaper) bool { return !ok(p) })
}

func list(r *web.Request, userID int64, papers []models.QuestionPaper) ([]listed, error) {
	ids := make([]int64, len(papers))
	for i, p := range papers {
		ids[i] = p.ID
	}
	sizes, err := db.Select[struct {
		PaperID int64
		Written bool
		N       int
	}](r, `select s.paper_id, q.type = any(?) as written, cast(count(*) as integer) as n from question_sources s
		join questions q on q.id = s.question_id
		where s.paper_id = any(?) and s.paper_item is not null and q.status = ? group by 1, 2`,
		models.WrittenTypes, ids, models.Published)
	if err != nil {
		return nil, fmt.Errorf("count paper questions: %w", err)
	}
	scores, err := db.Select[struct {
		PaperID int64
		Score   float64
		Total   int
	}](r, `select distinct on (paper_id) paper_id, score, total from attempts
		where user_id = ? and paper_id = any(?) and mode = ? and submitted_at is not null
		order by paper_id, score desc, id desc`, userID, ids, models.Mock)
	if err != nil {
		return nil, fmt.Errorf("load paper scores: %w", err)
	}

	out := make([]listed, len(papers))
	for i, p := range papers {
		item := listed{
			ID: p.ID, Exam: p.Exam, Board: p.Board, Institution: p.Institution, Unit: p.Unit, Year: p.Year,
			Subject: p.Subject, NegativeMark: p.NegativeMark,
		}
		item.TitleEn, item.TitleBn = actions.PaperName(p)
		for _, s := range sizes {
			if s.PaperID == p.ID && s.Written {
				item.Counts.Written = s.N
			} else if s.PaperID == p.ID {
				item.Counts.MCQ = s.N
			}
		}
		item.Minutes = actions.PaperMinutes(&p, item.Counts.MCQ)
		for _, s := range scores {
			if s.PaperID == p.ID {
				item.Best = &best{Score: s.Score, Total: s.Total}
			}
		}
		out[i] = item
	}

	return out, nil
}

// question is a question on the paper with its place there, such as "MCQ 12".
type question struct {
	catalog.StudyCard
	Item string `json:"item"`
}

// Show is the paper to read, with each answer hidden until the student opens it.
func Show(r *web.Request) *web.Response {
	paper, err := actions.OpenPapers("").With("subject").FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	info, err := list(r, user.ID, []models.QuestionPaper{paper})
	if err != nil {
		return web.Fail(err)
	}
	items, err := actions.PaperItems(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, len(items))
	for i, it := range items {
		ids[i] = it.QuestionID
	}
	loaded, err := catalog.LoadBody(model.Query[models.Question]().WhereIn("id", ids)).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	saved, err := catalog.Bookmarked(r, user.ID, ids)
	if err != nil {
		return web.Fail(err)
	}
	questions := make([]question, 0, len(items))
	practice, timed := 0, 0
	for _, it := range items {
		i := slices.IndexFunc(loaded, func(q models.Question) bool { return q.ID == it.QuestionID })
		if i < 0 {
			continue
		}
		q := loaded[i]
		// The page already names this paper, so a question lists only the other exams it came in.
		q.Sources = slices.DeleteFunc(q.Sources, func(s models.QuestionSource) bool { return s.PaperID != nil && *s.PaperID == paper.ID })
		questions = append(questions, question{StudyCard: catalog.Card(r, q, saved), Item: it.Item})
		if slices.Contains(models.AutoTypes, it.Type) {
			practice++
		}
		if slices.Contains(models.ChoiceTypes, it.Type) {
			timed++
		}
	}

	attempts, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereEq("paper_id", paper.ID).
		OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unfinished := map[models.AttemptMode]bool{}
	for _, mode := range []models.AttemptMode{models.Practice, models.Mock} {
		open, err := actions.UnfinishedPaper(r, user.ID, paper.ID, mode)
		if err != nil {
			return web.Fail(err)
		}
		unfinished[mode] = open != nil
	}
	info[0].Minutes = actions.PaperMinutes(&paper, timed)
	site, address := actions.PaperOrigin(paper)

	return inertia.Render("Papers/Show", inertia.Props{
		"paper": info[0], "questions": questions, "attempts": attempts, "unfinished": unfinished,
		"practice": practice, "timed": timed, "reasons": models.ReportReasons,
		"source": map[string]string{"site": site, "url": address},
	})
}

type NewTry struct {
	Mode string `json:"mode"`
}

func (f *NewTry) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In(string(models.Practice), string(models.Mock))))
}

// Start practises the paper or sits it against the clock, or goes back to the try the student left.
func Start(r *web.Request) *web.Response {
	paper, err := actions.OpenPapers("").With("subject").FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewTry]()
	if err != nil {
		return web.Fail(err)
	}
	title, bn := actions.PaperName(paper)
	if lang.BanglaPage(r) {
		title = bn
	}
	attempt, err := actions.StartPaper(r, models.CurrentUser(r), &paper, models.AttemptMode(form.Mode), title)
	if errors.Is(err, actions.ErrNoQuestions) {
		lang.Flash(r, "toast", "This paper has only written questions. Read them here. · এই প্রশ্নপত্রে শুধু লিখিত প্রশ্ন আছে। এখানেই পড়ো।")
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

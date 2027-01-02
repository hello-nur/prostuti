package learn

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/links"
	"app/models"
	"app/seo"
	"app/settings"
)

func papersCrumb(r *web.Request) seo.Crumb {
	return seo.Crumb{Name: nameOf(r, "Past papers", "বিগত বছরের প্রশ্ন"), Path: "/past-papers"}
}

type paperRow struct {
	Path, Title, Exam string
	// Size says how many questions it has.
	Size string
}

func paperTitle(r *web.Request, p models.QuestionPaper) string {
	en, bn := actions.PaperName(p)

	return nameOf(r, en, bn)
}

// publicPapers are the past papers anyone may read, newest first: of one group, or of all of them. There are none while
// admins keep these pages closed.
func publicPapers(r *web.Request, track string) ([]paperRow, error) {
	cfg, err := settings.Get(r)
	if err != nil || !cfg.Public.Papers.On {
		return nil, err
	}
	papers, err := actions.OpenPapers(track).With("subject").Get(r)
	if err != nil {
		return nil, err
	}
	sizes, err := actions.PaperSizes(r)
	if err != nil {
		return nil, err
	}
	year := func(p models.QuestionPaper) int {
		if p.Year == nil {
			return 0
		}

		return *p.Year
	}
	slices.SortFunc(papers, func(a, b models.QuestionPaper) int {
		return cmp.Or(cmp.Compare(year(b), year(a)), cmp.Compare(a.ID, b.ID))
	})
	rows := make([]paperRow, len(papers))
	for i, p := range papers {
		count := seo.Count(sizes[p.ID])
		rows[i] = paperRow{Path: actions.PaperPath(p), Title: paperTitle(r, p), Exam: nameOf(r, p.Exam, actions.ExamNameBn(p.Exam)), Size: nameOf(r, count+" questions", count+"টি প্রশ্ন")}
	}

	return rows, nil
}

type paperGroup struct {
	Exam   string
	Papers []paperRow
}

// Papers lists the past papers with their answers, by exam.
func Papers(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Public.Papers.On {
		return web.Abort(404)
	}
	rows, err := publicPapers(r, "")
	if err != nil {
		return web.Fail(err)
	}
	groups := []paperGroup{}
	for _, row := range rows {
		i := slices.IndexFunc(groups, func(g paperGroup) bool { return g.Exam == row.Exam })
		if i < 0 {
			groups, i = append(groups, paperGroup{Exam: row.Exam}), len(groups)
		}
		groups[i].Papers = append(groups[i].Papers, row)
	}
	words := seo.Describe(r, "papers", seo.About{Path: "/past-papers", Thin: len(rows) == 0, Values: seo.Blanks{"papers": seo.Count(len(rows))}})

	return show(r, "learn.papers", words, struct {
		page
		Intro  seo.Text
		Groups []paperGroup
	}{pageOf(r), words.Intro, groups})
}

// paperQuestion is a question with its answer, whichever of the kinds it is.
type paperQuestion struct {
	Item, Stem   string
	Image, Audio *string
	// Options are for picking one, Steps come in their right order, Pairs belong together, and Accepted are typed answers.
	Options     []paperOption
	Steps       []string
	Pairs       [][2]string
	Accepted    []string
	Parts       []catalog.CardPart
	Explanation *string
}

type paperOption struct {
	sampleOption
	Image *string
}

// Paper is a whole past paper with every answer.
func Paper(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	param := r.PathValue("paper")
	number, _, _ := strings.Cut(param, "-")
	id, err := strconv.ParseInt(number, 10, 64)
	if err != nil || !cfg.Public.Papers.On {
		return web.Abort(404)
	}
	paper, err := actions.OpenPapers("").With("subject").WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	path := actions.PaperPath(paper)
	if param != strings.TrimPrefix(path, "/past-papers/") {
		return web.Redirect(path).WithStatus(301)
	}
	items, err := actions.PaperItems(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}
	ids, timed := make([]int64, len(items)), 0
	for i, it := range items {
		ids[i] = it.QuestionID
		if it.Type.IsChoice() {
			timed++
		}
	}
	loaded, err := catalog.LoadBody(model.Query[models.Question]().WhereIn("id", ids)).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	questions := make([]paperQuestion, 0, len(items))
	media, version := catalog.MediaLinker(r), models.StudyVersion(r)
	for _, it := range items {
		if i := slices.IndexFunc(loaded, func(q models.Question) bool { return q.ID == it.QuestionID }); i >= 0 {
			questions = append(questions, paperQuestionOf(loaded[i].In(version), it.Item, media))
		}
	}
	title := paperTitle(r, paper)
	en, _ := actions.PaperName(paper)
	minutes := actions.PaperMinutes(&paper, timed)
	crumbs := []seo.Crumb{papersCrumb(r)}
	words := seo.Describe(r, "paper", seo.About{
		Path: path, Crumbs: append(slices.Clone(crumbs), seo.Crumb{Name: title, Path: path}), Thin: len(questions) < cfg.Search.MinQuestions,
		Values: seo.Blanks{"paper": title, "paper_en": en, "questions": seo.Count(len(questions)), "minutes": seo.Count(minutes)},
	})
	site, address := actions.PaperOrigin(paper)
	practise := "/register"
	if signedIn(r) {
		practise = links.Path(r, "/papers/"+strconv.FormatInt(paper.ID, 10))
	}

	return show(r, "learn.paper", words, struct {
		page
		Title     string
		Intro     seo.Text
		Questions []paperQuestion
		// Timed is how many questions a sitting against the clock has.
		Timed, Minutes int
		Bangla         bool
		Practise       string
		// Origin and OriginURL are where a paper without permission came from.
		Origin, OriginURL string
	}{pageOf(r, crumbs...), title, words.Intro, questions, timed, minutes, lang.Of(r) == lang.Bangla, practise, site, address})
}

func paperQuestionOf(q models.Question, item string, media func(*string) *string) paperQuestion {
	out := paperQuestion{Item: item, Stem: q.Stem, Image: media(q.ImagePath), Audio: media(q.AudioPath), Explanation: q.Explanation}
	for i, o := range q.Options {
		switch {
		case q.Type.IsChoice():
			out.Options = append(out.Options, paperOption{sampleOption{Letter: string(rune('A' + i)), Text: o.Text, Correct: o.IsCorrect}, media(o.ImagePath)})
		case q.Type == models.Order:
			out.Steps = append(out.Steps, o.Text)
		case q.Type == models.Match && o.MatchText != nil:
			out.Pairs = append(out.Pairs, [2]string{o.Text, *o.MatchText})
		case q.Type == models.Fill:
			out.Accepted = append(out.Accepted, o.Text)
		}
	}
	for _, p := range q.Parts {
		out.Parts = append(out.Parts, catalog.CardPart{Label: models.PartLabel(q.Type, p.Part), Prompt: p.Prompt, ModelAnswer: p.ModelAnswer, Marks: p.Marks})
	}

	return out
}

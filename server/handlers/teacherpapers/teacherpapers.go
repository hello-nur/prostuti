// Package teacherpapers lets a teacher make a question paper from the question bank, and print it with an answer sheet
// and the answers.
package teacherpapers

import (
	"cmp"
	"slices"
	"strings"

	"go.laravel.com/date"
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
	"app/settings"
)

// Mine keeps the papers the signed-in teacher made.
func Mine(r *web.Request) *model.Builder[models.TeacherPaper] {
	return model.Query[models.TeacherPaper]().WhereEq("teacher_id", models.CurrentUser(r).ID)
}

type listed struct {
	models.TeacherPaper
	Questions int `json:"questions"`
}

func Index(r *web.Request) *web.Response {
	papers, err := Mine(r).With("level", "subject").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Papers/Index", inertia.Props{
		"papers": papers.Map(func(p models.TeacherPaper) listed {
			return listed{TeacherPaper: p, Questions: len(p.QuestionIDs.V)}
		}),
	})
}

type choice struct {
	// Version is the language of the paper; the page's own language when empty.
	Version string `json:"version"`
}

func Create(r *web.Request) *web.Response {
	c, err := r.Query[choice]()
	if err != nil {
		return web.Fail(err)
	}
	version := c.Version
	if !slices.Contains(models.StudyVersions, version) {
		version = lang.Of(r)
	}
	levels, err := catalog.PaperLevels(r, version)
	if err != nil {
		return web.Fail(err)
	}
	school, subject, err := usual(r, version)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Papers/Create", inertia.Props{"levels": levels, "version": version, "school": school, "subject_id": subject})
}

// usual is the school's name and the subject to start the form on: those of the last paper in this language, or the ones
// the teacher signed up with.
func usual(r *web.Request, version string) (string, *int64, error) {
	last, err := Mine(r).WhereEq("version", version).OrderByDesc("id").First(r)
	if err == nil {
		return last.School, &last.SubjectID, nil
	}
	if !db.IsNotFound(err) {
		return "", nil, err
	}
	application, err := model.Query[models.TeacherApplication]().With("school").WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if db.IsNotFound(err) || err == nil && application.School == nil {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	name := cmp.Or(application.School.NameEn, application.School.NameBn)
	if version == models.BanglaVersion {
		name = cmp.Or(application.School.NameBn, name)
	}

	return name, application.SubjectID, nil
}

type Heading struct {
	School  string `json:"school"`
	Title   string `json:"title"`
	Minutes int    `json:"minutes"`
}

func (f *Heading) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.School, rule.Required, rule.Max(150)),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Minutes, rule.Required, rule.Between(5, 300)),
	)
}

type Form struct {
	School    string `json:"school"`
	Title     string `json:"title"`
	Minutes   int    `json:"minutes"`
	Version   string `json:"version"`
	LevelID   *int64 `json:"level_id"`
	SubjectID *int64 `json:"subject_id"`
	// ChapterIDs is empty for the whole book.
	ChapterIDs []int64 `json:"chapter_ids"`
	MCQs       int     `json:"mcqs"`
	Written    int     `json:"written"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.School, rule.Required, rule.Max(150)),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Minutes, rule.Required, rule.Between(5, 300)),
		rule.Field(&f.Version, rule.Required, rule.In(models.StudyVersions...)),
		rule.Field(&f.LevelID, rule.When(f.LevelID != nil, model.Exists[models.Level]())),
		rule.Field(&f.SubjectID, rule.Required, rule.When(f.SubjectID != nil, model.Exists[models.Subject]())),
		rule.Field(&f.ChapterIDs, rule.Max(100)),
		rule.Field(&f.MCQs, rule.Between(0, 100)),
		rule.Field(&f.Written, rule.Between(0, 15)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MCQs+form.Written == 0 {
		return web.Invalid("mcqs", "Choose how many questions you want.")
	}
	chapters := slices.Compact(slices.Sorted(slices.Values(form.ChapterIDs)))
	if len(chapters) > 0 {
		found, err := model.Query[models.Chapter]().WhereEq("subject_id", *form.SubjectID).WhereIn("id", chapters).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if int(found) != len(chapters) {
			return web.Invalid("chapter_ids", "Choose a chapter of this subject.")
		}
	}

	full, err := noneLeft(r)
	if err != nil {
		return web.Fail(err)
	}
	if full {
		return web.Invalid("mcqs", "You made as many papers as your plan allows in 30 days.")
	}

	paper := models.TeacherPaper{TeacherID: models.CurrentUser(r).ID, LevelID: form.LevelID, SubjectID: *form.SubjectID,
		School: strings.TrimSpace(form.School), Title: strings.TrimSpace(form.Title), Version: form.Version, Minutes: form.Minutes}
	paper.ChapterIDs.V = append([]int64{}, chapters...)
	mcqs, err := actions.PickPaperQuestions(r, &paper, models.MCQ, form.MCQs)
	if err != nil {
		return web.Fail(err)
	}
	written, err := actions.PickPaperQuestions(r, &paper, models.CQ, form.Written)
	if err != nil {
		return web.Fail(err)
	}
	paper.QuestionIDs.V = append(mcqs, written...)
	if len(paper.QuestionIDs.V) == 0 {
		return web.Invalid("mcqs", "No questions are ready here yet. Choose other chapters.")
	}
	if err := model.Create(r, &paper); err != nil {
		return web.Fail(err)
	}
	err = actions.Audit(r, "paper.created", "teacher_paper", paper.ID, map[string]any{"title": paper.Title, "questions": len(paper.QuestionIDs.V)})
	if err != nil {
		return web.Fail(err)
	}
	if len(paper.QuestionIDs.V) < form.MCQs+form.Written {
		lang.Flash(r, "toast", "Paper made, with fewer questions: no more are ready in these chapters.")
	} else {
		lang.Flash(r, "toast", "Paper made. Read it, then print it.")
	}

	return web.RedirectRoute("teacher.papers.show", "paper", paper.ID)
}

// noneLeft reports whether the teacher made as many papers in the last 30 days as their plan allows.
func noneLeft(r *web.Request) (bool, error) {
	tools, err := toolsOf(r)
	if err != nil || tools.PerMonth == 0 {
		return false, err
	}
	made, err := Mine(r).WhereGt("created_at", date.Now(r).AddDate(0, 0, -30)).Count(r)

	return int(made) >= tools.PerMonth, err
}

func toolsOf(r *web.Request) (actions.TeacherTools, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return actions.TeacherTools{}, err
	}

	return actions.ToolsOf(r, cfg, models.CurrentUser(r))
}

type option struct {
	Text      string  `json:"text"`
	Image     *string `json:"image"`
	IsCorrect bool    `json:"is_correct"`
}

type part struct {
	Prompt string  `json:"prompt"`
	Answer *string `json:"answer"`
	Marks  int     `json:"marks"`
}

type question struct {
	ID      int64               `json:"id"`
	Type    models.QuestionType `json:"type"`
	Stem    string              `json:"stem"`
	Image   *string             `json:"image"`
	Options []option            `json:"options"`
	Parts   []part              `json:"parts"`
	// TakenDown is true when staff have hidden the question since, often because it has a mistake.
	TakenDown bool `json:"taken_down"`
}

func Show(r *web.Request) *web.Response {
	paper, err := Mine(r).With("level", "subject").FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	questions, err := onPaper(r, paper)
	if err != nil {
		return web.Fail(err)
	}
	chapters := []string{}
	if len(paper.ChapterIDs.V) > 0 {
		rows, err := model.Query[models.Chapter]().WhereIn("id", paper.ChapterIDs.V).OrderBy("number").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, c := range rows {
			chapters = append(chapters, c.In(paper.Version).Name)
		}
	}

	tools, err := toolsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	// The questions of set B and later are mixed by the paper's number, so a set printed again keeps its order.
	return inertia.Render("Teacher/Papers/Show", inertia.Props{"paper": paper, "chapters": chapters, "questions": questions, "tools": tools, "mix": paper.ID})
}

// onPaper lists the paper's questions in their order, in the paper's language. Deleted questions are left out.
func onPaper(r *web.Request, paper models.TeacherPaper) ([]question, error) {
	out := []question{}
	if len(paper.QuestionIDs.V) == 0 {
		return out, nil
	}
	rows, err := catalog.LoadBody(model.Query[models.Question]()).WhereIn("id", paper.QuestionIDs.V).Get(r)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b models.Question) int {
		return cmp.Compare(slices.Index(paper.QuestionIDs.V, a.ID), slices.Index(paper.QuestionIDs.V, b.ID))
	})
	link := catalog.MediaLinker(r)
	for _, row := range rows {
		row = row.In(paper.Version)
		q := question{ID: row.ID, Type: row.Type, Stem: row.Stem, Image: link(row.ImagePath), Options: []option{}, Parts: []part{},
			TakenDown: row.Status != models.Published}
		for _, o := range row.Options {
			q.Options = append(q.Options, option{Text: o.Text, Image: link(o.ImagePath), IsCorrect: o.IsCorrect})
		}
		for _, p := range row.Parts {
			q.Parts = append(q.Parts, part{Prompt: p.Prompt, Answer: p.ModelAnswer, Marks: p.Marks})
		}
		out = append(out, q)
	}

	return out, nil
}

func Update(r *web.Request) *web.Response {
	paper, err := Mine(r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Heading]()
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &paper, db.Values{"school": strings.TrimSpace(form.School), "title": strings.TrimSpace(form.Title), "minutes": form.Minutes})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "paper.updated", "teacher_paper", paper.ID, map[string]any{"title": paper.Title}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Heading changed.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	paper, err := Mine(r).FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "paper.deleted", "teacher_paper", paper.ID, map[string]any{"title": paper.Title}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Paper deleted.")

	return web.RedirectRoute("teacher.papers.index")
}

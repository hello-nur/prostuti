package adminquestions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"slices"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/permissions"
	"app/settings"
)

type Filters struct {
	Status    string `json:"status"`
	Type      string `json:"type"`
	Flag      string `json:"flag"`
	SubjectID int64  `json:"subject_id"`
	ChapterID int64  `json:"chapter_id"`
	Origin    string `json:"origin"`
	PackID    int64  `json:"pack_id"`
	Search    string `json:"search"`
	// Board, Year and Exam match where a past-paper question appeared (question_sources).
	Board      string `json:"board"`
	Year       int    `json:"year"`
	Exam       string `json:"exam"`
	Difficulty int    `json:"difficulty"`
	Curriculum string `json:"curriculum"`
	// Missing is bn or en: questions that students of that version cannot see yet.
	Missing string `json:"missing"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Question]().
		WithQuery("options", byPosition).
		WithQuery("parts", byPart).
		With("subject", "chapter", "creator", "sources")
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Type != "" {
		q = q.WhereEq("type", filters.Type)
	}
	if filters.Flag != "" {
		q = q.WhereEq("stats_flag", filters.Flag)
	}
	if filters.SubjectID != 0 {
		q = q.WhereEq("subject_id", filters.SubjectID)
	}
	if filters.ChapterID != 0 {
		q = q.WhereEq("chapter_id", filters.ChapterID)
	}
	if filters.Origin != "" {
		q = q.WhereEq("origin", filters.Origin)
	}
	if filters.PackID != 0 {
		q = q.WhereEq("pack_id", filters.PackID)
	}
	if filters.Search != "" {
		q = q.WhereLike("stem", "%"+filters.Search+"%", false)
	}
	if filters.Difficulty != 0 {
		q = q.WhereEq("difficulty", filters.Difficulty)
	}
	if filters.Curriculum != "" {
		q = q.WhereRaw("chapter_id in (select id from chapters where curriculum = ?)", filters.Curriculum)
	}
	if slices.Contains(models.StudyVersions, filters.Missing) {
		q = q.WhereRaw("not "+models.VersionSQL("questions"), filters.Missing)
	}
	if filters.Board != "" || filters.Year != 0 || filters.Exam != "" {
		q = q.WhereRaw(`id in (select question_id from question_sources
			where (? = '' or board = ?) and (? = 0 or year = ?) and (? = '' or exam = ?))`,
			filters.Board, filters.Board, filters.Year, filters.Year, filters.Exam, filters.Exam)
	}
	// Staff see their own questions and those in the subjects where they hold questions.view: a reviewer for SSC physics sees only those.
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsView)
	q = actions.OwnOrInSubjectScope(q, user.ID, "created_by", "subject_id", scopes, everywhere)

	questions, err := q.OrderByDesc("updated_at").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	subjects, chapters, err := syllabus(r)
	if err != nil {
		return web.Fail(err)
	}
	sources, err := sourceChoices(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Questions/Index", inertia.Props{
		"sources":   sources,
		"curricula": cfg.Curricula,
		"questions": questions.WithQueryString().Map(func(q models.Question) adminQuestion { return withImage(r, q) }),
		"filters":   filters,
		"subjects":  subjects,
		"chapters":  chapters,
		"statuses":  models.QuestionStatuses,
	})
}

func Create(r *web.Request) *web.Response {
	link, err := r.Query[PaperLink]()
	if err != nil {
		return web.Fail(err)
	}
	var sources []actions.SourceInput
	if link.PaperID != 0 {
		paper, err := model.Find[models.QuestionPaper](r, link.PaperID)
		if err != nil {
			return web.Fail(err)
		}
		if paper.RightsStatus != models.PaperRightsAuthorized {
			return web.Invalid("paper_id", "Only authorized papers can be used to add questions.")
		}
		sources = []actions.SourceInput{actions.PaperSource(paper, "")}
	}

	return editor(r, nil, nil, sources, link)
}

// PaperLink is what a link to the editor fills in for a new question: a paper, or a type with its subject and chapter.
type PaperLink struct {
	PaperID   int64  `json:"paper_id"`
	Type      string `json:"type"`
	SubjectID int64  `json:"subject_id"`
	ChapterID int64  `json:"chapter_id"`
}

type QuestionForm struct {
	Type        string                `json:"type"`
	SubjectID   int64                 `json:"subject_id"`
	ChapterID   int64                 `json:"chapter_id"`
	TopicID     *int64                `json:"topic_id"`
	Stem        string                `json:"stem"`
	Options     []string              `json:"options"`
	Correct     int                   `json:"correct"`
	Images      []string              `json:"images"`
	Pairs       []string              `json:"pairs"`
	Audio       string                `json:"audio"`
	Parts       []actions.PartInput   `json:"parts"`
	Sources     []actions.SourceInput `json:"sources"`
	Explanation *string               `json:"explanation"`
	// Difficulty is the level staff chose, 0 to take it from students' answers.
	Difficulty int     `json:"difficulty"`
	Status     string  `json:"status"`
	SourceNote *string `json:"source_note"`
	// Translation is the question in the other version. Left out, the saved one stays.
	Translation *TranslationForm `json:"translation"`
}

// TranslationForm is the other version as the editor sends it. Blank boxes arrive as null, so the lists take null.
type TranslationForm struct {
	Stem        string                  `json:"stem"`
	Options     []*string               `json:"options"`
	Pairs       []*string               `json:"pairs"`
	Parts       []models.TranslatedPart `json:"parts"`
	Explanation string                  `json:"explanation"`
}

func (f *TranslationForm) input() *actions.TranslationInput {
	if f == nil {
		return nil
	}
	in := actions.TranslationInput{Stem: f.Stem, Parts: f.Parts, Explanation: f.Explanation}
	for _, o := range f.Options {
		in.Options = append(in.Options, deref(o))
	}
	for _, p := range f.Pairs {
		in.Pairs = append(in.Pairs, deref(p))
	}

	return &in
}

func (f *QuestionForm) Rules() validation.Rules {
	kind := models.QuestionType(f.Type)
	if kind == "" {
		kind = models.MCQ
	}
	fourOptions := kind == models.MCQ || kind == models.Listening
	types := make([]string, len(models.QuestionTypes))
	for i, t := range models.QuestionTypes {
		types[i] = string(t)
	}

	return validation.For(f,
		rule.Field(&f.Type, rule.When(f.Type != "", rule.In(types...))),
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
		rule.Field(&f.ChapterID, rule.Required, model.Exists[models.Chapter]()),
		rule.Field(&f.TopicID, rule.When(f.TopicID != nil, model.Exists[models.Topic]())),
		rule.Field(&f.Stem, rule.Required, rule.Max(5000)),
		rule.Field(&f.Options, rule.When(fourOptions, rule.Required, rule.Size(4), rule.Each(rule.Required, rule.Max(500))),
			rule.When(!fourOptions, rule.Max(8), rule.Each(rule.Max(500)))),
		rule.Field(&f.Correct, rule.Between(0, 7)),
		rule.Field(&f.Images, rule.Max(4), rule.Each(rule.Regex(`^questions/options/[0-9a-f]{24}\.jpg$`))),
		rule.Field(&f.Pairs, rule.Max(6), rule.Each(rule.Max(500))),
		rule.Field(&f.Audio, rule.When(f.Audio != "", rule.Regex(`^questions/audio/[0-9a-f]{24}\.(mp3|m4a|aac|ogg)$`))),
		rule.Field(&f.Parts, rule.When(kind == models.CQ, rule.Required, rule.Between(3, len(models.CQPartLabels))),
			rule.When(kind == models.Structured, rule.Required, rule.Max(len(models.StructuredPartLabels)))),
		rule.Field(&f.Sources, rule.Max(10)),
		rule.Field(&f.Explanation, rule.Max(4000)),
		rule.Field(&f.Difficulty, rule.Between(0, 5)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "review", "published", "hidden", "rejected")),
		rule.Field(&f.SourceNote, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	in, resp := input(r, form, user)
	if resp != nil {
		return resp
	}
	in.Origin = models.FromManual
	if len(in.Sources) > 0 {
		in.Origin = models.FromBoard
	}
	in.CreatedBy = &user.ID

	if err := in.CheckTranslation(); err != nil {
		return web.Invalid("translation", err.Error())
	}
	q, err := actions.CreateQuestion(r, in)
	if err != nil {
		return web.Invalid(bodyField(in.Type), err.Error())
	}
	if err := actions.Audit(r, "question.created", "question", q.ID, map[string]any{"status": q.Status, "type": q.Type}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Question saved.")

	return web.RedirectRoute("admin.questions.edit", "question", q.ID)
}

func Edit(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().
		WithQuery("options", byPosition).
		WithQuery("parts", byPart).
		With("creator", "sources", "translation").
		FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	reports, err := model.Query[models.Report]().With("user").WhereEq("question_id", question.ID).Latest("created_at").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return editor(r, &question, reports, nil, PaperLink{})
}

func Update(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().WithQuery("options", byPosition).FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}

	in, resp := input(r, form, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	if err := in.CheckTranslation(); err != nil {
		return web.Invalid("translation", err.Error())
	}
	before := map[string]any{"status": question.Status, "stem": question.Stem}
	if err := actions.UpdateQuestion(r, &question, in); err != nil {
		return web.Invalid(bodyField(in.Type), err.Error())
	}
	if err := actions.Audit(r, "question.updated", "question", question.ID, map[string]any{
		"from": before, "to": map[string]any{"status": in.Status, "stem": in.Stem}, "both_versions": in.Translation != nil && in.Translation.Stem != "",
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Question updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &question); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question.deleted", "question", question.ID, map[string]any{"stem": question.Stem}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Question deleted.")

	return web.RedirectRoute("admin.questions.index")
}

func editor(r *web.Request, question *models.Question, reports []models.Report, initialSources []actions.SourceInput, start PaperLink) *web.Response {
	if !slices.Contains(models.QuestionTypes, models.QuestionType(start.Type)) {
		start.Type = ""
	}
	subjects, chapters, err := syllabus(r)
	if err != nil {
		return web.Fail(err)
	}
	topics, err := catalog.TopicChoices(r)
	if err != nil {
		return web.Fail(err)
	}

	var shown *adminQuestion
	duplicates := []actions.Duplicate{}
	if question != nil {
		q := withImage(r, *question)
		shown = &q
		if duplicates, err = actions.Duplicates(r, question.ChapterID, question.Stem, question.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Admin/Questions/Edit", inertia.Props{
		"question":       shown,
		"initialSources": nonNilSources(initialSources),
		"start":          start,
		"reports":        reports,
		"duplicates":     duplicates,
		"canReview":      question != nil && auth.Authorize(r, models.ReviewQuestion(question)) == nil,
		"subjects":       subjects,
		"chapters":       chapters,
		"topics":         topics,
		"boards":         models.Boards,
		"exams":          models.SourceExams,
		"statuses":       allowedStatuses(r, models.CurrentUser(r)),
	})
}

func nonNilSources(sources []actions.SourceInput) []actions.SourceInput {
	if sources == nil {
		return []actions.SourceInput{}
	}

	return sources
}

// bodyField is where the editor shows a problem with the question's answer part.
func bodyField(t models.QuestionType) string {
	switch t {
	case models.CQ, models.Structured, models.MCQ, models.Writing, models.Speaking, "":
		return "stem"
	case models.Listening:
		return "audio"
	}

	return "options"
}

// adminQuestion is a question with the public addresses of its picture, sound clip and option pictures.
type adminQuestion struct {
	models.Question
	ImageURL     *string   `json:"image_url"`
	AudioURL     *string   `json:"audio_url"`
	OptionImages []*string `json:"option_images"`
	// Translation is the question in the other version, for the editor.
	Translation *models.QuestionTranslation `json:"translation"`
}

func withImage(r *web.Request, q models.Question) adminQuestion {
	link := catalog.MediaLinker(r)
	out := adminQuestion{Question: q, ImageURL: link(q.ImagePath), AudioURL: link(q.AudioPath), OptionImages: []*string{}, Translation: q.Translation}
	for _, o := range q.Options {
		out.OptionImages = append(out.OptionImages, link(o.ImagePath))
	}

	return out
}

// input checks the chapter and topic belong together and keeps teachers from publishing their own questions.
func input(r *web.Request, form QuestionForm, user *models.User) (actions.QuestionInput, *web.Response) {
	chapter, err := model.Find[models.Chapter](r, form.ChapterID)
	if err != nil {
		return actions.QuestionInput{}, web.Fail(err)
	}
	if chapter.SubjectID != form.SubjectID {
		return actions.QuestionInput{}, web.Invalid("chapter_id", "This chapter is not in the chosen subject.")
	}
	if form.TopicID != nil {
		topic, err := model.Find[models.Topic](r, *form.TopicID)
		if err != nil {
			return actions.QuestionInput{}, web.Fail(err)
		}
		if topic.ChapterID != chapter.ID {
			return actions.QuestionInput{}, web.Invalid("topic_id", "This topic is not in the chosen chapter.")
		}
	}

	target, err := models.SubjectTarget(r, form.SubjectID)
	if err != nil {
		return actions.QuestionInput{}, web.Fail(err)
	}
	if !user.Can(r, permissions.QuestionsEdit, target) && !user.Can(r, permissions.QuestionsPublish, target) {
		return actions.QuestionInput{}, web.Invalid("subject_id", "You cannot write questions for this subject.")
	}

	status := models.QuestionStatus(form.Status)
	var reviewer *int64
	if user.Can(r, permissions.QuestionsPublish, target) {
		if status == models.Published {
			reviewer = &user.ID
		}
	} else if status != models.Draft {
		status = models.InReview
	}

	return actions.QuestionInput{
		Type:          models.QuestionType(form.Type),
		SubjectID:     form.SubjectID,
		ChapterID:     form.ChapterID,
		TopicID:       form.TopicID,
		Stem:          form.Stem,
		Options:       form.Options,
		Correct:       form.Correct,
		OptionImages:  form.Images,
		Pairs:         form.Pairs,
		AudioPath:     form.Audio,
		Parts:         form.Parts,
		Sources:       form.Sources,
		Explanation:   deref(form.Explanation),
		Difficulty:    form.Difficulty,
		DifficultySet: form.Difficulty > 0,
		Status:        status,
		SourceNote:    deref(form.SourceNote),
		ReviewedBy:    reviewer,
		Translation:   form.Translation.input(),
		TranslatedBy:  &user.ID,
	}, nil
}

func allowedStatuses(r *web.Request, user *models.User) []models.QuestionStatus {
	if user.Can(r, permissions.QuestionsPublish, models.Anywhere) {
		return models.QuestionStatuses
	}

	return []models.QuestionStatus{models.Draft, models.InReview}
}

type choices struct {
	Boards []string `json:"boards"`
	Years  []int    `json:"years"`
	Exams  []string `json:"exams"`
}

// sourceChoices lists the boards, years and exams that past-paper questions name, for the filter menus.
func sourceChoices(r *web.Request) (choices, error) {
	var c choices
	var err error
	if c.Boards, err = db.Select[string](r, "select distinct board from question_sources where board is not null and board <> '' order by board"); err != nil {
		return c, err
	}
	if c.Years, err = db.Select[int](r, "select distinct year from question_sources where year is not null order by year desc"); err != nil {
		return c, err
	}
	c.Exams, err = db.Select[string](r, "select distinct exam from question_sources where exam <> '' order by exam")

	return c, err
}

func syllabus(r *web.Request) ([]catalog.SubjectChoice, []catalog.ChapterChoice, error) {
	subjects, err := catalog.SubjectChoices(r)
	if err != nil {
		return nil, nil, err
	}
	chapters, err := catalog.ChapterChoices(r)

	return subjects, chapters, err
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

func byPart(q *model.Builder[models.CQPart]) *model.Builder[models.CQPart] {
	return q.OrderBy("part")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// DraftTranslation answers with the saved question written in its other version by AI. The editor fills it in for a
// person to check; nothing is saved here.
func DraftTranslation(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().
		WithQuery("options", byPosition).
		WithQuery("parts", byPart).
		With("subject").
		FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditQuestion(&question)); err != nil {
		return web.Fail(err)
	}
	draft, err := actions.DraftTranslation(r, question, models.CurrentUser(r).ID)
	if err != nil {
		return web.Invalid("translation", "The AI could not write it: "+err.Error())
	}

	return web.JSON(draft)
}

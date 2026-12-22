package adminquestionpapers

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

const localTime = "2006-01-02T15:04"

type Filters struct {
	Search    string `json:"search"`
	Exam      string `json:"exam"`
	Board     string `json:"board"`
	Status    string `json:"status"`
	SubjectID int64  `json:"subject_id"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Exam, rule.When(f.Exam != "", rule.In(models.SourceExams...))),
		rule.Field(&f.Board, rule.When(f.Board != "", rule.In(models.Boards...))),
		rule.Field(&f.Status, rule.When(f.Status != "", rule.In(string(models.PaperRightsPending), string(models.PaperRightsAuthorized), string(models.PaperRightsDenied)))),
		rule.Field(&f.SubjectID, rule.Min(0)),
	)
}

type listedPaper struct {
	ID           int64                    `json:"id"`
	SourceKey    string                   `json:"source_key"`
	Exam         string                   `json:"exam"`
	Board        *string                  `json:"board"`
	Year         *int                     `json:"year"`
	PaperCode    *string                  `json:"paper_code"`
	RightsStatus models.PaperRightsStatus `json:"rights_status"`
	Subject      *models.Subject          `json:"subject"`
	SourcesCount *int                     `json:"sources_count"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query, err := papersInUserScope(r)
	if err != nil {
		return web.Fail(err)
	}
	query = query.With("subject").WithCount("sources")
	if filters.Search != "" {
		like := "%" + strings.TrimSpace(filters.Search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.QuestionPaper]) *model.Builder[models.QuestionPaper] {
			return q.WhereLike("source_key", like, false).OrWhereLike("paper_code", like, false)
		})
	}
	if filters.Exam != "" {
		query = query.WhereEq("exam", filters.Exam)
	}
	if filters.Board != "" {
		query = query.WhereEq("board", filters.Board)
	}
	if filters.Status != "" {
		query = query.WhereEq("rights_status", filters.Status)
	}
	if filters.SubjectID != 0 {
		query = query.WhereEq("subject_id", filters.SubjectID)
	}
	papers, err := query.OrderByDesc("year").OrderByDesc("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := subjectsInUserScope(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPapers/Index", inertia.Props{
		"papers": papers.WithQueryString().Map(func(p models.QuestionPaper) listedPaper {
			return listedPaper{
				ID: p.ID, SourceKey: p.SourceKey, Exam: p.Exam, Board: p.Board, Year: p.Year,
				PaperCode: p.PaperCode, RightsStatus: p.RightsStatus, Subject: p.Subject,
				SourcesCount: p.SourcesCount,
			}
		}),
		"filters": filters, "subjects": subjects,
		"exams": models.SourceExams, "boards": models.Boards,
		"rightsStatuses": paperRightsStatuses(),
	})
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PaperForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := canManageSubject(r, form.SubjectID); invalid != nil {
		return invalid
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	if invalid := canManageRightsStatus(r, form.SubjectID, models.PaperRightsPending, models.PaperRightsStatus(values["rights_status"].(string))); invalid != nil {
		return invalid
	}
	exists, err := model.Query[models.QuestionPaper]().WhereEq("source_key", values["source_key"]).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("source_key", "This source key is already in use.")
	}

	paper := models.QuestionPaper{}
	form.fill(&paper, values)
	if err := model.Create(r, &paper); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question_paper.created", "question_paper", paper.ID, map[string]any{
		"source_key": paper.SourceKey, "rights_status": paper.RightsStatus,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Paper source saved.")

	return web.RedirectRoute("admin.question-papers.show", "question_paper", paper.ID)
}

func Show(r *web.Request) *web.Response {
	query, err := papersInUserScope(r)
	if err != nil {
		return web.Fail(err)
	}
	paper, err := query.
		With("subject").
		WithQuery("sources", func(q *model.Builder[models.QuestionSource]) *model.Builder[models.QuestionSource] {
			return q.With("question.subject", "question.chapter").OrderBy("id")
		}).
		WithCount("sources").
		FromRoute(r, "question_paper")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPapers/Show", inertia.Props{
		"paper":           viewPaper(&paper),
		"canAddQuestions": paper.RightsStatus == models.PaperRightsAuthorized,
	})
}

func Edit(r *web.Request) *web.Response {
	paper, err := scopedPaper(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &paper)
}

func Update(r *web.Request) *web.Response {
	paper, err := scopedPaper(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PaperForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.SourceKey != paper.SourceKey {
		return web.Invalid("source_key", "The source key cannot be changed after a paper has been created.")
	}
	if invalid := canManageSubject(r, form.SubjectID); invalid != nil {
		return invalid
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	nextStatus := models.PaperRightsStatus(values["rights_status"].(string))
	rightsDetailsChanged := values["source_url"] != paper.SourceURL ||
		values["source_hash"] != paper.SourceHash ||
		values["rights_basis"] != string(paper.RightsBasis) ||
		values["rights_reference"] != paper.RightsReference ||
		!sameTime(values["rights_verified_at"].(*time.Time), paper.RightsVerifiedAt)
	if rightsDetailsChanged || nextStatus != paper.RightsStatus {
		if invalid := canManageRights(r, form.SubjectID); invalid != nil {
			return invalid
		}
	}

	sourceCount, err := model.Query[models.QuestionSource]().WhereEq("paper_id", paper.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if sourceCount > 0 && (form.Exam != paper.Exam || !sameText(form.Board, paper.Board) ||
		form.Year != valueInt(paper.Year) || form.SubjectID != paper.SubjectID) {
		return web.Invalid("exam", "Exam, board, year, and subject cannot change after questions are linked to this paper.")
	}

	if err := model.Update(r, &paper, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "question_paper.updated", "question_paper", paper.ID, map[string]any{
		"source_key": paper.SourceKey, "rights_status": paper.RightsStatus,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Paper source updated.")

	return web.RedirectRoute("admin.question-papers.show", "question_paper", paper.ID)
}

type PaperForm struct {
	SourceKey        string `json:"source_key"`
	Exam             string `json:"exam"`
	Board            string `json:"board"`
	Year             int    `json:"year"`
	SubjectID        int64  `json:"subject_id"`
	PaperCode        string `json:"paper_code"`
	SourceURL        string `json:"source_url"`
	SourceHash       string `json:"source_hash"`
	RightsBasis      string `json:"rights_basis"`
	RightsReference  string `json:"rights_reference"`
	RightsStatus     string `json:"rights_status"`
	RightsVerifiedAt string `json:"rights_verified_at"`
}

func (f *PaperForm) Rules() validation.Rules {
	boardRequired := f.Exam == "SSC" || f.Exam == "HSC"
	return validation.For(f,
		rule.Field(&f.SourceKey, rule.Required, rule.Max(120)),
		rule.Field(&f.Exam, rule.Required, rule.In(models.SourceExams...)),
		rule.Field(&f.Board, rule.When(boardRequired, rule.Required), rule.When(f.Board != "", rule.In(models.Boards...))),
		rule.Field(&f.Year, rule.Required, rule.Between(1990, 2100)),
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
		rule.Field(&f.PaperCode, rule.Max(100)),
		rule.Field(&f.SourceURL, rule.Required, rule.Max(1000), rule.URLSchemes("https", "http")),
		rule.Field(&f.SourceHash, rule.Required, rule.Regex(`^[a-fA-F0-9]{64}$`)),
		rule.Field(&f.RightsBasis, rule.Required, rule.In(
			string(models.OpenLicense), string(models.WrittenPermission),
			string(models.PublicDomain), string(models.RightsHolderOwned),
		)),
		rule.Field(&f.RightsReference, rule.Required, rule.Max(2000)),
		rule.Field(&f.RightsStatus, rule.When(f.RightsStatus != "", rule.In(
			string(models.PaperRightsPending), string(models.PaperRightsAuthorized), string(models.PaperRightsDenied),
		))),
		rule.Field(&f.RightsVerifiedAt, rule.When(f.RightsStatus == string(models.PaperRightsAuthorized), rule.Required, rule.DateFormat(localTime)),
			rule.When(f.RightsVerifiedAt != "", rule.DateFormat(localTime))),
	)
}

func (f *PaperForm) values() (db.Values, *web.Response) {
	status := f.RightsStatus
	if status == "" {
		status = string(models.PaperRightsPending)
	}
	var verifiedAt *time.Time
	if f.RightsVerifiedAt != "" {
		value, err := time.ParseInLocation(localTime, f.RightsVerifiedAt, actions.Dhaka)
		if err != nil {
			return nil, web.Invalid("rights_verified_at", "Enter a valid Bangladesh date and time.")
		}
		value = value.UTC()
		verifiedAt = &value
	}

	var board, paperCode *string
	if strings.TrimSpace(f.Board) != "" {
		board = stringPointer(strings.TrimSpace(f.Board))
	}
	if strings.TrimSpace(f.PaperCode) != "" {
		paperCode = stringPointer(strings.TrimSpace(f.PaperCode))
	}

	return db.Values{
		"source_key":         strings.TrimSpace(f.SourceKey),
		"exam":               strings.TrimSpace(f.Exam),
		"board":              board,
		"year":               f.Year,
		"subject_id":         f.SubjectID,
		"paper_code":         paperCode,
		"source_url":         strings.TrimSpace(f.SourceURL),
		"source_hash":        strings.ToLower(strings.TrimSpace(f.SourceHash)),
		"rights_basis":       f.RightsBasis,
		"rights_reference":   strings.TrimSpace(f.RightsReference),
		"rights_status":      status,
		"rights_verified_at": verifiedAt,
	}, nil
}

func (f *PaperForm) fill(paper *models.QuestionPaper, values db.Values) {
	paper.SourceKey = values["source_key"].(string)
	paper.Exam = values["exam"].(string)
	paper.Board = values["board"].(*string)
	paper.Year = intPointer(values["year"].(int))
	paper.SubjectID = values["subject_id"].(int64)
	paper.PaperCode = values["paper_code"].(*string)
	paper.SourceURL = values["source_url"].(string)
	paper.SourceHash = values["source_hash"].(string)
	paper.RightsBasis = models.PaperRightsBasis(values["rights_basis"].(string))
	paper.RightsReference = values["rights_reference"].(string)
	paper.RightsStatus = models.PaperRightsStatus(values["rights_status"].(string))
	paper.RightsVerifiedAt = values["rights_verified_at"].(*time.Time)
}

type paperView struct {
	ID               int64                    `json:"id"`
	SourceKey        string                   `json:"source_key"`
	Exam             string                   `json:"exam"`
	Board            *string                  `json:"board"`
	Year             *int                     `json:"year"`
	SubjectID        int64                    `json:"subject_id"`
	PaperCode        *string                  `json:"paper_code"`
	SourceURL        string                   `json:"source_url"`
	SourceHash       string                   `json:"source_hash"`
	RightsBasis      models.PaperRightsBasis  `json:"rights_basis"`
	RightsReference  string                   `json:"rights_reference"`
	RightsStatus     models.PaperRightsStatus `json:"rights_status"`
	RightsVerifiedAt string                   `json:"rights_verified_at"`
	Subject          *models.Subject          `json:"subject,omitempty"`
	Sources          []models.QuestionSource  `json:"sources,omitempty"`
	SourcesCount     *int                     `json:"sources_count,omitempty"`
}

func renderForm(r *web.Request, paper *models.QuestionPaper) *web.Response {
	subjects, err := subjectsInUserScope(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	canPublishSubjectIDs := make([]int64, 0, len(subjects))
	for _, subject := range subjects {
		target, err := models.SubjectTarget(r, subject.ID)
		if err != nil {
			return web.Fail(err)
		}
		if user.Can(r, permissions.QuestionsPublish, target) {
			canPublishSubjectIDs = append(canPublishSubjectIDs, subject.ID)
		}
	}
	return inertia.Render("Admin/QuestionPapers/Edit", inertia.Props{
		"paper":                viewPaper(paper),
		"subjects":             subjects,
		"exams":                models.SourceExams,
		"boards":               models.Boards,
		"rightsBases":          paperRightsBases(),
		"rightsStatuses":       paperRightsStatuses(),
		"canPublishSubjectIDs": canPublishSubjectIDs,
	})
}

func papersInUserScope(r *web.Request) (*model.Builder[models.QuestionPaper], error) {
	scopes, everywhere, err := userScopes(r)
	if err != nil {
		return nil, err
	}

	return actions.InSubjectScope(model.Query[models.QuestionPaper](), "subject_id", scopes, everywhere), nil
}

func subjectsInUserScope(r *web.Request) ([]models.Subject, error) {
	scopes, everywhere, err := userScopes(r)
	if err != nil {
		return nil, err
	}

	return actions.InSubjectScope(model.Query[models.Subject](), "id", scopes, everywhere).OrderBy("sort").Get(r)
}

func scopedPaper(r *web.Request) (models.QuestionPaper, error) {
	query, err := papersInUserScope(r)
	if err != nil {
		return models.QuestionPaper{}, err
	}

	return query.FromRoute(r, "question_paper")
}

func userScopes(r *web.Request) ([]models.Scope, bool, error) {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return nil, false, err
	}
	importScopes, importEverywhere := access.Scopes(permissions.QuestionsImport)
	publishScopes, publishEverywhere := access.Scopes(permissions.QuestionsPublish)
	everywhere := importEverywhere || publishEverywhere
	scopes := append(importScopes, publishScopes...)
	relevant := make([]models.Scope, 0, len(scopes))
	for _, scope := range scopes {
		if len(scope.Subjects)+len(scope.Tracks)+len(scope.Levels) > 0 {
			relevant = append(relevant, scope)
		}
	}
	if !everywhere && len(relevant) == 0 {
		relevant = []models.Scope{{Subjects: []string{"__no_subject_access__"}}}
	}

	return relevant, everywhere, nil
}

func viewPaper(paper *models.QuestionPaper) *paperView {
	if paper == nil {
		return nil
	}
	out := &paperView{
		ID: paper.ID, SourceKey: paper.SourceKey, Exam: paper.Exam, Board: paper.Board, Year: paper.Year,
		SubjectID: paper.SubjectID, PaperCode: paper.PaperCode, SourceURL: paper.SourceURL,
		SourceHash: paper.SourceHash, RightsBasis: paper.RightsBasis, RightsReference: paper.RightsReference,
		RightsStatus: paper.RightsStatus, Subject: paper.Subject, Sources: paper.Sources,
		SourcesCount: paper.SourcesCount,
	}
	if paper.RightsVerifiedAt != nil {
		out.RightsVerifiedAt = paper.RightsVerifiedAt.In(actions.Dhaka).Format(localTime)
	}

	return out
}

func canManageRightsStatus(r *web.Request, subjectID int64, current, next models.PaperRightsStatus) *web.Response {
	if next == "" || current == next {
		return nil
	}

	return canManageRights(r, subjectID)
}

func canManageRights(r *web.Request, subjectID int64) *web.Response {
	target, err := models.SubjectTarget(r, subjectID)
	if err != nil {
		return web.Fail(err)
	}
	if !models.CurrentUser(r).Can(r, permissions.QuestionsPublish, target) {
		return web.Abort(403)
	}

	return nil
}

func sameTime(value, current *time.Time) bool {
	if value == nil || current == nil {
		return value == nil && current == nil
	}

	return value.Equal(*current)
}

func canManageSubject(r *web.Request, subjectID int64) *web.Response {
	target, err := models.SubjectTarget(r, subjectID)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if !user.Can(r, permissions.QuestionsImport, target) && !user.Can(r, permissions.QuestionsPublish, target) {
		return web.Abort(403)
	}

	return nil
}

func paperRightsBases() []models.PaperRightsBasis {
	return []models.PaperRightsBasis{
		models.OpenLicense, models.WrittenPermission, models.PublicDomain, models.RightsHolderOwned,
	}
}

func paperRightsStatuses() []models.PaperRightsStatus {
	return []models.PaperRightsStatus{
		models.PaperRightsPending, models.PaperRightsAuthorized, models.PaperRightsDenied,
	}
}

func sameText(value string, current *string) bool {
	if current == nil {
		return strings.TrimSpace(value) == ""
	}

	return strings.TrimSpace(value) == *current
}

func valueInt(value *int) int {
	if value == nil {
		return 0
	}

	return *value
}

func stringPointer(value string) *string {
	return &value
}

func intPointer(value int) *int {
	return &value
}

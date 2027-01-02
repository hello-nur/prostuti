package adminquestionpapers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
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
		rule.Field(&f.Status, rule.When(f.Status != "", rule.In(rightsStatusNames()...))),
		rule.Field(&f.SubjectID, rule.Min(0)),
	)
}

type listedPaper struct {
	ID           int64                    `json:"id"`
	SourceKey    string                   `json:"source_key"`
	Name         string                   `json:"name"`
	Exam         string                   `json:"exam"`
	Board        *string                  `json:"board"`
	Year         *int                     `json:"year"`
	PaperCode    *string                  `json:"paper_code"`
	RightsStatus models.PaperRightsStatus `json:"rights_status"`
	Subject      *models.Subject          `json:"subject"`
	Track        *models.Track            `json:"track"`
	SourcesCount *int                     `json:"sources_count"`
	Waiting      int                      `json:"waiting"`
	PublishedAt  *time.Time               `json:"published_at"`
	CanPublish   bool                     `json:"can_publish"`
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
	query = query.With("subject", "track").WithCount("sources")
	if filters.Search != "" {
		like := "%" + strings.TrimSpace(filters.Search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.QuestionPaper]) *model.Builder[models.QuestionPaper] {
			return q.WhereLike("source_key", like, false).OrWhereLike("paper_code", like, false).
				OrWhereLike("name_en", like, false).OrWhereLike("name_bn", like, false).OrWhereLike("institution", like, false)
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

	ids := make([]int64, len(papers.Items()))
	for i, p := range papers.Items() {
		ids[i] = p.ID
	}
	waiting, err := actions.WaitingForPapers(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsPublish)
	mayPublish, err := actions.InSubjectScope(model.Query[models.QuestionPaper]().WhereIn("id", ids), "subject_id", scopes, everywhere).Pluck[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := subjectsInUserScope(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPapers/Index", inertia.Props{
		"papers": papers.WithQueryString().Map(func(p models.QuestionPaper) listedPaper {
			name, _ := actions.PaperName(p)

			return listedPaper{
				ID: p.ID, SourceKey: p.SourceKey, Name: name, Track: p.Track, PublishedAt: p.PublishedAt, Exam: p.Exam, Board: p.Board, Year: p.Year,
				PaperCode: p.PaperCode, RightsStatus: p.RightsStatus, Subject: p.Subject,
				SourcesCount: p.SourcesCount, Waiting: waiting[p.ID], CanPublish: slices.Contains(mayPublish, p.ID),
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
	if invalid := CanManageSubject(r, form.SubjectID); invalid != nil {
		return invalid
	}
	values, invalid := form.values()
	if invalid != nil {
		return invalid
	}
	if invalid := canManageRightsStatus(r, form.SubjectID, models.PaperRightsPending, models.PaperRightsStatus(values["rights_status"].(string))); invalid != nil {
		return invalid
	}
	key, err := freeKey(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	if key == "" {
		return web.Invalid("source_key", "This source key is already in use.")
	}
	values["source_key"] = key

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
		With("subject", "track").
		WithQuery("sources", func(q *model.Builder[models.QuestionSource]) *model.Builder[models.QuestionSource] {
			return q.With("question.subject", "question.chapter").OrderBy("id")
		}).
		WithCount("sources").
		FromRoute(r, "question_paper")
	if err != nil {
		return web.Fail(err)
	}

	slices.SortStableFunc(paper.Sources, func(a, b models.QuestionSource) int {
		return actions.ComparePaperItems(itemOf(a), itemOf(b))
	})
	target, err := paperTarget(r, SubjectID(paper))
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	canPublish := user.Can(r, permissions.QuestionsPublish, target)
	prepared, err := actions.PaperDraftQuestions(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := actions.WaitingForPapers(r, []int64{paper.ID})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPapers/Show", inertia.Props{
		"paper":           viewPaper(&paper),
		"canAddQuestions": paper.RightsStatus.Usable(),
		"canImport":       paper.RightsStatus.Usable() && user.Can(r, permissions.QuestionsImport, target),
		"canPublish":      canPublish,
		"prepared":        prepared,
		"inBank":          waiting[paper.ID] - len(prepared),
	})
}

func Edit(r *web.Request) *web.Response {
	paper, err := Scoped(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &paper)
}

func Update(r *web.Request) *web.Response {
	paper, err := Scoped(r)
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
	if invalid := CanManageSubject(r, form.SubjectID); invalid != nil {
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
		form.Year != valueInt(paper.Year) || form.SubjectID != SubjectID(paper) ||
		!sameText(form.Institution, paper.Institution) || !sameText(form.Unit, paper.Unit)) {
		return web.Invalid("exam", "Exam, board, university, unit, year, and subject cannot change after questions are linked to this paper.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &paper, values); err != nil {
			return err
		}

		return actions.FillPaper(ctx, paper)
	})
	if err != nil {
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

	// Whole marks a paper across several subjects, which has no SubjectID; TrackID then says whose it is.
	Whole           bool    `json:"whole"`
	TrackID         int64   `json:"track_id"`
	Institution     string  `json:"institution"`
	Unit            string  `json:"unit"`
	NameEn          string  `json:"name_en"`
	NameBn          string  `json:"name_bn"`
	DurationMinutes int     `json:"duration_minutes"`
	NegativeMark    float64 `json:"negative_mark"`
}

func (f *PaperForm) Rules() validation.Rules {
	boardRequired := f.Exam == "SSC" || f.Exam == "HSC"
	return validation.For(f,
		rule.Field(&f.SourceKey, rule.Max(120)),
		rule.Field(&f.Exam, rule.Required, rule.In(models.SourceExams...)),
		rule.Field(&f.Board, rule.When(boardRequired, rule.Required), rule.When(f.Board != "", rule.In(models.Boards...))),
		rule.Field(&f.Year, rule.Required, rule.Between(actions.FirstPaperYear, 2100)),
		rule.Field(&f.SubjectID, rule.When(!f.Whole, rule.Required, model.Exists[models.Subject]())),
		rule.Field(&f.TrackID, rule.When(f.TrackID != 0, model.Exists[models.Track]())),
		rule.Field(&f.Institution, rule.When(f.Exam == "Admission", rule.Required), rule.Max(150)),
		rule.Field(&f.Unit, rule.Max(40)),
		rule.Field(&f.NameEn, rule.Max(200)),
		rule.Field(&f.NameBn, rule.Max(200)),
		rule.Field(&f.DurationMinutes, rule.Between(0, 600)),
		rule.Field(&f.NegativeMark, rule.Between(0, 5)),
		rule.Field(&f.PaperCode, rule.Max(100)),
		rule.Field(&f.SourceURL, rule.Required, rule.Max(1000), rule.URLSchemes("https", "http")),
		rule.Field(&f.SourceHash, rule.Required, rule.Regex(`^[a-fA-F0-9]{64}$`)),
		rule.Field(&f.RightsBasis, rule.Required, rule.In(
			string(models.OpenLicense), string(models.WrittenPermission),
			string(models.PublicDomain), string(models.RightsHolderOwned), string(models.RightsUnconfirmed),
		)),
		rule.Field(&f.RightsReference, rule.Required, rule.Max(2000)),
		rule.Field(&f.RightsStatus, rule.When(f.RightsStatus != "", rule.In(rightsStatusNames()...))),
		rule.Field(&f.RightsVerifiedAt, rule.When(f.RightsStatus == string(models.PaperRightsAuthorized), rule.Required, rule.DateFormat(localTime)),
			rule.When(f.RightsVerifiedAt != "", rule.DateFormat(localTime))),
	)
}

func (f *PaperForm) values() (db.Values, *web.Response) {
	status := f.RightsStatus
	if status == "" {
		status = string(models.PaperRightsPending)
	}
	if status == string(models.PaperRightsAuthorized) && f.RightsBasis == string(models.RightsUnconfirmed) {
		return nil, web.Invalid("rights_basis", "Say why Prostuti may use this paper before you authorize it.")
	}
	basis := f.RightsBasis
	if status == string(models.PaperNoPermission) {
		basis = string(models.RightsUnconfirmed)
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

	var subject, track *int64
	if f.Whole {
		f.SubjectID = 0
		if f.TrackID != 0 {
			track = &f.TrackID
		}
	} else {
		subject = &f.SubjectID
	}
	var minutes *int
	if f.DurationMinutes > 0 {
		minutes = &f.DurationMinutes
	}

	return db.Values{
		"source_key":         strings.TrimSpace(f.SourceKey),
		"exam":               strings.TrimSpace(f.Exam),
		"board":              textPointer(f.Board),
		"institution":        textPointer(f.Institution),
		"unit":               textPointer(f.Unit),
		"year":               f.Year,
		"subject_id":         subject,
		"track_id":           track,
		"name_en":            textPointer(f.NameEn),
		"name_bn":            textPointer(f.NameBn),
		"duration_minutes":   minutes,
		"negative_mark":      f.NegativeMark,
		"paper_code":         textPointer(f.PaperCode),
		"source_url":         strings.TrimSpace(f.SourceURL),
		"source_hash":        strings.ToLower(strings.TrimSpace(f.SourceHash)),
		"rights_basis":       basis,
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
	paper.SubjectID = values["subject_id"].(*int64)
	paper.TrackID = values["track_id"].(*int64)
	paper.Institution = values["institution"].(*string)
	paper.Unit = values["unit"].(*string)
	paper.NameEn = values["name_en"].(*string)
	paper.NameBn = values["name_bn"].(*string)
	paper.DurationMinutes = values["duration_minutes"].(*int)
	paper.NegativeMark = values["negative_mark"].(float64)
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
	SubjectID        *int64                   `json:"subject_id"`
	TrackID          *int64                   `json:"track_id"`
	Institution      *string                  `json:"institution"`
	Unit             *string                  `json:"unit"`
	NameEn           *string                  `json:"name_en"`
	NameBn           *string                  `json:"name_bn"`
	TitleEn          string                   `json:"title_en"`
	TitleBn          string                   `json:"title_bn"`
	DurationMinutes  *int                     `json:"duration_minutes"`
	NegativeMark     float64                  `json:"negative_mark"`
	PublishedAt      *time.Time               `json:"published_at"`
	Track            *models.Track            `json:"track,omitempty"`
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
	tracks, err := catalog.AllTracks(r)
	if err != nil {
		return web.Fail(err)
	}
	_, everywhere, err := userScopes(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/QuestionPapers/Edit", inertia.Props{
		"tracks": tracks,
		// Papers across several subjects belong to no one subject, so only staff of every subject manage them.
		"canManageWhole":       everywhere,
		"canPublishWhole":      user.Can(r, permissions.QuestionsPublish, noSubject),
		"paper":                viewPaper(paper),
		"subjects":             subjects,
		"exams":                models.SourceExams,
		"boards":               models.Boards,
		"rightsBases":          paperRightsBases(),
		"rightsStatuses":       paperRightsStatuses(),
		"canPublishSubjectIDs": canPublishSubjectIDs,
	})
}

// Mine finds a paper by its number among those the user may work on.
func Mine(r *web.Request, id int64) (models.QuestionPaper, error) {
	query, err := papersInUserScope(r)
	if err != nil {
		return models.QuestionPaper{}, err
	}

	return query.With("subject").Find(r, id)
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

// Scoped is the paper in the address, among those the user may work on.
func Scoped(r *web.Request) (models.QuestionPaper, error) {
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
	titleEn, titleBn := actions.PaperName(*paper)
	out := &paperView{
		TrackID: paper.TrackID, Institution: paper.Institution, Unit: paper.Unit, NameEn: paper.NameEn, NameBn: paper.NameBn,
		TitleEn: titleEn, TitleBn: titleBn, DurationMinutes: paper.DurationMinutes, NegativeMark: paper.NegativeMark,
		PublishedAt: paper.PublishedAt, Track: paper.Track,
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
	target, err := paperTarget(r, subjectID)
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

// CanManageSubject refuses staff who may neither import nor publish questions of the subject; 0 is a paper across several.
func CanManageSubject(r *web.Request, subjectID int64) *web.Response {
	target, err := paperTarget(r, subjectID)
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
		models.OpenLicense, models.WrittenPermission, models.PublicDomain, models.RightsHolderOwned, models.RightsUnconfirmed,
	}
}

func paperRightsStatuses() []models.PaperRightsStatus {
	return []models.PaperRightsStatus{
		models.PaperRightsPending, models.PaperRightsAuthorized, models.PaperNoPermission, models.PaperRightsDenied,
	}
}

func rightsStatusNames() []string {
	statuses := paperRightsStatuses()
	names := make([]string, len(statuses))
	for i, status := range statuses {
		names[i] = string(status)
	}

	return names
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

func textPointer(value string) *string {
	if value = strings.TrimSpace(value); value == "" {
		return nil
	}

	return &value
}

func itemOf(s models.QuestionSource) string {
	if s.PaperItem == nil {
		return ""
	}

	return *s.PaperItem
}

// SubjectID is the paper's subject, or 0 for a paper across several.
func SubjectID(paper models.QuestionPaper) int64 {
	if paper.SubjectID == nil {
		return 0
	}

	return *paper.SubjectID
}

// noSubject matches no scope, so only staff who hold a permission everywhere pass a check on it.
var noSubject = models.Target{Subjects: []string{""}}

func paperTarget(r *web.Request, subjectID int64) (models.Target, error) {
	if subjectID == 0 {
		return noSubject, nil
	}

	return models.SubjectTarget(r, subjectID)
}

// freeKey is the key staff typed, or one made from the paper's details; "" when the typed key is taken.
func freeKey(r *web.Request, form *PaperForm) (string, error) {
	typed := strings.TrimSpace(form.SourceKey)
	base := typed
	if base == "" {
		parts := []string{form.Exam, form.Board, form.Institution, form.Unit}
		if !form.Whole {
			subject, err := model.Find[models.Subject](r, form.SubjectID)
			if err != nil {
				return "", err
			}
			parts = append(parts, subject.Slug)
		}
		base = actions.Slugify(strings.Join(append(parts, form.PaperCode, strconv.Itoa(form.Year)), " "), 110)
	}
	for n := 1; ; n++ {
		key := base
		if n > 1 {
			key = fmt.Sprintf("%s-%d", base, n)
		}
		taken, err := model.Query[models.QuestionPaper]().WhereEq("source_key", key).Exists(r)
		if err != nil {
			return "", err
		}
		if !taken {
			return key, nil
		}
		if typed != "" {
			return "", nil
		}
	}
}

// Publish opens a whole paper to students.
func Publish(r *web.Request) *web.Response {
	paper, invalid := publishable(r)
	if invalid != nil {
		return invalid
	}
	shown, err := actions.PublishPaper(r, &paper, models.CurrentUser(r).ID)
	switch {
	case errors.Is(err, actions.ErrPaperDenied):
		return web.Invalid("paper", "Its owner refused. If that has changed, change the rights status in Edit paper.")
	case errors.Is(err, actions.ErrPaperEmpty):
		return web.Invalid("paper", "This paper has no question that is ready. Add one or approve one first.")
	case err != nil:
		return web.Fail(err)
	}
	questions := "1 question"
	if shown != 1 {
		questions = fmt.Sprintf("%d questions", shown)
	}

	return published(r, &paper, "question_paper.published", "Students can open this paper now, with "+questions+".")
}

// Unpublish takes a whole paper back from students.
func Unpublish(r *web.Request) *web.Response {
	paper, invalid := publishable(r)
	if invalid != nil {
		return invalid
	}
	if err := actions.TakeDownPaper(r, &paper); err != nil {
		return web.Fail(err)
	}

	return published(r, &paper, "question_paper.unpublished", "Students no longer see this paper.")
}

func publishable(r *web.Request) (models.QuestionPaper, *web.Response) {
	paper, err := Scoped(r)
	if err != nil {
		return paper, web.Fail(err)
	}

	return paper, canManageRights(r, SubjectID(paper))
}

func published(r *web.Request, paper *models.QuestionPaper, action, toast string) *web.Response {
	if err := actions.Audit(r, action, "question_paper", paper.ID, map[string]any{"source_key": paper.SourceKey, "rights_status": paper.RightsStatus}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}

// PlaceForm says where on the paper a question stands, such as "MCQ 12".
type PlaceForm struct {
	QuestionID int64  `json:"question_id"`
	Item       string `json:"item"`
}

func (f *PlaceForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Item, rule.Required, rule.Max(40)))
}

// AddQuestion puts a question that is already in the bank on the paper.
func AddQuestion(r *web.Request) *web.Response {
	paper, err := Scoped(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PlaceForm]()
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere, err := userScopes(r)
	if err != nil {
		return web.Fail(err)
	}
	question, err := actions.InSubjectScope(model.Query[models.Question](), "subject_id", scopes, everywhere).Find(r, form.QuestionID)
	if db.IsNotFound(err) {
		return web.Invalid("question_id", "There is no question with this number.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AddToPaper(r, question, paper, form.Item); err != nil {
		return web.Invalid("item", "This question could not be added: "+err.Error()+".")
	}

	return placed(r, paper, "question_paper.question_added", question.ID, form.Item, "Question added to the paper.")
}

// MoveQuestion changes a question's place on the paper.
func MoveQuestion(r *web.Request) *web.Response {
	paper, source, invalid := placedSource(r)
	if invalid != nil {
		return invalid
	}
	form, err := r.Validate[PlaceForm]()
	if err != nil {
		return web.Fail(err)
	}
	item := strings.TrimSpace(form.Item)
	taken, err := model.Query[models.QuestionSource]().WhereEq("paper_id", paper.ID).WhereEq("paper_item", item).WhereNe("id", source.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("item", item+" is already on this paper.")
	}
	if err := model.Update(r, &source, db.Values{"paper_item": item}); err != nil {
		return web.Fail(err)
	}

	return placed(r, paper, "question_paper.question_moved", source.QuestionID, item, "Place saved.")
}

// RemoveQuestion takes a question off the paper. The question itself stays in the bank.
func RemoveQuestion(r *web.Request) *web.Response {
	paper, source, invalid := placedSource(r)
	if invalid != nil {
		return invalid
	}
	if err := model.Delete(r, &source); err != nil {
		return web.Fail(err)
	}

	return placed(r, paper, "question_paper.question_removed", source.QuestionID, itemOf(source), "Question taken off the paper.")
}

func placedSource(r *web.Request) (models.QuestionPaper, models.QuestionSource, *web.Response) {
	paper, err := Scoped(r)
	if err != nil {
		return paper, models.QuestionSource{}, web.Fail(err)
	}
	source, err := model.Query[models.QuestionSource]().WhereEq("paper_id", paper.ID).FromRoute(r, "source")
	if err != nil {
		return paper, source, web.Fail(err)
	}

	return paper, source, nil
}

func placed(r *web.Request, paper models.QuestionPaper, action string, questionID int64, item, toast string) *web.Response {
	err := actions.Audit(r, action, "question_paper", paper.ID, map[string]any{"question_id": questionID, "item": item})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}

func intPointer(value int) *int {
	return &value
}

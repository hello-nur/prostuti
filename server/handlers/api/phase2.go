package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/bookmarks"
	"app/handlers/exams"
	"app/handlers/savedresults"
	"app/handlers/sheets"
	"app/models"
)

// Live lists the exams for the student's group: live ones by time, then ready-made mock exams.
func Live(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	now := date.Now(r)

	list, err := exams.Visible(r, user).WithCount("questions").
		OrderByRaw("case when kind = 'live' then 0 else 1 end").
		OrderByDesc("starts_at").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type item struct {
		models.Exam
		State     string `json:"state"`
		AttemptID *int64 `json:"attempt_id"`
	}
	mine := map[int64]int64{}
	if len(list) > 0 {
		ids := make([]int64, len(list))
		for i, e := range list {
			ids[i] = e.ID
		}
		sittings, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereIn("exam_id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, a := range sittings {
			mine[*a.ExamID] = a.ID
		}
	}

	out := make([]item, len(list))
	for i, e := range list {
		out[i] = item{Exam: e, State: exams.State(&e, now)}
		if id, ok := mine[e.ID]; ok {
			out[i].AttemptID = &id
		}
	}

	return web.JSON(map[string]any{"exams": out, "now": now})
}

// StartExam starts or resumes the student's sitting and returns its sheet, like a mock test.
func StartExam(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	exam, err := exams.Visible(r, user).FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}

	start, err := r.Validate[examStart]()
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := actions.StartExam(r, user, &exam, actions.DeviceID(r), start.TakeOver)
	if errors.Is(err, actions.ErrOtherDevice) {
		return web.JSON(map[string]string{"message": err.Error(), "code": "other_device"}).WithStatus(409)
	}
	if errors.Is(err, actions.ErrLateEntry) {
		return web.JSON(map[string]string{"message": err.Error(), "code": "late_entry"}).WithStatus(409)
	}
	if errors.Is(err, actions.ErrExamClosed) || errors.Is(err, actions.ErrExamEmpty) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(409)
	}
	if err != nil {
		return web.Fail(err)
	}

	return sheet(r, attempt, 201)
}

// examStart is the optional body of POST /exams/{exam}/start: take_over moves a one-device sitting to this phone.
type examStart struct {
	TakeOver bool `json:"take_over"`
}

type rankQuery struct {
	District string `json:"district"`
}

// ExamLeaderboard ranks an exam's sittings once its results are open.
func ExamLeaderboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	exam, err := exams.Visible(r, user).FromRoute(r, "exam")
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[rankQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if !exam.ResultsOpen(date.Now(r)) || !exam.MeritOpen() {
		return web.JSON(map[string]any{"open": false, "opens_at": exam.EndsAt, "ranks": []any{}, "mine": nil})
	}

	ranks, mine, err := actions.Ranks(r, &exam, query.District, user.ID, 100)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"open": true, "ranks": ranks, "mine": mine})
}

// WeeklyLeaderboard ranks the student's group by correct answers since Saturday.
func WeeklyLeaderboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	query, err := r.Query[rankQuery]()
	if err != nil {
		return web.Fail(err)
	}

	ranks, mine, err := actions.WeeklyRanks(r, user.TrackSlug(), query.District, user.ID, 100)
	if err != nil {
		return web.Fail(err)
	}
	if user.LevelSlug() == actions.YoungLevel {
		ranks = []actions.RankRow{}
	}

	return web.JSON(map[string]any{"ranks": ranks, "mine": mine, "week_started": actions.WeekStart(date.Now(r))})
}

// Notices lists the notice board with the unread count, then marks it read.
func Notices(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	unread, err := actions.UnreadNotices(r, user)
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.VisibleNotices(user).OrderByDesc("pinned").Latest("published_at").OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"notices_seen_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"notices": list, "unread": unread})
}

// Results lists published results with their dates, official links and whether rolls can be searched.
func Results(r *web.Request) *web.Response {
	list, err := model.Query[models.ResultSource]().WhereEq("status", models.ExamPublished).
		OrderByDesc("result_date").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type item struct {
		models.ResultSource
		PDFURL     *string `json:"pdf_url"`
		Searchable bool    `json:"searchable"`
	}
	out := make([]item, len(list))
	for i, s := range list {
		out[i] = item{ResultSource: s, PDFURL: catalog.ImageURL(r, s.PDFPath), Searchable: s.RollsCount > 0}
	}

	return web.JSON(map[string]any{"results": out})
}

// RollCheck answers whether a roll passed, and saves the check in the student's results.
func RollCheck(r *web.Request) *web.Response {
	source, err := model.Query[models.ResultSource]().WhereEq("status", models.ExamPublished).FromRoute(r, "result")
	if err != nil {
		return web.Fail(err)
	}
	roll := r.PathValue("roll")
	if !validRoll(roll) || source.RollsCount == 0 {
		return web.Invalid("roll", "Enter the roll number in digits, for a result that has a roll list.")
	}

	outcome, err := actions.CheckRoll(r, models.CurrentUser(r), &source, roll)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"result_id": source.ID, "roll": roll, "outcome": outcome, "passed": outcome == actions.Passed})
}

func MyResults(r *web.Request) *web.Response {
	saved, err := model.Query[models.SavedResult]().WhereEq("user_id", models.CurrentUser(r).ID).Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"results": saved})
}

func SaveResult(r *web.Request) *web.Response {
	form, err := r.Validate[savedresults.Form]()
	if err != nil {
		return web.Fail(err)
	}

	saved := models.SavedResult{UserID: models.CurrentUser(r).ID, Title: form.Title, Roll: form.Roll, Outcome: form.Outcome}
	if err := model.Create(r, &saved); err != nil {
		return web.Fail(err)
	}

	return web.JSON(saved).WithStatus(201)
}

func RemoveResult(r *web.Request) *web.Response {
	saved, err := model.FromRoute[models.SavedResult](r, "saved")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnSavedResult(&saved)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &saved); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func validRoll(roll string) bool {
	if len(roll) < 4 || len(roll) > 10 {
		return false
	}
	for _, c := range roll {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

type packQuery struct {
	Version string `json:"version"`
	// Types lists the question types the app can show; older apps send none and get MCQs only.
	Types string `json:"types"`
}

// Pack is a subject's whole published MCQ set for offline practice. Its version changes whenever a question does,
// so the app downloads it again only when something changed.
func Pack(r *web.Request) *web.Response {
	subject, err := model.Query[models.Subject]().FromRouteBy(r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[packQuery]()
	if err != nil {
		return web.Fail(err)
	}

	type stamp struct {
		N       int        `db:"n"`
		Changed *time.Time `db:"changed"`
	}
	types := askedTypes(query.Types)
	stamps, err := db.Select[stamp](r, `select cast(count(*) as integer) as n, max(updated_at) as changed
		from questions where subject_id = ? and status = ? and type = any(?)`, subject.ID, models.Published, types)
	if err != nil {
		return web.Fail(err)
	}
	version := fmt.Sprintf("%d-0", stamps[0].N)
	if stamps[0].Changed != nil {
		version = fmt.Sprintf("%d-%d", stamps[0].N, stamps[0].Changed.Unix())
	}
	if len(types) > 1 {
		version += fmt.Sprintf("-t%d", len(types))
	}
	// A question's exams can change without the question, such as when a paper loses its reuse rights.
	type sourceStamp struct {
		N    int   `db:"n"`
		Last int64 `db:"last"`
	}
	past, err := db.Select[sourceStamp](r, `select cast(count(*) as integer) as n, coalesce(max(question_sources.id), 0) as last
		from question_sources join questions on questions.id = question_sources.question_id
		where questions.subject_id = ? and questions.status = ? and questions.origin <> ? and `+models.ShownSourceSQL, subject.ID, models.Published, models.FromAI)
	if err != nil {
		return web.Fail(err)
	}
	if past[0].N > 0 {
		version += fmt.Sprintf("-p%d-%d", past[0].N, past[0].Last)
	}
	sheetStamps, err := db.Select[stamp](r, `select cast(count(*) as integer) as n, max(sheet_updated_at) as changed
		from chapters where subject_id = ? and sheet_updated_at is not null`, subject.ID)
	if err != nil {
		return web.Fail(err)
	}
	if sheetStamps[0].Changed != nil {
		version += fmt.Sprintf("-s%d-%d", sheetStamps[0].N, sheetStamps[0].Changed.Unix())
	}
	cards, err := catalog.SubjectCards(r, subject.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(cards) > 0 {
		latest := cards[0].UpdatedAt
		for _, c := range cards {
			if c.UpdatedAt.After(latest) {
				latest = c.UpdatedAt
			}
		}
		version += fmt.Sprintf("-c%d-%d", len(cards), latest.Unix())
	}
	if query.Version == version {
		return web.JSON(map[string]any{"subject": subject.Slug, "version": version, "up_to_date": true})
	}

	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).OrderByRaw(models.AppNumberSQL).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var questions []models.Question
	// In steps: loading the options of a very large subject at once would pass PostgreSQL's 65,535 parameters a query.
	for step, err := range model.Query[models.Question]().WhereEq("status", models.Published).WhereIn("type", types).
		WhereEq("subject_id", subject.ID).With("chapter", "translation").WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).ChunkByID(r, 5000) {
		if err != nil {
			return web.Fail(err)
		}
		questions = append(questions, step...)
	}

	ids := make([]int64, len(questions))
	for i, q := range questions {
		ids[i] = q.ID
	}
	credits, err := catalog.CheckedBy(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	link := catalog.MediaLinker(r)
	out := make([]apiQuestion, 0, len(questions))
	for _, q := range questions {
		item := toAPI(r, link, q, subject.Slug)
		item.CheckedBy = credits[q.ID]
		out = append(out, item)
	}

	type packChapter struct {
		Number int    `json:"number"`
		Name   string `json:"name"`
		// Sheet is the address of the chapter's formula sheet PDF, when it has one.
		Sheet *string `json:"sheet,omitempty"`
	}
	chs := make([]packChapter, len(chapters))
	for i, c := range chapters {
		chs[i] = packChapter{Number: c.ForApp(), Name: c.Name}
		if c.SheetUpdatedAt != nil {
			u := absoluteURL(r, sheets.URL(c.ID))
			chs[i].Sheet = &u
		}
	}

	return web.JSON(map[string]any{
		"subject":   map[string]any{"slug": subject.Slug, "name_en": subject.NameEn, "name_bn": subject.NameBn},
		"version":   version,
		"chapters":  chs,
		"questions": out,
		"cards":     cards,
	})
}

type SyncBookmark struct {
	QuestionID int64   `json:"question_id"`
	Note       *string `json:"note"`
	Removed    bool    `json:"removed"`
}

type SyncAnswer struct {
	QuestionID int64 `json:"question_id"`
	Choice     int   `json:"choice"`
	// Response answers a match, order or fill question; the server marks it.
	Response   *models.Response `json:"response"`
	AnsweredAt time.Time        `json:"answered_at"`
}

// SyncDose is one day's Daily Dose that the app answered offline.
type SyncDose struct {
	Day     string               `json:"day"`
	Answers []actions.DoseAnswer `json:"answers"`
}

// SyncBatch is what the app made offline: bookmark changes, practice answers from offline packs under one ref, Daily Dose
// answers, and the XP the app counted for each day.
type SyncBatch struct {
	Bookmarks []SyncBookmark   `json:"bookmarks"`
	Ref       string           `json:"ref"`
	Answers   []SyncAnswer     `json:"answers"`
	Daily     []SyncDose       `json:"daily"`
	Days      []actions.AppDay `json:"days"`
}

func (f *SyncBatch) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Bookmarks, rule.Max(500)),
		rule.Field(&f.Ref, rule.When(len(f.Answers) > 0, rule.Required), rule.Max(64)),
		rule.Field(&f.Answers, rule.Max(1000)),
		rule.Field(&f.Daily, rule.Max(14)),
		rule.Field(&f.Days, rule.Max(60)),
	)
}

// Sync applies what the app did offline and returns the student's bookmarks and saved results as the server has them.
func Sync(r *web.Request) *web.Response {
	form, err := r.Validate[SyncBatch]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	for _, b := range form.Bookmarks {
		if b.Removed {
			if _, err := db.Table("bookmarks").WhereEq("user_id", user.ID).WhereEq("question_id", b.QuestionID).Delete(r); err != nil {
				return web.Fail(err)
			}
			continue
		}
		exists, err := actions.PublishedMCQs().WhereEq("id", b.QuestionID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			continue
		}
		mark, err := bookmarks.Add(r, user, b.QuestionID)
		if errors.Is(err, bookmarks.ErrNotNow) {
			continue
		}
		if err != nil {
			return web.Fail(err)
		}
		if b.Note != nil {
			if err := model.Update(r, mark, db.Values{"note": b.Note}); err != nil {
				return web.Fail(err)
			}
		}
	}

	recorded := 0
	if len(form.Answers) > 0 {
		recorded, err = recordOffline(r, user, form.Ref, form.Answers)
		if err != nil {
			return web.Fail(err)
		}
	}

	for _, dose := range form.Daily {
		day, err := actions.ParseDay(dose.Day)
		if err != nil || day.After(actions.Today(r)) || day.Before(actions.Today(r).AddDate(0, 0, -7)) || len(dose.Answers) > 100 {
			continue
		}
		if _, err := actions.RecordDoseAnswers(r, user, day, dose.Answers); err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
	}
	if err := actions.MergeAppDays(r, user.ID, form.Days); err != nil {
		return web.Fail(err)
	}

	marks, err := model.Query[models.Bookmark]().WhereEq("user_id", user.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	saved, err := model.Query[models.SavedResult]().WhereEq("user_id", user.ID).Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	resp, err := standing(r, user)
	if err != nil {
		return web.Fail(err)
	}
	resp["bookmarks"], resp["results"], resp["answers_recorded"] = marks, saved, recorded

	return web.JSON(resp)
}

// recordOffline stores offline practice as one finished practice attempt, so progress and leaderboards count it.
func recordOffline(r *web.Request, user *models.User, ref string, answers []SyncAnswer) (int, error) {
	done, err := model.Query[models.Attempt]().WhereEq("user_id", user.ID).WhereEq("client_ref", ref).Exists(r)
	if err != nil || done {
		return 0, err
	}

	ids := make([]int64, 0, len(answers))
	for _, a := range answers {
		ids = append(ids, a.QuestionID)
	}
	questions, err := model.Query[models.Question]().WhereIn("id", ids).WhereIn("type", models.AutoTypes).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).Get(r)
	if err != nil {
		return 0, err
	}
	byID := map[int64]models.Question{}
	for _, q := range questions {
		byID[q.ID] = q
	}

	now := date.Now(r)
	type row struct {
		question int64
		option   *int64
		response *models.Response
		correct  bool
		at       time.Time
	}
	var rows []row
	seen := map[int64]bool{}
	for _, a := range answers {
		q, ok := byID[a.QuestionID]
		if !ok || seen[a.QuestionID] {
			continue
		}
		x := row{question: q.ID}
		if q.Type.IsChoice() {
			if a.Choice < 0 || a.Choice >= len(q.Options) {
				continue
			}
			x.option, x.correct = &q.Options[a.Choice].ID, q.Options[a.Choice].IsCorrect
		} else {
			if a.Response == nil {
				continue
			}
			correct, valid := actions.Mark(q, *a.Response)
			if !valid {
				continue
			}
			x.response, x.correct = a.Response, correct
		}
		seen[a.QuestionID] = true
		x.at = a.AnsweredAt
		if x.at.IsZero() || x.at.After(now) {
			x.at = now
		}
		rows = append(rows, x)
	}
	if len(rows) == 0 {
		return 0, nil
	}

	started := rows[0].at
	for _, x := range rows {
		if x.at.Before(started) {
			started = x.at
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		attempt := models.Attempt{
			UserID: user.ID, Mode: models.Practice, Title: "Offline practice", ClientRef: &ref,
			Settings:  db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(rows)}},
			StartedAt: started, SubmittedAt: &now, Total: len(rows),
		}
		if err := model.Create(ctx, &attempt); err != nil {
			return err
		}
		values := make([]db.Values, len(rows))
		for i, x := range rows {
			var response any
			if x.response != nil {
				response = db.JSON[models.Response]{V: *x.response}
			}
			values[i] = db.Values{"attempt_id": attempt.ID, "question_id": x.question, "position": i, "option_id": x.option,
				"response": response, "is_correct": x.correct, "answered_at": x.at}
		}
		if err := db.Table("attempt_answers").Insert(ctx, values...); err != nil {
			return err
		}

		if err := actions.Score(ctx, &attempt); err != nil {
			return err
		}

		if err := actions.ReviewOffline(ctx, attempt.ID); err != nil {
			return err
		}

		return actions.RefreshAttemptMastery(ctx, attempt.ID, user.ID)
	})

	return len(rows), err
}

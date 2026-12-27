package api

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/handlers/aipractice"
	"app/handlers/attempts"
	"app/handlers/bookmarks"
	"app/handlers/profile"
	"app/handlers/tutormessages"
	"app/lang"
	"app/models"
)

// Me returns the signed-in student. needs_profile tells the app to ask for their group first.
func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	unread, err := actions.UnreadNotices(r, user)
	if err != nil {
		return web.Fail(err)
	}

	resp, err := standing(r, user)
	if err != nil {
		return web.Fail(err)
	}
	studyChange, err := profile.LatestStudyChange(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	inbox, err := actions.UnreadInbox(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	experiments, err := actions.ExperimentsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	resp["user"], resp["needs_profile"], resp["unread_notices"], resp["unread_inbox"] = user, !user.HasProfile(), unread, inbox
	if resp["unread_chats"], err = actions.UnreadChats(r, user.ID); err != nil {
		return web.Fail(err)
	}
	resp["experiments"] = experiments
	resp["plus_until"] = nil
	if user.IsPremium(date.Now(r)) {
		resp["plus_until"] = user.PremiumUntil
	}
	resp["language"] = lang.Of(r)
	resp["study_change_request"] = studyChange

	return web.JSON(resp)
}

func UpdateMe(r *web.Request) *web.Response {
	form, err := r.Validate[profile.UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	outcome, err := profile.Apply(r, user, form)
	if err != nil {
		return profile.AppFailure(err)
	}
	studyChange, err := profile.LatestStudyChange(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"user": user, "needs_profile": false,
		"study_change_request": studyChange, "study_change_requested": outcome == profile.Requested,
	})
}

// needsProfile answers 409 when the student has not picked a group, since every study page depends on it.
func needsProfile(user *models.User) *web.Response {
	if user.HasProfile() {
		return nil
	}

	return web.JSON(map[string]string{"message": "Pick your class or exam group first.", "code": "profile_required"}).WithStatus(409)
}

func Attempts(r *web.Request) *web.Response {
	list, err := model.Query[models.Attempt]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func StartAttempt(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}

	form, err := r.Validate[attempts.NewAttempt]()
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := attempts.Start(r, user, form)
	if errors.Is(err, attempts.ErrNoTemplate) {
		return web.Invalid("template_id", "This ready-made mock test is not available for your group.")
	}
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("subject_ids", "There are no questions for this selection yet. Pick other chapters.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return sheet(r, attempt, 201)
}

func Attempt(r *web.Request) *web.Response {
	attempt, err := ownAttempt(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CloseStaleAISet(r, &attempt); err != nil {
		return web.Fail(err)
	}
	if err := actions.OpenAISet(r, &attempt); err != nil {
		return web.Fail(err)
	}
	if !attempt.IsFinished() && attempt.IsExpired(date.Now(r)) {
		if err := actions.Submit(r, &attempt); err != nil {
			return web.Fail(err)
		}
	}

	return sheet(r, &attempt, 200)
}

type Choice struct {
	OptionID int64 `json:"option_id"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.OptionID, rule.Required))
}

func Answer(r *web.Request) *web.Response {
	attempt, err := ownAttempt(r)
	if err != nil {
		return web.Fail(err)
	}
	question, err := r.PathInt("question")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		return otherDevice(err)
	}

	_, err = actions.Answer(r, &attempt, question, form.OptionID)
	switch {
	case errors.Is(err, actions.ErrFinished), errors.Is(err, actions.ErrTimeUp), errors.Is(err, actions.ErrPreparing):
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(409)
	case errors.Is(err, actions.ErrAlreadyGiven), errors.Is(err, actions.ErrBadOption):
		return web.Invalid("option_id", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	return sheet(r, &attempt, 200)
}

func Submit(r *web.Request) *web.Response {
	attempt, err := ownAttempt(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		return otherDevice(err)
	}
	err = actions.Submit(r, &attempt)
	if errors.Is(err, actions.ErrPreparing) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(409)
	}
	if err != nil {
		return web.Fail(err)
	}

	return sheet(r, &attempt, 200)
}

// otherDevice answers 409 when a one-device exam sitting was taken over by another phone or browser.
func otherDevice(err error) *web.Response {
	return web.JSON(map[string]string{"message": err.Error(), "code": "other_device"}).WithStatus(409)
}

// Exit counts one time the student left the exam screen, as the app reports it.
func Exit(r *web.Request) *web.Response {
	attempt, err := ownAttempt(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RecordExit(r, &attempt); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func ownAttempt(r *web.Request) (models.Attempt, error) {
	attempt, err := model.FromRoute[models.Attempt](r, "attempt")
	if err != nil {
		return attempt, err
	}

	return attempt, auth.Authorize(r, models.ViewAttempt(&attempt))
}

func sheet(r *web.Request, attempt *models.Attempt, status int) *web.Response {
	fresh, err := model.Find[models.Attempt](r, attempt.ID)
	if err != nil {
		return web.Fail(err)
	}
	answers := []models.AttemptAnswer{}
	if fresh.IsPreparing() {
		// The app waits for the whole set, as it always has.
		fresh.Total = 0
	} else if answers, err = catalog.SheetAnswers(r, fresh.ID); err != nil {
		return web.Fail(err)
	}
	questions, err := catalog.Sheet(r, &fresh, answers)
	if err != nil {
		return web.Fail(err)
	}
	visible, err := catalog.ResultsVisible(r, &fresh)
	if err != nil {
		return web.Fail(err)
	}
	catalog.HideScore(&fresh, visible)

	return web.JSON(map[string]any{"attempt": fresh, "questions": questions, "now": date.Now(r)}).WithStatus(status)
}

// BoardQuestions lists past board and admission MCQs of the student's group, with answers.
func BoardQuestions(r *web.Request) *web.Response {
	return bank(r, catalog.BankQuestions)
}

// CreativeQuestions lists creative questions of the student's group, with model answers.
func CreativeQuestions(r *web.Request) *web.Response {
	return bank(r, catalog.CreativeQuestions)
}

func bank(r *web.Request, pick func(string, []int64, catalog.BankFilters) *model.Builder[models.Question]) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}

	filters, err := r.Query[catalog.BankFilters]()
	if err != nil {
		return web.Fail(err)
	}
	_, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}
	ids, _ := catalog.PickSubject(subjects, filters.Subject)

	questions, err := catalog.LoadBody(pick(user.Version(), ids, filters)).OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	saved, err := catalog.Bookmarked(r, user.ID, catalog.QuestionIDs(questions.Items()))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(questions.WithQueryString().Map(func(q models.Question) catalog.StudyCard { return catalog.Card(r, q, saved) }))
}

func Bookmarks(r *web.Request) *web.Response {
	marks, err := bookmarks.Saved(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"bookmarks": marks})
}

func AddBookmark(r *web.Request) *web.Response {
	form, err := r.Validate[bookmarks.NewBookmark]()
	if err != nil {
		return web.Fail(err)
	}

	mark, err := bookmarks.Add(r, models.CurrentUser(r), form.QuestionID)
	if err != nil {
		return bookmarks.Refuse(err)
	}

	return web.JSON(mark).WithStatus(201)
}

func UpdateBookmark(r *web.Request) *web.Response {
	mark, err := ownBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[bookmarks.Note]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &mark, db.Values{"note": form.Note}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(mark)
}

func RemoveBookmark(r *web.Request) *web.Response {
	mark, err := ownBookmark(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &mark); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func ownBookmark(r *web.Request) (models.Bookmark, error) {
	mark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return mark, err
	}

	return mark, auth.Authorize(r, models.EditBookmark(&mark))
}

// AIQuestions asks the AI to write a short practice set; the app polls the attempt until ai_status is ready.
func AIQuestions(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}

	form, err := r.Validate[aipractice.Request]()
	if err != nil {
		return web.Fail(err)
	}

	attempt, err := aipractice.Start(r, user, []int64{form.ChapterID}, form.Count, form.Difficulty, form.Language, 0)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(429)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"attempt": attempt}).WithStatus(202)
}

func TutorHistory(r *web.Request) *web.Response {
	messages, err := tutormessages.History(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"messages": messages})
}

func AskTutor(r *web.Request) *web.Response {
	form, err := r.Validate[tutormessages.Message]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	chat, err := actions.LatestTutorChat(r, user.ID, true)
	if err != nil {
		return web.Fail(err)
	}
	reply, err := actions.AskTutor(r, user, chat, form.Message, nil)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(429)
	}
	if err != nil {
		r.Report(err)
		return web.JSON(map[string]string{"message": "The tutor could not answer right now. Try again in a minute."}).WithStatus(503)
	}

	return web.JSON(map[string]any{"reply": reply})
}

func Progress(r *web.Request) *web.Response {
	p, err := catalog.StudentProgress(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"progress": p, "weak_after": catalog.WeakAfter})
}

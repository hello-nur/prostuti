// Package groupposts writes, changes and deletes posts and comments in a study group.
package groupposts

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

type Form struct {
	Body       string `json:"body"`
	Ready      *int   `json:"ready"`
	ParentID   *int64 `json:"parent_id"`
	ChapterID  *int64 `json:"chapter_id"`
	QuestionID *int64 `json:"question_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Max(1000)),
		rule.Field(&f.ChapterID, model.Exists[models.Chapter]()),
	)
}

// Find finds a post of a group the student is in. A hidden one is there only for its writer.
func Find(r *web.Request) (models.StudyGroup, models.StudyGroupPost, *web.Response) {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return group, models.StudyGroupPost{}, resp
	}
	post, err := model.Query[models.StudyGroupPost]().WhereEq("study_group_id", group.ID).
		WhereRaw("(hidden_at is null or user_id = ?)", models.CurrentUser(r).ID).FromRoute(r, "post")
	if err != nil {
		return group, post, web.Fail(err)
	}

	return group, post, nil
}

// Own is Find for a post the student wrote.
func Own(r *web.Request) (models.StudyGroup, models.StudyGroupPost, *web.Response) {
	group, post, resp := Find(r)
	if resp == nil && post.UserID != models.CurrentUser(r).ID {
		resp = web.Abort(http.StatusForbidden)
	}

	return group, post, resp
}

func Store(r *web.Request) *web.Response {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.QuestionID != nil {
		// A post shows the answer, so the questions of a live exam wait until it is over.
		found, err := actions.PublishedMCQs().WhereEq("id", *form.QuestionID).
			WhereRaw(`not exists (select 1 from exam_questions eq join exams e on e.id = eq.exam_id
				where eq.question_id = questions.id and e.kind = 'live' and e.ends_at > ?)`, date.Now(r)).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !found {
			return web.Invalid("question_id", "This question cannot be shared. · এই প্রশ্নটি শেয়ার করা যাবে না।")
		}
	}
	post, err := actions.CreateGroupPost(r, models.CurrentUser(r), &group, actions.GroupPostInput(form))
	if err != nil {
		return studygroups.Refuse(err)
	}
	if studygroups.IsApp(r) {
		return web.JSON(map[string]any{"id": post.ID, "worry": post.Worry}).WithStatus(201)
	}
	toast := ""
	if form.QuestionID != nil {
		toast = "Shared with your group. · তোমার গ্রুপে শেয়ার হয়েছে।"
	}

	return studygroups.Done(r, toast)
}

type Words struct {
	Body string `json:"body"`
}

func (f *Words) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(1000)))
}

func Update(r *web.Request) *web.Response {
	group, post, resp := Own(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Words]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.EditGroupPost(r, models.CurrentUser(r), &group, &post, form.Body); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "")
}

// Destroy deletes the student's own post, or any post for the leader. A hidden one waits for staff.
func Destroy(r *web.Request) *web.Response {
	group, post, resp := Find(r)
	if resp != nil {
		return resp
	}
	me := models.CurrentUser(r).ID
	if post.UserID != me && group.OwnerID != me {
		return web.Abort(http.StatusForbidden)
	}
	if post.HiddenAt != nil {
		return studygroups.Refuse(actions.ErrPostHidden)
	}
	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "Deleted. · মুছে ফেলা হয়েছে।")
}

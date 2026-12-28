// Package groupposts writes, changes and deletes posts and comments in a study group.
package groupposts

import (
	"encoding/base64"
	"net/http"
	"os"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/lang"
	"app/models"
	"app/settings"
)

type Form struct {
	Body       string `json:"body"`
	Ready      *int   `json:"ready"`
	ParentID   *int64 `json:"parent_id"`
	ChapterID  *int64 `json:"chapter_id"`
	QuestionID *int64 `json:"question_id"`
	// Lang is the app's own language, which can differ from the one saved on the website.
	Lang  string        `json:"lang"`
	Files []*web.Upload `json:"files"`
	// The app sends each file's name and its data: URL or base64 instead.
	Attachments []Attachment `json:"attachments"`
}

type Attachment struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

// Limits lets through a few of the largest files an admin can allow, also as the app's base64.
var Limits = web.Limits{Uploads: 3 * settings.ChatMaxMB << 20, Body: 3 * settings.ChatMaxMB << 20 * 4 / 3}

func (f *Form) input() (actions.GroupPostInput, error) {
	in := actions.GroupPostInput{Body: f.Body, Ready: f.Ready, ParentID: f.ParentID, ChapterID: f.ChapterID, QuestionID: f.QuestionID}
	for _, up := range f.Files {
		data, err := os.ReadFile(up.Path())
		if err != nil {
			return in, err
		}
		in.Files = append(in.Files, actions.ChatUpload{Name: up.Name, Data: data})
	}
	for _, a := range f.Attachments {
		text := a.Data
		if _, rest, ok := strings.Cut(text, ";base64,"); ok {
			text = rest
		}
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return in, actions.GroupRule(actions.ErrChatFileType)
		}
		in.Files = append(in.Files, actions.ChatUpload{Name: a.Name, Data: data})
	}

	return in, nil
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
		WhereRaw("(hidden_at is null and not waiting or user_id = ?)", models.CurrentUser(r).ID).FromRoute(r, "post")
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
	in, err := form.input()
	if err != nil {
		return studygroups.Refuse(err)
	}
	in.Language = lang.Of(r)
	if slices.Contains(lang.Languages, form.Lang) {
		in.Language = form.Lang
	}
	post, err := actions.CreateGroupPost(r, models.CurrentUser(r), &group, in)
	if err != nil {
		return studygroups.Refuse(err)
	}
	if studygroups.IsApp(r) {
		return web.JSON(map[string]any{"id": post.ID, "worry": post.Worry, "waiting": post.Waiting}).WithStatus(201)
	}
	toast := ""
	if form.QuestionID != nil {
		toast = "Shared with your group. · তোমার গ্রুপে শেয়ার হয়েছে।"
	}
	if post.Waiting {
		toast = "Sent. The leader will read it before the group sees it. · পাঠানো হয়েছে। সবাই দেখার আগে লিডার পড়ে দেখবে।"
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

// Destroy deletes the student's own post, or any post for the leader and, but for the leader's own, the moderators. A hidden one waits for staff.
func Destroy(r *web.Request) *web.Response {
	group, post, resp := Find(r)
	if resp != nil {
		return resp
	}
	me := models.CurrentUser(r).ID
	if post.UserID != me {
		runs, err := actions.RunsGroup(r, &group, me)
		if err != nil {
			return web.Fail(err)
		}
		if !runs || post.UserID == group.OwnerID {
			return web.Abort(http.StatusForbidden)
		}
	}
	if post.HiddenAt != nil {
		return studygroups.Refuse(actions.ErrPostHidden)
	}
	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "Deleted. · মুছে ফেলা হয়েছে।")
}

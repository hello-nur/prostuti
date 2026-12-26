// Package grouppostquestions sends a student's own unanswered post to the Ask a teacher board.
package grouppostquestions

import (
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/board"
	"app/handlers/groupposts"
	"app/handlers/studygroups"
	"app/models"
)

// Form names the subject when the post has no chapter.
type Form struct {
	SubjectID int64 `json:"subject_id"`
}

func Store(r *web.Request) *web.Response {
	_, post, resp := groupposts.Own(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case post.HiddenAt != nil:
		return studygroups.Refuse(actions.ErrPostHidden)
	case post.Kind != models.GroupText:
		return studygroups.Refuse(actions.ErrPostEmpty)
	case post.BoardQuestionID != nil:
		return studygroups.Refuse(actions.ErrPostAsked)
	case utf8.RuneCountInString(post.Body) < 15:
		return studygroups.Refuse(actions.ErrPostShort)
	}
	ask := board.AskForm{SubjectID: form.SubjectID, ChapterID: post.ChapterID, Body: post.Body}
	if post.ChapterID != nil {
		chapter, err := model.Find[models.Chapter](r, *post.ChapterID)
		if err != nil {
			return web.Fail(err)
		}
		ask.SubjectID = chapter.SubjectID
	}
	question, resp := board.Send(r, ask)
	if resp != nil {
		return resp
	}
	if err := model.Update(r, &post, db.Values{"board_question_id": question.ID}); err != nil {
		return web.Fail(err)
	}

	return studygroups.Done(r, "Sent to the Ask board. You will get a notification when it is answered. · প্রশ্ন বোর্ডে পাঠানো হয়েছে। উত্তর এলে জানতে পারবে।")
}

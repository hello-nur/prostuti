// Package adminboard is the staff side of the Ask board, where the AI tutor answers first: moderators (support.handle) approve or reject
// questions and hide answers, approved teachers (classes.teach) answer, and content managers (syllabus.edit) turn
// a good answer into the topic's concept card.
package adminboard

import (
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/permissions"
	"app/settings"
)

type filter struct {
	Tab string `json:"tab"`
}

type topicOption struct {
	ID        int64  `db:"id" json:"id"`
	Name      string `db:"name" json:"name"`
	SubjectID int64  `db:"subject_id" json:"subject_id"`
	ChapterID int64  `db:"chapter_id" json:"chapter_id"`
	ChapterNo int    `db:"chapter_no" json:"chapter_no"`
	HasCard   bool   `db:"has_card" json:"has_card"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	can := map[string]bool{
		"moderate": user.Can(r, permissions.SupportHandle, models.Anywhere),
		"answer":   user.Can(r, permissions.ClassesTeach, models.Anywhere),
		"card":     user.Can(r, permissions.SyllabusEdit, models.Anywhere),
	}
	f, err := r.Query[filter]()
	if err != nil {
		return web.Fail(err)
	}
	tab := f.Tab
	if tab != "pending" && tab != "answer" && tab != "answered" {
		tab = "answer"
		if can["moderate"] {
			tab = "pending"
		}
	}
	var items []actions.BoardItem
	switch tab {
	case "pending":
		if !can["moderate"] {
			return web.Abort(http.StatusForbidden)
		}
		items, err = actions.BoardItems(r, actions.BoardFilter{Status: models.BoardPending, WithHidden: true, Limit: 100})
	case "answer":
		items, err = actions.BoardItems(r, actions.BoardFilter{Status: models.BoardApproved, Unanswered: true, WithHidden: true, Limit: 100})
	default:
		items, err = actions.BoardItems(r, actions.BoardFilter{Status: models.BoardApproved, WithHidden: true, Limit: 100})
		if err == nil {
			kept := items[:0]
			for _, it := range items {
				if len(it.Answers) > 0 {
					kept = append(kept, it)
				}
			}
			items = kept
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	counts, err := db.Select[struct {
		Pending int `db:"pending" json:"pending"`
		Answer  int `db:"answer" json:"answer"`
	}](r, `select cast(count(*) filter (where status = ?) as integer) as pending,
		cast(count(*) filter (where status = ? and not exists (select 1 from board_answers a
			where a.board_question_id = q.id and not a.hidden)) as integer) as answer
		from board_questions q`, models.BoardPending, models.BoardApproved)
	if err != nil {
		return web.Fail(err)
	}

	topics := []topicOption{}
	if can["card"] && len(items) > 0 {
		subjectIDs := []int64{}
		for _, it := range items {
			subjectIDs = append(subjectIDs, it.SubjectID)
		}
		topics, err = db.Select[topicOption](r, `select t.id, t.name, c.subject_id, c.id as chapter_id, c.number as chapter_no,
			exists (select 1 from concept_cards k where k.topic_id = t.id) as has_card
			from topics t join chapters c on c.id = t.chapter_id where c.subject_id = any(?) order by c.number, t.name`, subjectIDs)
		if err != nil {
			return web.Fail(err)
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Board", inertia.Props{
		"tab": tab, "items": items, "counts": counts[0], "can": can, "topics": topics,
		"board": cfg.Board, "defaults": settings.DefaultBoard(), "ai_ready": actions.SiteAIOn(r),
	})
}

type ModerateForm struct {
	Approve bool `json:"approve"`
}

// Update approves or rejects a pending question.
func Update(r *web.Request) *web.Response {
	q, err := model.Query[models.BoardQuestion]().FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ModerateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ModerateBoardQuestion(r, models.CurrentUser(r).ID, q, form.Approve); err != nil {
		return web.Fail(err)
	}
	action := "board.rejected"
	if form.Approve {
		action = "board.approved"
	}
	if err := actions.Audit(r, action, "board_question", q.ID, map[string]any{"from": q.Status}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type AnswerForm struct {
	Body string `json:"body"`
}

func (f *AnswerForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Min(10), rule.Max(4000)))
}

// Answer adds an approved teacher's answer to an approved question.
func Answer(r *web.Request) *web.Response {
	q, err := model.Query[models.BoardQuestion]().FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if q.Status != models.BoardApproved {
		return web.Invalid("body", "Only approved questions can be answered.")
	}
	form, err := r.Validate[AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.AnswerBoard(r, models.CurrentUser(r), q, form.Body)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "board.answered", "board_answer", id, map[string]any{"question": q.ID}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Answer posted. The student has been told.")

	return web.Back()
}

type HideForm struct {
	Hidden bool `json:"hidden"`
}

// Hide hides an answer from students, or shows it again. Showing the AI tutor's draft on a question that still waits
// also lets the question through, and tells the student.
func Hide(r *web.Request) *web.Response {
	answer, err := model.Query[models.BoardAnswer]().FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[HideForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &answer, db.Values{"hidden": form.Hidden, "updated_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	if !form.Hidden {
		if err := release(r, answer); err != nil {
			return web.Fail(err)
		}
	}
	action := "board.answer_shown"
	if form.Hidden {
		action = "board.answer_hidden"
	}
	if err := actions.Audit(r, action, "board_answer", answer.ID, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// release approves the waiting question of an answer that staff chose to show.
func release(r *web.Request, answer models.BoardAnswer) error {
	q, err := model.Find[models.BoardQuestion](r, answer.BoardQuestionID)
	if err != nil || q.Status != models.BoardPending {
		return err
	}
	if err := actions.ModerateBoardQuestion(r, models.CurrentUser(r).ID, q, true); err != nil {
		return err
	}
	if err := actions.Audit(r, "board.approved", "board_question", q.ID, map[string]any{"from": q.Status, "with_answer": answer.ID}); err != nil {
		return err
	}

	return actions.NotifyBoardAI(r, q)
}

type CardForm struct {
	TopicID int64  `json:"topic_id"`
	BodyEn  string `json:"body_en"`
	BodyBn  string `json:"body_bn"`
}

func (f *CardForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TopicID, rule.Required),
		rule.Field(&f.BodyEn, rule.Required, rule.Max(4000)),
		rule.Field(&f.BodyBn, rule.Required, rule.Max(4000)),
	)
}

// Card writes a topic's concept card from an answer, replacing the card's text but keeping its picture and formula.
func Card(r *web.Request) *web.Response {
	answer, err := model.Query[models.BoardAnswer]().FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CardForm]()
	if err != nil {
		return web.Fail(err)
	}
	q, err := model.Query[models.BoardQuestion]().Find(r, answer.BoardQuestionID)
	if err != nil {
		return web.Fail(err)
	}
	topic, err := model.Query[models.Topic]().With("card").WhereEq("id", form.TopicID).First(r)
	if db.IsNotFound(err) || (err == nil && !inSubject(r, topic.ChapterID, q.SubjectID)) {
		return web.Invalid("topic_id", "Pick a topic of the question's subject.")
	}
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	values := db.Values{"body_en": strings.TrimSpace(form.BodyEn), "body_bn": strings.TrimSpace(form.BodyBn),
		"updated_by": models.CurrentUser(r).ID, "updated_at": now}
	if topic.Card == nil {
		values["topic_id"], values["created_at"] = topic.ID, now
		err = db.Table("concept_cards").Insert(r, values)
	} else {
		err = model.Update(r, topic.Card, values)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &answer, db.Values{"card_topic_id": topic.ID, "updated_at": now}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "syllabus.card_saved", "topic", topic.ID, map[string]any{"topic": topic.Name, "from_answer": answer.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Concept card saved from the answer.")

	return web.Back()
}

func inSubject(r *web.Request, chapterID, subjectID int64) bool {
	n, err := db.Table("chapters").WhereEq("id", chapterID).WhereEq("subject_id", subjectID).Count(r)

	return err == nil && n > 0
}

type SettingsForm struct {
	settings.Board `json:",inline"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuestionsPerDay, rule.Between(0, 20)),
		rule.Field(&f.VideoMB, rule.Between(5, 200)),
	)
}

// Settings sets whether the AI tutor answers, how many questions a student may ask a day and the largest topic video.
func Settings(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	before := cfg.Board
	cfg.Board = form.Board
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.board_updated", "settings", 0, map[string]any{"from": before, "to": cfg.Board}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Board settings saved.")

	return web.Back()
}

package actions

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/settings"
)

var (
	ErrBoardClosed  = errors.New("The board is not taking new questions just now. · এখন নতুন প্রশ্ন নেওয়া হচ্ছে না।")
	ErrBoardLimit   = errors.New("You've asked as many questions as you can today. Try again tomorrow. · আজকের প্রশ্নের সীমা শেষ, কাল আবার জিজ্ঞাসা করো।")
	ErrBoardWords   = errors.New("Please ask without rude words. · অশোভন শব্দ ছাড়া প্রশ্ন করো।")
	ErrBoardSubject = errors.New("Pick one of your subjects. · তোমার একটি বিষয় বেছে নাও।")
	ErrBoardChapter = errors.New("That chapter is not in the subject. · অধ্যায়টি এই বিষয়ের নয়।")
)

// BoardAsk is a student's new question for the board.
type BoardAsk struct {
	SubjectID int64
	ChapterID *int64
	Body      string
}

// AskedToday is how many board questions the student asked in the last 24 hours.
func AskedToday(ctx context.Context, userID int64) (int, error) {
	return db.Table("board_questions").WhereEq("user_id", userID).
		WhereRaw("created_at > ?", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)
}

// AskBoard puts a student's question in the moderation queue. The subject must be one of the student's track.
func AskBoard(ctx context.Context, user *models.User, subjectIDs []int64, ask BoardAsk) (models.BoardQuestion, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return models.BoardQuestion{}, err
	}
	if cfg.Board.QuestionsPerDay <= 0 {
		return models.BoardQuestion{}, ErrBoardClosed
	}
	asked, err := AskedToday(ctx, user.ID)
	if err != nil {
		return models.BoardQuestion{}, err
	}
	if asked >= cfg.Board.QuestionsPerDay {
		return models.BoardQuestion{}, ErrBoardLimit
	}
	found := false
	for _, id := range subjectIDs {
		found = found || id == ask.SubjectID
	}
	if !found {
		return models.BoardQuestion{}, ErrBoardSubject
	}
	if ask.ChapterID != nil {
		n, err := db.Table("chapters").WhereEq("id", *ask.ChapterID).WhereEq("subject_id", ask.SubjectID).Count(ctx)
		if err != nil {
			return models.BoardQuestion{}, err
		}
		if n == 0 {
			return models.BoardQuestion{}, ErrBoardChapter
		}
	}
	body := strings.TrimSpace(ask.Body)
	if HasBlockedWord(body, cfg.Community.BlockedWords) {
		return models.BoardQuestion{}, ErrBoardWords
	}

	now := date.Now(ctx)
	q := models.BoardQuestion{UserID: user.ID, SubjectID: ask.SubjectID, ChapterID: ask.ChapterID, Body: body,
		Status: models.BoardPending, CreatedAt: now, UpdatedAt: now}
	id, err := db.Table("board_questions").InsertGetID(ctx, db.Values{
		"user_id": q.UserID, "subject_id": q.SubjectID, "chapter_id": q.ChapterID, "body": q.Body, "status": q.Status,
		"created_at": now, "updated_at": now,
	})
	q.ID = id

	return q, err
}

// BoardAITutor is the name students see on the AI tutor's answers.
const BoardAITutor = "Prostuti AI tutor"

// BoardAnswerView is an answer as students and staff see it. TeacherID is 0 for the AI tutor's, and CheckedBy names the
// teacher who checked it.
type BoardAnswerView struct {
	ID          int64     `db:"id" json:"id"`
	QuestionID  int64     `db:"board_question_id" json:"question_id"`
	Teacher     string    `db:"teacher" json:"teacher"`
	TeacherID   int64     `db:"teacher_id" json:"teacher_id"`
	ByAI        bool      `db:"by_ai" json:"by_ai"`
	CheckedBy   *string   `db:"checked_by" json:"checked_by"`
	Body        string    `db:"body" json:"body"`
	Hidden      bool      `db:"hidden" json:"hidden"`
	CardTopicID *int64    `db:"card_topic_id" json:"card_topic_id"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// BoardItem is a board question with its subject, chapter and answers. Asker is the student's first name only.
type BoardItem struct {
	ID          int64   `db:"id" json:"id"`
	UserID      int64   `db:"user_id" json:"-"`
	Asker       string  `db:"asker" json:"asker"`
	Mine        bool    `db:"-" json:"mine"`
	SubjectID   int64   `db:"subject_id" json:"subject_id"`
	Subject     string  `db:"subject" json:"subject"`
	SubjectSlug string  `db:"subject_slug" json:"subject_slug"`
	SubjectBn   string  `db:"subject_bn" json:"subject_bn"`
	ChapterID   *int64  `db:"chapter_id" json:"chapter_id"`
	Chapter     *string `db:"chapter" json:"chapter"`
	ChapterNo   *int    `db:"chapter_no" json:"chapter_no"`
	Body        string  `db:"body" json:"body"`
	Status      string  `db:"status" json:"status"`
	AIStatus    *string `db:"ai_status" json:"ai_status"`
	// AINote is for staff only: why the AI tutor did not answer.
	AINote    *string           `db:"ai_note" json:"ai_note,omitempty"`
	CreatedAt time.Time         `db:"created_at" json:"created_at"`
	Answers   []BoardAnswerView `db:"-" json:"answers"`
}

// BoardFilter picks board questions. Zero fields don't filter.
type BoardFilter struct {
	ID         int64
	SubjectIDs []int64
	Status     string
	UserID     int64
	// ForUser shows a student the approved questions and their own, whatever the status.
	ForUser int64
	// Unanswered keeps questions with no visible answer yet.
	Unanswered bool
	// Answered keeps questions with a visible answer.
	Answered bool
	// WithAnswers keeps questions with any answer, hidden or not.
	WithAnswers bool
	// WithHidden includes hidden answers, for moderators.
	WithHidden bool
	Limit      int
	Offset     int
}

// where is the condition on board_questions q that keeps what the filter asks for.
func (f BoardFilter) where() (string, []any) {
	where := []string{"true"}
	args := []any{}
	if len(f.SubjectIDs) > 0 {
		where = append(where, "q.subject_id = any(?)")
		args = append(args, f.SubjectIDs)
	}
	if f.ID != 0 {
		where = append(where, "q.id = ?")
		args = append(args, f.ID)
	}
	if f.Status != "" {
		where = append(where, "q.status = ?")
		args = append(args, f.Status)
	}
	if f.UserID != 0 {
		where = append(where, "q.user_id = ?")
		args = append(args, f.UserID)
	}
	if f.ForUser != 0 {
		where = append(where, "(q.status = ? or q.user_id = ?)")
		args = append(args, models.BoardApproved, f.ForUser)
	}
	if f.Unanswered {
		where = append(where, "not exists (select 1 from board_answers a where a.board_question_id = q.id and not a.hidden)")
	}
	if f.WithAnswers {
		where = append(where, "exists (select 1 from board_answers a where a.board_question_id = q.id)")
	}
	if f.Answered {
		where = append(where, "exists (select 1 from board_answers a where a.board_question_id = q.id and not a.hidden)")
	}

	return strings.Join(where, " and "), args
}

// BoardPage is one page of BoardItems with the number of questions the filter keeps.
func BoardPage(ctx context.Context, f BoardFilter, page pagination.Page) (*pagination.Paginator[BoardItem], error) {
	where, args := f.where()
	total, err := db.SelectOne[int](ctx, "select cast(count(*) as integer) from board_questions q where "+where, args...)
	if err != nil {
		return nil, err
	}
	f.Limit, f.Offset = page.Size, page.Offset()
	items, err := BoardItems(ctx, f)
	if err != nil {
		return nil, err
	}

	return pagination.New(items, total, page), nil
}

// BoardItems lists board questions, newest first, with their answers in the order they came.
func BoardItems(ctx context.Context, f BoardFilter) ([]BoardItem, error) {
	where, args := f.where()
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, f.Offset)

	items, err := db.Select[BoardItem](ctx, `select q.id, q.user_id, split_part(trim(u.name), ' ', 1) as asker,
		q.subject_id, s.name_en as subject, s.slug as subject_slug, s.name_bn as subject_bn, q.chapter_id,
		`+models.ChapterNameSQL(models.StudyVersion(ctx), "c")+` as chapter, c.number as chapter_no, q.body, q.status, q.ai_status, q.ai_note, q.created_at
		from board_questions q join users u on u.id = q.user_id join subjects s on s.id = q.subject_id
		left join chapters c on c.id = q.chapter_id
		where `+where+` order by q.created_at desc, q.id desc limit ? offset ?`, args...)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return []BoardItem{}, nil
	}

	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
		items[i].Answers = []BoardAnswerView{}
		items[i].Mine = f.ForUser != 0 && items[i].UserID == f.ForUser
		if f.ForUser != 0 {
			items[i].AINote = nil
		}
	}
	answers, err := db.Select[BoardAnswerView](ctx, `select a.id, a.board_question_id, case when a.by_ai then ? else coalesce(u.name, '') end as teacher,
		coalesce(a.teacher_id, 0) as teacher_id, a.by_ai, c.name as checked_by, a.body, a.hidden, a.card_topic_id, a.created_at
		from board_answers a left join users u on u.id = a.teacher_id left join users c on c.id = a.checked_by
		where a.board_question_id = any(?) and (? or not a.hidden) order by a.created_at, a.id`, SiteName(ctx).En(BoardAITutor), ids, f.WithHidden)
	if err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i, it := range items {
		at[it.ID] = i
	}
	for _, a := range answers {
		i := at[a.QuestionID]
		items[i].Answers = append(items[i].Answers, a)
	}

	return items, nil
}

// BoardWaiting counts the approved questions no student can read an answer to yet.
func BoardWaiting(ctx context.Context) (int, error) {
	return model.Query[models.BoardQuestion]().WhereEq("status", models.BoardApproved).
		WhereRaw("not exists (select 1 from board_answers a where a.board_question_id = board_questions.id and not a.hidden)").Count(ctx)
}

// ModerateBoardQuestion approves or rejects a pending question.
func ModerateBoardQuestion(ctx context.Context, moderatorID int64, q models.BoardQuestion, approve bool) error {
	status := models.BoardRejected
	if approve {
		status = models.BoardApproved
	}
	now := date.Now(ctx)
	_, err := db.Table("board_questions").WhereEq("id", q.ID).Update(ctx, db.Values{
		"status": status, "moderated_by": moderatorID, "moderated_at": now, "updated_at": now,
	})

	return err
}

// AnswerBoard adds a teacher's answer to an approved question and tells the student who asked.
func AnswerBoard(ctx context.Context, teacher *models.User, q models.BoardQuestion, body string) (int64, error) {
	now := date.Now(ctx)
	id, err := db.Table("board_answers").InsertGetID(ctx, db.Values{
		"board_question_id": q.ID, "teacher_id": teacher.ID, "body": strings.TrimSpace(body),
		"created_at": now, "updated_at": now,
	})
	if err != nil {
		return 0, err
	}
	err = Notify(ctx, []int64{q.UserID}, Note{
		Kind:    models.NoteClasses,
		TitleEn: "A teacher answered your question", TitleBn: "শিক্ষক তোমার প্রশ্নের উত্তর দিয়েছেন",
		BodyEn: teacher.Name + " answered: " + excerpt(q.Body, 80), BodyBn: teacher.Name + " উত্তর দিয়েছেন: " + excerpt(q.Body, 80),
		URL: "/ask/" + strconv.FormatInt(q.ID, 10),
	})

	return id, err
}

// excerpt shortens text to at most n letters, ending with an ellipsis when cut.
func excerpt(text string, n int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= n {
		return string(runes)
	}

	return string(runes[:n-1]) + "…"
}

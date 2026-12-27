package actions

import (
	"context"
	"time"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
	"app/services"
)

// boardTries is how many times the AI tutor may write an answer before a person takes over.
const boardTries = 2

// BoardAIOn reports whether the AI tutor answers this student's new board questions right now: switched on for the
// board, and with AI left for the student today. Their other questions go to a teacher.
func BoardAIOn(ctx context.Context, userID int64) bool {
	access, cfg, err := StudentAI(ctx, userID)
	if err != nil || !cfg.Board.AIAnswers {
		return false
	}
	_, err = access.allowance(ctx, userID, 0, boardAIUsed)

	return err == nil
}

// boardAIUsed counts the board questions of the last 24 hours that the AI tutor took, failed ones aside.
func boardAIUsed(ctx context.Context, userID int64) (int, error) {
	return model.Query[models.BoardQuestion]().WhereEq("user_id", userID).WhereNotNull("ai_status").
		WhereNe("ai_status", models.BoardAIFailed).WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)
}

// HandToBoardAI marks a question as waiting for the AI tutor; jobs.AnswerBoardQuestion then answers it.
func HandToBoardAI(ctx context.Context, questionID int64) error {
	_, err := db.Table("board_questions").WhereEq("id", questionID).Update(ctx, db.Values{
		"ai_status": models.BoardAIWaiting, "ai_note": nil, "updated_at": date.Now(ctx),
	})

	return err
}

// AnswerBoardWithAI has the AI tutor answer a waiting question. A second reading checks the answer, and only one that
// passes is shown to students. Anything else is kept as a hidden draft for staff, with the reason. It runs on the
// student's own AI, or on the site's key when staff asked for the answer.
func AnswerBoardWithAI(ctx context.Context, questionID int64, byStaff bool) error {
	q, err := model.Find[models.BoardQuestion](ctx, questionID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if q.AIStatus == nil || *q.AIStatus != models.BoardAIWaiting {
		return nil
	}
	var client *ai.Client
	if byStaff {
		if client, err = services.AI(ctx); err != nil {
			return err
		}
	} else {
		access, _, err := StudentAI(ctx, q.UserID)
		if err != nil {
			return settleBoardAI(ctx, q, models.BoardAIFailed, err.Error(), "")
		}
		client = access.Client
	}
	items, err := BoardItems(ctx, BoardFilter{ID: q.ID})
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	asker, err := model.Query[models.User]().With("student").Find(ctx, q.UserID)
	if err != nil {
		return err
	}
	ask := ai.BoardQuestion{Level: studentLevel(ctx, &asker), Subject: items[0].Subject, Text: q.Body}
	if items[0].Chapter != nil {
		ask.Chapter = *items[0].Chapter
	}

	problem, draft := "", ""
	for range boardTries {
		reply, err := client.AnswerBoard(ctx, ask, problem, &asker.ID)
		if err != nil {
			return settleBoardAI(ctx, q, models.BoardAIFailed, err.Error(), draft)
		}
		if !reply.Allowed {
			return settleBoardAI(ctx, q, models.BoardAIUnsure, "Not a question for the board: "+reply.Reason, "")
		}
		draft = reply.Answer
		if !reply.Sure {
			return settleBoardAI(ctx, q, models.BoardAIUnsure, "The AI tutor was not sure: "+reply.Reason, draft)
		}
		check, err := client.CheckBoardAnswer(ctx, ask, reply.Answer, &asker.ID)
		if err != nil {
			return settleBoardAI(ctx, q, models.BoardAIFailed, err.Error(), draft)
		}
		if check.Correct {
			return publishBoardAI(ctx, q, reply.Answer)
		}
		problem = check.Problem
	}

	return settleBoardAI(ctx, q, models.BoardAIUnsure, "The second check found a problem: "+problem, draft)
}

// claimBoardAI ends the wait with status, or reports false when another run already did.
func claimBoardAI(ctx context.Context, q models.BoardQuestion, status, note string) (bool, error) {
	values := db.Values{"ai_status": status, "ai_note": nil, "updated_at": date.Now(ctx)}
	if note != "" {
		values["ai_note"] = excerpt(note, 480)
	}
	n, err := db.Table("board_questions").WhereEq("id", q.ID).WhereEq("ai_status", models.BoardAIWaiting).Update(ctx, values)

	return n == 1, err
}

// settleBoardAI leaves the question to staff, with the AI tutor's draft hidden from students.
func settleBoardAI(ctx context.Context, q models.BoardQuestion, status, note, draft string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		won, err := claimBoardAI(ctx, q, status, note)
		if err != nil || !won || draft == "" {
			return err
		}
		_, err = saveBoardAIAnswer(ctx, q, draft, true)

		return err
	})
}

// publishBoardAI shows a checked answer to the student and to everyone who studies the subject.
func publishBoardAI(ctx context.Context, q models.BoardQuestion, answer string) error {
	won := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		won, err = claimBoardAI(ctx, q, models.BoardAIAnswered, "")
		if err != nil || !won {
			return err
		}
		now := date.Now(ctx)
		// A question a moderator rejected while the AI was writing stays rejected.
		n, err := db.Table("board_questions").WhereEq("id", q.ID).WhereNe("status", models.BoardRejected).
			Update(ctx, db.Values{"status": models.BoardApproved, "updated_at": now})
		if err != nil {
			return err
		}
		won = n == 1
		_, err = saveBoardAIAnswer(ctx, q, answer, !won)

		return err
	})
	if err != nil || !won {
		return err
	}

	return NotifyBoardAI(ctx, q)
}

func saveBoardAIAnswer(ctx context.Context, q models.BoardQuestion, body string, hidden bool) (int64, error) {
	now := date.Now(ctx)

	return db.Table("board_answers").InsertGetID(ctx, db.Values{
		"board_question_id": q.ID, "teacher_id": nil, "by_ai": true, "body": strings.TrimSpace(body), "hidden": hidden,
		"created_at": now, "updated_at": now,
	})
}

// NotifyBoardAI tells the student that the AI tutor's answer is ready.
func NotifyBoardAI(ctx context.Context, q models.BoardQuestion) error {
	return Notify(ctx, []int64{q.UserID}, Note{
		Kind:    models.NoteClasses,
		TitleEn: "Your question has an answer", TitleBn: "তোমার প্রশ্নের উত্তর এসেছে",
		BodyEn: "The AI tutor answered: " + excerpt(q.Body, 80), BodyBn: "এআই টিউটর উত্তর দিয়েছে: " + excerpt(q.Body, 80),
		URL: "/ask/" + strconv.FormatInt(q.ID, 10),
	})
}

// CheckBoardAnswer saves a teacher's correction, or approval as it stands, of an AI tutor's answer.
func CheckBoardAnswer(ctx context.Context, teacher *models.User, answer models.BoardAnswer, body string) error {
	now := date.Now(ctx)

	return model.Update(ctx, &answer, db.Values{
		"body": strings.TrimSpace(body), "checked_by": teacher.ID, "checked_at": now, "updated_at": now,
	})
}

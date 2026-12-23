package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// AnswerBoardQuestion has the AI tutor answer a student's question on the Ask board and check its own answer.
type AnswerBoardQuestion struct {
	QuestionID int64
	// ByStaff runs it on the site's key instead of the student's own.
	ByStaff bool
}

func (AnswerBoardQuestion) JobName() string { return "board-questions.answer" }

func (AnswerBoardQuestion) JobOptions() queue.Options {
	return queue.Options{Queue: StudentQueue, Tries: 1, Timeout: 8 * time.Minute}
}

func (j AnswerBoardQuestion) Handle(ctx context.Context) error {
	return actions.AnswerBoardWithAI(ctx, j.QuestionID, j.ByStaff)
}

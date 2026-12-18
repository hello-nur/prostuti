package models

import (
	"time"

	"go.laravel.com/db"
)

// XP kinds: what a student earned points for.
const (
	XPCorrect = "correct"
	XPReview  = "review"
	XPDaily   = "daily"
	XPMock    = "mock"
	XPLevel   = "level"
	// XPApp tops a day up to what the app counted offline, when the app counted more.
	XPApp = "app"
)

type XPEvent struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Kind      string    `json:"kind"`
	Points    int       `json:"points"`
	Ref       string    `json:"ref"`
	Day       time.Time `json:"day"`
	CreatedAt time.Time `json:"created_at"`
}

func (XPEvent) TableName() string {
	return "xp_events"
}

// Streak counts the days in a row a student finished their Daily Dose. A freeze covers one missed day.
type Streak struct {
	ID           int64      `json:"-"`
	UserID       int64      `json:"user_id"`
	Current      int        `json:"current" db:",default"`
	Best         int        `json:"best" db:",default"`
	LastActiveOn *time.Time `json:"last_active_on"`
	Freezes      int        `json:"freezes" db:",default"`
	CreatedAt    time.Time  `json:"-"`
	UpdatedAt    time.Time  `json:"-"`
}

// DailySession is one day's Daily Dose for a student: the questions picked for that day and the attempt that answers them.
type DailySession struct {
	ID          int64            `json:"id"`
	UserID      int64            `json:"user_id"`
	Day         time.Time        `json:"day"`
	QuestionIDs db.JSON[[]int64] `json:"question_ids" db:"question_ids"`
	AttemptID   *int64           `json:"attempt_id"`
	FinishedAt  *time.Time       `json:"finished_at"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// ReviewItem is a question a student got wrong, due again on DueOn. Step counts the right answers in a row since.
type ReviewItem struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	QuestionID int64      `json:"question_id"`
	Step       int        `json:"step" db:",default"`
	DueOn      time.Time  `json:"due_on"`
	DoneAt     *time.Time `json:"done_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	Question   *Question  `json:"question,omitzero" model:"belongs_to"`
}

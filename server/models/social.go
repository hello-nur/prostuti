package models

import (
	"time"

	"go.laravel.com/db"
)

// Friendship is a friend request from UserID to FriendID, and a friendship both ways once accepted.
type Friendship struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	FriendID   int64      `json:"friend_id"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Challenge is the same ten questions for two friends, answered in their own time.
type Challenge struct {
	ID            int64            `json:"id"`
	FromID        int64            `json:"from_id"`
	ToID          int64            `json:"to_id"`
	SubjectID     int64            `json:"subject_id"`
	QuestionIDs   db.JSON[[]int64] `json:"-" db:"question_ids"`
	FromAttemptID *int64           `json:"from_attempt_id"`
	ToAttemptID   *int64           `json:"to_attempt_id"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

// StudyGroup is up to twenty students with a shared weekly XP goal.
type StudyGroup struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	OwnerID    int64     `json:"owner_id"`
	InviteCode string    `json:"invite_code"`
	WeeklyGoal int       `json:"weekly_goal" db:",default"`
	Reports    int       `json:"reports" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type StudyGroupMember struct {
	ID           int64     `json:"id"`
	StudyGroupID int64     `json:"study_group_id"`
	UserID       int64     `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

package models

import (
	"time"

	"go.laravel.com/db"
)

// Battle is a live quiz: up to a few students answer the same questions between StartsAt and EndsAt.
type Battle struct {
	ID          int64            `json:"id"`
	HostID      int64            `json:"host_id"`
	SubjectID   int64            `json:"subject_id"`
	QuestionIDs db.JSON[[]int64] `json:"-" db:"question_ids"`
	// Version is the host's study version, which every player sees the questions in.
	Version    string `json:"version"`
	Seconds    int    `json:"seconds"`
	MaxPlayers int    `json:"max_players"`
	// FriendsOnly battles are those of Class 1–5 students.
	FriendsOnly bool `json:"friends_only" db:",default"`
	// StudyGroupID is the study group the battle was opened from, whose members the host can invite.
	StudyGroupID *int64     `json:"study_group_id"`
	StartsAt     *time.Time `json:"starts_at"`
	EndsAt       *time.Time `json:"ends_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CancelledAt  *time.Time `json:"cancelled_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

type BattleStage string

const (
	BattleWaiting   BattleStage = "waiting"
	BattleCountdown BattleStage = "countdown"
	BattlePlaying   BattleStage = "playing"
	BattleDone      BattleStage = "done"
	// BattleClosed is a battle that was called off, or that nobody started in time.
	BattleClosed BattleStage = "closed"
)

// BattleWait is how long a battle waits for its host to start it.
const BattleWait = time.Hour

// Stage is where the battle stands at a moment. The last answers have the same few seconds' grace as any test.
func (b *Battle) Stage(now time.Time) BattleStage {
	switch {
	case b.CancelledAt != nil:
		return BattleClosed
	case b.FinishedAt != nil:
		return BattleDone
	case b.StartsAt == nil && now.After(b.CreatedAt.Add(BattleWait)):
		return BattleClosed
	case b.StartsAt == nil:
		return BattleWaiting
	case now.Before(*b.StartsAt):
		return BattleCountdown
	case now.After(b.EndsAt.Add(AnswerGrace)):
		return BattleDone
	default:
		return BattlePlaying
	}
}

type BattlePlayerStatus string

const (
	BattleInvited  BattlePlayerStatus = "invited"
	BattleJoined   BattlePlayerStatus = "joined"
	BattleDeclined BattlePlayerStatus = "declined"
)

type BattlePlayer struct {
	ID        int64              `json:"id"`
	BattleID  int64              `json:"battle_id"`
	UserID    int64              `json:"user_id"`
	Status    BattlePlayerStatus `json:"status"`
	AttemptID *int64             `json:"attempt_id"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Attempt *Attempt `json:"attempt,omitzero" model:"belongs_to"`
}

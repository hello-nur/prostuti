package models

import "time"

// Quest goals: what a quest counts.
const (
	GoalAnswers  = "answers"
	GoalMocks    = "mocks"
	GoalMastered = "mastered"
	GoalStreak   = "streak"
)

var QuestGoals = []string{GoalAnswers, GoalMocks, GoalMastered, GoalStreak}

// Quest periods: how long a student has to reach the target before it starts again.
const (
	PeriodDay    = "day"
	PeriodWeek   = "week"
	PeriodSeason = "season"
)

var QuestPeriods = []string{PeriodDay, PeriodWeek, PeriodSeason}

// XPQuest is the XP kind paid for a finished quest.
const XPQuest = "quest"

type Badge struct {
	ID            int64     `json:"id"`
	NameEn        string    `json:"name_en"`
	NameBn        string    `json:"name_bn"`
	DescriptionEn *string   `json:"description_en"`
	DescriptionBn *string   `json:"description_bn"`
	Icon          string    `json:"icon" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Quest is a goal built in the admin panel: reach Target of Goal within Period, for XP and an optional badge.
type Quest struct {
	ID        int64      `json:"id"`
	TitleEn   string     `json:"title_en"`
	TitleBn   string     `json:"title_bn"`
	Goal      string     `json:"goal"`
	Target    int        `json:"target" db:",default"`
	SubjectID *int64     `json:"subject_id"`
	ChapterID *int64     `json:"chapter_id"`
	Period    string     `json:"period"`
	StartsOn  *time.Time `json:"starts_on"`
	EndsOn    *time.Time `json:"ends_on"`
	XP        int        `json:"xp" db:"xp,default"`
	BadgeID   *int64     `json:"badge_id"`
	Active    bool       `json:"active" db:",default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Badge   *Badge   `json:"badge,omitzero" model:"belongs_to"`
	Chapter *Chapter `json:"chapter,omitzero" model:"belongs_to"`
	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

type QuestProgress struct {
	ID          int64      `json:"id"`
	QuestID     int64      `json:"quest_id"`
	UserID      int64      `json:"user_id"`
	PeriodKey   string     `json:"period_key"`
	Progress    int        `json:"progress" db:",default"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (QuestProgress) TableName() string {
	return "quest_progress"
}

type UserBadge struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	BadgeID   int64     `json:"badge_id"`
	QuestID   *int64    `json:"quest_id"`
	AwardedAt time.Time `json:"awarded_at"`

	Badge *Badge `json:"badge,omitzero" model:"belongs_to"`
}

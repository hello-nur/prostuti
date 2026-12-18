package models

import "time"

// League outcomes, written when a week closes. Moving down is never shown to the student as a loss.
const (
	MovedUp   = "up"
	MovedDown = "down"
	Stayed    = "stay"
)

// League is about thirty students of one group and tier, racing for XP from Saturday to Friday.
type League struct {
	ID        int64     `json:"id"`
	Tier      int       `json:"tier" db:",default"`
	WeekStart time.Time `json:"week_start"`
	Level     string    `json:"level"`
	Track     string    `json:"track"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LeagueMember is one student's place in one week's league.
type LeagueMember struct {
	ID        int64     `json:"id"`
	LeagueID  int64     `json:"league_id"`
	UserID    int64     `json:"user_id"`
	WeekStart time.Time `json:"week_start"`
	Tier      int       `json:"tier" db:",default"`
	XPWeek    int       `json:"xp_week" db:"xp_week,default"`
	Rank      *int      `json:"rank"`
	Outcome   *string   `json:"outcome"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

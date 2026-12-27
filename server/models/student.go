package models

import "time"

// Student holds a student's study details. Their sign-in details stay on User.
type Student struct {
	ID            int64   `json:"id"`
	UserID        int64   `json:"user_id"`
	Level         *string `json:"level"`
	Track         *string `json:"track"`
	ClassNo       *int    `json:"class_no"`
	TargetExam    *string `json:"target_exam"`
	Institution   *string `json:"institution"`
	District      *string `json:"district"`
	GuardianPhone *string `json:"guardian_phone"`
	FriendCode    *string `json:"friend_code"`
	// ParentCode is what the student gives a parent to link to them; it stays out of JSON.
	ParentCode *string `json:"-"`
	SchoolID   *int64  `json:"school_id"`
	Findable   bool    `json:"findable" db:",default"`
	// Listed is whether other students find this one in the list of students. Class 1–5 students are never in it.
	Listed bool `json:"listed" db:",default"`
	// LastSeenAt is when the student last opened anything, to the minute.
	LastSeenAt *time.Time `json:"-"`
	// GuideClosedAt is when the student closed Home's checklist for new students.
	GuideClosedAt *time.Time `json:"-"`
	// ExamOn is the exam date the student set for their exam plan; nil follows the group's exam routine.
	ExamOn    *time.Time `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	School *School `json:"school,omitzero" model:"belongs_to"`
}

// GuardianLink lets a parent follow one child, read-only.
type GuardianLink struct {
	ID         int64  `json:"id"`
	GuardianID int64  `json:"guardian_id"`
	StudentID  int64  `json:"student_id"`
	Token      string `json:"-"`
	WeeklySMS  bool   `json:"weekly_sms" db:"weekly_sms,default"`
	// SMSLanguage is bn or en.
	SMSLanguage string     `json:"sms_language" db:"sms_language,default"`
	LastSentAt  *time.Time `json:"last_sent_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Guardian *User `json:"guardian,omitzero" model:"belongs_to,foreign_key=guardian_id"`
	Student  *User `json:"student,omitzero" model:"belongs_to,foreign_key=student_id"`
}

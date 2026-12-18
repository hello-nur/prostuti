package models

import "time"

// Teacher application states.
const (
	Pending  = "pending"
	Approved = "approved"
	Declined = "rejected"
)

// Assignment kinds.
const (
	AssignPractice = "practice"
	AssignMock     = "mock"
	AssignChapter  = "chapter"
)

var AssignmentKinds = []string{AssignPractice, AssignMock, AssignChapter}

type TeacherApplication struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	SchoolID  int64      `json:"school_id"`
	SubjectID *int64     `json:"subject_id"`
	Note      *string    `json:"note"`
	Status    string     `json:"status" db:",default"`
	DecidedBy *int64     `json:"decided_by"`
	DecidedAt *time.Time `json:"decided_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	School  *School  `json:"school,omitzero" model:"belongs_to"`
	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

// Classroom is a teacher's class: students join with its invite code.
type Classroom struct {
	ID         int64     `json:"id"`
	TeacherID  int64     `json:"teacher_id"`
	SchoolID   *int64    `json:"school_id"`
	Name       string    `json:"name"`
	InviteCode string    `json:"invite_code"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Teacher      *User             `json:"teacher,omitzero" model:"belongs_to"`
	MembersCount *int              `json:"members_count,omitzero" model:"count"`
	Members      []ClassroomMember `json:"-" model:"has_many"`
}

type ClassroomMember struct {
	ID          int64     `json:"id"`
	ClassroomID int64     `json:"classroom_id"`
	UserID      int64     `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Assignment is homework a teacher set for a class, due by DueAt.
type Assignment struct {
	ID          int64     `json:"id"`
	ClassroomID int64     `json:"classroom_id"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	SubjectID   *int64    `json:"subject_id"`
	ChapterID   *int64    `json:"chapter_id"`
	Count       int       `json:"count" db:",default"`
	Minutes     *int      `json:"minutes"`
	DueAt       time.Time `json:"due_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Chapter *Chapter `json:"chapter,omitzero" model:"belongs_to"`
	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
}

// AssignmentAttempt links a student's attempt to an assignment, and notes when they completed it.
type AssignmentAttempt struct {
	ID           int64      `json:"id"`
	AssignmentID int64      `json:"assignment_id"`
	UserID       int64      `json:"user_id"`
	AttemptID    *int64     `json:"attempt_id"`
	CompletedAt  *time.Time `json:"completed_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

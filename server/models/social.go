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

// GroupCovers are the colours of a group's cover, and GroupEmblems the pictures on it. Each app draws them itself.
var (
	GroupCovers  = []string{"board", "sky", "grape", "brick", "amber", "slate"}
	GroupEmblems = []string{"books", "atom", "maths", "globe", "pen", "flask", "rocket", "trophy", "star", "laptop", "dna", "tiger"}
)

// StudyGroup is students who study together towards a shared weekly XP goal.
type StudyGroup struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	OwnerID    int64  `json:"owner_id"`
	InviteCode string `json:"invite_code"`
	WeeklyGoal int    `json:"weekly_goal" db:",default"`
	Reports    int    `json:"reports" db:",default"`
	// ExamName and ExamOn are the exam the group counts the days to.
	ExamName *string    `json:"exam_name"`
	ExamOn   *time.Time `json:"exam_on"`
	// Key names the group for good, because names repeat.
	Key string `json:"key" db:",default"`
	// Public groups are listed, and students of a suitable age join them without asking.
	Public bool `json:"public" db:",default"`
	// ApprovePosts keeps members' posts back until the leader or a moderator approves them.
	ApprovePosts bool   `json:"approve_posts" db:",default"`
	About        string `json:"about" db:",default"`
	// Rules are the leader's own, one on each line. Members agree to them before they post.
	Rules  string `json:"rules" db:",default"`
	Cover  string `json:"cover" db:",default"`
	Emblem string `json:"emblem" db:",default"`
	// Files is whether staff allow photos and files here whatever the setting for all groups says; nil follows it.
	Files *bool `json:"-"`
	// BannedAt is when staff closed the group. Its members see only BanReason.
	BannedAt  *time.Time `json:"banned_at"`
	BanReason *string    `json:"ban_reason"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type StudyGroupMember struct {
	ID           int64 `json:"id"`
	StudyGroupID int64 `json:"study_group_id"`
	UserID       int64 `json:"user_id"`
	// Muted turns off the group's notifications for this member.
	Muted bool `json:"muted" db:",default"`
	// SilencedUntil is when a member the leader stopped from posting may write again.
	SilencedUntil *time.Time `json:"silenced_until"`
	// Moderator helps the leader: lets students in, approves posts, and quiets or removes members.
	Moderator bool `json:"moderator" db:",default"`
	// AgreedAt is when they agreed to the group's rules as they are now.
	AgreedAt  *time.Time `json:"agreed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type GroupRequestStatus string

const (
	// GroupAsked is a student who typed the code and waits for the leader.
	GroupAsked GroupRequestStatus = "asked"
	// GroupInvited is a friend the leader asked.
	GroupInvited GroupRequestStatus = "invited"
	// GroupDeclined is a friend who said no, and is not asked again.
	GroupDeclined GroupRequestStatus = "declined"
	// GroupRefused is a student the leader turned down or removed; the code no longer works for them.
	GroupRefused GroupRequestStatus = "refused"
)

// StudyGroupPractice is one set of questions that every member answers in their own time.
type StudyGroupPractice struct {
	ID           int64            `json:"id"`
	StudyGroupID int64            `json:"study_group_id"`
	SubjectID    int64            `json:"subject_id"`
	ChapterID    *int64           `json:"chapter_id"`
	QuestionIDs  db.JSON[[]int64] `json:"-" db:"question_ids"`
	// Version is the leader's study version, which every member sees the questions in.
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
	Chapter *Chapter `json:"chapter,omitzero" model:"belongs_to"`
}

type StudyGroupSitting struct {
	ID                   int64     `json:"id"`
	StudyGroupPracticeID int64     `json:"study_group_practice_id"`
	UserID               int64     `json:"user_id"`
	AttemptID            int64     `json:"attempt_id"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// StudyGroupTask is a chapter in the group's plan for one week.
type StudyGroupTask struct {
	ID           int64     `json:"id"`
	StudyGroupID int64     `json:"study_group_id"`
	ChapterID    int64     `json:"chapter_id"`
	Week         time.Time `json:"week"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type GroupPostKind string

const (
	GroupText GroupPostKind = "text"
	// GroupReady is a ready-made message, the only kind Class 1–5 students can send.
	GroupReady GroupPostKind = "ready"
	// GroupShare is a chapter or question without words.
	GroupShare GroupPostKind = "share"
)

// GroupReactions are the taps under a post.
var GroupReactions = []string{"helpful", "well_done"}

// StudyGroupPost is a post in a study group, or a comment when it has a parent.
type StudyGroupPost struct {
	ID           int64         `json:"id"`
	StudyGroupID int64         `json:"study_group_id"`
	UserID       int64         `json:"user_id"`
	ParentID     *int64        `json:"parent_id"`
	Kind         GroupPostKind `json:"kind"`
	Body         string        `json:"body"`
	// BodyBn is always empty now: a post stays in the language its writer sent it in. Older apps still ask for it.
	BodyBn          *string    `json:"body_bn"`
	ChapterID       *int64     `json:"chapter_id"`
	QuestionID      *int64     `json:"question_id"`
	BestID          *int64     `json:"best_id"`
	BoardQuestionID *int64     `json:"board_question_id"`
	PinnedAt        *time.Time `json:"pinned_at"`
	EditedAt        *time.Time `json:"edited_at"`
	// HiddenAt takes the post out of the group until staff have looked at it, and CheckedAt is when they put it back.
	HiddenAt  *time.Time `json:"hidden_at"`
	CheckedAt *time.Time `json:"checked_at"`
	Worry     bool       `json:"worry" db:",default"`
	// Waiting is a post the leader or a moderator has not approved yet.
	Waiting   bool      `json:"waiting" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// StudyGroupFile is a photo or file on a study group post. Its row stays after its bytes are deleted.
type StudyGroupFile struct {
	ID               int64  `json:"id"`
	StudyGroupPostID int64  `json:"study_group_post_id"`
	Name             string `json:"name"`
	MIME             string `json:"mime" db:"mime"`
	Size             int    `json:"size"`
	// Width and Height are 0 for anything but a picture.
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	Path      string     `json:"-"`
	ExpiresAt *time.Time `json:"expires_at"`
	PurgedAt  *time.Time `json:"purged_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

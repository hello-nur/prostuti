package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
	"app/settings"
	"app/smsgateway"
)

var (
	ErrNoSuchChild  = errors.New("no student has this code: ask your child for the code on their profile page")
	ErrOwnChild     = errors.New("this is your own code: enter your child's code")
	ErrTooManyKids  = errors.New("you already follow as many children as one account may")
	ErrAlreadyChild = errors.New("you already follow this child")
)

// ParentCode is the code a student gives a parent to link to them, made the first time it is asked for.
func ParentCode(ctx context.Context, userID int64) (string, error) {
	student, err := model.Query[models.Student]().WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return "", err
	}
	if student.ParentCode != nil {
		return *student.ParentCode, nil
	}

	return newParentCode(ctx, student.ID, true)
}

// ResetParentCode gives the student a new code; parents already linked stay linked until the student removes them.
func ResetParentCode(ctx context.Context, userID int64) (string, error) {
	student, err := model.Query[models.Student]().WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return "", err
	}

	return newParentCode(ctx, student.ID, false)
}

func newParentCode(ctx context.Context, studentID int64, onlyIfMissing bool) (string, error) {
	for range 5 {
		code := NewCode(8)
		q := db.Table("students").WhereEq("id", studentID).WhereNotExists(db.Table("students").WhereEq("parent_code", code))
		if onlyIfMissing {
			q = q.WhereNull("parent_code")
		}
		n, err := q.Update(ctx, db.Values{"parent_code": code})
		if err != nil {
			return "", err
		}
		if n == 1 {
			return code, nil
		}
	}

	return "", errors.New("could not make a parent code")
}

// LinkChild links a parent to the student whose code it is.
func LinkChild(ctx context.Context, guardian *models.User, code string) (*models.GuardianLink, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	child, err := model.Query[models.Student]().WhereEq("parent_code", code).First(ctx)
	if db.IsNotFound(err) || code == "" {
		return nil, ErrNoSuchChild
	}
	if err != nil {
		return nil, err
	}
	if child.UserID == guardian.ID {
		return nil, ErrOwnChild
	}
	have, err := model.Query[models.GuardianLink]().WhereEq("guardian_id", guardian.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range have {
		if l.StudentID == child.UserID {
			return nil, ErrAlreadyChild
		}
	}
	if len(have) >= max(cfg.Parents.MaxChildren, 1) {
		return nil, ErrTooManyKids
	}
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	link := models.GuardianLink{GuardianID: guardian.ID, StudentID: child.UserID, Token: hex.EncodeToString(b), WeeklySMS: guardian.Phone != nil}
	if err := model.Create(ctx, &link); err != nil {
		return nil, err
	}
	if err := OpenParentAccount(ctx, guardian); err != nil {
		return nil, err
	}

	return &link, nil
}

// OpenParentAccount marks an account without a class as a parent's, so it opens on the children page. Students and staff
// who follow a child keep their own home page.
func OpenParentAccount(ctx context.Context, user *models.User) error {
	if user.IsParent || user.HasProfile() || user.IsStaff() {
		return nil
	}

	return model.Update(ctx, user, db.Values{"is_parent": true})
}

// ChildSummary is everything a parent sees about a child: no answers, messages, friends or contact details.
type ChildSummary struct {
	LinkID      int64   `json:"link_id"`
	Name        string  `json:"name"`
	Group       string  `json:"group"`
	GroupBn     string  `json:"group_bn"`
	Streak      int     `json:"streak"`
	BestStreak  int     `json:"best_streak"`
	DaysActive  int     `json:"days_active"`
	Mastered    int     `json:"mastered"`
	Strong      int     `json:"strong"`
	Mocks       int     `json:"mocks"`
	Answers     int     `json:"answers"`
	Accuracy    float64 `json:"accuracy"`
	WeeklySMS   bool    `json:"weekly_sms"`
	SMSLanguage string  `json:"sms_language"`
	SummaryLink string  `json:"summary_link"`
}

// SummaryOf counts the child's last seven days for their parent.
func SummaryOf(ctx context.Context, link models.GuardianLink) (ChildSummary, error) {
	child, err := model.Query[models.User]().With("student").Find(ctx, link.StudentID)
	if err != nil {
		return ChildSummary{}, err
	}
	since := date.Now(ctx).Add(-7 * 24 * time.Hour)
	s := ChildSummary{LinkID: link.ID, Name: firstName(child.Name), WeeklySMS: link.WeeklySMS, SMSLanguage: link.SMSLanguage}
	if child.Student != nil && child.Student.Track != nil {
		track, err := model.Query[models.Track]().WhereEq("slug", *child.Student.Track).First(ctx)
		if err == nil {
			s.Group, s.GroupBn = track.NameEn, track.NameBn
		}
	}
	streak, err := StreakOf(ctx, child.ID)
	if err != nil {
		return s, err
	}
	s.Streak, s.BestStreak = streak.Current, streak.Best
	counts, err := db.Select[struct {
		Mastered int `db:"mastered"`
		Strong   int `db:"strong"`
	}](ctx, `select cast(count(*) filter (where level >= ?) as integer) as mastered,
		cast(count(*) filter (where level = ?) as integer) as strong
		from mastery where user_id = ? and topic_id is null`, models.Mastered, models.Strong, child.ID)
	if err != nil {
		return s, err
	}
	if len(counts) == 1 {
		s.Mastered, s.Strong = counts[0].Mastered, counts[0].Strong
	}
	mocks, err := model.Query[models.Attempt]().WhereEq("user_id", child.ID).WhereIn("mode", []models.AttemptMode{models.Mock, models.ExamMode}).
		WhereNotNull("submitted_at").WhereGe("submitted_at", since).Count(ctx)
	if err != nil {
		return s, err
	}
	s.Mocks = int(mocks)
	week, err := db.Select[struct {
		Answers int `db:"answers"`
		Right   int `db:"right_count"`
		Days    int `db:"days"`
	}](ctx, `select cast(count(*) as integer) as answers, cast(count(*) filter (where aa.is_correct) as integer) as right_count,
		cast(count(distinct date(aa.answered_at + interval '6 hours')) as integer) as days
		from attempt_answers aa join attempts a on a.id = aa.attempt_id
		where a.user_id = ? and aa.is_correct is not null and aa.answered_at >= ?`, child.ID, since)
	if err != nil {
		return s, err
	}
	if len(week) == 1 {
		s.Answers, s.DaysActive = week[0].Answers, week[0].Days
		if week[0].Answers > 0 {
			s.Accuracy = float64(week[0].Right*1000/week[0].Answers) / 10
		}
	}
	s.SummaryLink = urls.To(ctx, "/p/"+link.Token)

	return s, nil
}

func firstName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return f[0]
	}

	return name
}

// ParentSMS fills the weekly text from the admin's wording.
func ParentSMS(template string, s ChildSummary) string {
	return strings.NewReplacer(
		"{name}", s.Name, "{streak}", fmt.Sprint(s.Streak), "{mastered}", fmt.Sprint(s.Mastered),
		"{mocks}", fmt.Sprint(s.Mocks), "{answers}", fmt.Sprint(s.Answers), "{link}", s.SummaryLink,
	).Replace(template)
}

// SendParentSummaries texts each parent who asked for it the week's summary of their child, once a week.
func SendParentSummaries(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if !cfg.Parents.WeeklySMS {
		return nil
	}
	cutoff := date.Now(ctx).Add(-6 * 24 * time.Hour)
	links, err := model.Query[models.GuardianLink]().With("guardian").WhereEq("weekly_sms", true).
		WhereGroup(func(q *model.Builder[models.GuardianLink]) *model.Builder[models.GuardianLink] {
			return q.WhereNull("last_sent_at").OrWhereLt("last_sent_at", cutoff)
		}).Get(ctx)
	if err != nil {
		return err
	}
	for _, link := range links {
		if link.Guardian == nil || link.Guardian.Phone == nil {
			continue
		}
		to, err := smsgateway.Normalize(*link.Guardian.Phone)
		if err != nil {
			continue
		}
		summary, err := SummaryOf(ctx, link)
		if err != nil {
			return err
		}
		text := ParentSMS(cfg.Parents.SMSBn, summary)
		if link.SMSLanguage == "en" {
			text = ParentSMS(cfg.Parents.SMSEn, summary)
		}
		if _, err := smsgateway.Send(ctx, cfg, smsgateway.PurposeParents, to, text); err != nil {
			continue
		}
		if err := model.Update(ctx, &link, db.Values{"last_sent_at": date.Now(ctx)}); err != nil {
			return err
		}
	}

	return nil
}

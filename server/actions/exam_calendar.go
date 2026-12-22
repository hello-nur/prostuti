package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

var banglaMonths = [...]string{"জানুয়ারি", "ফেব্রুয়ারি", "মার্চ", "এপ্রিল", "মে", "জুন", "জুলাই", "আগস্ট", "সেপ্টেম্বর", "অক্টোবর", "নভেম্বর", "ডিসেম্বর"}

// BanglaDay writes a date's day and month, such as "2 জানুয়ারি".
func BanglaDay(t time.Time) string { return t.Format("2 ") + banglaMonths[t.Month()-1] }

const (
	// waitForResult is how many days an exam stays on the calendar while its result has no date.
	waitForResult = 60
	// keepResult is how many days an exam stays after its result.
	keepResult = 7
)

// CalendarExam is a circular on a student's exam calendar.
type CalendarExam struct {
	models.Circular
	Following bool `json:"following"`
}

// ExamCalendar lists the exams a student can still apply for, sit or wait for a result from: those for their group or
// for everyone, and any they follow. An empty track lists every group's. The nearest exam comes first, then those with
// no date yet.
func ExamCalendar(ctx context.Context, userID int64, track string) ([]CalendarExam, error) {
	follows, err := db.Table("circular_follows").WhereEq("user_id", userID).Pluck[int64](ctx, "circular_id")
	if err != nil {
		return nil, err
	}
	if follows == nil {
		follows = []int64{}
	}
	today := Today(ctx)
	q := model.Query[models.Circular]().WhereEq("published", true).
		WhereRaw("(deadline > ? or (result_on is null and exam_on >= ?) or result_on >= ?)",
			date.Now(ctx), today.AddDate(0, 0, -waitForResult), today.AddDate(0, 0, -keepResult))
	if track != "" {
		q = q.WhereRaw("(jsonb_array_length(tracks) = 0 or tracks @> to_jsonb(cast(? as text)) or id = any(?))", track, follows)
	}
	list, err := q.OrderByRaw("exam_on nulls last, exam_time nulls last, deadline, id").Limit(500).Get(ctx)
	if err != nil {
		return nil, err
	}
	exams := make([]CalendarExam, len(list))
	for i, c := range list {
		exams[i] = CalendarExam{Circular: c, Following: slices.Contains(follows, c.ID)}
	}

	return exams, nil
}

// NextFollowedExam is the nearest exam the student follows, or nil.
func NextFollowedExam(ctx context.Context, userID int64) (*models.Circular, error) {
	c, err := model.Query[models.Circular]().WhereEq("published", true).WhereGe("exam_on", Today(ctx)).
		WhereRaw("exists (select 1 from circular_follows f where f.circular_id = circulars.id and f.user_id = ?)", userID).
		OrderByRaw("exam_on, exam_time nulls last, id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// FollowExam adds an exam to the student's own list, which turns its reminders on.
func FollowExam(ctx context.Context, userID, circularID int64) error {
	now := date.Now(ctx)
	_, err := db.Table("circular_follows").Upsert(ctx, []db.Values{{
		"user_id": userID, "circular_id": circularID, "created_at": now, "updated_at": now,
	}}, []string{"user_id", "circular_id"}, []string{"updated_at"})

	return err
}

// UnfollowExam takes an exam off the student's own list.
func UnfollowExam(ctx context.Context, userID, circularID int64) error {
	_, err := db.Table("circular_follows").WhereEq("user_id", userID).WhereEq("circular_id", circularID).Delete(ctx)

	return err
}

// examDay writes an exam's day and time in English and Bangla.
func examDay(c models.Circular) (string, string) {
	en, bn := c.ExamOn.Format("2 January"), BanglaDay(*c.ExamOn)
	if c.ExamTime == nil {
		return en, bn
	}
	at, err := time.Parse("15:04", *c.ExamTime)
	if err != nil {
		return en, bn
	}

	return en + ", " + at.Format("3:04 PM"), bn + ", " + at.Format("3:04 PM")
}

func notifyFollowers(ctx context.Context, c models.Circular, n Note) error {
	n.Kind, n.URL = models.NoteNews, "/exam-calendar"
	_, err := notifyWhere(ctx, n, nil, "exists (select 1 from circular_follows f where f.user_id = u.id and f.circular_id = ?)", c.ID)

	return err
}

// SendExamReminders tells the students who follow an exam, once each, when its admit card is out, some days before
// the exam, the day before, and when its result is due. A date that changes is reminded about again.
func SendExamReminders(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	days := cfg.Notifications.ExamDays
	if days <= 0 {
		return nil
	}
	today := Today(ctx)
	list, err := model.Query[models.Circular]().WhereEq("published", true).
		WhereRaw("exists (select 1 from circular_follows f where f.circular_id = circulars.id)").
		WhereRaw("(admit_card_on between ? and ? or exam_on between ? and ? or result_on = ?)",
			today.AddDate(0, 0, -3), today, today.AddDate(0, 0, 1), today.AddDate(0, 0, days), today).Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range list {
		for _, n := range examNotes(c, today, days) {
			if err := notifyFollowers(ctx, c, n); err != nil {
				return err
			}
		}
	}

	return nil
}

func examNotes(c models.Circular, today time.Time, days int) []Note {
	var notes []Note
	key := func(what string, day time.Time) string {
		return fmt.Sprintf("exam-%s:%d:%s", what, c.ID, day.Format(time.DateOnly))
	}
	sat := c.ExamOn != nil && !c.ExamOn.After(today)
	if c.AdmitCardOn != nil && !c.AdmitCardOn.After(today) && !c.AdmitCardOn.Before(today.AddDate(0, 0, -3)) && !sat {
		notes = append(notes, Note{
			Dedupe:  key("admit", *c.AdmitCardOn),
			TitleEn: "Admit card: " + c.TitleEn, TitleBn: "প্রবেশপত্র: " + c.TitleBn,
			BodyEn: "The admit card is due from " + c.AdmitCardOn.Format("2 January") + ". Check the official site and print it.",
			BodyBn: BanglaDay(*c.AdmitCardOn) + " থেকে প্রবেশপত্র পাওয়ার কথা। অফিসিয়াল সাইট দেখে প্রিন্ট করে রাখো।",
		})
	}
	if c.ExamOn != nil {
		en, bn := examDay(c)
		switch left := int(c.ExamOn.Sub(today).Hours() / 24); {
		case left == 1:
			notes = append(notes, Note{
				Dedupe:  key("tomorrow", *c.ExamOn),
				TitleEn: "Exam tomorrow: " + c.TitleEn, TitleBn: "কাল পরীক্ষা: " + c.TitleBn,
				BodyEn: en + ". Keep your admit card ready and sleep well. Good luck!",
				BodyBn: bn + "। প্রবেশপত্র গুছিয়ে রাখো, ভালো করে ঘুমাও। শুভকামনা!",
			})
		case left > 1 && left <= days:
			notes = append(notes, Note{
				Dedupe:  key("soon", *c.ExamOn),
				TitleEn: fmt.Sprintf("%d days left: %s", left, c.TitleEn), TitleBn: fmt.Sprintf("আর %d দিন: %s", left, c.TitleBn),
				BodyEn: "The exam is on " + en + ". Take a mock test to see where you stand.",
				BodyBn: "পরীক্ষা " + bn + "। একটি মডেল টেস্ট দিয়ে প্রস্তুতি দেখে নাও।",
			})
		}
	}
	if c.ResultOn != nil && c.ResultOn.Equal(today) {
		notes = append(notes, Note{
			Dedupe:  key("result", *c.ResultOn),
			TitleEn: "Result due today: " + c.TitleEn, TitleBn: "আজ ফল প্রকাশের কথা: " + c.TitleBn,
			BodyEn: "Check the official site for your result.", BodyBn: "অফিসিয়াল সাইটে তোমার ফল দেখো।",
		})
	}

	return notes
}

// ExamDateChanged tells followers when an exam they are waiting for gets its date, moves to another day or time, or
// loses its date.
func ExamDateChanged(ctx context.Context, before, after models.Circular) error {
	today := Today(ctx)
	if !after.Published || (before.ExamOn == nil && after.ExamOn == nil) || (before.ExamOn != nil && before.ExamOn.Before(today)) ||
		(after.ExamOn != nil && after.ExamOn.Before(today)) {
		return nil
	}
	n := Note{TitleEn: "Exam date changed: " + after.TitleEn, TitleBn: "পরীক্ষার তারিখ বদলেছে: " + after.TitleBn}
	stamp := fmt.Sprintf("exam-moved:%d:%d:", after.ID, date.Now(ctx).Unix())
	if after.ExamOn == nil {
		n.Dedupe = stamp + "none"
		n.BodyEn, n.BodyBn = "The new date is not announced yet. We will tell you when it is.", "নতুন তারিখ এখনো জানানো হয়নি। জানা গেলে আমরা জানাব।"

		return notifyFollowers(ctx, after, n)
	}
	en, bn := examDay(after)
	n.Dedupe = stamp + en
	if before.ExamOn == nil {
		n.TitleEn, n.TitleBn = "Exam date announced: "+after.TitleEn, "পরীক্ষার তারিখ জানা গেছে: "+after.TitleBn
		n.BodyEn, n.BodyBn = "The exam is on "+en+".", "পরীক্ষা "+bn+"।"

		return notifyFollowers(ctx, after, n)
	}
	if was, _ := examDay(before); was == en && before.ExamOn.Equal(*after.ExamOn) {
		return nil
	}
	n.BodyEn, n.BodyBn = "The exam is now on "+en+".", "পরীক্ষা এখন "+bn+"।"

	return notifyFollowers(ctx, after, n)
}

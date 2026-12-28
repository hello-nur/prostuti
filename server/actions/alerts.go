package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
)

// StaffAlert is a piece of work waiting for a staff member, shown under the admin header's bell.
type StaffAlert struct {
	Label string `json:"label"`
	Count int    `json:"count"`
	Href  string `json:"href"`
	// New is how many came since the staff member last marked the alert read.
	New int `json:"new"`
}

// StaffAlerts lists what is waiting for this staff member, leaving out anything with nothing waiting. The alert that leads
// to the page at the address they are on counts as read; at is empty when they are not on a page.
func StaffAlerts(ctx context.Context, user *models.User, at string) ([]StaffAlert, error) {
	type check struct {
		alert StaffAlert
		count func() (int, error)
		// told says that each one is also a notification, so the bell must not count it twice.
		told bool
	}
	access, err := user.Access(ctx)
	if err != nil {
		return nil, err
	}
	var checks []check
	if access.Can(permissions.QuestionsPublish, models.Anywhere) {
		scopes, everywhere := access.Scopes(permissions.QuestionsPublish)
		checks = append(checks,
			check{StaffAlert{Label: "Questions waiting for review", Href: "/admin/review"}, func() (int, error) {
				return InSubjectScope(model.Query[models.Question]().WhereEq("status", models.InReview), "subject_id", scopes, everywhere).Count(ctx)
			}, false},
			check{StaffAlert{Label: "Questions almost everyone gets wrong", Href: "/admin/questions?flag=too_hard&status=published"}, func() (int, error) {
				return InSubjectScope(model.Query[models.Question]().WhereEq("stats_flag", models.TooHard).WhereEq("status", models.Published), "subject_id", scopes, everywhere).Count(ctx)
			}, false},
		)
	} else {
		checks = append(checks, check{StaffAlert{Label: "Your questions sent back", Href: "/admin/questions?status=rejected"}, func() (int, error) {
			return model.Query[models.Question]().WhereEq("created_by", user.ID).WhereEq("status", models.Rejected).Count(ctx)
		}, false})
	}
	if access.Can(permissions.ReportsHandle, models.Anywhere) {
		scopes, everywhere := access.Scopes(permissions.ReportsHandle)
		checks = append(checks, check{StaffAlert{Label: "Open reports from students", Href: "/admin/reports"}, func() (int, error) {
			return InQuestionScope(model.Query[models.Report]().WhereEq("status", models.ReportOpen), "question_id", scopes, everywhere).Count(ctx)
		}, false})
	}
	if access.Can(permissions.SupportHandle, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Problem reports waiting for a reply", Href: "/admin/tickets?status=open"}, func() (int, error) {
			return model.Query[models.SupportTicket]().WhereEq("status", models.TicketOpen).Count(ctx)
		}, true}, check{StaffAlert{Label: "Student questions waiting for a person", Href: "/admin/board?tab=pending"}, func() (int, error) {
			return model.Query[models.BoardQuestion]().WhereEq("status", models.BoardPending).
				WhereRaw("ai_status is distinct from ?", models.BoardAIWaiting).Count(ctx)
		}, false})
	}
	if access.Can(permissions.StudentsEdit, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Study group posts waiting for a check", Href: "/admin/study-groups"}, func() (int, error) {
			return GroupPostsWaiting(ctx)
		}, false})
	}
	if access.Can(permissions.ChatsCheck, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Chat messages waiting for a check", Href: chatChecks}, func() (int, error) {
			return ChatsWaiting(ctx)
		}, false})
	}
	if access.Can(permissions.PaymentsManage, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Payments to check", Href: PaymentsPage}, func() (int, error) {
			return PaymentsWaiting(ctx)
		}, true})
	}
	if access.Can(permissions.TeachersApprove, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Teachers waiting for approval", Href: "/admin/teachers"}, func() (int, error) {
			return model.Query[models.TeacherApplication]().WhereEq("status", models.Pending).Count(ctx)
		}, false})
	}

	alerts, err := finishedBatches(ctx, user)
	if err != nil {
		return nil, err
	}
	read, err := alertsRead(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	for _, c := range checks {
		n, err := c.count()
		if err != nil {
			return nil, err
		}
		// When some of the work they saw is done, what comes next must count as new.
		if seen := read[c.alert.Href]; AdminBehind(ctx) == nil && (n < seen || (c.alert.Href == at && n > seen)) {
			if err := saveAlertRead(ctx, user.ID, c.alert.Href, n); err != nil {
				return nil, err
			}
			read[c.alert.Href] = n
		}
		if n > 0 {
			c.alert.Count = n
			if !c.told {
				c.alert.New = n - read[c.alert.Href]
			}
			alerts = append(alerts, c.alert)
		}
	}

	return alerts, nil
}

// ReadAlerts marks the staff member's alerts read as they stand now. The work stays listed as waiting until someone does
// it; only the bell's number goes down.
func ReadAlerts(ctx context.Context, user *models.User) error {
	alerts, err := StaffAlerts(ctx, user, "")
	if err != nil {
		return err
	}
	for _, a := range alerts {
		if a.New == 0 {
			continue
		}
		if id, ok := strings.CutPrefix(a.Href, batchPath); ok {
			// A finished AI batch is news rather than work, so once read it leaves the list.
			_, err = db.Table("ai_batches").WhereEq("user_id", user.ID).WhereEq("id", id).Update(ctx, db.Values{"seen_at": date.Now(ctx)})
		} else {
			err = saveAlertRead(ctx, user.ID, a.Href, a.Count)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// alertsRead is how much of each alert the staff member has seen, by the alert's address.
func alertsRead(ctx context.Context, userID int64) (map[string]int, error) {
	rows, err := db.Select[struct {
		Alert string `db:"alert"`
		Count int    `db:"count"`
	}](ctx, `select alert, count from staff_alert_reads where user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	read := make(map[string]int, len(rows))
	for _, r := range rows {
		read[r.Alert] = r.Count
	}

	return read, nil
}

func saveAlertRead(ctx context.Context, userID int64, href string, count int) error {
	now := date.Now(ctx)
	_, err := db.Table("staff_alert_reads").Upsert(ctx, []db.Values{{
		"user_id": userID, "alert": href, "count": count, "created_at": now, "updated_at": now,
	}}, []string{"user_id", "alert"}, []string{"count", "updated_at"})

	return err
}

// batchPath is where an AI batch opens, before its number.
const batchPath = "/admin/ai/"

// finishedBatches gives one alert for each AI batch the user asked for that finished since they last looked...
func finishedBatches(ctx context.Context, user *models.User) ([]StaffAlert, error) {
	alerts := []StaffAlert{}
	if !user.Can(ctx, permissions.AIDrafts, models.Anywhere) {
		return alerts, nil
	}

	batches, err := model.Query[models.AIBatch]().
		With("chapter").
		WhereEq("user_id", user.ID).
		WhereIn("status", []models.AIBatchStatus{models.BatchDone, models.BatchFailed}).
		WhereNull("seen_at").
		OrderByDesc("id").
		Limit(10).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, b := range batches {
		alerts = append(alerts, StaffAlert{Label: batchNotice(b), Count: 1, New: 1, Href: fmt.Sprintf("%s%d", batchPath, b.ID)})
	}

	return alerts, nil
}

func batchNotice(b models.AIBatch) string {
	chapter := "a chapter"
	if b.Chapter != nil {
		chapter = b.Chapter.Name
	}
	if b.Status == models.BatchFailed {
		return fmt.Sprintf("AI questions failed: %s", chapter)
	}

	return fmt.Sprintf("AI wrote %d of %d questions: %s", b.Saved, b.Count, chapter)
}

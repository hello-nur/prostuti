package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
	"app/permissions"
)

// StaffAlert is a piece of work waiting for a staff member, shown under the admin header's bell.
type StaffAlert struct {
	Label string `json:"label"`
	Count int    `json:"count"`
	Href  string `json:"href"`
}

// StaffAlerts lists what is waiting for this staff member, leaving out anything with nothing waiting.
func StaffAlerts(ctx context.Context, user *models.User) ([]StaffAlert, error) {
	type check struct {
		alert StaffAlert
		count func() (int, error)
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
			}},
			check{StaffAlert{Label: "Questions almost everyone gets wrong", Href: "/admin/questions?flag=too_hard&status=published"}, func() (int, error) {
				return InSubjectScope(model.Query[models.Question]().WhereEq("stats_flag", models.TooHard).WhereEq("status", models.Published), "subject_id", scopes, everywhere).Count(ctx)
			}},
		)
	} else {
		checks = append(checks, check{StaffAlert{Label: "Your questions sent back", Href: "/admin/questions?status=rejected"}, func() (int, error) {
			return model.Query[models.Question]().WhereEq("created_by", user.ID).WhereEq("status", models.Rejected).Count(ctx)
		}})
	}
	if access.Can(permissions.ReportsHandle, models.Anywhere) {
		scopes, everywhere := access.Scopes(permissions.ReportsHandle)
		checks = append(checks, check{StaffAlert{Label: "Open reports from students", Href: "/admin/reports"}, func() (int, error) {
			return InQuestionScope(model.Query[models.Report]().WhereEq("status", models.ReportOpen), "question_id", scopes, everywhere).Count(ctx)
		}})
	}
	if access.Can(permissions.SupportHandle, models.Anywhere) {
		checks = append(checks, check{StaffAlert{Label: "Problem reports waiting for a reply", Href: "/admin/tickets?status=open"}, func() (int, error) {
			return model.Query[models.SupportTicket]().WhereEq("status", models.TicketOpen).Count(ctx)
		}}, check{StaffAlert{Label: "Student questions waiting for a person", Href: "/admin/board?tab=pending"}, func() (int, error) {
			return model.Query[models.BoardQuestion]().WhereEq("status", models.BoardPending).
				WhereRaw("ai_status is distinct from ?", models.BoardAIWaiting).Count(ctx)
		}})
	}

	alerts, err := finishedBatches(ctx, user)
	if err != nil {
		return nil, err
	}
	for _, c := range checks {
		n, err := c.count()
		if err != nil {
			return nil, err
		}
		if n > 0 {
			c.alert.Count = n
			alerts = append(alerts, c.alert)
		}
	}

	return alerts, nil
}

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
		alerts = append(alerts, StaffAlert{Label: batchNotice(b), Count: 1, Href: fmt.Sprintf("/admin/ai/%d", b.ID)})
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

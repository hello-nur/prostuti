package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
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
	var checks []check
	if user.CanReview() {
		checks = append(checks,
			check{StaffAlert{Label: "Questions waiting for review", Href: "/admin/questions?status=review"}, func() (int, error) {
				return model.Query[models.Question]().WhereEq("status", models.InReview).Count(ctx)
			}},
			check{StaffAlert{Label: "Open reports from students", Href: "/admin/reports"}, func() (int, error) {
				return model.Query[models.Report]().WhereEq("status", models.ReportOpen).Count(ctx)
			}},
			check{StaffAlert{Label: "Questions almost everyone gets wrong", Href: "/admin/questions?flag=too_hard&status=published"}, func() (int, error) {
				return model.Query[models.Question]().WhereEq("stats_flag", models.TooHard).WhereEq("status", models.Published).Count(ctx)
			}},
		)
	} else {
		checks = append(checks, check{StaffAlert{Label: "Your questions sent back", Href: "/admin/questions?status=rejected"}, func() (int, error) {
			return model.Query[models.Question]().WhereEq("created_by", user.ID).WhereEq("status", models.Rejected).Count(ctx)
		}})
	}

	alerts := []StaffAlert{}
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

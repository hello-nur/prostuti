package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ReportQuestion records a report and hides a published question once it has HideAtReports open reports.
func ReportQuestion(ctx context.Context, questionID int64, userID *int64, reason string, note *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		report := models.Report{QuestionID: questionID, UserID: userID, Reason: reason, Note: note}
		if err := model.Create(ctx, &report); err != nil {
			return err
		}

		open, err := model.Query[models.Report]().
			WhereEq("question_id", questionID).
			WhereEq("status", models.ReportOpen).
			Count(ctx)
		if err != nil {
			return err
		}

		values := db.Values{"report_count": open}
		if open >= models.HideAtReports {
			_, err = db.Table("questions").
				WhereEq("id", questionID).
				WhereEq("status", models.Published).
				Update(ctx, db.Values{"report_count": open, "status": models.Hidden})
			if err != nil {
				return err
			}
		}

		_, err = db.Table("questions").WhereEq("id", questionID).Update(ctx, values)

		return err
	})
}

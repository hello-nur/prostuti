package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createPlans adds the paid plans: payments that staff check, the days people get, and the date a student studies for.
func createPlans(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		// TeacherProUntil is for teachers what premium_until is for students.
		table.Timestamp("teacher_pro_until").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "students", func(table *schema.Blueprint) {
		// ExamOn is the exam date the student set; empty follows the group's exam routine.
		table.Date("exam_on").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "plan_payments", func(table *schema.Blueprint) {
		table.ID()
		// A payment stays in the accounts when the person deletes their account.
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		// PayerID is who sent the money: the person themselves or a parent.
		table.ForeignID("payer_id").Nullable().References("users").NullOnDelete()
		table.String("plan").Length(10)
		table.Integer("days")
		table.Integer("amount")
		table.String("method").Length(10)
		table.String("sender").Length(60)
		table.String("trx_id").Length(40)
		table.String("status").Length(10).Default("waiting")
		table.String("note").Length(300).Nullable()
		table.ForeignID("checked_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("checked_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("user_id")
		table.Index("payer_id")
	})
	if err != nil {
		return err
	}
	for _, index := range []string{
		`create unique index plan_payments_trx_unique on plan_payments (method, trx_id) where status <> 'refused'`,
		`create unique index plan_payments_waiting_unique on plan_payments (user_id, plan) where status = 'waiting'`,
	} {
		if _, err := db.Exec(ctx, index); err != nil {
			return err
		}
	}
	err = schema.Create(ctx, "plan_days", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("plan").Length(10)
		// Days is negative when a refund takes them back.
		table.Integer("days")
		// Source is payment, helper, staff or refund.
		table.String("source").Length(10)
		// Ref names what the days are for, so nothing gives them twice.
		table.String("ref").Length(80).Unique()
		table.String("note").Length(300).Nullable()
		table.ForeignID("given_by").Nullable().References("users").NullOnDelete()
		// EndsAt is when the plan ended after this change.
		table.Timestamp("ends_at")
		table.Timestamps()

		table.Index("user_id", "plan")
	})
	if err != nil {
		return err
	}
	now := time.Now()
	if err := db.Table("badges").Insert(ctx, db.Values{
		"slug": "top-helper", "name_en": "Top helper", "name_bn": "সেরা সাহায্যকারী", "icon": "💡",
		"description_en": "Among the week's best helpers in study groups", "description_bn": "স্টাডি গ্রুপে সপ্তাহের সেরা সাহায্যকারীদের একজন",
		"created_at": now, "updated_at": now,
	}); err != nil {
		return err
	}

	return grant(ctx, "payments.manage", "admin")
}

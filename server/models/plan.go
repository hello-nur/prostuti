package models

import "time"

type PaymentStatus string

const (
	PaymentWaiting  PaymentStatus = "waiting"
	PaymentApproved PaymentStatus = "approved"
	PaymentRefused  PaymentStatus = "refused"
	PaymentRefunded PaymentStatus = "refunded"
)

// PaymentStatuses are in the order staff filter by them.
var PaymentStatuses = []string{string(PaymentWaiting), string(PaymentApproved), string(PaymentRefused), string(PaymentRefunded)}

// PlanPayment is money someone says they sent for a plan. Staff compare it with their own statement before the days are
// added.
type PlanPayment struct {
	ID int64 `json:"id"`
	// UserID gets the plan; PayerID sent the money, which may be a parent.
	UserID  *int64        `json:"user_id"`
	PayerID *int64        `json:"payer_id"`
	Plan    string        `json:"plan"`
	Days    int           `json:"days"`
	Amount  int           `json:"amount"`
	Method  string        `json:"method"`
	Sender  string        `json:"sender"`
	TrxID   string        `json:"trx_id"`
	Status  PaymentStatus `json:"status" db:",default"`
	// Note is what staff told the person when they refused or refunded it.
	Note      *string    `json:"note"`
	CheckedBy *int64     `json:"checked_by"`
	CheckedAt *time.Time `json:"checked_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	User    *User `json:"user,omitzero" model:"belongs_to"`
	Payer   *User `json:"payer,omitzero" model:"belongs_to,foreign_key=payer_id"`
	Checker *User `json:"checker,omitzero" model:"belongs_to,foreign_key=checked_by"`
}

// Where plan days came from.
const (
	DaysPaid     = "payment"
	DaysHelper   = "helper"
	DaysStaff    = "staff"
	DaysRefunded = "refund"
)

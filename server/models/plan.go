package models

import (
	"time"

	"go.laravel.com/crypt"
)

type PaymentStatus string

const (
	PaymentWaiting  PaymentStatus = "waiting"
	PaymentApproved PaymentStatus = "approved"
	PaymentRefused  PaymentStatus = "refused"
	PaymentRefunded PaymentStatus = "refunded"
)

// PaymentStatuses are in the order staff filter by them.
var PaymentStatuses = []string{string(PaymentWaiting), string(PaymentApproved), string(PaymentRefused), string(PaymentRefunded)}

// PlanPayment is money someone says they sent for a plan. The days are added once the money is seen to have arrived: by
// the system, which leaves CheckedBy empty, or by staff.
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
	// TrialUntil is until when the plan is on while the payment is looked for.
	TrialUntil *time.Time `json:"trial_until"`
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
	DaysTrial    = "trial"
)

// How a receipt reached us.
const (
	FromPhone = "phone"
	FromStaff = "staff"
)

// Receipt is money that really arrived, read from the message of bKash, Nagad, Rocket or a bank, or typed by staff from
// their statement.
type Receipt struct {
	ID     int64  `json:"id"`
	Method string `json:"method"`
	TrxID  string `json:"trx_id"`
	// Poisha is the amount; 100 make a taka.
	Poisha int64  `json:"poisha"`
	Sender string `json:"sender"`
	Source string `json:"source"`
	// PaymentID is the payment it was used for. One receipt pays once.
	PaymentID *int64    `json:"payment_id"`
	AddedBy   *int64    `json:"added_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Payment *PlanPayment `json:"payment,omitzero" model:"belongs_to"`
}

// PaymentPhone is a phone that passes on the messages about money that arrived. Its secret signs each one.
type PaymentPhone struct {
	ID     int64                   `json:"id"`
	Name   string                  `json:"name"`
	Secret crypt.Encrypted[string] `json:"-"`
	SeenAt *time.Time              `json:"seen_at"`
	// UnreadAt is when it last passed on a message from a payment service that we could not read.
	UnreadAt  *time.Time `json:"unread_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

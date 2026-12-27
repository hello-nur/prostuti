package settings

import (
	"cmp"
	"strings"
)

// The two paid plans. Class 1–5 students and staff who do more than teach are never offered one.
const (
	StudentPlan = "student"
	TeacherPlan = "teacher"
)

// Who gets a feature of a plan: everyone for free, only those who paid, or nobody.
const (
	ForEveryone = "everyone"
	ForPaid     = "paid"
	ForNobody   = "off"
)

// FeatureChoices lists them for an In rule.
var FeatureChoices = []string{ForEveryone, ForPaid, ForNobody}

// Allowed reports whether someone gets a feature that is set to choice.
func Allowed(choice string, paid bool) bool {
	return choice == ForEveryone || choice == ForPaid && paid
}

// PlanPrices are in taka; 0 does not offer that length.
type PlanPrices struct {
	Month   int `json:"month"`
	Quarter int `json:"quarter"`
	Year    int `json:"year"`
}

// PlanLength is one length a plan is sold for.
type PlanLength struct {
	Key    string `json:"key"`
	Days   int    `json:"days"`
	Amount int    `json:"amount"`
}

// Lengths lists the lengths on offer, shortest first.
func (p PlanPrices) Lengths() []PlanLength {
	out := []PlanLength{}
	for _, l := range []PlanLength{{"month", 30, p.Month}, {"quarter", 90, p.Quarter}, {"year", 365, p.Year}} {
		if l.Amount > 0 {
			out = append(out, l)
		}
	}

	return out
}

// StudentPlus is what Prostuti Plus costs and adds. Its chat, group file and AI limits are kept with those settings.
type StudentPlus struct {
	On     bool       `json:"on"`
	Prices PlanPrices `json:"prices"`
	// ExamPlan is the day-by-day plan up to the exam.
	ExamPlan string `json:"exam_plan"`
	// BattlesPerDay and Groups take the place of the free limits when they are higher.
	BattlesPerDay int `json:"battles_per_day"`
	Groups        int `json:"groups"`
}

// TeacherPro is what Teacher Pro costs and adds.
type TeacherPro struct {
	On     bool       `json:"on"`
	Prices PlanPrices `json:"prices"`
	// CleanPapers prints question papers without the line that names Prostuti.
	CleanPapers string `json:"clean_papers"`
	// PaperSets prints one paper as sets A, B, C and D with the questions in another order.
	PaperSets string `json:"paper_sets"`
	// PapersFree and PapersPro are the most new papers in 30 days; 0 is no limit.
	PapersFree int `json:"papers_free"`
	PapersPro  int `json:"papers_pro"`
}

// PayMethods are the ways to pay, in the order people see them.
var PayMethods = []string{"bkash", "nagad", "rocket", "bank", "other"}

// PayWay is one way to send the money. Number is a phone number, or the bank account with its bank and branch.
type PayWay struct {
	On     bool   `json:"on"`
	Number string `json:"number"`
	// Business says that the number takes "Payment" and not "Send Money".
	Business bool   `json:"business"`
	NoteEn   string `json:"note_en"`
	NoteBn   string `json:"note_bn"`
	// Senders are the names, with commas, that this service's own messages come from. Only those are believed.
	Senders string `json:"senders"`
}

// PayWays are the ways people can pay. While none is on, the plan pages say that payment opens soon.
type PayWays struct {
	Bkash  PayWay `json:"bkash"`
	Nagad  PayWay `json:"nagad"`
	Rocket PayWay `json:"rocket"`
	Bank   PayWay `json:"bank"`
	Other  PayWay `json:"other"`
	// OtherEn and OtherBn name the other way, such as Upay.
	OtherEn string `json:"other_en"`
	OtherBn string `json:"other_bn"`
	// Auto turns a plan on by itself when the money that arrived matches; off leaves every payment to staff.
	Auto bool `json:"auto"`
	// TrialHours is how long the plan is on while a payment is still looked for; 0 waits for the answer. A person gets it
	// once until a payment of theirs is approved.
	TrialHours int `json:"trial_hours"`
}

// Way returns one of PayMethods.
func (w *PayWays) Way(key string) *PayWay {
	switch key {
	case "bkash":
		return &w.Bkash
	case "nagad":
		return &w.Nagad
	case "rocket":
		return &w.Rocket
	case "bank":
		return &w.Bank
	}

	return &w.Other
}

// MethodOf tells which service sent a message, by the name it came from, or "".
func (w *PayWays) MethodOf(from string) string {
	from = strings.TrimSpace(from)
	for _, key := range PayMethods {
		for _, name := range strings.Split(w.Way(key).Senders, ",") {
			if name = strings.TrimSpace(name); name != "" && strings.EqualFold(name, from) {
				return key
			}
		}
	}

	return ""
}

// OpenWay is a way to pay as people see it.
type OpenWay struct {
	Key      string `json:"key"`
	NameEn   string `json:"name_en"`
	NameBn   string `json:"name_bn"`
	Number   string `json:"number"`
	Business bool   `json:"business"`
	NoteEn   string `json:"note_en"`
	NoteBn   string `json:"note_bn"`
}

// Open lists the ways that are on and have a number.
func (w PayWays) Open() []OpenWay {
	out := []OpenWay{}
	for _, key := range PayMethods {
		way := w.Way(key)
		if !way.On || way.Number == "" {
			continue
		}
		en, bn := w.Name(key)
		out = append(out, OpenWay{key, en, bn, way.Number, way.Business, way.NoteEn, way.NoteBn})
	}

	return out
}

// Name is what people call a way to pay.
func (w PayWays) Name(key string) (en, bn string) {
	switch key {
	case "bkash":
		return "bKash", "বিকাশ"
	case "nagad":
		return "Nagad", "নগদ"
	case "rocket":
		return "Rocket", "রকেট"
	case "bank":
		return "Bank", "ব্যাংক"
	}
	if w.OtherEn == "" {
		return "Other", "অন্য মাধ্যম"
	}

	return w.OtherEn, cmp.Or(w.OtherBn, w.OtherEn)
}

// Helpers rewards students whose comment is picked as the best answer in a study group.
type Helpers struct {
	On bool `json:"on"`
	// XP is for each best answer, for PerDay answers a day at most.
	XP     int `json:"xp"`
	PerDay int `json:"per_day"`
	// Every Saturday the WeeklyTop students with at least WeeklyMin best answers in the week get WeeklyDays of Plus.
	WeeklyTop  int `json:"weekly_top"`
	WeeklyMin  int `json:"weekly_min"`
	WeeklyDays int `json:"weekly_days"`
}

// Plans are the paid plans, how people pay, and the free Plus days that helpers earn.
type Plans struct {
	Student StudentPlus `json:"student"`
	Teacher TeacherPro  `json:"teacher"`
	Pay     PayWays     `json:"pay"`
	// RemindDays is how long before the end a reminder goes out; 0 sends none.
	RemindDays int `json:"remind_days"`
	// RefundDays is how long after paying someone may ask for the money back; 0 promises nothing.
	RefundDays int     `json:"refund_days"`
	Helpers    Helpers `json:"helpers"`
}

// CanPay reports whether a plan can be bought now.
func (p Plans) CanPay(plan string) bool {
	on, prices := p.Student.On, p.Student.Prices
	if plan == TeacherPlan {
		on, prices = p.Teacher.On, p.Teacher.Prices
	}

	return on && len(prices.Lengths()) > 0 && len(p.Pay.Open()) > 0
}

// Prices returns a plan's prices.
func (p Plans) Prices(plan string) PlanPrices {
	if plan == TeacherPlan {
		return p.Teacher.Prices
	}

	return p.Student.Prices
}

func DefaultPlans() Plans {
	return Plans{
		Student:    StudentPlus{On: true, Prices: PlanPrices{Month: 99, Quarter: 249}, ExamPlan: ForPaid, BattlesPerDay: 30, Groups: 10},
		Teacher:    TeacherPro{On: true, Prices: PlanPrices{Month: 149}, CleanPapers: ForPaid, PaperSets: ForPaid},
		Pay:        PayWays{Bkash: PayWay{Senders: "bKash"}, Nagad: PayWay{Senders: "NAGAD"}, Rocket: PayWay{Senders: "16216"}, Auto: true, TrialHours: 24},
		RemindDays: 3, RefundDays: 7,
		Helpers: Helpers{On: true, XP: 5, PerDay: 5, WeeklyTop: 10, WeeklyMin: 5, WeeklyDays: 7},
	}
}

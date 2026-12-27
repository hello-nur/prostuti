package settings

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

// PayWay is one way to send the money. Number is a phone number, or the bank account with its bank and branch.
type PayWay struct {
	On     bool   `json:"on"`
	Number string `json:"number"`
	NoteEn string `json:"note_en"`
	NoteBn string `json:"note_bn"`
}

// PayWays are the ways people can pay. While none is on, the plan pages say that payment opens soon.
type PayWays struct {
	Bkash PayWay `json:"bkash"`
	Nagad PayWay `json:"nagad"`
	Bank  PayWay `json:"bank"`
}

// OpenWay is a way to pay that people can use now.
type OpenWay struct {
	Key string `json:"key"`
	PayWay
}

// Open lists the ways that are on and have a number.
func (w PayWays) Open() []OpenWay {
	out := []OpenWay{}
	for _, way := range []OpenWay{{"bkash", w.Bkash}, {"nagad", w.Nagad}, {"bank", w.Bank}} {
		if way.On && way.Number != "" {
			out = append(out, way)
		}
	}

	return out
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
		RemindDays: 3, RefundDays: 7,
		Helpers: Helpers{On: true, XP: 5, PerDay: 5, WeeklyTop: 10, WeeklyMin: 5, WeeklyDays: 7},
	}
}

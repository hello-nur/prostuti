package models

import (
	"fmt"
	"time"

	"go.laravel.com/db"
)

// Circular kinds.
const (
	CircularAdmission = "admission"
	CircularJob       = "job"
)

// Circular is an admission or job circular: who is hiring or admitting, when applications open and close, and the
// official link. Tracks are the groups it is for; none means everyone.
type Circular struct {
	ID           int64      `json:"id"`
	Kind         string     `json:"kind"`
	TitleEn      string     `json:"title_en"`
	TitleBn      string     `json:"title_bn"`
	Organisation string     `json:"organisation"`
	Slug         string     `json:"slug"`
	Details      *string    `json:"details"`
	ApplyFrom    *time.Time `json:"apply_from"`
	Deadline     time.Time  `json:"deadline"`
	// AdmitCardOn, ExamOn and ResultOn are days in Bangladesh, nil until announced. ExamTime is a time such as 10:00.
	AdmitCardOn *time.Time `json:"admit_card_on"`
	ExamOn      *time.Time `json:"exam_on"`
	ExamTime    *string    `json:"exam_time"`
	ResultOn    *time.Time `json:"result_on"`
	// DatesTentative marks dates that the organisation may still change.
	DatesTentative bool              `json:"dates_tentative" db:",default"`
	Link           string            `json:"link"`
	Tracks         db.JSON[[]string] `json:"tracks"`
	// AdmissionUnitID is the university unit these dates are for, if it is one the site has.
	AdmissionUnitID *int64 `json:"admission_unit_id"`
	// The fields from here to CheckedOn are for job circulars, nil where the notice does not say.
	JobCategoryID *int64  `json:"job_category_id"`
	Vacancies     *int    `json:"vacancies"`
	Pay           *string `json:"pay"`
	AgeLimit      *string `json:"age_limit"`
	Qualification *string `json:"qualification"`
	Fee           *string `json:"fee"`
	// Posts are the jobs in one circular.
	Posts db.JSON[[]JobPost] `json:"posts" db:",default"`
	// HowToApply has one step on each line.
	HowToApply *string `json:"how_to_apply"`
	// ApplyLink is where to apply, when that is not on the page of the notice.
	ApplyLink *string `json:"apply_link"`
	NoticeNo  *string `json:"notice_no"`
	// NoticedOn is the day the notice came out, and CheckedOn the day staff last compared the page with it.
	NoticedOn *time.Time `json:"noticed_on"`
	CheckedOn *time.Time `json:"checked_on"`
	Published bool       `json:"published"`
	CreatedBy *int64     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// JobPost is one job in a circular. Places is 0 when the notice does not say.
type JobPost struct {
	Name   string `json:"name"`
	Places int    `json:"places"`
	Pay    string `json:"pay"`
	Needs  string `json:"needs"`
}

// JobCategory is a kind of employer that job circulars are filtered by, such as banks.
type JobCategory struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	// Track is the group that prepares for these jobs, nil for none.
	Track     *string   `json:"track"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CircularFollow is a student who will take a circular's exam and wants its reminders.
type CircularFollow struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	CircularID int64     `json:"circular_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Path is the circular's public page.
func (c Circular) Path() string {
	return fmt.Sprintf("/circulars/%d-%s", c.ID, c.Slug)
}

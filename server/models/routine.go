package models

import "time"

// ExamRoutine is one paper of a group's exam timetable, such as SSC Bangla 1st paper on 15 February.
type ExamRoutine struct {
	ID          int64     `json:"id"`
	TrackID     int64     `json:"track_id"`
	PaperNameEn string    `json:"paper_name_en"`
	PaperNameBn string    `json:"paper_name_bn"`
	StartsAt    time.Time `json:"starts_at"`
	// Link opens the board's own routine. SourceName and SourceLink are where the date was collected from.
	Link       *string   `json:"link"`
	SourceName *string   `json:"source_name"`
	SourceLink *string   `json:"source_link"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Track *Track `json:"track,omitzero" model:"belongs_to"`
}

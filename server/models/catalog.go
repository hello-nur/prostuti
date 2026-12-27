package models

import "time"

// DefaultCurriculum is the NCTB curriculum every subject and chapter followed before curricula were tagged.
const DefaultCurriculum = "2012"

type Level struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	NameEn    string    `json:"name_en"`
	NameBn    string    `json:"name_bn"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Tracks []Track `json:"tracks,omitzero" model:"has_many"`
}

type Track struct {
	ID           int64   `json:"id"`
	LevelID      int64   `json:"level_id"`
	Slug         string  `json:"slug"`
	NameEn       string  `json:"name_en"`
	NameBn       string  `json:"name_bn"`
	NegativeMark float64 `json:"negative_mark"`
	Sort         int     `json:"sort"`
	// PlacementCount and PlacementMinutes are the size and time of the group's placement test.
	PlacementCount   int `json:"placement_count" db:",default"`
	PlacementMinutes int `json:"placement_minutes" db:",default"`
	// Active groups are the ones students can pick; a new group stays hidden until its content target is met.
	Active bool `json:"active" db:",default"`
	// Adaptive Daily Doses pick questions just above each student's measured ability.
	Adaptive bool `json:"adaptive" db:",default"`
	// Curriculum is the NCTB curriculum this version of the group follows.
	Curriculum string `json:"curriculum" db:",default"`
	// ReplacedBy is the group's version for the next curriculum; from MovesOn, students who pick this group start
	// on it. Students already on this group stay.
	ReplacedBy *int64     `json:"replaced_by"`
	MovesOn    *time.Time `json:"moves_on"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Level    *Level    `json:"level,omitzero" model:"belongs_to"`
	Subjects []Subject `json:"subjects,omitzero" model:"belongs_to_many"`
}

type Subject struct {
	ID     int64   `json:"id"`
	Slug   string  `json:"slug"`
	NameEn string  `json:"name_en"`
	NameBn string  `json:"name_bn"`
	Icon   *string `json:"icon"`
	Sort   int     `json:"sort"`
	// Curriculum is the NCTB curriculum year the subject follows, such as 2012 or 2027.
	Curriculum string `json:"curriculum" db:",default"`
	// OneVersion marks a subject that the Bangla and the English version share as it is, such as English.
	OneVersion bool `json:"one_version" db:",default"`
	// BookBn and BookEn are the web addresses of the official textbook in each version.
	BookBn *string `json:"book_bn"`
	BookEn *string `json:"book_en"`
	// BookBnMB and BookEnMB are the files' sizes in megabytes, empty when not known.
	BookBnMB  *int      `json:"book_bn_mb" db:"book_bn_mb"`
	BookEnMB  *int      `json:"book_en_mb" db:"book_en_mb"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Chapters []Chapter `json:"chapters,omitzero" model:"has_many"`
	Tracks   []Track   `json:"tracks,omitzero" model:"belongs_to_many"`

	ChaptersCount  *int       `json:"chapters_count,omitzero" model:"count"`
	QuestionsCount *int       `json:"questions_count,omitzero" model:"count"`
	Questions      []Question `json:"-" model:"has_many"`
}

type Chapter struct {
	ID        int64  `json:"id"`
	SubjectID int64  `json:"subject_id"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
	// NameBn and NameEn name the chapter in that version when it differs from Name.
	NameBn     *string `json:"name_bn,omitempty"`
	NameEn     *string `json:"name_en,omitempty"`
	Curriculum string  `json:"curriculum" db:",default"`
	// Importance is staff's advice on what to study first: 0 for no label, 1 important, 2 most important.
	Importance int `json:"importance" db:",default"`
	// Sheet is the chapter's one-page formula and summary sheet in short Markdown; it stays out of JSON because
	// chapter lists would carry every sheet.
	Sheet          string     `json:"-" db:",default"`
	SheetUpdatedAt *time.Time `json:"sheet_updated_at"`
	// The chapter's first and last page in the subject's Bangla and English textbook files, counted from the first
	// page of the PDF, not as printed on the page. Both are empty when they are not known.
	BookBnFrom *int `json:"-"`
	BookBnTo   *int `json:"-"`
	BookEnFrom *int `json:"-"`
	BookEnTo   *int `json:"-"`
	// BookPagesAt is when staff last set the pages; until then the starter pages apply.
	BookPagesAt *time.Time `json:"-"`
	// AppNumber is the number the Android app knows the chapter by, when that is not Number.
	AppNumber *int      `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// HasReading is filled in by catalog.MarkReading: whether Read has textbook pages or a text to open.
	HasReading bool `json:"has_reading" db:"-"`

	Subject *Subject `json:"subject,omitzero" model:"belongs_to"`
	Topics  []Topic  `json:"topics,omitzero" model:"has_many"`

	QuestionsCount *int       `json:"questions_count,omitzero" model:"count"`
	Questions      []Question `json:"-" model:"has_many"`
}

type Topic struct {
	ID        int64  `json:"id"`
	ChapterID int64  `json:"chapter_id"`
	Name      string `json:"name"`
	// Month marks a current affairs topic with the first day of the month it covers.
	Month *time.Time `json:"month"`
	// VideoURL is the topic's YouTube explainer; VideoPath an uploaded explainer on the public disk.
	VideoURL  *string   `json:"video_url"`
	VideoPath *string   `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Video is the explainer to show, filled in by catalog.TopicVideo.
	Video *Video `json:"video" db:"-"`

	Card *ConceptCard `json:"card,omitzero" model:"has_one"`

	QuestionsCount *int       `json:"questions_count,omitzero" model:"count"`
	Questions      []Question `json:"-" model:"has_many"`
}

// ConceptCard is a topic's short revision card, shown before the topic's first practice and from Revise.
type ConceptCard struct {
	ID        int64     `json:"id"`
	TopicID   int64     `json:"topic_id"`
	BodyEn    string    `json:"body_en"`
	BodyBn    string    `json:"body_bn"`
	Formula   *string   `json:"formula"`
	ImagePath *string   `json:"-"`
	UpdatedBy *int64    `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Image is the picture's public address, filled in by catalog.CardImages.
	Image *string `json:"image" db:"-"`
	// Video is the topic's explainer, shown under the card, filled in by catalog.Cards.
	Video *Video `json:"video" db:"-"`
}

// Video is a topic's short explainer: a YouTube video, embedded without tracking cookies, or an uploaded file.
type Video struct {
	// Kind is youtube or file.
	Kind string `json:"kind"`
	// URL is the page to watch it on (YouTube) or the file's public address.
	URL string `json:"url"`
	// Embed is the address to put in a frame, for YouTube.
	Embed string `json:"embed,omitempty"`
}

// ChapterMap records that an old curriculum chapter's questions were copied into a new curriculum's chapter.
type ChapterMap struct {
	ID            int64     `json:"id"`
	FromChapterID int64     `json:"from_chapter_id"`
	ToChapterID   int64     `json:"to_chapter_id"`
	Copied        int       `json:"copied" db:",default"`
	MappedBy      *int64    `json:"mapped_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

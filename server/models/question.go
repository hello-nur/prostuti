package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/permissions"
)

type QuestionStatus string

const (
	Draft     QuestionStatus = "draft"
	InReview  QuestionStatus = "review"
	Published QuestionStatus = "published"
	Hidden    QuestionStatus = "hidden"
	Rejected  QuestionStatus = "rejected"
)

var QuestionStatuses = []QuestionStatus{Draft, InReview, Published, Hidden, Rejected}

type Origin string

const (
	FromManual Origin = "manual"
	FromImport Origin = "import"
	FromAI     Origin = "ai"
	FromBoard  Origin = "board"
	FromBank   Origin = "bank"
)

type QuestionType string

const (
	MCQ QuestionType = "mcq"
	CQ  QuestionType = "cq"
	// Picture is an MCQ whose options are pictures.
	Picture QuestionType = "picture"
	// Match pairs each option with its MatchText from a shuffled second list.
	Match QuestionType = "match"
	// Fill is typed: the options are the accepted answers.
	Fill QuestionType = "fill"
	// TrueFalse has two options, True and False.
	TrueFalse QuestionType = "truefalse"
	// Order lists steps in their right order; students see them shuffled.
	Order QuestionType = "order"
	// Listening is an MCQ about a sound clip.
	Listening QuestionType = "listening"
	// Writing is an IELTS Writing task: a prompt only, scored by the AI against the band criteria.
	Writing QuestionType = "writing"
	// Structured is a past-paper style written question, as in O and A Level: one to eight parts, (a) to (h), each
	// with its own marks.
	Structured QuestionType = "structured"
	// Speaking is an IELTS Speaking question: a prompt the student answers aloud, transcribed and scored by the AI.
	Speaking QuestionType = "speaking"
)

// WrittenTypes are answered in writing, part by part, and marked by the AI or a teacher.
var WrittenTypes = []QuestionType{CQ, Structured}

// IsWritten reports whether the type is answered in writing, part by part.
func (t QuestionType) IsWritten() bool {
	return slices.Contains(WrittenTypes, t)
}

// ChoiceTypes are answered by picking one option.
var ChoiceTypes = []QuestionType{MCQ, Picture, TrueFalse, Listening}

// AutoTypes are every type the server marks by itself: all but creative questions.
var AutoTypes = []QuestionType{MCQ, Picture, Match, Fill, TrueFalse, Order, Listening}

// QuestionTypes are every type, for the editor and filters.
var QuestionTypes = append([]QuestionType{CQ, Structured, Writing, Speaking}, AutoTypes...)

// IsChoice reports whether the type is answered by picking one option.
func (t QuestionType) IsChoice() bool {
	return slices.Contains(ChoiceTypes, t)
}

// CQPartLabels are the parts of a creative question: four worth 1, 2, 3 and 4 marks, or in maths three worth 2, 4 and 4.
var CQPartLabels = []string{"ক", "খ", "গ", "ঘ"}

// CQPartMarks are the usual marks of a creative question's parts, by how many parts it has.
var CQPartMarks = map[int][]int{3: {2, 4, 4}, 4: {1, 2, 3, 4}}

// StructuredPartLabels label the parts of a structured question, as past papers do: (a) to (h).
var StructuredPartLabels = []string{"a", "b", "c", "d", "e", "f", "g", "h"}

// PartLabel names a written question's part, counted from 1 as parts are saved.
func PartLabel(t QuestionType, part int) string {
	labels := CQPartLabels
	if t == Structured {
		labels = StructuredPartLabels
	}
	if part < 1 || part > len(labels) {
		return ""
	}

	return labels[part-1]
}

// Statistics flags, set nightly once enough students have answered a question...
const (
	TooEasy = "too_easy"
	TooHard = "too_hard"
	// StrongWrong marks a question that strong students get wrong as often as weak ones, or more: often a wrong key
	// or an unclear question.
	StrongWrong = "strong_wrong"
)

// Open reports at which a published question is hidden until a reviewer checks it...
const HideAtReports = 3

type Question struct {
	ID          int64        `json:"id"`
	SubjectID   int64        `json:"subject_id"`
	ChapterID   int64        `json:"chapter_id"`
	TopicID     *int64       `json:"topic_id"`
	Type        QuestionType `json:"type" db:",default"`
	Stem        string       `json:"stem"`
	Explanation *string      `json:"explanation"`
	// Difficulty is 1 to 5: the level a person chose, else the one students' answers show, else 3 or the AI's guess.
	Difficulty int `json:"difficulty" db:",default"`
	// DifficultySet is whether a person chose the difficulty.
	DifficultySet bool           `json:"difficulty_set" db:",default"`
	Language      string         `json:"language" db:",default"`
	Status        QuestionStatus `json:"status" db:",default"`
	Origin        Origin         `json:"origin" db:",default"`
	SourceNote    *string        `json:"source_note"`
	ImagePath     *string        `json:"image_path"`
	AudioPath     *string        `json:"audio_path"`
	StatsFlag     *string        `json:"stats_flag"`
	ExaminerNote  *string        `json:"examiner_note"`
	CreatedBy     *int64         `json:"created_by"`
	ReviewedBy    *int64         `json:"reviewed_by"`
	ReviewedAt    *time.Time     `json:"reviewed_at"`
	MergedInto    *int64         `json:"merged_into"`
	AskedTopicID  *int64         `json:"asked_topic_id"`
	AIBatchID     *int64         `json:"ai_batch_id" db:"ai_batch_id"`
	// PackID is the pack the question came in. HiddenWithPack is set while it is hidden only because its pack is.
	PackID         *int64 `json:"pack_id"`
	HiddenWithPack bool   `json:"-" db:",default"`
	// HiddenWithPaper is set while it is hidden only because staff took down the past paper it came from.
	HiddenWithPaper bool `json:"-" db:",default"`
	ReportCount     int  `json:"report_count" db:",default"`
	AnsweredCount   int  `json:"answered_count" db:",default"`
	CorrectCount    int  `json:"correct_count" db:",default"`
	// DifficultyLogit and Discrimination are measured nightly from students' answers once enough have answered.
	DifficultyLogit *float64   `json:"difficulty_logit"`
	Discrimination  *float64   `json:"discrimination"`
	StatsAt         *time.Time `json:"stats_at"`
	// CopiedFrom is the old curriculum's question this one was copied from.
	CopiedFrom *int64    `json:"copied_from"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Options []QuestionOption `json:"options,omitzero" model:"has_many"`
	Parts   []CQPart         `json:"parts,omitzero" model:"has_many"`
	Sources []QuestionSource `json:"sources,omitzero" model:"has_many"`
	// Translation is the question in the other version, Bangla or English.
	Translation *QuestionTranslation `json:"-" model:"has_one"`
	Subject     *Subject             `json:"subject,omitzero" model:"belongs_to"`
	Chapter     *Chapter             `json:"chapter,omitzero" model:"belongs_to"`
	Topic       *Topic               `json:"topic,omitzero" model:"belongs_to"`
	Creator     *User                `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Reviewer    *User                `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewed_by"`
}

type QuestionOption struct {
	ID         int64   `json:"id"`
	QuestionID int64   `json:"question_id"`
	Position   int     `json:"position"`
	Text       string  `json:"text"`
	IsCorrect  bool    `json:"is_correct"`
	ImagePath  *string `json:"image_path"`
	MatchText  *string `json:"match_text"`
}

// CQPart is one part (ক খ গ ঘ) of a creative question.
type CQPart struct {
	ID          int64   `json:"id"`
	QuestionID  int64   `json:"question_id"`
	Part        int     `json:"part"`
	Prompt      string  `json:"prompt"`
	ModelAnswer *string `json:"model_answer"`
	Marks       int     `json:"marks"`
}

func (CQPart) TableName() string {
	return "cq_parts"
}

// QuestionSource records where a question appeared, such as Dhaka Board 2024 or DU A unit 2023.
type QuestionSource struct {
	ID          int64   `json:"id"`
	QuestionID  int64   `json:"question_id"`
	Exam        string  `json:"exam"`
	Board       *string `json:"board"`
	Year        *int    `json:"year"`
	Institution *string `json:"institution"`
	Unit        *string `json:"unit"`
	PaperID     *int64  `json:"paper_id"`
	PaperItem   *string `json:"paper_item"`

	Paper    *QuestionPaper `json:"paper,omitzero" model:"belongs_to,foreign_key=paper_id"`
	Question *Question      `json:"question,omitzero" model:"belongs_to"`
}

// ShownSourceSQL is true for the rows of question_sources that students may see: a real exam's year with its board or
// institution, or an exam that is known by its own name, from no paper or from one that staff decided to use.
const ShownSourceSQL = `question_sources.year is not null
	and (question_sources.board is not null or question_sources.institution is not null
		or question_sources.exam in ('BCS', 'Primary teacher', 'NTRCA', 'Cambridge O Level', 'Cambridge A Level',
			'Edexcel International GCSE', 'Edexcel International A Level'))
	and (question_sources.paper_id is null or exists (select 1 from question_papers p
		where p.id = question_sources.paper_id and p.rights_status in ('authorized', 'no_permission')))`

type PaperRightsBasis string

const (
	OpenLicense       PaperRightsBasis = "open_license"
	WrittenPermission PaperRightsBasis = "written_permission"
	PublicDomain      PaperRightsBasis = "public_domain"
	RightsHolderOwned PaperRightsBasis = "rights_holder_owned"
	// RightsUnconfirmed is a paper that nobody has shown we may reuse. It cannot be authorized, only used with no permission.
	RightsUnconfirmed PaperRightsBasis = "unconfirmed"
)

type PaperRightsStatus string

const (
	PaperRightsPending    PaperRightsStatus = "pending"
	PaperRightsAuthorized PaperRightsStatus = "authorized"
	PaperRightsDenied     PaperRightsStatus = "denied"
	// PaperNoPermission is a paper that staff use although nobody gave permission.
	PaperNoPermission PaperRightsStatus = "no_permission"
)

// UsablePaperRights are the statuses of papers that may have questions and be opened to students.
var UsablePaperRights = []PaperRightsStatus{PaperRightsAuthorized, PaperNoPermission}

// Usable is whether staff decided to use the paper, with permission or without.
func (s PaperRightsStatus) Usable() bool { return slices.Contains(UsablePaperRights, s) }

// PreparedQuestion is an MCQ typed up from a paper and solved, before it is in the question bank.
type PreparedQuestion struct {
	Item string `json:"item"`
	// Subject is the subject's slug, and Chapter its chapter's number.
	Subject     string   `json:"subject"`
	Chapter     int      `json:"chapter"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	// Doubt says why a person should look at the answer, or is empty.
	Doubt string `json:"doubt"`
}

// PaperDraft holds the questions prepared from a paper. Only staff see them: they join the question bank once the
// paper's reuse rights are authorized, and then the draft is gone.
type PaperDraft struct {
	ID        int64                       `json:"id"`
	PaperID   int64                       `json:"paper_id"`
	Questions db.JSON[[]PreparedQuestion] `json:"questions"`
	CreatedAt time.Time                   `json:"created_at"`
	UpdatedAt time.Time                   `json:"updated_at"`
}

type QuestionPaper struct {
	ID        int64   `json:"id"`
	SourceKey string  `json:"-"`
	Exam      string  `json:"exam"`
	Board     *string `json:"board"`
	Year      *int    `json:"year"`
	// SubjectID is nil for a paper across several subjects, which TrackID places in a group instead.
	SubjectID   *int64  `json:"subject_id"`
	TrackID     *int64  `json:"track_id"`
	Institution *string `json:"institution"`
	Unit        *string `json:"unit"`
	NameEn      *string `json:"name_en"`
	NameBn      *string `json:"name_bn"`
	// DurationMinutes is the time the exam gave; without it students get a minute for each question.
	DurationMinutes  *int              `json:"duration_minutes"`
	NegativeMark     float64           `json:"negative_mark" db:",default"`
	PaperCode        *string           `json:"paper_code"`
	SourceURL        string            `json:"-"`
	SourceHash       string            `json:"-"`
	RightsBasis      PaperRightsBasis  `json:"rights_basis"`
	RightsReference  string            `json:"-"`
	RightsStatus     PaperRightsStatus `json:"rights_status"`
	RightsVerifiedAt *time.Time        `json:"rights_verified_at"`
	// PublishedAt is when staff opened the whole paper to students, who see it while its rights status is usable.
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Subject      *Subject         `json:"subject,omitzero" model:"belongs_to"`
	Track        *Track           `json:"track,omitzero" model:"belongs_to"`
	Sources      []QuestionSource `json:"sources,omitzero" model:"has_many,foreign_key=paper_id"`
	SourcesCount *int             `json:"sources_count,omitzero" model:"count"`
}

// Boards are the education boards whose past questions the bank keeps.
var Boards = []string{"Dhaka", "Rajshahi", "Cumilla", "Jashore", "Chattogram", "Barishal", "Sylhet", "Dinajpur", "Mymensingh", "Madrasah", "Technical"}

// SourceExams are the exams a question can come from.
var SourceExams = []string{"SSC", "HSC", "Admission", "Test exam", "Cambridge O Level", "Edexcel International GCSE",
	"Cambridge A Level", "Edexcel International A Level", "BCS", "Bank job", "Primary teacher", "NTRCA", "Other"}

// KnownDifficulty is the difficulty that a person chose or students' answers show, or 0 while nobody knows it.
func (q *Question) KnownDifficulty() int {
	if q.DifficultySet || q.DifficultyLogit != nil {
		return q.Difficulty
	}

	return 0
}

// KnownDifficultySQL is KnownDifficulty for the questions table under the name q.
const KnownDifficultySQL = "case when q.difficulty_set or q.difficulty_logit is not null then q.difficulty else 0 end"

func (q *Question) CorrectOption() *QuestionOption {
	for i := range q.Options {
		if q.Options[i].IsCorrect {
			return &q.Options[i]
		}
	}

	return nil
}

// EditQuestion lets reviewers of the question's subject edit it; others with questions.edit may edit their own, or any in their
// questions.view scope, until it is published.
func EditQuestion(q *Question) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		access, err := user.Access(ctx)
		if err != nil {
			return err
		}
		target, err := SubjectTarget(ctx, q.SubjectID)
		if err != nil {
			return err
		}
		if access.Can(permissions.QuestionsPublish, target) {
			return nil
		}

		own := q.CreatedBy != nil && *q.CreatedBy == user.ID
		return auth.Allow(access.Can(permissions.QuestionsEdit, target) && q.Status != Published &&
			(own || access.Can(permissions.QuestionsView, target)))
	}
}

// SaveQuestion lets students keep a published question, whose answer their saved list then shows. Staff also keep
// the unpublished questions they work on.
func SaveQuestion(q *Question) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if q.CreatedBy != nil && *q.CreatedBy == user.ID {
			return nil
		}
		if user.IsStaff() {
			access, err := user.Access(ctx)
			if err != nil {
				return err
			}
			target, err := SubjectTarget(ctx, q.SubjectID)
			if err != nil {
				return err
			}
			for _, p := range []string{permissions.QuestionsView, permissions.QuestionsPublish, permissions.AIDrafts} {
				if access.Can(p, target) {
					return nil
				}
			}
		}

		return auth.Allow(q.Status == Published)
	}
}

// ReviewQuestion lets reviewers act on questions of the subjects they review.
func ReviewQuestion(q *Question) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		target, err := SubjectTarget(ctx, q.SubjectID)
		if err != nil {
			return err
		}

		return auth.Allow(user.Can(ctx, permissions.QuestionsPublish, target))
	}
}

// TrackTarget is a track with its level and subjects, for scope checks on what belongs to a whole track, such as an exam.
func TrackTarget(ctx context.Context, trackID int64) (Target, error) {
	rows, err := db.Select[struct {
		Track   string  `db:"track"`
		Level   string  `db:"level"`
		Subject *string `db:"subject"`
	}](ctx, `select t.slug as track, l.slug as level, s.slug as subject
		from tracks t
		join levels l on l.id = t.level_id
		left join subject_track st on st.track_id = t.id
		left join subjects s on s.id = st.subject_id
		where t.id = ?`, trackID)
	if err != nil {
		return Target{}, err
	}

	// An unknown track, or one without subjects, matches no scope that names subjects.
	target := Target{Levels: []string{""}, Tracks: []string{""}, Subjects: []string{""}}
	for _, row := range rows {
		target.Levels, target.Tracks = []string{row.Level}, []string{row.Track}
		if row.Subject != nil {
			target.Subjects = append(target.Subjects, *row.Subject)
		}
	}

	return target, nil
}

// SubjectTarget is a subject with the tracks and levels that study it, for scope checks on its questions.
func SubjectTarget(ctx context.Context, subjectID int64) (Target, error) {
	rows, err := db.Select[struct {
		Subject string  `db:"subject"`
		Track   *string `db:"track"`
		Level   *string `db:"level"`
	}](ctx, `select s.slug as subject, t.slug as track, l.slug as level
		from subjects s
		left join subject_track st on st.subject_id = s.id
		left join tracks t on t.id = st.track_id
		left join levels l on l.id = t.level_id
		where s.id = ?`, subjectID)
	if err != nil {
		return Target{}, err
	}

	var target Target
	for _, row := range rows {
		target.Subjects = appendNew(target.Subjects, row.Subject)
		if row.Track != nil {
			target.Tracks = appendNew(target.Tracks, *row.Track)
		}
		if row.Level != nil {
			target.Levels = appendNew(target.Levels, *row.Level)
		}
	}
	if len(target.Subjects) == 0 {
		// An unknown subject matches no scope rather than every scope.
		target.Subjects = []string{""}
	}

	return target, nil
}

func appendNew(list []string, v string) []string {
	if slices.Contains(list, v) {
		return list
	}

	return append(list, v)
}

// QualitySample is a published question drawn each month for a second reviewer to check.
type QualitySample struct {
	ID               int64      `json:"id"`
	QuestionID       int64      `json:"question_id"`
	TrackID          *int64     `json:"track_id"`
	Month            time.Time  `json:"month"`
	FirstReviewerID  *int64     `json:"first_reviewer_id"`
	SecondReviewerID *int64     `json:"second_reviewer_id"`
	Verdict          string     `json:"verdict" db:",default"`
	Note             *string    `json:"note"`
	CheckedAt        *time.Time `json:"checked_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Question       *Question `json:"question,omitzero" model:"belongs_to"`
	Track          *Track    `json:"track,omitzero" model:"belongs_to"`
	FirstReviewer  *User     `json:"first_reviewer,omitzero" model:"belongs_to,foreign_key=first_reviewer_id"`
	SecondReviewer *User     `json:"second_reviewer,omitzero" model:"belongs_to,foreign_key=second_reviewer_id"`
}

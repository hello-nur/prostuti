package actions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrPaperRights = errors.New("the paper's reuse rights are not settled yet")
	ErrPaperDenied = errors.New("the paper's owner refused its reuse")
	ErrPaperEmpty  = errors.New("the paper has no question that is ready for students")
)

// FirstPaperYear is the earliest year a past paper can be of.
const FirstPaperYear = 1970

func (p PackPaper) key() string {
	return Slugify(fmt.Sprintf("%s %s %d", p.Exam, p.Institution, p.Year), 110)
}

// PreparePackPapers adds the past papers a pack names that the site does not have yet. Their reuse rights stay undecided,
// so students see none of them until staff publish each one.
func PreparePackPapers(ctx context.Context, pack models.QuestionPack, papers []PackPaper) error {
	for _, p := range papers {
		key := p.key()
		known, err := model.Query[models.QuestionPaper]().WhereEq("source_key", key).Exists(ctx)
		if err != nil {
			return fmt.Errorf("find a pack's paper: %w", err)
		}
		if known {
			continue
		}
		paper := models.QuestionPaper{
			SourceKey: key, Exam: p.Exam, Institution: &p.Institution, Year: &p.Year, NameEn: &p.NameEn, NameBn: optional(p.NameBn),
			NegativeMark: p.NegativeMark, SourceURL: pack.URL, SourceHash: p.Hash, RightsBasis: models.OpenLicense,
			RightsReference: pack.Credit, RightsStatus: models.PaperRightsPending,
		}
		if p.Track != "" {
			track, err := model.Query[models.Track]().WhereEq("slug", p.Track).First(ctx)
			if err != nil {
				return fmt.Errorf("find the group of a pack's paper: %w", err)
			}
			paper.TrackID = &track.ID
		}
		if err := model.Create(ctx, &paper); err != nil {
			return fmt.Errorf("prepare a pack's paper: %w", err)
		}
	}

	return nil
}

// waitsForPaper are the sources s, of questions q, that say they came in paper p and where, but are not on it yet.
const waitsForPaper = `s.paper_id is null and s.paper_item is not null and s.exam = p.exam and s.institution = p.institution and s.year = p.year
	and s.board is not distinct from p.board and s.unit is not distinct from p.unit
	and (p.subject_id is null or q.subject_id = p.subject_id)
	and not exists (select 1 from question_sources o where o.paper_id = p.id and o.paper_item = s.paper_item)`

// FillPaper puts on a paper whose rights are settled the questions whose own sources already say they came in it, and where.
func FillPaper(ctx context.Context, paper models.QuestionPaper) error {
	if !paper.RightsStatus.Usable() {
		return nil
	}
	_, err := db.Exec(ctx, `update question_sources set paper_id = ? where id in (
			select min(s.id) from question_sources s join questions q on q.id = s.question_id join question_papers p on p.id = ?
			where `+waitsForPaper+` group by s.paper_item)`, paper.ID, paper.ID)
	if err != nil {
		return fmt.Errorf("fill the paper: %w", err)
	}

	return nil
}

// FillPackPapers puts a pack's questions on those of its papers whose rights staff settled before.
func FillPackPapers(ctx context.Context, papers []PackPaper) error {
	for _, p := range papers {
		known, err := model.Query[models.QuestionPaper]().WhereEq("source_key", p.key()).Get(ctx)
		if err != nil {
			return fmt.Errorf("find a pack's paper: %w", err)
		}
		for _, paper := range known {
			if err := FillPaper(ctx, paper); err != nil {
				return err
			}
		}
	}

	return nil
}

// WaitingForPapers counts, by the paper's id, the questions that are ready for a paper but not on it: those FillPaper will put
// there, and those typed up from it.
func WaitingForPapers(ctx context.Context, paperIDs []int64) (map[int64]int, error) {
	rows, err := db.Select[struct {
		ID int64
		N  int
	}](ctx, `select p.id, cast(
			(select count(distinct s.paper_item) from question_sources s join questions q on q.id = s.question_id where `+waitsForPaper+`)
			+ coalesce((select jsonb_array_length(d.questions) from paper_drafts d where d.paper_id = p.id), 0) as integer) as n
		from question_papers p where p.id = any(?)`, paperIDs)
	if err != nil {
		return nil, fmt.Errorf("count the questions that wait for papers: %w", err)
	}
	waiting := make(map[int64]int, len(rows))
	for _, row := range rows {
		waiting[row.ID] = row.N
	}

	return waiting, nil
}

// PaperSource is where a question on the paper appeared, for the question's own list of sources.
func PaperSource(p models.QuestionPaper, item string) SourceInput {
	in := SourceInput{Exam: p.Exam, PaperID: p.ID, PaperItem: item}
	for _, f := range []struct {
		to   *string
		from *string
	}{{&in.Board, p.Board}, {&in.Institution, p.Institution}, {&in.Unit, p.Unit}} {
		if f.from != nil {
			*f.to = *f.from
		}
	}
	if p.Year != nil {
		in.Year = *p.Year
	}

	return in
}

var examsBn = map[string]string{
	"SSC": "এসএসসি", "HSC": "এইচএসসি", "Admission": "ভর্তি পরীক্ষা", "Test exam": "নির্বাচনী পরীক্ষা", "BCS": "বিসিএস",
	"Bank job": "ব্যাংক নিয়োগ", "Primary teacher": "প্রাথমিক শিক্ষক নিয়োগ", "NTRCA": "এনটিআরসিএ", "Other": "অন্যান্য",
}

var boardsBn = map[string]string{
	"Dhaka": "ঢাকা", "Rajshahi": "রাজশাহী", "Cumilla": "কুমিল্লা", "Jashore": "যশোর", "Chattogram": "চট্টগ্রাম",
	"Barishal": "বরিশাল", "Sylhet": "সিলেট", "Dinajpur": "দিনাজপুর", "Mymensingh": "ময়মনসিংহ", "Madrasah": "মাদ্রাসা",
	"Technical": "কারিগরি",
}

// ExamNameBn is an exam's Bangla name, or its English one when it has none.
func ExamNameBn(exam string) string { return cmp.Or(examsBn[exam], exam) }

// PaperName is the paper's own name, or one made of its exam, subject, board or university and year, such as
// "SSC Physics, Dhaka Board 2023" or "Admission, DU, A unit 2023". The paper's subject must be loaded.
func PaperName(p models.QuestionPaper) (en, bn string) {
	first, firstBn := p.Exam, ExamNameBn(p.Exam)
	if p.Subject != nil {
		first += " " + p.Subject.NameEn
		firstBn += " " + cmp.Or(p.Subject.NameBn, p.Subject.NameEn)
	}
	parts, partsBn := []string{first}, []string{firstBn}
	if p.PaperCode != nil {
		parts, partsBn = append(parts, *p.PaperCode), append(partsBn, *p.PaperCode)
	}
	if p.Board != nil {
		parts, partsBn = append(parts, *p.Board+" Board"), append(partsBn, cmp.Or(boardsBn[*p.Board], *p.Board)+" বোর্ড")
	}
	if p.Institution != nil {
		parts, partsBn = append(parts, *p.Institution), append(partsBn, *p.Institution)
	}
	if p.Unit != nil {
		parts, partsBn = append(parts, *p.Unit+" unit"), append(partsBn, *p.Unit+" ইউনিট")
	}
	en, bn = strings.Join(parts, ", "), strings.Join(partsBn, ", ")
	if p.Year != nil {
		en, bn = fmt.Sprintf("%s %d", en, *p.Year), fmt.Sprintf("%s %d", bn, *p.Year)
	}
	if p.NameEn != nil {
		// A paper named in one language only keeps that name in the other.
		en, bn = *p.NameEn, *p.NameEn
	}
	if p.NameBn != nil {
		bn = *p.NameBn
	}

	return en, bn
}

// OpenPapers are the past papers students can open: published by staff, with settled rights and at least one
// published question. A track keeps those of its subjects and its own; "" keeps every group's.
func OpenPapers(track string) *model.Builder[models.QuestionPaper] {
	q := model.Query[models.QuestionPaper]().
		WhereIn("rights_status", models.UsablePaperRights).
		WhereNotNull("published_at").
		WhereRaw(`exists (select 1 from question_sources s join questions q on q.id = s.question_id
			where s.paper_id = question_papers.id and s.paper_item is not null and q.status = ?)`, models.Published)
	if track == "" {
		return q
	}

	return q.WhereRaw(`(subject_id in (select st.subject_id from subject_track st join tracks t on t.id = st.track_id where t.slug = ?)
		or track_id in (select id from tracks where slug = ?) or (subject_id is null and track_id is null))`, track, track)
}

// PaperPath is the paper's public page. The paper's subject must be loaded, as its name may be in the address.
func PaperPath(p models.QuestionPaper) string {
	en, _ := PaperName(p)

	return strings.TrimSuffix(fmt.Sprintf("/past-papers/%d-%s", p.ID, Slugify(en, 80)), "-")
}

// PaperSizes counts the published questions on each paper, by its id.
func PaperSizes(ctx context.Context) (map[int64]int, error) {
	rows, err := db.Select[struct {
		PaperID int64
		N       int
	}](ctx, `select s.paper_id, cast(count(*) as integer) as n from question_sources s join questions q on q.id = s.question_id
		where s.paper_id is not null and s.paper_item is not null and q.status = ? group by 1`, models.Published)
	if err != nil {
		return nil, fmt.Errorf("count the questions on papers: %w", err)
	}
	sizes := make(map[int64]int, len(rows))
	for _, row := range rows {
		sizes[row.PaperID] = row.N
	}

	return sizes, nil
}

// PaperItem is one question on a paper, with the place the paper gives it, such as "MCQ 12".
type PaperItem struct {
	QuestionID int64               `json:"question_id"`
	Item       string              `json:"item"`
	Type       models.QuestionType `json:"type"`
}

// PaperItems lists the paper's published questions in the paper's order.
func PaperItems(ctx context.Context, paperID int64) ([]PaperItem, error) {
	items, err := db.Select[PaperItem](ctx, `select s.question_id, s.paper_item as item, q.type from question_sources s
		join questions q on q.id = s.question_id
		where s.paper_id = ? and s.paper_item is not null and q.status = ?`, paperID, models.Published)
	if err != nil {
		return nil, fmt.Errorf("load paper items: %w", err)
	}
	slices.SortStableFunc(items, func(a, b PaperItem) int { return ComparePaperItems(a.Item, b.Item) })

	return items, nil
}

var itemParts = regexp.MustCompile(`^(\D*)(\d*)(.*)$`)

// ComparePaperItems puts paper items in the paper's order: multiple choice before written ones, then by number, so
// "MCQ 2" comes before "MCQ 10" and both before "CQ 1".
func ComparePaperItems(a, b string) int {
	split := func(s string) (rank int, section string, number int, rest string) {
		m := itemParts.FindStringSubmatch(bnDigits.Replace(strings.ToLower(strings.TrimSpace(s))))
		if m == nil {
			return 1, s, 0, ""
		}
		section = strings.TrimSpace(m[1])
		if section != "" && section != "mcq" {
			rank = 1
		} else {
			section = ""
		}
		number, _ = strconv.Atoi(m[2])

		return rank, section, number, m[3]
	}
	ar, as, an, ax := split(a)
	br, bs, bn, bx := split(b)

	return cmp.Or(cmp.Compare(ar, br), cmp.Compare(as, bs), cmp.Compare(an, bn), cmp.Compare(ax, bx))
}

// PublishPaper opens the whole paper to students, with its questions that wait and have no doubt about their answer. A paper
// whose rights nobody settled is recorded as used with no permission. It returns how many questions students now see.
func PublishPaper(ctx context.Context, paper *models.QuestionPaper, by int64) (int, error) {
	if paper.RightsStatus == models.PaperRightsDenied {
		return 0, ErrPaperDenied
	}
	shown := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if !paper.RightsStatus.Usable() {
			err := model.Update(ctx, paper, db.Values{
				"rights_status": models.PaperNoPermission, "rights_basis": models.RightsUnconfirmed, "rights_verified_at": nil,
			})
			if err != nil {
				return err
			}
		}
		if err := FillPaper(ctx, *paper); err != nil {
			return err
		}
		if _, err := AddPaperDraft(ctx, *paper, by, true); err != nil && !db.IsNotFound(err) {
			return err
		}
		// No reviewer is noted, as nobody looked at each question. A pack's questions have their own check, which this does not skip.
		_, err := db.Exec(ctx, `update questions set status = 'published', hidden_with_paper = false, updated_at = ?
			where id in (select question_id from question_sources where paper_id = ? and paper_item is not null)
				and (status = 'hidden' and hidden_with_paper
					or status = 'review' and examiner_note is null and pack_id is null and report_count = 0)`, now, paper.ID)
		if err != nil {
			return fmt.Errorf("approve the paper's questions: %w", err)
		}
		items, err := PaperItems(ctx, paper.ID)
		if err != nil {
			return err
		}
		if shown = len(items); shown == 0 {
			return ErrPaperEmpty
		}
		if paper.PublishedAt != nil {
			return nil
		}

		return model.Update(ctx, paper, db.Values{"published_at": now})
	})

	return shown, err
}

// TakeDownPaper closes the paper to students. Without permission for it, its questions leave practice too, except those that
// also came from somewhere else.
func TakeDownPaper(ctx context.Context, paper *models.QuestionPaper) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, paper, db.Values{"published_at": nil}); err != nil {
			return err
		}
		if paper.RightsStatus == models.PaperRightsAuthorized {
			return nil
		}
		_, err := db.Exec(ctx, `update questions set status = 'hidden', hidden_with_paper = true, updated_at = ?
			where status = 'published' and origin = ? and pack_id is null
				and id in (select question_id from question_sources where paper_id = ?)
				and not exists (select 1 from question_sources o where o.question_id = questions.id and o.paper_id is distinct from ?)`,
			date.Now(ctx), models.FromBoard, paper.ID, paper.ID)
		if err != nil {
			return fmt.Errorf("hide the paper's questions: %w", err)
		}

		return nil
	})
}

// PaperOrigin is the site a paper we have no permission for was taken from, and its address. It is empty for other papers.
func PaperOrigin(p models.QuestionPaper) (site, address string) {
	from, err := url.Parse(p.SourceURL)
	if err != nil || p.RightsStatus != models.PaperNoPermission {
		return "", ""
	}

	return strings.TrimPrefix(from.Host, "www."), p.SourceURL
}

// PaperMinutes is how long a timed sitting lasts: the exam's own time, or a minute for each question.
func PaperMinutes(paper *models.QuestionPaper, questions int) int {
	if paper.DurationMinutes != nil && *paper.DurationMinutes > 0 {
		return *paper.DurationMinutes
	}

	return questions
}

// StartPaper practises a past paper or sits it against the clock, in the paper's own order. Written questions stay on
// the paper's page, as neither way can mark them. An unfinished try of the same kind goes on where it stopped.
func StartPaper(ctx context.Context, user *models.User, paper *models.QuestionPaper, mode models.AttemptMode, title string) (*models.Attempt, error) {
	open, err := UnfinishedPaper(ctx, user.ID, paper.ID, mode)
	if err != nil || open != nil {
		return open, err
	}

	types := models.AutoTypes
	if mode == models.Mock {
		types = models.ChoiceTypes
	}
	items, err := PaperItems(ctx, paper.ID)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, it := range items {
		if slices.Contains(types, it.Type) {
			ids = append(ids, it.QuestionID)
		}
	}
	if len(ids) == 0 {
		return nil, ErrNoQuestions
	}

	if runes := []rune(title); len(runes) > 250 {
		title = string(runes[:250])
	}
	now := date.Now(ctx)
	attempt := models.Attempt{
		UserID: user.ID, Mode: mode, Title: title, TrackID: paper.TrackID, PaperID: &paper.ID, StartedAt: now, Total: len(ids),
		Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{SubjectIDs: []int64{}, ChapterIDs: []int64{}, Count: len(ids)}},
	}
	if paper.SubjectID != nil {
		attempt.Settings.V.SubjectIDs = []int64{*paper.SubjectID}
	}
	if mode == models.Mock {
		seconds := PaperMinutes(paper, len(ids)) * 60
		deadline := now.Add(time.Duration(seconds) * time.Second)
		attempt.DurationSeconds, attempt.DeadlineAt, attempt.NegativeMark = &seconds, &deadline, paper.NegativeMark
	}
	err = db.Transaction(ctx, func(ctx context.Context) error { return createAttempt(ctx, &attempt, ids) })
	if err != nil {
		return nil, fmt.Errorf("start paper: %w", err)
	}

	return &attempt, nil
}

// UnfinishedPaper is the student's latest try of the paper that can still go on, or nil.
func UnfinishedPaper(ctx context.Context, userID, paperID int64, mode models.AttemptMode) (*models.Attempt, error) {
	attempt, err := model.Query[models.Attempt]().
		WhereEq("user_id", userID).WhereEq("paper_id", paperID).WhereEq("mode", mode).WhereNull("submitted_at").
		WhereRaw("(deadline_at is null or deadline_at > ?)", date.Now(ctx)).
		OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find unfinished paper: %w", err)
	}

	return &attempt, nil
}

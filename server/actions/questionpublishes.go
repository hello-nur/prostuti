package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
)

// QuestionFilters are the filters of Admin → All questions.
type QuestionFilters struct {
	Status    string `json:"status"`
	Type      string `json:"type"`
	Flag      string `json:"flag"`
	SubjectID int64  `json:"subject_id"`
	ChapterID int64  `json:"chapter_id"`
	Origin    string `json:"origin"`
	PackID    int64  `json:"pack_id"`
	Search    string `json:"search"`
	// Board, Year and Exam match where a past-paper question appeared (question_sources).
	Board      string `json:"board"`
	Year       int    `json:"year"`
	Exam       string `json:"exam"`
	Difficulty int    `json:"difficulty"`
	Curriculum string `json:"curriculum"`
	// Missing is bn or en: questions that students of that version cannot see yet.
	Missing string `json:"missing"`
}

// Apply keeps the questions that match the filters.
func (f QuestionFilters) Apply(q *model.Builder[models.Question]) *model.Builder[models.Question] {
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Type != "" {
		q = q.WhereEq("type", f.Type)
	}
	if f.Flag != "" {
		q = q.WhereEq("stats_flag", f.Flag)
	}
	if f.SubjectID != 0 {
		q = q.WhereEq("subject_id", f.SubjectID)
	}
	if f.ChapterID != 0 {
		q = q.WhereEq("chapter_id", f.ChapterID)
	}
	if f.Origin != "" {
		q = q.WhereEq("origin", f.Origin)
	}
	if f.PackID != 0 {
		q = q.WhereEq("pack_id", f.PackID)
	}
	if f.Search != "" {
		q = q.WhereLike("stem", "%"+f.Search+"%", false)
	}
	if f.Difficulty != 0 {
		q = q.WhereEq("difficulty", f.Difficulty)
	}
	if f.Curriculum != "" {
		q = q.WhereRaw("chapter_id in (select id from chapters where curriculum = ?)", f.Curriculum)
	}
	if slices.Contains(models.StudyVersions, f.Missing) {
		q = q.WhereRaw("not "+models.VersionSQL("questions"), f.Missing)
	}
	if f.Board != "" || f.Year != 0 || f.Exam != "" {
		q = q.WhereRaw(`id in (select question_id from question_sources
			where (? = '' or board = ?) and (? = 0 or year = ?) and (? = '' or exam = ?))`,
			f.Board, f.Board, f.Year, f.Year, f.Exam, f.Exam)
	}

	return q
}

const (
	// publishStep is how many questions are published at a time.
	publishStep = 200
	// publishesShown and publishesFor are how many publishes the page lists, and how old they may be.
	publishesShown = 5
	publishesFor   = 30 * 24 * time.Hour
	// publishLost is how long a publish may show no progress before the scheduler starts it again.
	publishLost = 2 * time.Minute
)

// BulkStatuses are the statuses whose questions can be published all at once. Hidden and rejected ones were taken from
// students for a reason, so a person goes through those.
var BulkStatuses = []string{string(models.Draft), string(models.InReview)}

var (
	ErrPublishBusy      = errors.New("another group of questions is being published")
	ErrNothingToPublish = errors.New("no question to publish")
	ErrPublishUndone    = errors.New("this publish is already undone")
)

// notHeldBack leaves out questions that another one replaced and those of packs that staff hid.
const notHeldBack = `merged_into is null and not exists (select 1 from question_packs p where p.id = questions.pack_id and p.hidden_at is not null)`

// Publishable is what publishing every question of a filter would do.
type Publishable struct {
	Total int `json:"total"`
	// Unchecked are the ones whose answer neither the AI nor a person has checked, and Doubted those where the AI or an
	// import had a doubt.
	Unchecked int `json:"unchecked"`
	Doubted   int `json:"doubted"`
}

func publishable(ctx context.Context, f QuestionFilters) (*model.Builder[models.Question], error) {
	access, err := models.CurrentUser(ctx).Access(ctx)
	if err != nil {
		return nil, err
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsPublish)

	return InSubjectScope(f.Apply(model.Query[models.Question]()).WhereRaw(notHeldBack), "subject_id", scopes, everywhere), nil
}

// CountPublishable counts the questions of a filter that the signed-in staff member can publish at once, or gives nil when
// the filter is for another status.
func CountPublishable(ctx context.Context, f QuestionFilters) (*Publishable, error) {
	if !slices.Contains(BulkStatuses, f.Status) {
		return nil, nil
	}
	count := func(where string) (int, error) {
		q, err := publishable(ctx, f)
		if err != nil {
			return 0, err
		}
		n, err := q.WhereRaw(where).Count(ctx)
		if err != nil {
			return 0, fmt.Errorf("count the questions to publish: %w", err)
		}

		return int(n), nil
	}
	var p Publishable
	var err error
	if p.Total, err = count("true"); err != nil || p.Total == 0 {
		return nil, err
	}
	if p.Unchecked, err = count("reviewed_by is null and examiner_note is null"); err != nil {
		return nil, err
	}
	p.Doubted, err = count("reviewed_by is null and examiner_note is not null")

	return &p, err
}

// PublishAll notes every question of a filter, for the worker to publish in steps.
func PublishAll(ctx context.Context, f QuestionFilters) (models.QuestionPublish, error) {
	var publish models.QuestionPublish
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Two people who press the button at once wait for each other here.
		if _, err := db.Exec(ctx, "lock table question_publishes in share row exclusive mode"); err != nil {
			return fmt.Errorf("start publishing: %w", err)
		}
		busy, err := model.Query[models.QuestionPublish]().WhereIn("status", []models.PublishStatus{models.PublishRunning, models.PublishUndoing}).Exists(ctx)
		if err != nil {
			return fmt.Errorf("start publishing: %w", err)
		}
		if busy {
			return ErrPublishBusy
		}
		q, err := publishable(ctx, f)
		if err != nil {
			return err
		}
		ids, err := q.OrderBy("id").Pluck[int64](ctx, "id")
		if err != nil {
			return fmt.Errorf("find the questions to publish: %w", err)
		}
		if len(ids) == 0 {
			return ErrNothingToPublish
		}
		publish = models.QuestionPublish{UserID: &models.CurrentUser(ctx).ID, FromStatus: models.QuestionStatus(f.Status), Status: models.PublishRunning, Total: len(ids)}
		if err := model.Create(ctx, &publish); err != nil {
			return fmt.Errorf("start publishing: %w", err)
		}
		_, err = db.Exec(ctx, `insert into question_publish_items (question_publish_id, question_id, status)
			select ?, id, 'waiting' from unnest(cast(? as bigint[])) as n(id)`, publish.ID, ids)
		if err != nil {
			return fmt.Errorf("note the questions to publish: %w", err)
		}

		return nil
	})

	return publish, err
}

// UndoPublish has the worker take the questions of a publish back from students. One that is still going on stops.
func UndoPublish(ctx context.Context, publish models.QuestionPublish) error {
	changed, err := db.Table("question_publishes").WhereEq("id", publish.ID).
		WhereIn("status", []models.PublishStatus{models.PublishRunning, models.PublishDone}).
		Update(ctx, db.Values{"status": models.PublishUndoing, "updated_at": date.Now(ctx)})
	if err != nil {
		return fmt.Errorf("undo a publish: %w", err)
	}
	if changed == 0 {
		return ErrPublishUndone
	}

	return nil
}

// PublishStep publishes the next questions, or takes them back when staff undo it, and reports whether any may be left.
func PublishStep(ctx context.Context, id int64) (bool, error) {
	more := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Holding the row keeps a second worker and the undo button waiting until this step is saved.
		publish, err := model.Query[models.QuestionPublish]().LockForUpdate().Find(ctx, id)
		if err != nil || !publish.Status.Active() {
			return err
		}
		undo := publish.Status == models.PublishUndoing
		take, end := "waiting", models.PublishDone
		if undo {
			take, end = "published", models.PublishUndone
		}
		ids, err := db.Select[int64](ctx, "select question_id from question_publish_items where question_publish_id = ? and status = ? order by id limit ?", id, take, publishStep)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return model.Update(ctx, &publish, db.Values{"status": end})
		}
		more = true
		var changed []int64
		result := "published"
		if undo {
			result = "undone"
			// What a person or the AI has confirmed or changed since stays as it is.
			changed, err = db.Select[int64](ctx, `update questions set status = ?, hidden_with_pack = false, updated_at = ?
				where id = any(?) and (status = 'published' or (status = 'hidden' and hidden_with_pack)) and reviewed_by is null
					and not exists (select 1 from answer_checks c where c.question_id = questions.id and c.result in ('agreed', 'fixed'))
				returning id`, publish.FromStatus, date.Now(ctx), ids)
		} else {
			// No reviewer is noted, because nobody looked at each one: students would read that a teacher checked it, and
			// Fix wrong answers would pass it over.
			changed, err = db.Select[int64](ctx, `update questions set status = 'published', updated_at = ?
				where id = any(?) and status = ? and `+notHeldBack+` returning id`, date.Now(ctx), ids, publish.FromStatus)
		}
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `update question_publish_items set status = case when question_id = any(?) then ? else 'skipped' end
			where question_publish_id = ? and question_id = any(?)`, changed, result, id, ids)
		if err != nil {
			return err
		}

		return model.Update(ctx, &publish, db.Values{"updated_at": date.Now(ctx)})
	})
	if err != nil {
		return false, fmt.Errorf("publish questions: %w", err)
	}

	return more, nil
}

// LostPublishes are the ones that stopped halfway, such as when the server restarted.
func LostPublishes(ctx context.Context) ([]int64, error) {
	return model.Query[models.QuestionPublish]().WhereIn("status", []models.PublishStatus{models.PublishRunning, models.PublishUndoing}).
		WhereLt("updated_at", date.Now(ctx).Add(-publishLost)).Pluck[int64](ctx, "id")
}

// PublishProgress is a publish with what became of its questions so far.
type PublishProgress struct {
	ID         int64                 `json:"id" db:"id"`
	Status     models.PublishStatus  `json:"status" db:"status"`
	FromStatus models.QuestionStatus `json:"from_status" db:"from_status"`
	Total      int                   `json:"total" db:"total"`
	Waiting    int                   `json:"waiting" db:"waiting"`
	Published  int                   `json:"published" db:"published"`
	Skipped    int                   `json:"skipped" db:"skipped"`
	Undone     int                   `json:"undone" db:"undone"`
	CreatedAt  time.Time             `json:"created_at" db:"created_at"`
}

// RecentPublishes are the last publishes that the signed-in staff member may undo.
func RecentPublishes(ctx context.Context) ([]PublishProgress, error) {
	user := models.CurrentUser(ctx)
	access, err := user.Access(ctx)
	if err != nil {
		return nil, err
	}
	_, everywhere := access.Scopes(permissions.QuestionsPublish)
	list, err := db.Select[PublishProgress](ctx, `select p.id, p.status, p.from_status, p.total, p.created_at, i.*
		from question_publishes p cross join lateral (select
			cast(count(*) filter (where status = 'waiting') as integer) as waiting,
			cast(count(*) filter (where status = 'published') as integer) as published,
			cast(count(*) filter (where status = 'skipped') as integer) as skipped,
			cast(count(*) filter (where status = 'undone') as integer) as undone
			from question_publish_items where question_publish_id = p.id) i
		where p.created_at > ? and (? or p.user_id = ?) order by p.id desc limit ?`, date.Now(ctx).Add(-publishesFor), everywhere, user.ID, publishesShown)
	if err != nil {
		return nil, fmt.Errorf("load the last publishes: %w", err)
	}

	return list, nil
}

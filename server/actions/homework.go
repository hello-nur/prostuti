package actions

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// settleHomework notes when students finished these assignments, at the time they did it, so lateness does not depend on
// when someone looks: a submitted (or fully answered) set, a test handed in, or a chapter that reached Practised. A
// userID of 0 settles the whole class.
func settleHomework(ctx context.Context, assignmentIDs []int64, userID int64) error {
	if len(assignmentIDs) == 0 {
		return nil
	}
	now := date.Now(ctx)

	// A test whose time ran out while the student was away is handed in with what they answered.
	expired, err := model.Query[models.Attempt]().WhereNull("submitted_at").WhereLt("deadline_at", now.Add(-models.AnswerGrace)).
		WhereRaw(`id in (select l.attempt_id from assignment_attempts l where l.assignment_id = any(?)
			and (cast(? as bigint) = 0 or l.user_id = ?))`, assignmentIDs, userID, userID).Get(ctx)
	if err != nil {
		return err
	}
	for i := range expired {
		if err := Submit(ctx, &expired[i]); err != nil && !errors.Is(err, ErrPreparing) {
			return err
		}
	}

	_, err = db.Exec(ctx, `update assignment_attempts link set completed_at = found.at, updated_at = ?
		from (select l.id, coalesce(least(t.submitted_at, t.deadline_at),
				(select max(x.answered_at) from attempt_answers x where x.attempt_id = t.id)) as at
			from assignment_attempts l join assignments a on a.id = l.assignment_id join attempts t on t.id = l.attempt_id
			where l.completed_at is null and a.kind <> ? and l.assignment_id = any(?) and (cast(? as bigint) = 0 or l.user_id = ?)
				and (t.submitted_at is not null or (t.mode <> ?
					and not exists (select 1 from attempt_answers x where x.attempt_id = t.id and x.answered_at is null)))) found
		where found.id = link.id and found.at is not null`,
		now, models.AssignChapter, assignmentIDs, userID, userID, models.Mock)
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `insert into assignment_attempts (assignment_id, user_id, completed_at, created_at, updated_at)
		select a.id, m.user_id, cast(? as timestamp), cast(? as timestamp), cast(? as timestamp)
		from assignments a join classroom_members cm on cm.classroom_id = a.classroom_id
		join mastery m on m.user_id = cm.user_id and m.chapter_id = a.chapter_id and m.topic_id is null and m.level >= ?
		where a.kind = ? and a.id = any(?) and (cast(? as bigint) = 0 or cm.user_id = ?)
		on conflict (assignment_id, user_id) do update set completed_at = excluded.completed_at, updated_at = excluded.updated_at
		where assignment_attempts.completed_at is null`,
		now, now, now, models.Practised, models.AssignChapter, assignmentIDs, userID, userID)

	return err
}

// HomeworkSummary is an assignment with how the class is doing on it. Average is the finished students' share of right
// answers, or nil while nobody finished and for a chapter, which has no marks.
type HomeworkSummary struct {
	models.Assignment
	ClassName string `json:"class_name"`
	Students  int    `json:"students"`
	Finished  int    `json:"finished"`
	Average   *int   `json:"average"`
}

// HomeworkSummaries adds to each assignment how many students finished it and their average mark. The assignments need
// their chapter loaded.
func HomeworkSummaries(ctx context.Context, assignments []models.Assignment, version string) ([]HomeworkSummary, error) {
	out := make([]HomeworkSummary, len(assignments))
	ids := make([]int64, len(assignments))
	for i, a := range assignments {
		ids[i] = a.ID
	}
	if len(ids) == 0 {
		return out, nil
	}
	if err := settleHomework(ctx, ids, 0); err != nil {
		return nil, err
	}
	rows, err := db.Select[struct {
		ID       int64  `db:"id"`
		Class    string `db:"class_name"`
		Students int    `db:"students"`
		Finished int    `db:"finished"`
		Average  *int   `db:"average"`
	}](ctx, `select a.id, c.name as class_name, cast(count(cm.user_id) as integer) as students,
			cast(count(l.completed_at) as integer) as finished,
			cast(round(avg(t.correct * 100.0 / nullif(t.total, 0)) filter (where l.completed_at is not null and a.kind <> ?)) as integer) as average
		from assignments a join classrooms c on c.id = a.classroom_id
		left join classroom_members cm on cm.classroom_id = a.classroom_id
		left join assignment_attempts l on l.assignment_id = a.id and l.user_id = cm.user_id
		left join attempts t on t.id = l.attempt_id
		where a.id = any(?) group by a.id, c.name`, models.AssignChapter, ids)
	if err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i, r := range rows {
		at[r.ID] = i
	}
	for i, a := range assignments {
		if a.Chapter != nil {
			chapter := a.Chapter.In(version)
			a.Chapter = &chapter
		}
		out[i].Assignment = a
		if n, ok := at[a.ID]; ok {
			r := rows[n]
			out[i].ClassName, out[i].Students, out[i].Finished, out[i].Average = r.Class, r.Students, r.Finished, r.Average
		}
	}

	return out, nil
}

// HomeworkMark is one student's line on a homework's results. Started is false until they open it. Correct counts right
// answers out of Total, which for a chapter is everything they answered in it since the homework was set.
type HomeworkMark struct {
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	Started     bool       `json:"started"`
	CompletedAt *time.Time `json:"completed_at"`
	Late        bool       `json:"late" db:"-"`
	Total       int        `json:"total"`
	Answered    int        `json:"answered"`
	Correct     int        `json:"correct"`
}

// countedAnswers picks the answers aa, of attempts t, that count for assignment a and class member m, whose link to it is
// l: those of the attempt they made for it, or for a chapter all they answered in it since. A running test stays closed.
// Its arguments are countedArgs.
const countedAnswers = `((a.kind <> ? and t.id = l.attempt_id)
	or (a.kind = ? and t.user_id = m.user_id and aa.answered_at >= a.created_at
		and exists (select 1 from questions q where q.id = aa.question_id and q.chapter_id = a.chapter_id)))
	and (t.submitted_at is not null or not t.mode = any(?))`

var countedArgs = []any{models.AssignChapter, models.AssignChapter,
	[]string{string(models.Mock), string(models.ExamMode), string(models.Placement), string(models.BattleMode)}}

// HomeworkMarks lists every student of the class with their marks on one assignment. Read it after HomeworkSummaries,
// which notes what was finished.
func HomeworkMarks(ctx context.Context, a models.Assignment) ([]HomeworkMark, error) {
	marks, err := db.Select[HomeworkMark](ctx, `select u.id as user_id, u.name, l.completed_at,
			(l.attempt_id is not null or l.completed_at is not null or got.answered > 0) as started, got.total, got.answered, got.correct
		from assignments a join classroom_members m on m.classroom_id = a.classroom_id join users u on u.id = m.user_id
		left join assignment_attempts l on l.assignment_id = a.id and l.user_id = m.user_id
		left join lateral (select cast(count(*) as integer) as total, cast(count(aa.answered_at) as integer) as answered,
				cast(count(*) filter (where aa.is_correct) as integer) as correct
			from attempt_answers aa join attempts t on t.id = aa.attempt_id where `+countedAnswers+`) got on true
		where a.id = ? order by u.name, u.id`, append(slices.Clone(countedArgs), a.ID)...)
	if err != nil {
		return nil, err
	}
	for i, m := range marks {
		marks[i].Late = (m.CompletedAt != nil && m.CompletedAt.After(a.DueAt)) || (m.CompletedAt == nil && date.Now(ctx).After(a.DueAt))
	}

	return marks, nil
}

// MissedQuestion is a question students of the class got wrong in a homework, with its right answer.
type MissedQuestion struct {
	ID          int64   `json:"id"`
	Stem        string  `json:"stem"`
	Image       *string `json:"image"`
	Answer      string  `json:"answer"`
	AnswerImage *string `json:"answer_image"`
	Explanation *string `json:"explanation"`
	Answered    int     `json:"answered"`
	Wrong       int     `json:"wrong"`
}

// MissedQuestions lists the ten questions most students of the class got wrong in a homework, worst first.
func MissedQuestions(ctx context.Context, a models.Assignment, version string) ([]MissedQuestion, error) {
	rows, err := db.Select[struct {
		QuestionID int64 `db:"question_id"`
		Answered   int   `db:"answered"`
		Wrong      int   `db:"wrong"`
	}](ctx, `select aa.question_id, cast(count(distinct m.user_id) as integer) as answered,
			cast(count(distinct m.user_id) filter (where not aa.is_correct) as integer) as wrong
		from assignments a join classroom_members m on m.classroom_id = a.classroom_id
		left join assignment_attempts l on l.assignment_id = a.id and l.user_id = m.user_id
		join attempts t on t.user_id = m.user_id join attempt_answers aa on aa.attempt_id = t.id
		where `+countedAnswers+` and a.id = ? and aa.is_correct is not null
		group by aa.question_id having bool_or(not aa.is_correct)
		order by wrong desc, answered, aa.question_id limit 10`, append(slices.Clone(countedArgs), a.ID)...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.QuestionID
	}
	questions, err := model.Query[models.Question]().WhereIn("id", ids).With("translation").
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Question{}
	for _, q := range questions {
		byID[q.ID] = q.In(version)
	}

	out := make([]MissedQuestion, 0, len(rows))
	for _, r := range rows {
		q, ok := byID[r.QuestionID]
		if !ok {
			continue
		}
		answer, image := rightAnswer(q)
		out = append(out, MissedQuestion{ID: q.ID, Stem: q.Stem, Image: q.ImagePath, Answer: answer, AnswerImage: image,
			Explanation: q.Explanation, Answered: r.Answered, Wrong: r.Wrong})
	}

	return out, nil
}

// rightAnswer writes a question's right answer in one line, with the picture of a picture option.
func rightAnswer(q models.Question) (string, *string) {
	var texts []string
	for _, o := range q.Options {
		switch q.Type {
		case models.Match:
			if o.MatchText != nil {
				texts = append(texts, o.Text+" – "+*o.MatchText)
			}
		case models.Order:
			texts = append(texts, o.Text)
		case models.Fill:
			return o.Text, nil
		default:
			if o.IsCorrect {
				return o.Text, o.ImagePath
			}
		}
	}
	if q.Type == models.Order {
		return strings.Join(texts, " → "), nil
	}

	return strings.Join(texts, "; "), nil
}

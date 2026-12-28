package actions

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// levelLogit is how far apart two neighbouring levels of the 1 to 5 difficulty are on the ability scale, with 3 at 0.
const levelLogit = 0.8

// levelOf is the 1 to 5 difficulty of a measured question: 3 when 40 to 60 in 100 answers are right, 1 from 77 up and
// 5 below 23.
func levelOf(logit float64) int {
	return int(min(max(math.Round(3+logit/levelLogit), 1), 5))
}

// fallbackLogit puts a question nobody has answered enough yet on the ability scale from its 1 to 5 difficulty.
const fallbackLogit = "coalesce(questions.difficulty_logit, (questions.difficulty - 3) * 0.8)"

// AdaptiveNightly measures questions from students' answers, flags the doubtful ones for reviewers and estimates each
// student's ability per subject.
func AdaptiveNightly(ctx context.Context) error {
	if err := FlagQuestionStats(ctx); err != nil {
		return err
	}

	return EstimateAbilities(ctx)
}

// FlagQuestionStats measures each published question that enough students answered: its difficulty, and its
// discrimination, the correlation between getting it right and doing well in the rest of its subject. The difficulty also
// becomes the question's 1 to 5 level, unless a person chose that. Questions
// nearly everyone gets right or wrong, and questions strong students get wrong, are flagged to reviewers.
func FlagQuestionStats(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	a := cfg.Adaptive
	rate := "correct_count::float / answered_count"
	enough := func() *db.Query { return db.Table("questions").WhereGe("answered_count", a.MinAnswers) }

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Each answer counts against the student's share right in the rest of the subject, so a question does not
		// lift its own correlation. An option marked right since then counts as right.
		_, err := db.Exec(ctx, `with answers as (
				select a.user_id, q.id as question_id, q.subject_id, case when coalesce(o.is_correct, aa.is_correct) then 1.0 else 0.0 end as ok
				from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
					left join question_options o on o.id = aa.option_id
				where aa.is_correct is not null and q.status = ?
			), totals as (
				select user_id, subject_id, sum(ok) as right_count, count(*) as n from answers group by user_id, subject_id
			), stats as (
				select x.question_id, avg(x.ok) as p, corr(x.ok, (t.right_count - x.ok) / (t.n - 1)) as r
				from answers x join totals t on t.user_id = x.user_id and t.subject_id = x.subject_id
				where t.n > 1
				group by x.question_id having count(distinct x.user_id) >= ?
			), measured as (
				select question_id, r, cast(ln((1 - least(greatest(p, 0.02), 0.98)) / least(greatest(p, 0.02), 0.98)) as float) as logit from stats
			)
			update questions set
				difficulty_logit = measured.logit, discrimination = measured.r, stats_at = ?,
				difficulty = case when difficulty_set then difficulty
					else cast(least(greatest(round(3 + measured.logit / ?), 1), 5) as integer) end
			from measured where questions.id = measured.question_id`, models.Published, a.MinAnswers, date.Now(ctx), levelLogit)
		if err != nil {
			return fmt.Errorf("measure questions: %w", err)
		}
		if _, err := db.Table("questions").WhereNotNull("stats_flag").Update(ctx, db.Values{"stats_flag": nil}); err != nil {
			return fmt.Errorf("clear stats flags: %w", err)
		}
		if _, err := enough().WhereRaw(rate+" >= ?", a.TooEasy).Update(ctx, db.Values{"stats_flag": models.TooEasy}); err != nil {
			return fmt.Errorf("flag easy questions: %w", err)
		}
		if _, err := enough().WhereRaw(rate+" <= ?", a.TooHard).Update(ctx, db.Values{"stats_flag": models.TooHard}); err != nil {
			return fmt.Errorf("flag hard questions: %w", err)
		}
		_, err = db.Table("questions").WhereNull("stats_flag").WhereNotNull("discrimination").
			WhereRaw("discrimination < ?", a.MinDiscrimination).Update(ctx, db.Values{"stats_flag": models.StrongWrong})
		if err != nil {
			return fmt.Errorf("flag questions strong students miss: %w", err)
		}

		return nil
	})
}

// Response is one answer for estimating ability: the question's difficulty and whether the answer was right.
type Response struct {
	Difficulty float64
	Right      bool
}

// EstimateAbility finds the Rasch ability that best explains the answers, pulled gently towards average so a short
// run of all-right or all-wrong answers gives a strong estimate rather than an endless one.
func EstimateAbility(responses []Response) float64 {
	theta := 0.0
	for range 30 {
		// Prior: a standard normal, so the gradient gains -theta and the curvature -1.
		grad, curve := -theta, -1.0
		for _, r := range responses {
			p := 1 / (1 + math.Exp(r.Difficulty-theta))
			if r.Right {
				grad += 1 - p
			} else {
				grad -= p
			}
			curve -= p * (1 - p)
		}
		step := grad / curve
		theta -= step
		if math.Abs(step) < 1e-4 {
			break
		}
	}

	return math.Round(theta*100) / 100
}

// EstimateAbilities updates every student's ability in each subject they answered in recently.
func EstimateAbilities(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	since := date.Now(ctx).Add(-time.Duration(max(cfg.Adaptive.AbilityDays, 1)) * 24 * time.Hour)
	subjects, err := db.Select[int64](ctx, `select distinct q.subject_id from attempt_answers aa join questions q on q.id = aa.question_id
		where aa.is_correct is not null and aa.answered_at >= ?`, since)
	if err != nil {
		return err
	}
	for _, subject := range subjects {
		rows, err := db.Select[struct {
			UserID     int64   `db:"user_id"`
			Difficulty float64 `db:"difficulty"`
			Right      bool    `db:"is_correct"`
		}](ctx, `select a.user_id, `+fallbackLogit+` as difficulty, aa.is_correct
			from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions on questions.id = aa.question_id
			where questions.subject_id = ? and aa.is_correct is not null and aa.answered_at >= ?
			order by a.user_id`, subject, since)
		if err != nil {
			return err
		}
		for start := 0; start < len(rows); {
			end := start
			var responses []Response
			for end < len(rows) && rows[end].UserID == rows[start].UserID {
				responses = append(responses, Response{Difficulty: rows[end].Difficulty, Right: rows[end].Right})
				end++
			}
			now := date.Now(ctx)
			_, err := db.Exec(ctx, `insert into abilities (user_id, subject_id, theta, answered, created_at, updated_at)
				values (?, ?, ?, ?, ?, ?)
				on conflict (user_id, subject_id) do update set theta = excluded.theta, answered = excluded.answered, updated_at = excluded.updated_at`,
				rows[start].UserID, subject, EstimateAbility(responses), len(responses), now, now)
			if err != nil {
				return err
			}
			start = end
		}
	}

	return nil
}

// Abilities are a student's measured abilities by subject.
func Abilities(ctx context.Context, userID int64) (map[int64]float64, error) {
	list, err := model.Query[models.Ability]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]float64, len(list))
	for _, a := range list {
		out[a.SubjectID] = a.Theta
	}

	return out, nil
}

// pickNear picks questions the student has not answered whose difficulty is closest to target, with a little chance
// so the same few questions are not picked every day; seen questions fill in when new ones run out.
func pickNear(ctx context.Context, user *models.User, base func() *model.Builder[models.Question], count int, target float64) ([]int64, error) {
	if count <= 0 {
		return nil, nil
	}
	answered := db.Table("attempt_answers").
		Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", user.ID).
		Select("attempt_answers.question_id")
	ids, err := models.InVersion(base(), user.Version()).WhereNotIn("id", answered).OrderByRaw("abs("+fallbackLogit+" - ?) + random() * 0.3", target).
		Limit(count).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, fmt.Errorf("pick questions near ability: %w", err)
	}
	if len(ids) < count {
		more, err := pickFresh(ctx, user, user.Version(), base().WhereNotIn("id", nonEmpty(ids)), count-len(ids))
		if err != nil {
			return nil, err
		}
		ids = append(ids, more...)
	}

	return ids, nil
}

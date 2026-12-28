package actions

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/settings"
)

// BadName returns why a name or group name is refused, or "" when it is fine. It checks the word list moderators edit
// in Admin → Study groups, ignoring case, spaces, dots and the usual number-for-letter swaps (0 for o, 1 for i).
func BadName(ctx context.Context, name string) string {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return ""
	}
	if HasBlockedWord(name, cfg.Community.BlockedWords) {
		return "Please choose another name. This one has a word we do not allow. · অন্য একটি নাম দাও, এই নামে এমন শব্দ আছে যা চলবে না।"
	}

	return ""
}

var leet = map[rune]rune{'0': 'o', '1': 'i', '3': 'e', '4': 'a', '5': 's', '7': 't', '@': 'a', '$': 's', '!': 'i'}

// nameWords lowercases a name, swaps look-alike digits and symbols for letters, and splits it into words.
func nameWords(s string) []string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if l, ok := leet[r]; ok {
			r = l
		}
		switch {
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}

	return strings.Fields(b.String())
}

// HasBlockedWord reports whether the text holds a word of the list. Words longer than three letters also match
// inside other words and across spaces or dots ("f.u.c.k"); shorter ones only as a whole word.
func HasBlockedWord(text string, words []string) bool {
	tokens := nameWords(text)
	joined := strings.Join(tokens, "")
	for _, w := range words {
		parts := nameWords(w)
		if len(parts) == 0 {
			continue
		}
		word := strings.Join(parts, "")
		if len([]rune(word)) <= 3 && len(parts) == 1 {
			for _, t := range tokens {
				if t == word {
					return true
				}
			}
			continue
		}
		if strings.Contains(joined, word) {
			return true
		}
	}

	return false
}

// ErrReportYourself refuses a report on one's own account.
var ErrReportYourself = errors.New("you cannot report yourself")

// ReportUser notes a student's report on another student. A second report while the first is still open is ignored.
func ReportUser(ctx context.Context, userID int64, reported *models.User, reason, place string) error {
	if reported.ID == userID {
		return ErrReportYourself
	}
	open, err := model.Query[models.UserReport]().WhereEq("user_id", userID).WhereEq("reported_id", reported.ID).
		WhereEq("status", models.UserReportOpen).Exists(ctx)
	if err != nil || open {
		return err
	}

	return model.Create(ctx, &models.UserReport{UserID: userID, ReportedID: reported.ID, Reason: reason, Place: place})
}

// WarnStudent sends the reported student an account message that cannot be turned off.
func WarnStudent(ctx context.Context, userID int64, note string) error {
	n := Note{
		Kind:    models.NoteAccount,
		TitleEn: SiteName(ctx).En("A warning from the Prostuti team"),
		TitleBn: SiteName(ctx).Bn("প্রস্তুতি টিমের সতর্কবার্তা"),
		BodyEn:  "Another student reported you. Please be kind to everyone in groups, challenges and friends. If it happens again, your account may be blocked.",
		BodyBn:  "আরেকজন শিক্ষার্থী তোমার নামে অভিযোগ করেছে। গ্রুপ, চ্যালেঞ্জ ও বন্ধুদের সঙ্গে সবার প্রতি সদয় থাকো। আবার হলে তোমার অ্যাকাউন্ট বন্ধ হতে পারে।",
		URL:     "/inbox",
	}
	if note = strings.TrimSpace(note); note != "" {
		n.BodyEn += "\n\n" + note
		n.BodyBn += "\n\n" + note
	}

	return Notify(ctx, []int64{userID}, n)
}

// CloseUserReports marks every open report on a student with the moderator's decision.
func CloseUserReports(ctx context.Context, reportedID, by int64, status string) error {
	_, err := db.Table("user_reports").WhereEq("reported_id", reportedID).WhereEq("status", models.UserReportOpen).
		Update(ctx, db.Values{"status": status, "handled_by": by, "updated_at": date.Now(ctx)})

	return err
}

// ExperimentBucket puts a student in one of 100 buckets for an experiment key. The same student and key always land
// in the same bucket, and the SQL in experimentBucketSQL works out the same number.
func ExperimentBucket(key string, userID int64) int {
	return int(((uint64(userID) + uint64(ExperimentSeed(key))) * 2654435761 % (1 << 32)) % 100)
}

func ExperimentSeed(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))

	return h.Sum32()
}

// experimentBucketSQL is ExperimentBucket in SQL for the user id column given; numeric keeps the product exact.
func experimentBucketSQL(column string) string {
	return "cast(mod(mod((cast(" + column + " as numeric) + ?) * 2654435761, 4294967296), 100) as integer)"
}

// InExperiment reports whether a student sees an experiment's feature. Lowering the percent takes the feature away
// from the students added last; raising it keeps everyone who already had it.
func InExperiment(e models.Experiment, userID int64) bool {
	return e.Active && ExperimentBucket(e.Key, userID) < e.Percent
}

// ExperimentsFor lists the keys of the running experiments a student sees, for the website and the app.
func ExperimentsFor(ctx context.Context, userID int64) ([]string, error) {
	running, err := model.Query[models.Experiment]().WhereEq("active", true).OrderBy("key").Get(ctx)
	if err != nil {
		return nil, err
	}
	keys := []string{}
	for _, e := range running {
		if InExperiment(e, userID) {
			keys = append(keys, e.Key)
		}
	}

	return keys, nil
}

// ExperimentGroup is the last seven days of one side of an experiment.
type ExperimentGroup struct {
	Students     int `json:"students" db:"students"`
	WeeklyActive int `json:"weekly_active" db:"weekly_active"`
	Answers      int `json:"answers" db:"answers"`
	Correct      int `json:"correct" db:"correct"`
	// ActiveShare is the percent of students active in the week; AnswersPerActive and Accuracy follow from the counts.
	ActiveShare      *float64 `json:"active_share" db:"-"`
	AnswersPerActive *float64 `json:"answers_per_active" db:"-"`
	Accuracy         *float64 `json:"accuracy" db:"-"`
}

// ExperimentResult compares the students who see a feature with those who do not.
type ExperimentResult struct {
	Experiment models.Experiment `json:"experiment"`
	With       ExperimentGroup   `json:"with"`
	Without    ExperimentGroup   `json:"without"`
}

// CompareExperiment works out, for the seven days before now, how active each side of an experiment was.
func CompareExperiment(ctx context.Context, e models.Experiment) (ExperimentResult, error) {
	res := ExperimentResult{Experiment: e}
	since := date.Now(ctx).AddDate(0, 0, -7)
	type row struct {
		Side bool `db:"side"`
		ExperimentGroup
	}
	rows, err := db.Select[row](ctx, `with s as (
			select u.id, `+experimentBucketSQL("u.id")+` < ? as side from users u where u.role = ? and u.blocked_at is null
		), a as (
			select a.user_id, count(*) as answers, count(*) filter (where aa.is_correct) as correct
			from attempt_answers aa join attempts a on a.id = aa.attempt_id where aa.answered_at >= ? group by a.user_id
		), x as (
			select distinct user_id from xp_events where day >= ?
		)
		select s.side, cast(count(*) as integer) as students,
			cast(count(*) filter (where a.user_id is not null or x.user_id is not null) as integer) as weekly_active,
			cast(coalesce(sum(a.answers), 0) as integer) as answers, cast(coalesce(sum(a.correct), 0) as integer) as correct
		from s left join a on a.user_id = s.id left join x on x.user_id = s.id group by s.side`,
		ExperimentSeed(e.Key), e.Percent, models.StudentRole, since, since.AddDate(0, 0, -1))
	if err != nil {
		return res, fmt.Errorf("compare experiment %s: %w", e.Key, err)
	}
	for _, r := range rows {
		g := r.ExperimentGroup
		g.ActiveShare = percent(g.WeeklyActive, g.Students)
		g.Accuracy = percent(g.Correct, g.Answers)
		g.AnswersPerActive = ratio(float64(g.Answers), float64(g.WeeklyActive))
		if r.Side {
			res.With = g
		} else {
			res.Without = g
		}
	}

	return res, nil
}

// NameRule refuses a student's name with a blocked word.
var NameRule = rule.Func(func(ctx context.Context, field validation.Field) error {
	if bad := BadName(ctx, field.String()); bad != "" {
		return field.Fail(bad)
	}

	return nil
})

// Reportable reports whether a student has met another on the site: as friends or a friend request, in the same
// study group or class, in a challenge or battle, or in the list of students.
func Reportable(ctx context.Context, userID, otherID int64) (bool, error) {
	rows, err := db.Select[bool](ctx, `select exists (
			select 1 from friendships where (user_id = ? and friend_id = ?) or (user_id = ? and friend_id = ?)
		) or exists (
			select 1 from study_group_members a join study_group_members b on b.study_group_id = a.study_group_id
			where a.user_id = ? and b.user_id = ?
		) or exists (
			select 1 from challenges where (from_id = ? and to_id = ?) or (from_id = ? and to_id = ?)
		) or exists (
			select 1 from classroom_members a join classroom_members b on b.classroom_id = a.classroom_id
			where a.user_id = ? and b.user_id = ?
		) or exists (
			select 1 from battle_players a join battle_players b on b.battle_id = a.battle_id
			where a.user_id = ? and b.user_id = ?
		) or exists (
			select 1 from students where user_id = ? and listed and level <> ?
		)`, userID, otherID, otherID, userID, userID, otherID, userID, otherID, otherID, userID, userID, otherID, userID, otherID, otherID, YoungLevel)
	if err != nil {
		return false, err
	}

	return rows[0], nil
}

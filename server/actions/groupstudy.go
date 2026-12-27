package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

const (
	ErrGroupPractices   = GroupRule("Your group has had enough new practice sets today. Start another tomorrow. · আজ তোমার গ্রুপে যথেষ্ট অনুশীলন খোলা হয়েছে। কাল আরেকটি শুরু করো।")
	ErrGroupNoQuestions = GroupRule("There are no questions here yet. Pick another chapter. · এখানে এখনো প্রশ্ন নেই। অন্য অধ্যায় বেছে নাও।")
	ErrGroupTasks       = GroupRule("The week's plan is full. · এই সপ্তাহের পরিকল্পনা পূর্ণ।")
)

const (
	// groupTasksMost is how many chapters fit in a week's plan.
	groupTasksMost = 10
	// practicesShown is how many sets the group page lists.
	practicesShown = 5
	// weakPeople and weakAnswers are the fewest members and answers behind a weak chapter, so nobody can tell whose it is.
	weakPeople  = 3
	weakAnswers = 10
)

// GroupPracticeView is a set of the group as one member sees it. Results show once they have finished it themselves.
type GroupPracticeView struct {
	ID        int64     `json:"id" db:"id"`
	SubjectEn string    `json:"subject_en" db:"subject_en"`
	SubjectBn string    `json:"subject_bn" db:"subject_bn"`
	Chapter   *string   `json:"chapter" db:"chapter"`
	Questions int       `json:"questions" db:"questions"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	AttemptID *int64    `json:"attempt_id" db:"attempt_id"`
	Finished  bool      `json:"finished" db:"finished"`
	// Done is how many members finished it.
	Done int           `json:"done" db:"done"`
	Top  []PracticeRow `json:"top" db:"-"`
}

// PracticeRow is one place in a practice result.
type PracticeRow struct {
	Rank    int    `json:"rank" db:"rank"`
	UserID  int64  `json:"user_id" db:"user_id"`
	Name    string `json:"name" db:"name"`
	Correct int    `json:"correct" db:"correct"`
	Me      bool   `json:"me" db:"me"`
}

// StartGroupPractice picks one set of questions for the whole group, new ones for the leader first.
func StartGroupPractice(ctx context.Context, leader *models.User, group *models.StudyGroup, subjectID int64, chapterID *int64) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	today := Today(ctx)
	opened, err := model.Query[models.StudyGroupPractice]().WhereEq("study_group_id", group.ID).
		WhereGe("created_at", time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, Dhaka)).Count(ctx)
	if err != nil {
		return err
	}
	if int(opened) >= cfg.Groups.PracticesPerDay {
		return ErrGroupPractices
	}
	base := PublishedMCQs().WhereEq("subject_id", subjectID)
	if chapterID != nil {
		base = base.WhereEq("chapter_id", *chapterID)
	}
	ids, err := pickFresh(ctx, leader, leader.Version(), base, cfg.Groups.PracticeQuestions)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return ErrGroupNoQuestions
	}
	practice := models.StudyGroupPractice{
		StudyGroupID: group.ID, SubjectID: subjectID, ChapterID: chapterID, QuestionIDs: db.JSON[[]int64]{V: ids}, Version: leader.Version(),
	}
	if err := model.Create(ctx, &practice); err != nil {
		return fmt.Errorf("start group practice: %w", err)
	}

	return notifyGroup(ctx, group, leader.ID, Note{
		TitleEn: "New group practice", TitleBn: "নতুন গ্রুপ অনুশীলন",
		BodyEn: fmt.Sprintf("%s has %d new questions. Everyone gets the same ones.", group.Name, len(ids)),
		BodyBn: fmt.Sprintf("“%s” গ্রুপে %dটি নতুন প্রশ্ন এসেছে। সবার জন্য একই প্রশ্ন।", group.Name, len(ids)),
		Dedupe: fmt.Sprintf("group-practice:%d", practice.ID),
	})
}

// SitGroupPractice starts, or returns, the member's own sheet of a practice.
func SitGroupPractice(ctx context.Context, user *models.User, practice *models.StudyGroupPractice) (*models.Attempt, error) {
	var attempt *models.Attempt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Holding the practice keeps two quick taps from starting two sheets.
		if _, err := model.Query[models.StudyGroupPractice]().LockForUpdate().Find(ctx, practice.ID); err != nil {
			return err
		}
		sitting, err := model.Query[models.StudyGroupSitting]().WhereEq("study_group_practice_id", practice.ID).WhereEq("user_id", user.ID).First(ctx)
		if err == nil {
			found, err := model.Find[models.Attempt](ctx, sitting.AttemptID)
			attempt = &found
			return err
		}
		if !db.IsNotFound(err) {
			return err
		}
		subject, err := model.Find[models.Subject](ctx, practice.SubjectID)
		if err != nil {
			return err
		}
		ids := practice.QuestionIDs.V
		attempt = &models.Attempt{
			UserID: user.ID, Mode: models.ChallengeMode, Title: "Group practice: " + subject.NameEn, StartedAt: date.Now(ctx), Total: len(ids),
			Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{
				SubjectIDs: []int64{practice.SubjectID}, Count: len(ids), Version: practice.Version,
			}},
		}
		if err := createAttempt(ctx, attempt, ids); err != nil {
			return err
		}

		return model.Create(ctx, &models.StudyGroupSitting{StudyGroupPracticeID: practice.ID, UserID: user.ID, AttemptID: attempt.ID})
	})

	return attempt, err
}

func groupPractices(ctx context.Context, userID, groupID int64) ([]GroupPracticeView, error) {
	list, err := db.Select[GroupPracticeView](ctx, `select p.id, s.name_en as subject_en, s.name_bn as subject_bn,
			`+models.ChapterNameSQL(models.StudyVersion(ctx), "c")+` as chapter, jsonb_array_length(p.question_ids) as questions, p.created_at,
			mine.attempt_id, a.submitted_at is not null as finished,
			cast((select count(*) from study_group_sittings d join attempts da on da.id = d.attempt_id
				where d.study_group_practice_id = p.id and da.submitted_at is not null) as integer) as done
		from study_group_practices p join subjects s on s.id = p.subject_id left join chapters c on c.id = p.chapter_id
		left join study_group_sittings mine on mine.study_group_practice_id = p.id and mine.user_id = ?
		left join attempts a on a.id = mine.attempt_id
		where p.study_group_id = ? order by p.id desc limit ?`, userID, groupID, practicesShown)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Top = []PracticeRow{}
		if !list[i].Finished {
			continue
		}
		// The first three and the member's own place. The last place is never shown to anyone else.
		list[i].Top, err = db.Select[PracticeRow](ctx, `select * from (
				select cast(row_number() over (order by a.correct desc, a.submitted_at - a.started_at, a.id) as integer) as rank,
					u.id as user_id, u.name, a.correct, u.id = ? as me
				from study_group_sittings t join attempts a on a.id = t.attempt_id join users u on u.id = t.user_id
				where t.study_group_practice_id = ? and a.submitted_at is not null and u.blocked_at is null
			) places where me or rank <= least(3, greatest(1, ? - 1)) order by rank`, userID, list[i].ID, list[i].Done)
		if err != nil {
			return nil, err
		}
	}

	return list, nil
}

// GroupTaskView is a chapter in this week's plan.
type GroupTaskView struct {
	ID        int64  `json:"id" db:"id"`
	ChapterID int64  `json:"chapter_id" db:"chapter_id"`
	SubjectEn string `json:"subject_en" db:"subject_en"`
	SubjectBn string `json:"subject_bn" db:"subject_bn"`
	Number    int    `json:"number" db:"number"`
	Chapter   string `json:"chapter" db:"chapter"`
	Mine      bool   `json:"mine" db:"mine"`
	// Done is how many members ticked it off.
	Done int `json:"done" db:"done"`
}

func groupTasks(ctx context.Context, userID, groupID int64) ([]GroupTaskView, error) {
	return db.Select[GroupTaskView](ctx, `select t.id, t.chapter_id, s.name_en as subject_en, s.name_bn as subject_bn, c.number,
			`+models.ChapterNameSQL(models.StudyVersion(ctx), "c")+` as chapter,
			exists (select 1 from study_group_ticks k where k.study_group_task_id = t.id and k.user_id = ?) as mine,
			cast((select count(*) from study_group_ticks k join study_group_members m on m.user_id = k.user_id and m.study_group_id = t.study_group_id
				where k.study_group_task_id = t.id) as integer) as done
		from study_group_tasks t join chapters c on c.id = t.chapter_id join subjects s on s.id = c.subject_id
		where t.study_group_id = ? and t.week = ? order by t.id`, userID, groupID, LeagueWeek(date.Now(ctx)))
}

// AddGroupTask puts a chapter in this week's plan.
func AddGroupTask(ctx context.Context, group *models.StudyGroup, chapterID int64) error {
	now := date.Now(ctx)
	week := LeagueWeek(now)
	n, err := model.Query[models.StudyGroupTask]().WhereEq("study_group_id", group.ID).WhereEq("week", week).Count(ctx)
	if err != nil {
		return err
	}
	if n >= groupTasksMost {
		return ErrGroupTasks
	}
	_, err = db.Table("study_group_tasks").InsertOrIgnore(ctx, db.Values{
		"study_group_id": group.ID, "chapter_id": chapterID, "week": week, "created_at": now, "updated_at": now,
	})

	return err
}

// TickGroupTask marks a chapter of the plan done for one member, or not done again.
func TickGroupTask(ctx context.Context, userID, taskID int64, done bool) error {
	if !done {
		_, err := db.Table("study_group_ticks").WhereEq("study_group_task_id", taskID).WhereEq("user_id", userID).Delete(ctx)
		return err
	}
	now := date.Now(ctx)
	_, err := db.Table("study_group_ticks").InsertOrIgnore(ctx, db.Values{
		"study_group_task_id": taskID, "user_id": userID, "created_at": now, "updated_at": now,
	})

	return err
}

// WeakChapter is a chapter the group gets wrong often, without a word on who.
type WeakChapter struct {
	ChapterID int64  `json:"chapter_id" db:"chapter_id"`
	SubjectID int64  `json:"subject_id" db:"subject_id"`
	SubjectEn string `json:"subject_en" db:"subject_en"`
	SubjectBn string `json:"subject_bn" db:"subject_bn"`
	Chapter   string `json:"chapter" db:"chapter"`
	// Wrong is the percent of answers that were wrong.
	Wrong int `json:"wrong" db:"wrong"`
}

func weakChapters(ctx context.Context, groupID int64) ([]WeakChapter, error) {
	return db.Select[WeakChapter](ctx, `with answers as (
			select q.chapter_id, a.user_id, aa.is_correct from study_group_members m join attempts a on a.user_id = m.user_id
			join attempt_answers aa on aa.attempt_id = a.id join questions q on q.id = aa.question_id
			where m.study_group_id = ? and aa.answered_at >= ? and aa.is_correct is not null and (a.submitted_at is not null or a.mode = ?)
		), chapters_wrong as (
			select chapter_id, cast(round(100.0 * count(*) filter (where not is_correct) / count(*)) as integer) as wrong
			from answers group by chapter_id having count(distinct user_id) >= ? and count(*) >= ?
		)
		select w.chapter_id, s.id as subject_id, s.name_en as subject_en, s.name_bn as subject_bn, w.wrong,
			`+models.ChapterNameSQL(models.StudyVersion(ctx), "c")+` as chapter
		from chapters_wrong w join chapters c on c.id = w.chapter_id join subjects s on s.id = c.subject_id
		where w.wrong >= 30 order by w.wrong desc, w.chapter_id limit 3`,
		groupID, date.Now(ctx).AddDate(0, 0, -30), models.Practice, weakPeople, weakAnswers)
}

// AwardGroupBadges gives the group badge, once ever, to every member who earned XP in a week their group reached its goal.
// A group of one has no goal to share.
func AwardGroupBadges(ctx context.Context) error {
	week := LeagueWeek(date.Now(ctx))
	// The week that just ended is counted too, for a goal reached in its last hour.
	for _, from := range []time.Time{week.AddDate(0, 0, -7), week} {
		_, err := db.Exec(ctx, `with earned as (
				select m.study_group_id, m.user_id, sum(x.points) as xp from study_group_members m
				join xp_events x on x.user_id = m.user_id and x.day >= ? and x.day < ? and x.created_at >= m.created_at
				group by m.study_group_id, m.user_id
			), reached as (
				select g.id from study_groups g join earned e on e.study_group_id = g.id where g.banned_at is null
				group by g.id, g.weekly_goal having count(*) >= 2 and sum(e.xp) >= g.weekly_goal
			)
			insert into user_badges (user_id, badge_id, awarded_at)
			select distinct e.user_id, b.id, cast(? as timestamp) from earned e join reached r on r.id = e.study_group_id
				join badges b on b.slug = 'group-goal' where e.xp > 0
			on conflict (user_id, badge_id) do nothing`, from, from.AddDate(0, 0, 7), date.Now(ctx).UTC())
		if err != nil {
			return fmt.Errorf("award group badges: %w", err)
		}
	}

	return nil
}

// SendGroupSummaries tells members on Friday what their group earned this week. Groups where nobody studied, and groups of
// one, hear nothing.
func SendGroupSummaries(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil || !cfg.Groups.On {
		return err
	}
	week := LeagueWeek(date.Now(ctx))
	groups, err := db.Select[struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
		Goal int    `db:"weekly_goal"`
		XP   int    `db:"xp"`
	}](ctx, `select g.id, g.name, g.weekly_goal, cast(sum(x.points) as integer) as xp from study_groups g
		join study_group_members m on m.study_group_id = g.id join xp_events x on x.user_id = m.user_id and x.day >= ?
		where g.banned_at is null and (select count(*) from study_group_members n where n.study_group_id = g.id) >= 2
		group by g.id, g.name, g.weekly_goal having sum(x.points) > 0 order by g.id`, week)
	if err != nil {
		return err
	}
	for _, g := range groups {
		n := Note{
			TitleEn: g.Name + ": this week", TitleBn: g.Name + ": এই সপ্তাহ", Dedupe: fmt.Sprintf("group-week:%d:%s", g.ID, week.Format(time.DateOnly)),
			BodyEn: fmt.Sprintf("Your group earned %d XP together. %d more reaches the goal of %d.", g.XP, g.Goal-g.XP, g.Goal),
			BodyBn: fmt.Sprintf("তোমার গ্রুপ একসাথে %d XP পেয়েছে। %d XP-এর লক্ষ্যে পৌঁছাতে আর %d বাকি।", g.XP, g.Goal, g.Goal-g.XP),
		}
		if g.XP >= g.Goal {
			n.BodyEn = fmt.Sprintf("Your group earned %d XP and reached its goal. Next week's goal is %d.", g.XP, g.Goal)
			n.BodyBn = fmt.Sprintf("তোমার গ্রুপ %d XP পেয়ে লক্ষ্যে পৌঁছেছে। আগামী সপ্তাহের লক্ষ্য %d।", g.XP, g.Goal)
		}
		if err := notifyGroup(ctx, &models.StudyGroup{ID: g.ID}, 0, n); err != nil {
			return err
		}
	}

	return nil
}

// OpenGroupBattle opens a live battle whose host can invite the whole group.
func OpenGroupBattle(ctx context.Context, host *models.User, group *models.StudyGroup, subjectID int64) (*models.Battle, error) {
	battle, err := CreateBattle(ctx, host, subjectID)
	if err != nil {
		return nil, err
	}

	return battle, model.Update(ctx, battle, db.Values{"study_group_id": group.ID})
}

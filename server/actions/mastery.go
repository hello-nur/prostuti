package actions

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// masteryWindow is how many of the latest answers the accuracy is taken over, so old mistakes stop counting.
const masteryWindow = 30

type answerMark struct {
	TopicID    *int64     `db:"topic_id"`
	IsCorrect  bool       `db:"is_correct"`
	AnsweredAt *time.Time `db:"answered_at"`
}

// RefreshMastery works out the student's level again in each chapter given, and in its topics, from every answer that
// counts: practice at once, mocks and exams once submitted. Each new level reached pays XPLevel once.
func RefreshMastery(ctx context.Context, userID int64, chapterIDs []int64) error {
	if len(chapterIDs) == 0 {
		return nil
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	today := Today(ctx)

	for _, chapterID := range uniq(chapterIDs) {
		marks, err := db.Select[answerMark](ctx, `select q.topic_id, aa.is_correct, aa.answered_at
			from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
			where a.user_id = ? and q.chapter_id = ? and aa.is_correct is not null
				and (a.mode not in (?, ?, ?, ?) or a.submitted_at is not null)
			order by aa.answered_at desc nulls last, aa.id desc`, userID, chapterID, models.Mock, models.ExamMode, models.Placement, models.BattleMode)
		if err != nil {
			return fmt.Errorf("load answers for mastery: %w", err)
		}
		if len(marks) == 0 {
			continue
		}
		byTopic := map[int64][]answerMark{}
		for _, m := range marks {
			if m.TopicID != nil {
				byTopic[*m.TopicID] = append(byTopic[*m.TopicID], m)
			}
		}

		if err := saveMastery(ctx, cfg.Study, userID, chapterID, nil, marks, today); err != nil {
			return err
		}
		for topicID, list := range byTopic {
			if err := saveMastery(ctx, cfg.Study, userID, chapterID, &topicID, list, today); err != nil {
				return err
			}
		}
	}

	return nil
}

func uniq(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := ids[:0:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}

	return out
}

// saveMastery stores one chapter's or topic's standing from its answers, newest first.
func saveMastery(ctx context.Context, rules settings.Study, userID, chapterID int64, topicID *int64, marks []answerMark, today time.Time) error {
	m := models.Mastery{UserID: userID, ChapterID: chapterID, TopicID: topicID, Answered: len(marks)}
	days := map[time.Time]bool{}
	recentRight := 0
	for i, a := range marks {
		if a.IsCorrect {
			m.Correct++
			if i < masteryWindow {
				recentRight++
			}
		}
		if a.AnsweredAt != nil {
			day := DayOf(*a.AnsweredAt)
			days[day] = true
			if m.LastOn == nil || day.After(*m.LastOn) {
				m.LastOn = &day
			}
		}
	}
	m.Days = len(days)
	m.Accuracy = math.Round(float64(recentRight)/float64(min(len(marks), masteryWindow))*1000) / 10
	m.Score = Decayed(rules, m.Accuracy, m.LastOn, today)
	m.Level = LevelFor(rules, m)

	now := date.Now(ctx)
	_, err := db.Exec(ctx, `insert into mastery (user_id, chapter_id, topic_id, answered, correct, accuracy, score, days, level, last_on, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict (user_id, chapter_id, topic_id) do update set answered = excluded.answered, correct = excluded.correct,
			accuracy = excluded.accuracy, score = excluded.score, days = excluded.days, level = excluded.level,
			last_on = excluded.last_on, updated_at = excluded.updated_at`,
		userID, chapterID, topicID, m.Answered, m.Correct, m.Accuracy, m.Score, m.Days, m.Level, m.LastOn, now, now)
	if err != nil {
		return fmt.Errorf("save mastery: %w", err)
	}
	if topicID != nil {
		return nil
	}

	for level := models.Started; level <= m.Level; level++ {
		ref := "level:" + strconv.FormatInt(chapterID, 10) + ":" + strconv.Itoa(level)
		if err := awardLevel(ctx, userID, ref, rules.XPLevel, today); err != nil {
			return err
		}
	}

	return nil
}

// awardLevel pays XPLevel for a level reached. The event is kept even when the admin pays nothing for levels, because
// the success dashboard counts chapters moved to Strong and Mastered from it.
func awardLevel(ctx context.Context, userID int64, ref string, points int, day time.Time) error {
	if points > 0 {
		return AwardXP(ctx, userID, models.XPLevel, ref, points, day)
	}
	_, err := db.Table("xp_events").InsertOrIgnore(ctx, db.Values{
		"user_id": userID, "kind": models.XPLevel, "ref": ref, "points": 0, "day": day, "created_at": date.Now(ctx),
	})
	if err != nil {
		return fmt.Errorf("record level: %w", err)
	}

	return nil
}

// Decayed is the score after a chapter is left alone: DecayPerWeek points for each week, or part, past DecayAfterDays.
func Decayed(rules settings.Study, accuracy float64, lastOn *time.Time, today time.Time) float64 {
	if lastOn == nil || rules.DecayPerWeek <= 0 {
		return accuracy
	}
	idle := daysBetween(*lastOn, today) - rules.DecayAfterDays
	if idle <= 0 {
		return accuracy
	}
	weeks := (idle + 6) / 7

	return math.Max(0, accuracy-float64(weeks*rules.DecayPerWeek))
}

// LevelFor names the level a standing earns under the admin's thresholds.
func LevelFor(rules settings.Study, m models.Mastery) int {
	enough := m.Answered >= max(rules.MasteryAnswers, 1)
	switch {
	case enough && m.Score >= float64(rules.MasteredScore) && m.Days >= max(rules.MasteryDays, 1):
		return models.Mastered
	case enough && m.Score >= float64(rules.StrongScore):
		return models.Strong
	case m.Answered >= max(rules.PractisedAfter, 1):
		return models.Practised
	case m.Answered > 0:
		return models.Started
	}

	return models.NotStarted
}

// DecayMastery lowers the scores of chapters and topics left alone too long, and their levels with them. It runs nightly.
func DecayMastery(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	rules := cfg.Study
	today := Today(ctx)
	stale, err := model.Query[models.Mastery]().Where("last_on", "<", today.AddDate(0, 0, -rules.DecayAfterDays)).
		WhereGt("score", 0).OrderBy("id").Limit(20000).Get(ctx)
	if err != nil {
		return err
	}
	for _, m := range stale {
		next := m
		next.Score = Decayed(rules, m.Accuracy, m.LastOn, today)
		if err := model.Update(ctx, &m, db.Values{"score": next.Score, "level": LevelFor(rules, next)}); err != nil {
			return err
		}
	}

	return nil
}

// attemptChapters lists the chapters an attempt's answered questions come from.
func attemptChapters(ctx context.Context, attemptID int64) ([]int64, error) {
	return db.Select[int64](ctx, `select distinct q.chapter_id from attempt_answers aa join questions q on q.id = aa.question_id
		where aa.attempt_id = ? and aa.is_correct is not null`, attemptID)
}

// RefreshAttemptMastery refreshes the levels of every chapter an attempt touched.
func RefreshAttemptMastery(ctx context.Context, attemptID int64, userID int64) error {
	chapters, err := attemptChapters(ctx, attemptID)
	if err != nil {
		return err
	}

	return RefreshMastery(ctx, userID, chapters)
}

// ChapterLevels is the student's level per chapter, for the subject map.
func ChapterLevels(ctx context.Context, userID int64, chapterIDs []int64) (map[int64]models.Mastery, error) {
	out := map[int64]models.Mastery{}
	if len(chapterIDs) == 0 {
		return out, nil
	}
	rows, err := model.Query[models.Mastery]().WhereEq("user_id", userID).WhereIn("chapter_id", chapterIDs).WhereNull("topic_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range rows {
		out[m.ChapterID] = m
	}

	return out, nil
}

// SubjectMastery counts a student's chapters at each level in one subject of their group.
type SubjectMastery struct {
	SubjectID int64  `json:"subject_id"`
	Slug      string `json:"slug"`
	NameEn    string `json:"name_en"`
	NameBn    string `json:"name_bn"`
	Chapters  int    `json:"chapters"`
	Strong    int    `json:"strong"`
	Mastered  int    `json:"mastered"`
}

// MasteryBySubject counts strong and mastered chapters in each subject of the student's group, in syllabus order.
func MasteryBySubject(ctx context.Context, user *models.User) ([]SubjectMastery, error) {
	return db.Select[SubjectMastery](ctx, `select s.id as subject_id, s.slug, s.name_en, s.name_bn,
			cast(count(c.id) as integer) as chapters,
			cast(count(m.id) filter (where m.level = ?) as integer) as strong,
			cast(count(m.id) filter (where m.level = ?) as integer) as mastered
		from subject_track st join tracks t on t.id = st.track_id join subjects s on s.id = st.subject_id
		join chapters c on c.subject_id = s.id
		left join mastery m on m.chapter_id = c.id and m.user_id = ? and m.topic_id is null
		where t.slug = ?
		group by s.id, s.slug, s.name_en, s.name_bn, st.sort order by st.sort`, models.Strong, models.Mastered, user.ID, user.TrackSlug())
}

package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// QuestWindow is the period a quest counts in right now: its key and the moments it starts and ends. ok is false for a
// season that has not started or has ended.
func QuestWindow(q models.Quest, now time.Time) (key string, from, to time.Time, ok bool) {
	local := now.In(Dhaka)
	switch q.Period {
	case models.PeriodDay:
		from = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Dhaka)
		return from.Format(time.DateOnly), from, from.AddDate(0, 0, 1), true
	case models.PeriodWeek:
		from = WeekStart(now)
		return "w" + from.Format(time.DateOnly), from, from.AddDate(0, 0, 7), true
	}

	from, to = time.Time{}, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	if q.StartsOn != nil {
		from = time.Date(q.StartsOn.Year(), q.StartsOn.Month(), q.StartsOn.Day(), 0, 0, 0, 0, Dhaka)
	}
	if q.EndsOn != nil {
		to = time.Date(q.EndsOn.Year(), q.EndsOn.Month(), q.EndsOn.Day(), 0, 0, 0, 0, Dhaka).AddDate(0, 0, 1)
	}

	return "season", from, to, !now.Before(from) && now.Before(to)
}

// questCount measures a student's progress toward a quest's goal within its window, from the study records the app and
// the website already keep: answers, submitted mocks, mastery levels and the streak.
func questCount(ctx context.Context, q models.Quest, userID int64, from, to time.Time) (int, error) {
	switch q.Goal {
	case models.GoalAnswers:
		query := db.Table("attempt_answers").Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
			WhereEq("attempts.user_id", userID).WhereGe("attempt_answers.answered_at", from).WhereLt("attempt_answers.answered_at", to)
		if q.ChapterID != nil || q.SubjectID != nil {
			query = query.Join("questions", "questions.id", "=", "attempt_answers.question_id")
			if q.ChapterID != nil {
				query = query.WhereEq("questions.chapter_id", *q.ChapterID)
			}
			if q.SubjectID != nil {
				query = query.WhereEq("questions.subject_id", *q.SubjectID)
			}
		}
		n, err := query.Count(ctx)
		return int(n), err
	case models.GoalMocks:
		n, err := model.Query[models.Attempt]().WhereEq("user_id", userID).WhereIn("mode", []models.AttemptMode{models.Mock, models.ExamMode}).
			WhereGe("submitted_at", from).WhereLt("submitted_at", to).Count(ctx)
		return int(n), err
	case models.GoalMastered:
		query := model.Query[models.Mastery]().WhereEq("user_id", userID).WhereNull("topic_id").WhereGe("level", models.Mastered)
		if q.ChapterID != nil {
			query = query.WhereEq("chapter_id", *q.ChapterID)
		}
		if q.SubjectID != nil {
			query = query.WhereIn("chapter_id", model.Query[models.Chapter]().WhereEq("subject_id", *q.SubjectID).Select("id"))
		}
		n, err := query.Count(ctx)
		return int(n), err
	case models.GoalStreak:
		s, err := StreakOf(ctx, userID)
		return s.Current, err
	}

	return 0, fmt.Errorf("unknown quest goal %q", q.Goal)
}

// QuestState is one quest as a student sees it now.
type QuestState struct {
	models.Quest
	Progress  int        `json:"progress"`
	Completed *time.Time `json:"completed_at"`
	EndsAt    *time.Time `json:"ends_at"`
}

// CheckQuests brings a student's progress on every running quest up to date. A quest reached for the first time in its
// period pays its XP once and awards its badge once ever, so checking again after every answer is safe.
func CheckQuests(ctx context.Context, userID int64) ([]QuestState, error) {
	quests, err := model.Query[models.Quest]().With("badge", "chapter").WhereEq("active", true).OrderBy("period").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	saved, err := model.Query[models.QuestProgress]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string]models.QuestProgress{}
	for _, p := range saved {
		known[fmt.Sprintf("%d:%s", p.QuestID, p.PeriodKey)] = p
	}
	out := []QuestState{}
	for _, q := range quests {
		key, from, to, ok := QuestWindow(q, now)
		if !ok {
			continue
		}
		count, err := questCount(ctx, q, userID, from, to)
		if err != nil {
			return nil, err
		}
		state := QuestState{Quest: q, Progress: min(count, q.Target)}
		if q.Period != models.PeriodSeason || q.EndsOn != nil {
			state.EndsAt = &to
		}
		if p, ok := known[fmt.Sprintf("%d:%s", q.ID, key)]; ok && p.Progress == state.Progress && (p.CompletedAt != nil || count < q.Target) {
			state.Completed = p.CompletedAt
			out = append(out, state)
			continue
		}
		if AdminBehind(ctx) != nil {
			out = append(out, state)
			continue
		}

		if _, err := db.Table("quest_progress").Upsert(ctx, []db.Values{{
			"quest_id": q.ID, "user_id": userID, "period_key": key, "progress": state.Progress, "created_at": now, "updated_at": now,
		}}, []string{"quest_id", "user_id", "period_key"}, []string{"progress", "updated_at"}); err != nil {
			return nil, fmt.Errorf("save quest progress: %w", err)
		}
		if count >= q.Target {
			if err := completeQuest(ctx, q, userID, key, now); err != nil {
				return nil, err
			}
		}
		progress, err := model.Query[models.QuestProgress]().WhereEq("quest_id", q.ID).WhereEq("user_id", userID).WhereEq("period_key", key).First(ctx)
		if err != nil {
			return nil, err
		}
		state.Completed = progress.CompletedAt
		out = append(out, state)
	}

	return out, nil
}

func completeQuest(ctx context.Context, q models.Quest, userID int64, key string, now time.Time) error {
	done, err := db.Table("quest_progress").WhereEq("quest_id", q.ID).WhereEq("user_id", userID).WhereEq("period_key", key).
		WhereNull("completed_at").Update(ctx, db.Values{"completed_at": now})
	if err != nil || done == 0 {
		return err
	}
	if err := AwardXP(ctx, userID, models.XPQuest, fmt.Sprintf("%d:%s", q.ID, key), q.XP, Today(ctx)); err != nil {
		return err
	}
	if q.BadgeID == nil {
		return nil
	}
	_, err = db.Table("user_badges").InsertOrIgnore(ctx, db.Values{"user_id": userID, "badge_id": *q.BadgeID, "quest_id": q.ID, "awarded_at": now})

	return err
}

// BadgesOf lists the badges a student earned, newest first.
func BadgesOf(ctx context.Context, userID int64) ([]models.UserBadge, error) {
	return model.Query[models.UserBadge]().With("badge").WhereEq("user_id", userID).OrderByDesc("awarded_at").Get(ctx)
}

// Share card kinds.
const (
	CardStreak   = "streak"
	CardMastered = "mastered"
	CardBadge    = "badge"
)

// ShareCard is an achievement a student may share as a picture. URL is filled in by the handler, signed so the
// picture opens without signing in.
type ShareCard struct {
	Kind    string `json:"kind"`
	Ref     int64  `json:"ref"`
	TitleEn string `json:"title_en"`
	TitleBn string `json:"title_bn"`
	URL     string `json:"url"`
}

// ShareCardsOf lists what a student can share: their best streak once it reaches a week, chapters they mastered and
// badges they earned.
func ShareCardsOf(ctx context.Context, userID int64) ([]ShareCard, error) {
	cards := []ShareCard{}
	streak, err := StreakOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	if streak.Best >= 7 {
		cards = append(cards, ShareCard{Kind: CardStreak, Ref: int64(streak.Best),
			TitleEn: fmt.Sprintf("%d-day streak", streak.Best), TitleBn: fmt.Sprintf("%d দিনের ধারা", streak.Best)})
	}

	type mastered struct {
		ID      int64  `db:"id"`
		Number  int    `db:"number"`
		Subject string `db:"subject"`
		Bn      string `db:"subject_bn"`
	}
	chapters, err := db.Select[mastered](ctx, `select c.id, c.number, s.name_en as subject, s.name_bn as subject_bn
		from mastery m join chapters c on c.id = m.chapter_id join subjects s on s.id = c.subject_id
		where m.user_id = ? and m.topic_id is null and m.level >= ? order by m.updated_at desc limit 20`, userID, models.Mastered)
	if err != nil {
		return nil, err
	}
	for _, c := range chapters {
		cards = append(cards, ShareCard{Kind: CardMastered, Ref: c.ID,
			TitleEn: fmt.Sprintf("%s chapter %d mastered", c.Subject, c.Number), TitleBn: fmt.Sprintf("%s অধ্যায় %d আয়ত্ত", c.Bn, c.Number)})
	}

	badges, err := BadgesOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, b := range badges {
		cards = append(cards, ShareCard{Kind: CardBadge, Ref: b.BadgeID, TitleEn: b.Badge.NameEn, TitleBn: b.Badge.NameBn})
	}

	return cards, nil
}

// ShareCardText is what a card says, or ok false when the student has not earned it.
func ShareCardText(ctx context.Context, userID int64, kind string, ref int64) (headline, detail string, ok bool, err error) {
	cards, err := ShareCardsOf(ctx, userID)
	if err != nil {
		return "", "", false, err
	}
	for _, c := range cards {
		if c.Kind != kind || (c.Ref != ref && kind != CardStreak) || (kind == CardStreak && ref > c.Ref) {
			continue
		}
		switch kind {
		case CardStreak:
			return fmt.Sprintf("%d-day streak", ref), fmt.Sprintf(SiteName(ctx).En("Practised on Prostuti")+" %d days in a row", ref), true, nil
		case CardMastered:
			return c.TitleEn, "Every topic practised until it stuck", true, nil
		default:
			badge, err := model.Find[models.Badge](ctx, ref)
			if err != nil {
				return "", "", false, err
			}
			detail := SiteName(ctx).En("Badge earned on Prostuti")
			if badge.DescriptionEn != nil && *badge.DescriptionEn != "" {
				detail = *badge.DescriptionEn
			}
			return badge.NameEn, detail, true, nil
		}
	}

	return "", "", false, nil
}

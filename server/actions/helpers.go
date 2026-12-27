package actions

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/settings"
)

// awardHelp pays the writer of a comment that the asker picked as the best answer. One post pays once, one asker pays the
// same helper once a day, and a helper is paid for some answers a day, so friends cannot pass points back and forth. It
// runs inside the transaction that holds the post.
func awardHelp(ctx context.Context, post, comment *models.StudyGroupPost) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	h := cfg.Plans.Helpers
	if !h.On || h.XP <= 0 || comment.UserID == post.UserID || comment.Kind != models.GroupText {
		return nil
	}
	if _, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext('help'), cast(? as integer))`, comment.UserID); err != nil {
		return err
	}
	// The ref keeps who asked, because the post may be deleted later.
	ref := fmt.Sprintf("help:%d:", post.ID)
	asker := strconv.FormatInt(post.UserID, 10)
	today := Today(ctx)
	paid, err := db.SelectOne[bool](ctx, `select exists (select 1 from xp_events where kind = ? and ref like ?)
		or exists (select 1 from xp_events where kind = ? and user_id = ? and day = ? and ref like ?)
		or (select count(*) from xp_events where kind = ? and user_id = ? and day = ?) >= ?`,
		models.XPHelp, ref+"%", models.XPHelp, comment.UserID, today, "help:%:"+asker,
		models.XPHelp, comment.UserID, today, h.PerDay)
	if err != nil || paid {
		return err
	}
	if err := AwardXP(ctx, comment.UserID, models.XPHelp, ref+asker, h.XP, today); err != nil {
		return err
	}

	return Notify(ctx, []int64{comment.UserID}, Note{
		Kind: models.NoteSocial, URL: fmt.Sprintf("/groups/%d", post.StudyGroupID), Dedupe: fmt.Sprintf("help:%d", post.ID),
		TitleEn: fmt.Sprintf("Your answer helped: +%d XP", h.XP), TitleBn: fmt.Sprintf("তোমার উত্তর কাজে লেগেছে: +%s XP", toBanglaDigits.Replace(strconv.Itoa(h.XP))),
		BodyEn: "It was picked as the best answer in your study group.", BodyBn: "স্টাডি গ্রুপে তোমার উত্তরটি সেরা উত্তর হয়েছে।",
	})
}

// HelpsThisWeek counts a student's paid best answers since Saturday.
func HelpsThisWeek(ctx context.Context, userID int64) (int, error) {
	return db.SelectOne[int](ctx, `select cast(count(*) as integer) from xp_events where kind = ? and user_id = ? and day >= ?`,
		models.XPHelp, userID, LeagueWeek(date.Now(ctx)))
}

// RewardHelpers gives the best helpers of the week that just ended free Plus days and a badge. It runs after midnight on
// Saturday, and running it again gives nothing twice.
func RewardHelpers(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	h := cfg.Plans.Helpers
	if !h.On || !cfg.Plans.Student.On || h.WeeklyTop <= 0 || h.WeeklyDays <= 0 {
		return nil
	}
	to := LeagueWeek(date.Now(ctx))
	from := to.AddDate(0, 0, -7)
	// Students with the same number of answers get the same reward, however many share the last place.
	winners, err := db.Select[int64](ctx, `select user_id from (
			select x.user_id, rank() over (order by count(*) desc) as place from xp_events x
			join users u on u.id = x.user_id join students s on s.user_id = u.id
			where x.kind = ? and x.day >= ? and x.day < ? and u.blocked_at is null and u.role = ? and s.level <> ?
			group by x.user_id having count(*) >= ?
		) t where place <= ? order by place, user_id`,
		models.XPHelp, from, to, models.StudentRole, YoungLevel, max(h.WeeklyMin, 1), h.WeeklyTop)
	if err != nil {
		return fmt.Errorf("find top helpers: %w", err)
	}
	for _, id := range winners {
		week := from.Format(time.DateOnly)
		ends, added, err := AddPlanDays(ctx, NewPlanDays{
			UserID: id, Plan: settings.StudentPlan, Days: h.WeeklyDays, Source: models.DaysHelper, Ref: fmt.Sprintf("helper:%s:%d", week, id),
		})
		if err != nil {
			return err
		}
		if !added {
			continue
		}
		now := date.Now(ctx)
		if _, err := db.Exec(ctx, `insert into user_badges (user_id, badge_id, awarded_at)
			select ?, id, cast(? as timestamp) from badges where slug = 'top-helper' on conflict (user_id, badge_id) do nothing`, id, now.UTC()); err != nil {
			return err
		}
		if err := Notify(ctx, []int64{id}, Note{
			Kind: models.NoteAccount, URL: PlanPage(settings.StudentPlan), Dedupe: "helper:" + week,
			TitleEn: fmt.Sprintf("You won %d free days of Plus", h.WeeklyDays),
			TitleBn: fmt.Sprintf("তুমি প্লাসের %s দিন ফ্রি পেয়েছ", toBanglaDigits.Replace(strconv.Itoa(h.WeeklyDays))),
			BodyEn:  "You were among last week's best helpers in study groups. Plus is on until " + dayEn(ends) + ".",
			BodyBn:  "গত সপ্তাহে স্টাডি গ্রুপের সেরা সাহায্যকারীদের একজন ছিলে তুমি। প্লাস চলবে " + dayBn(ends) + " পর্যন্ত।",
		}); err != nil {
			return err
		}
	}

	return nil
}

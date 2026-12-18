package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("flag-question-stats", actions.FlagQuestionStats).DailyAt("03:00")
	// Bangladesh is UTC+6: 18:30 UTC is half past midnight there, so a new day's decay is in before students wake.
	s.Call("mastery-decay", actions.DecayMastery).DailyAt("18:30").WithoutOverlapping()
	s.Call("quality-sample", actions.DrawQualitySampleTask).MonthlyOn(1, "01:00").WithoutOverlapping()
	s.Call("error-alerts", actions.SendErrorAlerts).EveryFiveMinutes().WithoutOverlapping()
}

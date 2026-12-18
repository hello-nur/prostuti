package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("flag-question-stats", actions.FlagQuestionStats).DailyAt("03:00")
	s.Call("quality-sample", actions.DrawQualitySampleTask).MonthlyOn(1, "01:00").WithoutOverlapping()
	s.Call("error-alerts", actions.SendErrorAlerts).EveryFiveMinutes().WithoutOverlapping()
}

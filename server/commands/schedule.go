package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("flag-question-stats", actions.FlagQuestionStats).DailyAt("03:00")
}

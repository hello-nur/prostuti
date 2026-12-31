package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/actions"
	"app/arrivals"
	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// Question statistics, flags for reviewers and students' abilities, for adaptive Daily Doses.
	s.Call("adaptive-estimates", actions.AdaptiveNightly).DailyAt("03:00").WithoutOverlapping()
	// Bangladesh is UTC+6: 18:30 UTC is half past midnight there, so a new day's decay is in before students wake.
	s.Call("mastery-decay", actions.DecayMastery).DailyAt("18:30").WithoutOverlapping()
	// 18:45 UTC is quarter to one in Bangladesh: the day just ended is complete, and decay has run.
	s.Call("success-metrics", actions.RecordMetrics).DailyAt("18:45").WithoutOverlapping()
	// Saturday 03:00 UTC is nine in the morning in Bangladesh, after the league week has turned over.
	s.Call("parent-summaries", actions.SendParentSummaries).WeeklyOn(time.Saturday, "03:00").WithoutOverlapping()
	s.Call("account-deletions", actions.DeleteRequestedAccounts).Hourly().WithoutOverlapping()
	s.Call("page-visit-sweep", actions.SweepVisits).Hourly().WithoutOverlapping()
	s.Call("quality-sample", actions.DrawQualitySampleTask).MonthlyOn(1, "01:00").WithoutOverlapping()
	// Friday 18:05 UTC is five past midnight on Saturday in Bangladesh, when the league week turns over.
	s.Call("league-week", actions.CloseLeagueWeeks).WeeklyOn(time.Friday, "18:05").WithoutOverlapping()
	// Ten minutes later: free Plus days for the best helpers of the week that ended.
	s.Call("top-helpers", actions.RewardHelpers).WeeklyOn(time.Friday, "18:15").WithoutOverlapping()
	// Ten in the morning in Bangladesh.
	s.Call("plan-reminders", actions.RemindPlans).DailyAt("04:00").WithoutOverlapping()
	s.Call("late-payments", actions.TellLatePayments).Hourly().WithoutOverlapping()
	s.Call("group-badges", actions.AwardGroupBadges).Hourly().WithoutOverlapping()
	// Friday 12:00 UTC is six in the evening in Bangladesh, the last hours of the study week.
	s.Call("group-summaries", actions.SendGroupSummaries).WeeklyOn(time.Friday, "12:00").WithoutOverlapping()
	// Chat photos, files and messages go soon after their time is over; nobody can open them from that moment on.
	s.Call("chat-sweep", actions.SweepChats).EveryFiveMinutes().WithoutOverlapping()
	s.Call("group-file-sweep", actions.SweepGroupFiles).EveryFiveMinutes().WithoutOverlapping()
	s.Call("error-alerts", actions.SendErrorAlerts).EveryFiveMinutes().WithoutOverlapping()
	// Chapters of the subjects switched on in Admin → Question pools get new questions before students run out.
	s.Call("question-pools", jobs.TopUpPools).EveryTenMinutes().WithoutOverlapping()
	// Questions of uploaded packs that students get only once the AI agrees with their answer.
	s.Call("question-packs", jobs.QueuePackChecks).EveryTenMinutes().WithoutOverlapping()
	// Questions staff sent to the AI to have wrong answers fixed.
	s.Call("answer-checks", jobs.QueueAnswerChecks).EveryTenMinutes().WithoutOverlapping()
	// Questions that staff published all at once go on when the server stopped halfway.
	s.Call("question-publishes", jobs.QueuePublishes).EveryFiveMinutes().WithoutOverlapping()
	// Questions of packs that students got wrong get an explanation.
	s.Call("pack-explanations", jobs.QueuePackExplanations).EveryTenMinutes().WithoutOverlapping()
	// Textbooks that staff put on the server are cut into single pages for the reader.
	s.Call("book-pages", jobs.QueueCutBooks).EveryFiveMinutes().WithoutOverlapping()
	// Lessons that staff asked the AI for go on when the server stopped halfway.
	s.Call("lesson-drafts", jobs.QueueLessons).EveryTenMinutes().WithoutOverlapping()
	// New notices, routines and question papers on the education boards' and NCTB's own sites.
	s.Call("official-items", actions.CollectOfficial).EveryThreeHours().WithoutOverlapping()
	// New and changed public pages, for Bing and the search engines it shares with.
	s.Call("announce-pages", arrivals.AnnouncePages).Hourly().WithoutOverlapping()
	// Campaigns that are due, daily reminders, then push and email for every message whose quiet hours are over.
	s.Call("notifications", actions.NotificationsTick).EveryMinute().WithoutOverlapping()
}

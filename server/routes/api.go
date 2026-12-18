package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/api"
	"app/handlers/pushsubscriptions"
)

// API serves the Android app under /api/v1.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", api.Version(laravel.Version))
	route.Post("/client-errors", api.ClientError).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-client-errors"))
	route.Get("/help", api.Help).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-help"))
	route.Get("/catalog", api.Catalog).Middleware(middleware.ThrottlePerMinute(30))
	route.Get("/questions", api.Questions).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-questions"))
	route.Post("/reports", api.Report).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-reports"))
	// The app checks every subject of the student's group in one sync, and many students share a mobile network address.
	route.Get("/packs/{subject}", api.Pack).Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-packs"))

	route.Post("/auth/google", api.GoogleLogin).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-google"))
	route.Post("/auth/otp", api.SendCode).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-otp"))
	route.Post("/auth/otp/verify", api.VerifyCode).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-otp-verify"))

	route.Middleware(auth.Via(api.User), middleware.ThrottlePerMinute(120).WithBucket("api-user")).Group(func(route *routing.Router) {
		route.Delete("/auth/token", api.Logout)
		route.Get("/me", api.Me)
		route.Put("/me", api.UpdateMe)
		route.Get("/attempts", api.Attempts)
		route.Post("/attempts", api.StartAttempt).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-attempts"))
		route.Get("/attempts/{attempt}", api.Attempt)
		route.Put("/attempts/{attempt}/answers/{question}", api.Answer)
		route.Post("/attempts/{attempt}/submission", api.Submit)
		route.Post("/attempts/{attempt}/exits", api.Exit).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-attempt-exits"))
		route.Get("/board-questions", api.BoardQuestions)
		route.Get("/creative-questions", api.CreativeQuestions)
		route.Post("/creative-questions/{question}/answers", api.StartCQAnswer).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-cq-answers"))
		route.Get("/cq-answers/{answer}", api.CQAnswer)
		route.Post("/snaps", api.StartSnap).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-snaps"))
		route.Get("/snaps/{snap}", api.Snap)
		route.Get("/bookmarks", api.Bookmarks)
		route.Post("/bookmarks", api.AddBookmark)
		route.Put("/bookmarks/{bookmark}", api.UpdateBookmark)
		route.Delete("/bookmarks/{bookmark}", api.RemoveBookmark)
		route.Post("/ai/questions", api.AIQuestions).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-ai-practice"))
		route.Get("/ai/tutor", api.TutorHistory)
		route.Post("/ai/tutor", api.AskTutor).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-tutor"))
		route.Get("/progress", api.Progress)
		route.Get("/live", api.Live)
		route.Post("/exams/{exam}/start", api.StartExam).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-exam-start"))
		route.Get("/exams/{exam}/leaderboard", api.ExamLeaderboard)
		route.Get("/leaderboard", api.WeeklyLeaderboard)
		route.Get("/quests", api.Quests).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-quests"))
		route.Get("/friends", api.Friends).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-friends"))
		route.Post("/friends", api.AddFriend).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-friend-adds"))
		route.Put("/friends/{friend}", api.AcceptFriend)
		route.Delete("/friends/{friend}", api.RemoveFriend)
		route.Put("/me/findable", api.Findable)
		route.Post("/friend-matches", api.MatchContacts).Middleware(middleware.ThrottlePerMinute(3).WithBucket("api-friend-matches"))
		route.Post("/challenges", api.StartChallenge).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-challenges"))
		route.Get("/challenges/{challenge}", api.Challenge)
		route.Post("/challenges/{challenge}/attempt", api.AcceptChallenge)
		route.Post("/groups", api.CreateGroup).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-groups"))
		route.Post("/groups/join", api.JoinGroup).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-joins"))
		route.Delete("/groups/{group}", api.LeaveGroup)
		route.Post("/groups/{group}/reports", api.ReportGroup).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-group-reports"))
		route.Get("/schools", api.Schools).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-schools"))
		route.Put("/me/school", api.SetSchool)
		route.Get("/school-battle", api.SchoolBattle).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-school-battle"))
		route.Get("/classes", api.Classes).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-classes"))
		route.Post("/classes/join", api.JoinClass).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-class-joins"))
		route.Post("/assignments/{assignment}/attempt", api.StartAssignment).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-assignment-starts"))
		route.Get("/inbox", api.Inbox).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-inbox"))
		route.Post("/inbox/read", api.InboxRead)
		route.Put("/me/notifications", api.NotificationPrefs)
		route.Get("/push-config", api.PushConfig)
		route.Post("/push-subscriptions", pushsubscriptions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-push-subscriptions"))
		route.Delete("/push-subscriptions", pushsubscriptions.Destroy)
		route.Get("/league", api.League).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-league"))
		route.Get("/notices", api.Notices)
		route.Get("/results", api.Results)
		route.Get("/results/{result}/roll/{roll}", api.RollCheck).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-roll-checks"))
		route.Get("/me/results", api.MyResults)
		route.Post("/me/results", api.SaveResult)
		route.Delete("/me/results/{saved}", api.RemoveResult)
		route.Get("/support", api.SupportTickets)
		route.Post("/support", api.OpenSupportTicket).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-support"))
		route.Post("/support/{ticket}/replies", api.ReplyToSupportTicket).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-support-replies"))
		route.Get("/daily", api.Daily).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-daily"))
		route.Post("/daily/{day}/answers", api.DailyAnswers).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-daily-answers"))
		route.Get("/mastery", api.Mastery).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-mastery"))
		route.Get("/routine", api.Routine).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-routine"))
		route.Post("/sync", api.Sync).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-sync"))
	})
}

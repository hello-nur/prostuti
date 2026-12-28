package routes

import (
	"app/handlers/chatfiles"
	"app/handlers/chatmessagereports"
	"app/handlers/chatmessages"
	"app/handlers/chatprivacy"
	"app/handlers/chats"
	"app/handlers/chattyping"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/gate"
	"app/handlers/api"
	"app/handlers/groupbattles"
	"app/handlers/groupclosures"
	"app/handlers/groupcodes"
	"app/handlers/groupfiles"
	"app/handlers/groupinvites"
	"app/handlers/groupleaders"
	"app/handlers/groupmembers"
	"app/handlers/groupmoderators"
	"app/handlers/groupnotifications"
	"app/handlers/grouppostanswers"
	"app/handlers/grouppostapprovals"
	"app/handlers/grouppostpins"
	"app/handlers/grouppostquestions"
	"app/handlers/grouppostreactions"
	"app/handlers/grouppostreports"
	"app/handlers/groupposts"
	"app/handlers/grouppractices"
	"app/handlers/grouprequests"
	"app/handlers/grouptasks"
	"app/handlers/ieltsspeakings"
	"app/handlers/inbox"
	"app/handlers/labtries"
	"app/handlers/parentcodes"
	"app/handlers/paymentmessages"
	"app/handlers/pushsubscriptions"
	"app/handlers/studygroups"
)

// API serves the Android app under /api/v1.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", api.Version(laravel.Version))
	route.Post("/client-errors", api.ClientError).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-client-errors"))
	route.Get("/help", api.Help).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-help"))
	route.Get("/catalog", api.Catalog).Middleware(middleware.ThrottlePerMinute(30))
	route.Get("/lab", api.Lab).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-lab"))
	route.Get("/questions", api.Questions).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-questions"))
	route.Post("/reports", api.Report).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-reports"))
	// The app checks every subject of the student's group in one sync, and many students share a mobile network address.
	route.Get("/packs/{subject}", api.Pack).Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-packs"))

	route.Post("/auth/google", api.GoogleLogin).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-google"))
	route.Post("/auth/otp", api.SendCode).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-otp"))
	route.Post("/auth/otp/verify", api.VerifyCode).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-otp-verify"))

	// A staff phone passes on messages about money that arrived, each signed with the phone's own secret.
	route.Post("/payment-phones/{phone}/messages", paymentmessages.Store).Name("api.payment-phones.messages.store").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-payment-messages"))

	// The link itself says whose file it is, because a picture in the app is asked for without the app's sign-in.
	route.Get("/chat-files/{message}/{user}", chatfiles.ShowSigned).Name("api.chat-files.show").
		Middleware(middleware.ValidateSignature{}, middleware.ThrottlePerMinute(120).WithBucket("api-chat-files"))

	route.Get("/group-files/{file}/{user}", groupfiles.ShowSigned).Name("api.group-files.show").
		Middleware(middleware.ValidateSignature{}, middleware.ThrottlePerMinute(240).WithBucket("api-group-files"))

	route.Middleware(auth.Via(api.User), middleware.ThrottlePerMinute(120).WithBucket("api-user"), gate.Seen{}, gate.Visits{}).Group(func(route *routing.Router) {
		route.Delete("/auth/token", api.Logout)
		route.Get("/me", api.Me)
		route.Get("/parent-code", parentcodes.Show)
		route.Put("/parent-code", parentcodes.Update).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-parent-codes"))
		route.Delete("/guardians/{link}", parentcodes.Destroy)
		route.Get("/parent/children", api.ParentChildren)
		route.Post("/parent/children", api.LinkChild).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-parent-links"))
		route.Put("/me", api.UpdateMe)
		route.Get("/attempts", api.Attempts)
		route.Post("/attempts", api.StartAttempt).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-attempts"))
		route.Get("/attempts/{attempt}", api.Attempt)
		route.Put("/attempts/{attempt}/answers/{question}", api.Answer)
		route.Post("/attempts/{attempt}/submission", api.Submit)
		route.Post("/attempts/{attempt}/exits", api.Exit).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-attempt-exits"))
		route.Get("/board-questions", api.BoardQuestions)
		route.Get("/ask", api.AskBoard)
		route.Post("/ask", api.Ask).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-ask"))
		route.Get("/ask/{question}", api.AskItem)
		route.Get("/creative-questions", api.CreativeQuestions)
		route.Post("/creative-questions/{question}/answers", api.StartCQAnswer).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-cq-answers"))
		route.Get("/cq-answers/{answer}", api.CQAnswer)
		route.Post("/snaps", api.StartSnap).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-snaps"))
		route.Get("/snaps/{snap}", api.Snap)
		route.Get("/ielts-prompts", api.IELTSPrompts)
		route.Post("/ielts-writings", api.StartIELTSWriting).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-ielts-writings"))
		route.Get("/ielts-writings/{writing}", api.IELTSWriting)
		route.Post("/ielts-speakings", api.StartSpeaking).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-ielts-speakings"))
		route.Get("/ielts-speakings/{speaking}", api.Speaking)
		route.Post("/ielts-speakings/{speaking}/answers/{answer}/audio", api.RecordSpeaking).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-ielts-speaking-audio"))
		route.Post("/ielts-speakings/{speaking}/submission", api.SubmitSpeaking).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-ielts-speakings"))
		route.Put("/ielts-speakings/{speaking}/keep", ieltsspeakings.Keep)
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
		route.Delete("/friend-requests/{student}", api.CancelFriendRequest)
		route.Put("/me/findable", api.Findable)
		route.Post("/friend-matches", api.MatchContacts).Middleware(middleware.ThrottlePerMinute(3).WithBucket("api-friend-matches"))
		route.Post("/challenges", api.StartChallenge).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-challenges"))
		route.Get("/challenges/{challenge}", api.Challenge)
		route.Post("/challenges/{challenge}/attempt", api.AcceptChallenge)
		route.Get("/battles", api.Battles).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-battles"))
		route.Post("/battles", api.CreateBattle).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-battle-starts"))
		route.Post("/battles/{battle}/seat", api.JoinBattle).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-battle-joins"))
		route.Get("/battles/{battle}", api.Battle).Middleware(middleware.ThrottlePerMinute(90).WithBucket("api-battle-views"))
		route.Delete("/battles/{battle}", api.LeaveBattle)
		route.Post("/battles/{battle}/start", api.StartBattle)
		route.Post("/battles/{battle}/invites", api.InviteToBattle).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-battle-invites"))
		route.Post("/battles/{battle}/attempt", api.PlayBattle)
		route.Put("/chat-privacy", chatprivacy.Update)
		route.Get("/chats", chats.Index).Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-chat-views"))
		route.Post("/chats", chats.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-chat-starts"))
		route.Get("/chats/{chat}", chats.Show).Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-chat-views"))
		route.Put("/chats/{chat}", chats.Update)
		route.Post("/chats/{chat}/messages", chatmessages.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-chat-messages")).Limits(chatmessages.Limits)
		route.Post("/chats/{chat}/typing", chattyping.Store).Middleware(middleware.ThrottlePerMinute(40).WithBucket("api-chat-typing"))
		route.Put("/chats/{chat}/messages/{message}", chatmessages.Update).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-chat-messages"))
		route.Delete("/chats/{chat}/messages/{message}", chatmessages.Destroy)
		route.Post("/chats/{chat}/messages/{message}/reports", chatmessagereports.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-chat-reports"))
		route.Post("/groups", api.CreateGroup).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-groups"))
		route.Post("/groups/join", api.JoinGroup).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-joins"))
		route.Delete("/groups/{group}", api.LeaveGroup)
		route.Get("/groups/{group}", studygroups.Show).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-group-views"))
		route.Put("/groups/{group}", studygroups.Update)
		route.Post("/groups/{group}/closure", groupclosures.Store)
		route.Post("/groups/{group}/code", groupcodes.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-group-codes"))
		route.Get("/open-groups", api.OpenGroups).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-open-groups"))
		route.Post("/groups/{group}/membership", groupmembers.Enter).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-joins"))
		route.Put("/groups/{group}/agreement", groupmembers.Agree)
		route.Post("/groups/{group}/moderators/{user}", groupmoderators.Store)
		route.Delete("/groups/{group}/moderators/{user}", groupmoderators.Destroy)
		route.Post("/groups/{group}/posts/{post}/approval", grouppostapprovals.Store)
		route.Delete("/groups/{group}/posts/{post}/approval", grouppostapprovals.Destroy)
		route.Put("/groups/{group}/leader", groupleaders.Update)
		route.Post("/groups/{group}/invites", groupinvites.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-group-invites"))
		route.Put("/group-invites/{group}", groupinvites.Update)
		route.Delete("/group-invites/{group}", groupinvites.Destroy)
		route.Put("/groups/{group}/requests/{user}", grouprequests.Update)
		route.Delete("/groups/{group}/requests/{user}", grouprequests.Destroy)
		route.Put("/groups/{group}/members/{user}", groupmembers.Update)
		route.Delete("/groups/{group}/members/{user}", groupmembers.Destroy)
		route.Put("/groups/{group}/notifications", groupnotifications.Update)
		route.Post("/groups/{group}/practices", grouppractices.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-practices"))
		route.Post("/groups/{group}/practices/{practice}/attempt", api.SitGroupPractice).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-group-sittings"))
		route.Post("/groups/{group}/battles", groupbattles.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-battle-starts"))
		route.Post("/groups/{group}/tasks", grouptasks.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-group-tasks"))
		route.Put("/groups/{group}/tasks/{task}", grouptasks.Update)
		route.Delete("/groups/{group}/tasks/{task}", grouptasks.Destroy)
		route.Post("/groups/{group}/posts", groupposts.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-posts")).Limits(groupposts.Limits)
		route.Put("/groups/{group}/posts/{post}", groupposts.Update).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-posts"))
		route.Delete("/groups/{group}/posts/{post}", groupposts.Destroy)
		route.Put("/groups/{group}/posts/{post}/reaction", grouppostreactions.Update).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-group-reactions"))
		route.Put("/groups/{group}/posts/{post}/pin", grouppostpins.Update)
		route.Put("/groups/{group}/posts/{post}/answer", grouppostanswers.Update)
		route.Post("/groups/{group}/posts/{post}/reports", grouppostreports.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-group-post-reports"))
		route.Post("/groups/{group}/posts/{post}/question", grouppostquestions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-group-post-questions"))
		route.Post("/groups/{group}/reports", api.ReportGroup).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-group-reports"))
		route.Post("/users/{user}/reports", api.ReportUser).Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-user-reports"))
		route.Get("/schools", api.Schools).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-schools"))
		route.Put("/me/school", api.SetSchool)
		route.Get("/school-battle", api.SchoolBattle).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-school-battle"))
		route.Get("/classes", api.Classes).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-classes"))
		route.Post("/classes/join", api.JoinClass).Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-class-joins"))
		route.Post("/assignments/{assignment}/attempt", api.StartAssignment).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-assignment-starts"))
		route.Get("/inbox", api.Inbox).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-inbox"))
		route.Post("/inbox/read", api.InboxRead)
		route.Put("/inbox/{message}", inbox.Update)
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
		route.Post("/lab/tries", labtries.Store).Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-lab-tries"))
		route.Get("/mastery", api.Mastery).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-mastery"))
		route.Get("/routine", api.Routine).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-routine"))
		route.Get("/circulars", api.Circulars).Middleware(middleware.ThrottlePerMinute(30).WithBucket("api-circulars"))
		route.Post("/sync", api.Sync).Middleware(middleware.ThrottlePerMinute(20).WithBucket("api-sync"))
	})
}

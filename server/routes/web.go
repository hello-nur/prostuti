package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/gate"
	"app/handlers/accountdeletions"
	"app/handlers/accountexports"
	"app/handlers/admission"
	"app/handlers/aikeytests"
	"app/handlers/aipractice"
	"app/handlers/aiqueue"
	"app/handlers/answers"
	"app/handlers/assignmentattempts"
	"app/handlers/attemptexits"
	"app/handlers/attempts"
	"app/handlers/bank"
	"app/handlers/battleattempts"
	"app/handlers/battleinvites"
	"app/handlers/battleplayers"
	"app/handlers/battles"
	"app/handlers/battlestarts"
	"app/handlers/bell"
	"app/handlers/board"
	"app/handlers/bookmarks"
	"app/handlers/bookpages"
	"app/handlers/bookparts"
	"app/handlers/books"
	"app/handlers/challengeattempts"
	"app/handlers/challenges"
	"app/handlers/childplans"
	"app/handlers/classes"
	"app/handlers/classmembers"
	"app/handlers/contactmessages"
	"app/handlers/cqanswers"
	"app/handlers/creative"
	"app/handlers/currentaffairs"
	"app/handlers/dashboard"
	"app/handlers/devlogins"
	"app/handlers/emailverifications"
	"app/handlers/examcalendar"
	"app/handlers/examplans"
	"app/handlers/exams"
	"app/handlers/examsittings"
	"app/handlers/friendrequests"
	"app/handlers/friends"
	"app/handlers/friendsettings"
	"app/handlers/gettingstarted"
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
	"app/handlers/groupreports"
	"app/handlers/grouprequests"
	"app/handlers/groupsittings"
	"app/handlers/grouptasks"
	"app/handlers/help"
	"app/handlers/home"
	"app/handlers/ieltsspeakings"
	"app/handlers/ieltswritings"
	"app/handlers/inbox"
	"app/handlers/lab"
	"app/handlers/labtries"
	"app/handlers/languages"
	"app/handlers/leaderboard"
	"app/handlers/learn"
	"app/handlers/legal"
	"app/handlers/manifests"
	"app/handlers/mistakes"
	"app/handlers/notices"
	"app/handlers/notificationprefs"
	"app/handlers/officialitems"
	"app/handlers/panelcolors"
	"app/handlers/papers"
	"app/handlers/parentaccounts"
	"app/handlers/parentcodes"
	"app/handlers/parents"
	"app/handlers/passwordcodes"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/phonecodes"
	"app/handlers/phonelogins"
	"app/handlers/phoneverificationcodes"
	"app/handlers/phoneverifications"
	"app/handlers/placements"
	"app/handlers/planpayments"
	"app/handlers/plans"
	"app/handlers/profile"
	"app/handlers/profileaikeys"
	"app/handlers/profilebirthdates"
	"app/handlers/profileclasses"
	"app/handlers/profileemails"
	"app/handlers/profilepasswords"
	"app/handlers/profilephones"
	"app/handlers/profileschools"
	"app/handlers/progress"
	"app/handlers/pushsubscriptions"
	"app/handlers/quests"
	"app/handlers/reading"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/resetlinks"
	"app/handlers/resultchecks"
	"app/handlers/results"
	"app/handlers/savedresults"
	"app/handlers/schoolbattles"
	"app/handlers/schoolsearch"
	"app/handlers/sessions"
	"app/handlers/sharecards"
	"app/handlers/sharedtutorchats"
	"app/handlers/sheets"
	"app/handlers/sitemap"
	"app/handlers/snaps"
	"app/handlers/sociallogin"
	"app/handlers/staffsessions"
	"app/handlers/studychanges"
	"app/handlers/studygroups"
	"app/handlers/studyversions"
	"app/handlers/subjects"
	"app/handlers/submissions"
	"app/handlers/support"
	"app/handlers/supportreplies"
	"app/handlers/teacherguide"
	"app/handlers/teaching"
	"app/handlers/themes"
	"app/handlers/today"
	"app/handlers/trials"
	"app/handlers/tutorchats"
	"app/handlers/tutorchatsends"
	"app/handlers/tutorchatshares"
	"app/handlers/tutormessages"
	"app/handlers/tutorsaved"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/unsubscribes"
	"app/handlers/userlogins"
	"app/handlers/userreports"
	"app/handlers/visitorlab"
	"app/handlers/wholebooks"
	"app/links"
	"app/permissions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	// Many students share one address at a school or on mobile data, so the limit is wide; each visitor's rounds are
	// counted in their session.
	route.Get("/try", trials.Show).Name("try.show").Middleware(middleware.ThrottlePerMinute(120).WithBucket("trials"))
	route.Post("/try", trials.Store).Name("try.store").Middleware(middleware.ThrottlePerMinute(120).WithBucket("trial-answers"))
	route.Get("/try-lab", visitorlab.Show).Name("lab.visitors")
	route.Post("/try-lab", visitorlab.Store).Name("lab.visitors.store").Middleware(middleware.ThrottlePerMinute(120).WithBucket("visitor-lab-tries"))
	route.Get("/privacy", legal.Privacy).Name("privacy")
	route.Get("/learn", learn.Index).Name("learn.index")
	route.Get("/learn/{level}", learn.Level).Name("learn.level")
	route.Get("/learn/{level}/{track}", learn.Track).Name("learn.track")
	route.Get("/learn/{level}/{track}/routine", learn.Routine).Name("learn.routine")
	route.Get("/learn/{level}/{track}/{subject}", learn.Subject).Name("learn.subject")
	route.Get("/learn/{level}/{track}/{subject}/{chapter}", learn.Chapter).Name("learn.chapter")
	route.Get("/learn/{level}/{track}/{subject}/{chapter}/lesson", learn.Lesson).Name("learn.lesson")
	route.Get("/past-papers", learn.Papers).Name("past-papers.index")
	route.Get("/past-papers/{paper}", learn.Paper).Name("past-papers.show")
	route.Get("/sheets/{chapter}", sheets.Show).Name("sheets.show").Middleware(middleware.ThrottlePerMinute(30).WithBucket("sheets"))
	route.Get("/jobs", learn.Jobs).Name("jobs.index")
	route.Get("/circulars", learn.Circulars).Name("circulars.index")
	route.Get("/circulars/{circular}", learn.Circular).Name("circulars.show")
	route.Get("/about", learn.About).Name("about")
	route.Get("/guides", learn.Guides).Name("guides.index")
	route.Get("/guides/{guide}", learn.Guide).Name("guides.show")
	route.Get("/guides/admission/{unit}", learn.Unit).Name("guides.units.show")
	route.Get("/manifest.json", manifests.Show).Name("manifest")
	route.Get("/sitemap.xml", sitemap.Show).Name("sitemap")
	route.Get("/indexnow.txt", sitemap.Key).Name("indexnow")
	route.Get("/robots.txt", sitemap.Robots).Name("robots")
	route.Get("/p/{token}", parents.Summary).Name("parent.summary").Middleware(middleware.ThrottlePerMinute(30).WithBucket("parent-summaries"))
	route.Get("/for-parents", parents.Guide).Name("parent.guide")
	route.Get("/for-teachers", teacherguide.Show).Name("teacher.guide")
	route.Get("/terms", legal.Terms).Name("terms")
	route.Put("/language", languages.Update).Name("language.update").Middleware(middleware.ThrottlePerMinute(20).WithBucket("languages"))
	route.Put("/theme", themes.Update).Name("theme.update").Middleware(middleware.ThrottlePerMinute(30).WithBucket("themes"))
	route.Get("/help", help.Index).Name("help.index")
	route.Get("/contact", contactmessages.Create).Name("contact.create")
	route.Post("/contact", contactmessages.Store).Name("contact.store").
		Middleware(middleware.ThrottlePerMinute(3).WithLimits(rate.PerDay(30)).WithBucket("contact"))
	route.Get("/cards/{user}/{kind}/{ref}", sharecards.Show).Name("cards.show").
		Middleware(middleware.ValidateSignature{}, middleware.ThrottlePerMinute(60).WithBucket("share-cards"))

	route.Get("/notifications/unsubscribe/{user}", unsubscribes.Show).Name("notifications.unsubscribe").
		Middleware(middleware.ValidateSignature{}, middleware.ThrottlePerMinute(30).WithBucket("unsubscribes"))

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("logins"))
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("registrations"))
		route.Get("/forgot-password", passwordresets.Create).Name("password.request")
		route.Post("/forgot-password", passwordresets.Store).Name("password.email").Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-resets"))
		route.Get("/forgot-password/code", passwordcodes.Create).Name("password.code")
		route.Post("/forgot-password/code", passwordcodes.Store).Name("password.code.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("password-codes"))
		route.Get("/reset-password/{token}", resetlinks.Create).Name("password.reset")
		route.Post("/reset-password", resetlinks.Store).Name("password.update.link").Middleware(middleware.ThrottlePerMinute(10).WithBucket("reset-links"))
		route.Post("/dev-login", devlogins.Store).Middleware(middleware.ThrottlePerMinute(10))
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect).Middleware(middleware.ThrottlePerMinute(20))
		route.Get("/auth/{provider}/callback", sociallogin.Callback).Middleware(middleware.ThrottlePerMinute(20))
		route.Post("/phone-codes", phonecodes.Store).Name("phone-codes.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("phone-codes"))
		route.Get("/login/code", phonelogins.Create).Name("login.code")
		route.Post("/login/code", phonelogins.Store).Name("login.code.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("phone-logins"))
		route.Get("/staff/login", staffsessions.Create).Name("staff.login")
		route.Post("/staff/login", staffsessions.Store).Name("staff.login.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("staff-logins"))
	})

	// Support is the only way to reach Prostuti, so it also opens for an account whose code or link never arrived.
	route.Middleware(gate.SupportSignIn{}, auth.Authenticate{}, gate.FreshPassword{}).Group(func(route *routing.Router) {
		route.Get("/support", support.Index).Name("support.index")
		route.Post("/support", support.Store).Name("support.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("support"))
		route.Post("/support/{ticket}/replies", supportreplies.Store).Name("support.replies.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("support-replies"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Delete("/login-as", userlogins.Destroy).Name("login-as.destroy")
		route.Put("/panel-color", panelcolors.Update).Name("panel-color.update").Middleware(middleware.ThrottlePerMinute(30).WithBucket("panel-colors"))
		route.Get("/verify-phone", phoneverifications.Create).Name("phone.verify")
		route.Post("/verify-phone", phoneverifications.Store).Name("phone.verify.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("phone-verifications"))
		route.Post("/verify-phone/code", phoneverificationcodes.Store).Name("phone.verify.code").Middleware(middleware.ThrottlePerMinute(3).WithBucket("phone-verification-codes"))
		route.Get("/email/verify", emailverifications.Create).Name("verification.notice")
		route.Post("/email/verification-notification", emailverifications.Store).Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", emailverifications.Show).Name("verification.verify").Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		route.Middleware(gate.Can(permissions.DashboardView)).Group(func(staff *routing.Router) {
			staff.Get("/password", passwords.Edit).Name("password.edit").Middleware(gate.OwnerOnly{})
			staff.Put("/password", passwords.Update).Name("password.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("passwords"))
		})

		route.Middleware(gate.FreshPassword{}, gate.Verified{}).Group(func(route *routing.Router) {
			route.Get("/profile", profile.Edit).Name("profile.edit")
			route.Post("/bookmarks", bookmarks.Store).Name("bookmarks.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("bookmarks"))
			route.Delete("/bookmarks/{bookmark}", bookmarks.Destroy).Name("bookmarks.destroy")
			route.Put("/profile", profile.Update).Name("profile.update")
			route.Put("/study-version", studyversions.Update).Name("study-version.update").Middleware(middleware.ThrottlePerMinute(20).WithBucket("study-versions"))
			route.Get("/profile/class", profileclasses.Edit).Name("profile.class.edit")
			route.Put("/profile/class", profileclasses.Update).Name("profile.class.update")
			route.Put("/profile/password", profilepasswords.Update).Name("profile.password.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("profile-passwords"))
			route.Post("/profile/phone", profilephones.Store).Name("profile.phone.store").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(5).WithBucket("profile-phones"))
			route.Put("/profile/phone", profilephones.Update).Name("profile.phone.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("profile-phone-codes"))
			route.Delete("/profile/phone", profilephones.Destroy).Name("profile.phone.destroy").Middleware(gate.OwnerOnly{})
			route.Put("/profile/email", profileemails.Update).Name("profile.email.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(5).WithBucket("profile-emails"))
			route.Put("/profile/school", profileschools.Update).Name("profile.school.update")
			route.Delete("/profile/study-change", studychanges.Destroy).Name("profile.study-change.destroy")
			route.Put("/profile/birth-date", profilebirthdates.Update).Name("profile.birth-date.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("birth-dates"))
			route.Put("/profile/ai-keys", profileaikeys.Update).Name("profile.ai-keys.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("ai-keys"))
			route.Delete("/profile/ai-keys/{provider}", profileaikeys.Destroy).Name("profile.ai-keys.destroy").Middleware(gate.OwnerOnly{})
			route.Post("/profile/ai-keys/test", aikeytests.Store).Name("profile.ai-keys.test").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ai-key-tests"))
			route.Get("/school-search", schoolsearch.Index).Name("school-search.index").Middleware(middleware.ThrottlePerMinute(60).WithBucket("school-search"))
			route.Get("/account/export", accountexports.Show).Name("account.export").Middleware(gate.FullOnly{}, middleware.ThrottlePerMinute(5).WithBucket("account-export"))
			route.Post("/account/deletion", accountdeletions.Store).Name("account.deletion.store").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(5).WithBucket("account-deletion"))
			route.Delete("/account/deletion", accountdeletions.Destroy).Name("account.deletion.destroy").Middleware(gate.OwnerOnly{})
			route.Get("/inbox", inbox.Index).Name("inbox.index")
			route.Get("/inbox/{message}", inbox.Show).Name("inbox.show")
			route.Put("/inbox/{message}", inbox.Update).Name("inbox.update")
			route.Get("/bell", bell.Show).Name("bell.show").Middleware(middleware.ThrottlePerMinute(60).WithBucket("bell"))
			route.Put("/bell", bell.Update).Name("bell.update")
			route.Get("/ai-queue", aiqueue.Show).Name("ai-queue.show").Middleware(middleware.ThrottlePerMinute(60).WithBucket("ai-queue"))
			route.Get("/cq-answers/{answer}/parts/{part}/image", cqanswers.Image).Name("cq-answers.image")
			route.Put("/notification-prefs", notificationprefs.Update).Name("notification-prefs.update")
			route.Post("/push-subscriptions", pushsubscriptions.Store).Name("push-subscriptions.store").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("push-subscriptions"))
			route.Delete("/push-subscriptions", pushsubscriptions.Destroy).Name("push-subscriptions.destroy").Middleware(gate.OwnerOnly{})
			route.Get("/teach", teaching.Create).Name("teach.create")
			route.Post("/teach", teaching.Store).Name("teach.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("teach"))
			route.Get("/parent", parents.Index).Name("parent.index")
			route.Post("/parent/account", parentaccounts.Store).Name("parent.account.store")
			route.Post("/parent/children", parents.Store).Name("parent.children.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("parent-links"))
			route.Put("/parent/children/{link}", parents.Update).Name("parent.children.update")
			route.Delete("/parent/children/{link}", parents.Destroy).Name("parent.children.destroy")
			route.Get("/parent/children/{link}/plus", childplans.Show).Name("parent.children.plus")
			route.Post("/parent/children/{link}/plus", childplans.Store).Name("parent.children.plus.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("plan-payments"))
			route.Delete("/plan-payments/{payment}", planpayments.Destroy).Name("plan-payments.destroy")
			route.Put("/parent-code", parentcodes.Update).Name("parent-code.update").Middleware(middleware.ThrottlePerMinute(5).WithBucket("parent-codes"))
			route.Delete("/guardians/{link}", parentcodes.Destroy).Name("guardians.destroy")

			staff := route.Middleware(gate.Can(permissions.DashboardView))
			staff.Get("/two-factor", twofactor.Edit).Name("two-factor.edit").Middleware(gate.OwnerOnly{})
			staff.Put("/two-factor", twofactor.Update).Name("two-factor.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("two-factor"))
			staff.Delete("/two-factor", twofactor.Destroy).Name("two-factor.destroy").Middleware(gate.OwnerOnly{})
			staff.Get("/two-factor/challenge", twofactorchallenges.Create).Name("two-factor.challenge")
			staff.Post("/two-factor/challenge", twofactorchallenges.Store).Name("two-factor.challenge.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("two-factor"))

			route.Middleware(gate.HasProfile{}, gate.Seen{}, gate.Visits{}).Group(func(route *routing.Router) {
				route.Get("/dashboard", dashboard.Show).Name("dashboard")
				route.Delete("/getting-started", gettingstarted.Destroy).Name("getting-started.destroy")
				route.Get("/today", today.Show).Name("today.show")
				route.Post("/today", today.Store).Name("today.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("today"))
				route.Get("/mistakes", mistakes.Index).Name("mistakes.index")
				route.Get("/current-affairs", currentaffairs.Index).Name("current-affairs.index")
				route.Get("/lab", lab.Index).Name("lab.index")
				route.Post("/lab/tries", labtries.Store).Name("lab.tries.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("lab-tries"))
				route.Get("/placement", placements.Show).Name("placement.show")
				route.Post("/placement", placements.Store).Name("placement.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("placement"))
				route.Post("/mistakes", mistakes.Store).Name("mistakes.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("mistakes"))
				route.Get("/subjects/{subject}", subjects.Show).Name("subjects.show")
				route.Get("/books", books.Index).Name("books.index")
				route.Get("/books/{subject}", books.Show).Name("books.show")
				route.Get("/books/{subject}/whole", wholebooks.Show).Name("books.whole")
				route.Get("/books/{subject}/part", bookparts.Show).Name("books.part").Middleware(middleware.ThrottlePerMinute(900).WithBucket("book-parts"))
				route.Get("/books/{subject}/pages/{page}", bookpages.Show).Name("books.page").Middleware(middleware.ThrottlePerMinute(300).WithBucket("book-pages"))
				route.Get("/read/{chapter}", reading.Show).Name("reading.show")
				route.Get("/tests", attempts.Index).Name("attempts.index")
				route.Get("/tests/new", attempts.Create).Name("attempts.create")
				route.Post("/tests", attempts.Store).Name("attempts.store").Middleware(middleware.ThrottlePerMinute(30))
				route.Get("/tests/{attempt}", attempts.Show).Name("attempts.show")
				route.Put("/tests/{attempt}/answers/{question}", answers.Update).Name("answers.update")
				route.Post("/tests/{attempt}/submission", submissions.Store).Name("submissions.store")
				route.Post("/tests/{attempt}/exits", attemptexits.Store).Name("attempts.exits.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("attempt-exits"))
				route.Post("/reports", reports.Store).Name("reports.store").Middleware(middleware.ThrottlePerMinute(10))
				route.Get("/bank", bank.Index).Name("bank.index")
				route.Get("/creative", creative.Index).Name("creative.index")
				route.Get("/creative/{question}/answer", cqanswers.Create).Name("creative.answer")
				route.Post("/creative/{question}/answers", cqanswers.Store).Name("creative.answers.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("cq-answers"))
				route.Get("/cq-answers/{answer}", cqanswers.Show).Name("cq-answers.show")
				route.Get("/snap", snaps.Index).Name("snap.index")
				route.Post("/snap", snaps.Store).Name("snap.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("snaps"))
				route.Get("/snap/{snap}", snaps.Show).Name("snap.show")
				route.Get("/snap/{snap}/photo", snaps.Photo).Name("snap.photo")
				route.Get("/ielts/writing", ieltswritings.Index).Name("ielts.writing.index")
				route.Post("/ielts/writing", ieltswritings.Store).Name("ielts.writing.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ielts-writings"))
				route.Get("/ielts/writing/{writing}", ieltswritings.Show).Name("ielts.writing.show")
				route.Get("/ielts/speaking", ieltsspeakings.Index).Name("ielts.speaking.index")
				route.Post("/ielts/speaking", ieltsspeakings.Store).Name("ielts.speaking.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ielts-speakings"))
				route.Get("/ielts/speaking/{speaking}", ieltsspeakings.Show).Name("ielts.speaking.show")
				route.Post("/ielts/speaking/{speaking}/answers/{answer}/audio", ieltsspeakings.StoreAudio).Name("ielts.speaking.audio.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("ielts-speaking-audio"))
				route.Get("/ielts/speaking/{speaking}/answers/{answer}/audio", ieltsspeakings.Audio).Name("ielts.speaking.audio")
				route.Post("/ielts/speaking/{speaking}/submission", ieltsspeakings.StoreSubmission).Name("ielts.speaking.submission").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ielts-speakings"))
				route.Put("/ielts/speaking/{speaking}/keep", ieltsspeakings.Keep).Name("ielts.speaking.keep")
				route.Get("/ask", board.Index).Name("ask.index")
				route.Post("/ask", board.Store).Name("ask.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ask"))
				route.Get("/ask/{question}", board.Show).Name("ask.show")
				route.Get("/bookmarks", bookmarks.Index).Name("bookmarks.index")
				route.Put("/bookmarks/{bookmark}", bookmarks.Update).Name("bookmarks.update")
				route.Get("/progress", progress.Show).Name("progress.show")
				route.Get("/ai-practice", aipractice.Create).Name("ai-practice.create")
				route.Post("/ai-practice", aipractice.Store).Name("ai-practice.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ai-practice"))
				route.Get("/tutor", tutorchats.Index).Name("tutor.index")
				route.Get("/tutor/saved", tutorsaved.Index).Name("tutor.saved")
				route.Post("/tutor/chats", tutorchats.Store).Name("tutor.chats.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("tutor-chats"))
				route.Put("/tutor/chats/{chat}", tutorchats.Update).Name("tutor.chats.update")
				route.Delete("/tutor/chats/{chat}", tutorchats.Destroy).Name("tutor.chats.destroy")
				route.Post("/tutor/chats/{chat}/share", tutorchatshares.Store).Name("tutor.chats.share.store")
				route.Delete("/tutor/chats/{chat}/share", tutorchatshares.Destroy).Name("tutor.chats.share.destroy")
				route.Post("/tutor/chats/{chat}/sends", tutorchatsends.Store).Name("tutor.chats.sends.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("tutor-chat-sends"))
				route.Get("/tutor/shared/{token}", sharedtutorchats.Show).Name("tutor.shared.show")
				route.Post("/tutor/shared/{token}/copy", sharedtutorchats.Store).Name("tutor.shared.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("tutor-shared-copies"))
				route.Post("/tutor/chats/{chat}/messages", tutormessages.Store).Name("tutor.messages.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("tutor"))
				route.Post("/tutor/chats/{chat}/replies", tutormessages.Stream).Name("tutor.replies.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("tutor"))
				route.Put("/tutor/messages/{message}", tutormessages.Update).Name("tutor.messages.update")
				route.Get("/exams", exams.Index).Name("exams.index")
				route.Get("/exams/{exam}", exams.Show).Name("exams.show")
				route.Post("/exams/{exam}/sitting", examsittings.Store).Name("exams.sitting.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("exam-sittings"))
				route.Get("/papers", papers.Index).Name("papers.index")
				route.Get("/papers/{paper}", papers.Show).Name("papers.show")
				route.Post("/papers/{paper}/attempts", papers.Start).Name("papers.attempts.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("paper-starts"))
				route.Get("/admission", admission.Index).Name("admission.index")
				route.Get("/admission/{unit}", admission.Show).Name("admission.show")
				route.Post("/admission/{unit}/attempts", admission.Store).Name("admission.attempts.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("admission-starts"))
				route.Post("/admission/{unit}/past", admission.StorePast).Name("admission.past.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("admission-starts"))
				route.Post("/admission/{unit}/patterns", admission.StorePattern).Name("admission.patterns.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("admission-starts"))
				route.Get("/leaderboard", leaderboard.Show).Name("leaderboard")
				route.Get("/plus", plans.Show).Name("plus.show")
				route.Post("/plus/payments", plans.Store).Name("plus.payments.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("plan-payments"))
				route.Get("/exam-plan", examplans.Show).Name("exam-plan.show")
				route.Put("/exam-plan", examplans.Update).Name("exam-plan.update").Middleware(middleware.ThrottlePerMinute(20).WithBucket("exam-plans"))
				route.Get("/quests", quests.Index).Name("quests.index")
				route.Get("/friends", friends.Index).Name("friends.index")
				Chats(route)
				route.Get("/school-battle", schoolbattles.Index).Name("school-battle.index")
				route.Get("/classes", classes.Index).Name("classes.index")
				route.Post("/class-members", classmembers.Store).Name("class-members.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("class-joins"))
				route.Post("/assignments/{assignment}/attempt", assignmentattempts.Store).Name("assignments.attempt.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("assignment-starts"))
				route.Post("/friends", friends.Store).Name("friends.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("friends"))
				route.Put("/friends/{friend}", friends.Update).Name("friends.update")
				route.Delete("/friends/{friend}", friends.Destroy).Name("friends.destroy")
				route.Delete("/friend-requests/{student}", friendrequests.Destroy).Name("friend-requests.destroy")
				route.Put("/friend-settings", friendsettings.Update).Name("friend-settings.update")
				route.Post("/challenges", challenges.Store).Name("challenges.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("challenges"))
				route.Post("/challenges/{challenge}/attempt", challengeattempts.Store).Name("challenges.attempt.store")
				route.Get("/battles", battles.Index).Name("battles.index").Middleware(middleware.ThrottlePerMinute(60).WithBucket("battles"))
				route.Post("/battles", battles.Store).Name("battles.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("battle-starts"))
				route.Get("/battles/{battle}", battles.Show).Name("battles.show").Middleware(middleware.ThrottlePerMinute(90).WithBucket("battle-views"))
				route.Delete("/battles/{battle}", battles.Destroy).Name("battles.destroy")
				route.Post("/battles/{battle}/start", battlestarts.Store).Name("battles.start.store")
				route.Post("/battles/{battle}/invites", battleinvites.Store).Name("battles.invites.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("battle-invites"))
				route.Post("/battles/{battle}/attempt", battleattempts.Store).Name("battles.attempt.store")
				route.Post("/battles/{battle}/seat", battleplayers.Store).Name("battles.seat.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("battle-joins"))
				route.Get("/groups", studygroups.Index).Name("groups.index").Middleware(middleware.ThrottlePerMinute(60).WithBucket("group-views"))
				route.Post("/groups", studygroups.Store).Name("groups.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("groups"))
				route.Delete("/groups/{group}", studygroups.Destroy).Name("groups.destroy")
				route.Post("/group-members", groupmembers.Store).Name("group-members.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-joins"))
				route.Get("/groups/{group}", studygroups.Show).Name("groups.show").Middleware(middleware.ThrottlePerMinute(60).WithBucket("group-views"))
				route.Put("/groups/{group}", studygroups.Update).Name("groups.update")
				route.Post("/groups/{group}/closure", groupclosures.Store).Name("groups.closure.store")
				route.Post("/groups/{group}/code", groupcodes.Store).Name("groups.code.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("group-codes"))
				route.Post("/groups/{group}/membership", groupmembers.Enter).Name("groups.membership.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-joins"))
				route.Put("/groups/{group}/agreement", groupmembers.Agree).Name("groups.agreement.update")
				route.Post("/groups/{group}/moderators/{user}", groupmoderators.Store).Name("groups.moderators.store")
				route.Delete("/groups/{group}/moderators/{user}", groupmoderators.Destroy).Name("groups.moderators.destroy")
				route.Post("/groups/{group}/posts/{post}/approval", grouppostapprovals.Store).Name("groups.posts.approval.store")
				route.Delete("/groups/{group}/posts/{post}/approval", grouppostapprovals.Destroy).Name("groups.posts.approval.destroy")
				route.Get("/group-files/{file}", groupfiles.Show).Name("group-files.show").Middleware(middleware.ThrottlePerMinute(240).WithBucket("group-files"))
				route.Put("/groups/{group}/leader", groupleaders.Update).Name("groups.leader.update")
				route.Post("/groups/{group}/invites", groupinvites.Store).Name("groups.invites.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("group-invites"))
				route.Put("/group-invites/{group}", groupinvites.Update).Name("group-invites.update")
				route.Delete("/group-invites/{group}", groupinvites.Destroy).Name("group-invites.destroy")
				route.Put("/groups/{group}/requests/{user}", grouprequests.Update).Name("groups.requests.update")
				route.Delete("/groups/{group}/requests/{user}", grouprequests.Destroy).Name("groups.requests.destroy")
				route.Put("/groups/{group}/members/{user}", groupmembers.Update).Name("groups.members.update")
				route.Delete("/groups/{group}/members/{user}", groupmembers.Destroy).Name("groups.members.destroy")
				route.Put("/groups/{group}/notifications", groupnotifications.Update).Name("groups.notifications.update")
				route.Post("/groups/{group}/practices", grouppractices.Store).Name("groups.practices.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-practices"))
				route.Post("/groups/{group}/practices/{practice}/attempt", groupsittings.Store).Name("groups.practices.attempt.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("group-sittings"))
				route.Post("/groups/{group}/battles", groupbattles.Store).Name("groups.battles.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("battle-starts"))
				route.Post("/groups/{group}/tasks", grouptasks.Store).Name("groups.tasks.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("group-tasks"))
				route.Put("/groups/{group}/tasks/{task}", grouptasks.Update).Name("groups.tasks.update")
				route.Delete("/groups/{group}/tasks/{task}", grouptasks.Destroy).Name("groups.tasks.destroy")
				route.Post("/groups/{group}/posts", groupposts.Store).Name("groups.posts.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-posts")).Limits(groupposts.Limits)
				route.Put("/groups/{group}/posts/{post}", groupposts.Update).Name("groups.posts.update").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-posts"))
				route.Delete("/groups/{group}/posts/{post}", groupposts.Destroy).Name("groups.posts.destroy")
				route.Put("/groups/{group}/posts/{post}/reaction", grouppostreactions.Update).Name("groups.posts.reaction.update").Middleware(middleware.ThrottlePerMinute(60).WithBucket("group-reactions"))
				route.Put("/groups/{group}/posts/{post}/pin", grouppostpins.Update).Name("groups.posts.pin.update")
				route.Put("/groups/{group}/posts/{post}/answer", grouppostanswers.Update).Name("groups.posts.answer.update")
				route.Post("/groups/{group}/posts/{post}/reports", grouppostreports.Store).Name("groups.posts.reports.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("group-post-reports"))
				route.Post("/groups/{group}/posts/{post}/question", grouppostquestions.Store).Name("groups.posts.question.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("group-post-questions"))
				route.Post("/groups/{group}/reports", groupreports.Store).Name("groups.reports.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("group-reports"))
				route.Post("/users/{user}/reports", userreports.Store).Name("users.reports.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("user-reports"))
				route.Get("/notices", notices.Index).Name("notices.index")
				route.Get("/official", officialitems.Index).Name("official.index")
				route.Get("/exam-calendar", examcalendar.Index).Name("exam-calendar.index")
				route.Post("/exam-calendar/{circular}/follow", examcalendar.Store).Name("exam-calendar.follow").Middleware(middleware.ThrottlePerMinute(60).WithBucket("exam-follows"))
				route.Delete("/exam-calendar/{circular}/follow", examcalendar.Destroy).Name("exam-calendar.unfollow")
				route.Get("/results", results.Index).Name("results.index")
				route.Post("/results/{result}/checks", resultchecks.Store).Name("results.checks.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("result-checks"))
				route.Post("/my-results", savedresults.Store).Name("my-results.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("my-results"))
				route.Delete("/my-results/{saved}", savedresults.Destroy).Name("my-results.destroy")
			})
		})
	})

	Teacher(route.Prefix("/teacher").Name("teacher.").Middleware(auth.Authenticate{}, gate.Can(permissions.ClassesTeach), gate.FreshPassword{}, gate.TwoFactor{}, gate.Seen{}))
	Admin(route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{}, gate.Can(permissions.DashboardView), gate.FreshPassword{}, gate.TwoFactor{}, gate.Seen{}))

	links.Use(route.Routes())

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

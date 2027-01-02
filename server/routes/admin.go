package routes

import (
	"app/handlers/adminchatchecks"
	"app/handlers/adminchatfiles"
	"app/handlers/adminchatpeople"
	"app/handlers/adminchatrules"
	"app/handlers/adminclasschats"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/gate"
	"app/handlers/adminaccount"
	"app/handlers/adminadaptive"
	"app/handlers/adminadmission"
	"app/handlers/adminaiservices"
	"app/handlers/adminanswerchecks"
	"app/handlers/adminapp"
	"app/handlers/adminaskedtopics"
	"app/handlers/adminbadges"
	"app/handlers/adminbattles"
	"app/handlers/adminbell"
	"app/handlers/adminboard"
	"app/handlers/adminbookmarks"
	"app/handlers/adminbooknotes"
	"app/handlers/adminbookpages"
	"app/handlers/admincampaigns"
	"app/handlers/adminchapters"
	"app/handlers/adminchaptersheets"
	"app/handlers/admincirculars"
	"app/handlers/adminclasses"
	"app/handlers/admincomingsoon"
	"app/handlers/admincommunity"
	"app/handlers/admincosts"
	"app/handlers/admincoverage"
	"app/handlers/admincqmarking"
	"app/handlers/admincurrentaffairs"
	"app/handlers/admincurriculum"
	"app/handlers/adminexams"
	"app/handlers/adminexperiments"
	"app/handlers/admingroupbans"
	"app/handlers/admingroupfiles"
	"app/handlers/admingroupmembers"
	"app/handlers/admingroupposts"
	"app/handlers/admingroups"
	"app/handlers/adminguides"
	"app/handlers/adminhelp"
	"app/handlers/adminhome"
	"app/handlers/adminielts"
	"app/handlers/adminjobcategories"
	"app/handlers/adminlab"
	"app/handlers/adminlabexperiments"
	"app/handlers/adminlabitems"
	"app/handlers/adminlabpreviews"
	"app/handlers/adminleagues"
	"app/handlers/adminlegal"
	"app/handlers/adminlessondrafts"
	"app/handlers/adminlevels"
	"app/handlers/adminmenu"
	"app/handlers/adminmetricruns"
	"app/handlers/adminmocktemplates"
	"app/handlers/adminnotices"
	"app/handlers/adminnotifications"
	"app/handlers/adminofficial"
	"app/handlers/adminpaperlinks"
	"app/handlers/adminparents"
	"app/handlers/adminpaymentphones"
	"app/handlers/adminpayments"
	"app/handlers/adminplandays"
	"app/handlers/adminplans"
	"app/handlers/adminportal"
	"app/handlers/adminpreview"
	"app/handlers/adminpublicpages"
	"app/handlers/adminquestionpacks"
	"app/handlers/adminquestionpapers"
	"app/handlers/adminquestionpools"
	"app/handlers/adminquestions"
	"app/handlers/adminquests"
	"app/handlers/adminreading"
	"app/handlers/adminreceipts"
	"app/handlers/adminreports"
	"app/handlers/adminresults"
	"app/handlers/adminroles"
	"app/handlers/adminroutines"
	"app/handlers/adminschools"
	"app/handlers/adminsearch"
	"app/handlers/adminsearchoverrides"
	"app/handlers/adminsearchrules"
	"app/handlers/adminsettings"
	"app/handlers/adminsharepictures"
	"app/handlers/adminsponsors"
	"app/handlers/adminstaff"
	"app/handlers/adminstudentactivity"
	"app/handlers/adminstudentprofilechanges"
	"app/handlers/adminstudents"
	"app/handlers/adminstudygroups"
	"app/handlers/adminstudysettings"
	"app/handlers/adminsubjects"
	"app/handlers/adminsuccess"
	"app/handlers/adminteachers"
	"app/handlers/admintextbooks"
	"app/handlers/admintickets"
	"app/handlers/admintopics"
	"app/handlers/admintracks"
	"app/handlers/adminuserreports"
	"app/handlers/adminusers"
	"app/handlers/adminwebsite"
	"app/handlers/aibatchbookmarks"
	"app/handlers/aidrafts"
	"app/handlers/auditlogs"
	"app/handlers/boardaianswers"
	"app/handlers/boardanswerchecks"
	"app/handlers/conceptcards"
	"app/handlers/duplicatedismissals"
	"app/handlers/emailtests"
	"app/handlers/exammerits"
	"app/handlers/exampublications"
	"app/handlers/examquestions"
	"app/handlers/ieltsstarters"
	"app/handlers/paperdrafts"
	"app/handlers/paperimports"
	"app/handlers/paperpreviews"
	"app/handlers/profilephones"
	"app/handlers/qualitysamples"
	"app/handlers/questionimages"
	"app/handlers/questionimports"
	"app/handlers/questionmedia"
	"app/handlers/questionmerges"
	"app/handlers/questionpublishes"
	"app/handlers/questionstatuses"
	"app/handlers/questiontemplates"
	"app/handlers/resultrolls"
	"app/handlers/reviewercredit"
	"app/handlers/reviewqueue"
	"app/handlers/schoolimports"
	"app/handlers/schoolmerges"
	"app/handlers/smstests"
	"app/handlers/staffpasswords"
	"app/handlers/studentactivityexports"
	"app/handlers/successexports"
	"app/handlers/ticketreplies"
	"app/handlers/topicvideos"
	"app/handlers/trackplacements"
	"app/handlers/trackswitches"
	"app/handlers/userblocks"
	"app/handlers/userlogins"
	"app/handlers/userpasswords"
	"app/handlers/userroles"
	"app/handlers/userstreaks"
	"app/permissions"
)

// Admin registers the admin panel. Every route needs dashboard.view; each area also checks its own named permission.
func Admin(route *routing.Router) {
	route.Get("/", adminhome.Show).Name("home")
	route.Get("/inbox", adminbell.Index).Name("inbox.index")
	route.Get("/bell", adminbell.Show).Name("bell.show").Middleware(middleware.ThrottlePerMinute(60).WithBucket("admin-bell"))
	route.Put("/bell", adminbell.Update).Name("bell.update")
	route.Get("/menu", adminmenu.Index).Name("menu")
	Chats(route)

	chatChecks := route.Middleware(gate.Can(permissions.ChatsCheck), gate.FullOnly{})
	chatChecks.Get("/chat-checks", adminchatchecks.Index).Name("chat-checks.index")
	chatChecks.Put("/chat-checks/{message}", adminchatchecks.Update).Name("chat-checks.update")
	chatChecks.Get("/chat-files/{message}", adminchatfiles.Show).Name("chat-files.show")
	chatChecks.Get("/class-chats/{chat}", adminclasschats.Show).Name("class-chats.show")

	// The rules for chats show nobody's messages.
	chatSettings := route.Middleware(gate.Can(permissions.ChatsCheck))
	chatSettings.Get("/chat-settings", adminchatrules.Edit).Name("chat-settings.edit")
	chatSettings.Put("/chat-people/{user}", adminchatpeople.Update).Name("chat-people.update")
	chatSettings.Delete("/chat-people/{user}", adminchatpeople.Destroy).Name("chat-people.destroy")
	chatSettings.Put("/chat-rules", adminchatrules.Update).Name("chat-rules.update")

	questions := route.Middleware(gate.Can(permissions.QuestionsView, permissions.QuestionsEdit))
	questions.Resource("questions", routing.Resource{
		Index:   adminquestions.Index,
		Create:  adminquestions.Create,
		Store:   adminquestions.Store,
		Edit:    adminquestions.Edit,
		Update:  adminquestions.Update,
		Destroy: adminquestions.Destroy,
	})
	questions.Post("/questions/{question}/translation-draft", adminquestions.DraftTranslation).Name("questions.translation-draft.store").
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("translation-drafts"))
	questions.Post("/questions/{question}/image", questionimages.Store).Name("questions.image.store")
	questions.Delete("/questions/{question}/image", questionimages.Destroy).Name("questions.image.destroy")
	questions.Post("/question-media", questionmedia.Store).Name("question-media.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("question-media"))

	route.Middleware(gate.Can(permissions.QuestionsView)).Get("/coverage", admincoverage.Index).Name("coverage.index")
	route.Middleware(gate.Can(permissions.QuestionsView)).Get("/coming-soon", admincomingsoon.Index).Name("coming-soon.index")

	preview := route.Middleware(gate.Can(permissions.BooksPreview))
	preview.Get("/preview/books", adminpreview.Index).Name("preview.books.index")
	preview.Get("/preview/books/{subject}", adminpreview.Show).Name("preview.books.show")
	preview.Get("/preview/subjects/{subject}", adminpreview.SubjectDetail).Name("preview.subjects.show")
	preview.Get("/preview/chapter/{chapter}", adminpreview.Chapter).Name("preview.chapter.show")

	route.Middleware(gate.Can(permissions.QuestionsPublish, permissions.AdaptiveManage)).Get("/adaptive", adminadaptive.Index).Name("adaptive.index")
	adaptive := route.Middleware(gate.Can(permissions.AdaptiveManage), gate.InContentScope(permissions.AdaptiveManage))
	adaptive.Put("/adaptive", adminadaptive.Update).Name("adaptive.update")
	adaptive.Put("/tracks/{track}/adaptive", adminadaptive.UpdateTrack).Name("tracks.adaptive.update")

	review := route.Middleware(gate.Can(permissions.QuestionsPublish))
	review.Put("/question-statuses", questionstatuses.Update).Name("question-statuses.update")
	review.Post("/question-publishes", questionpublishes.Store).Name("question-publishes.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("question-publishes"))
	review.Delete("/question-publishes/{publish}", questionpublishes.Destroy).Name("question-publishes.destroy")
	review.Get("/review", reviewqueue.Index).Name("review.index")
	review.Post("/questions/{question}/merge", questionmerges.Store).Name("questions.merge.store")
	review.Post("/questions/{question}/keep", duplicatedismissals.Store).Name("questions.keep.store")
	review.Put("/reviewer-credit", reviewercredit.Update).Name("reviewer-credit.update")
	review.Get("/quality", qualitysamples.Index).Name("quality.index")
	review.Post("/quality", qualitysamples.Store).Name("quality.store")
	review.Put("/quality/{sample}", qualitysamples.Update).Name("quality.update")
	review.Get("/asked-topics", adminaskedtopics.Index).Name("asked-topics.index")
	review.Put("/asked-topics/papers/{paper}", adminaskedtopics.UpdatePaper).Name("asked-topics.papers.update")
	review.Put("/asked-topics/{topic}", adminaskedtopics.UpdateTopic).Name("asked-topics.update")

	route.Middleware(gate.Can(permissions.QuestionsView, permissions.AISettings)).Get("/ielts", adminielts.Index).Name("ielts.index")
	route.Middleware(gate.Can(permissions.AISettings)).Put("/ielts", adminielts.Update).Name("ielts.update")
	review.Post("/ielts/starters", ieltsstarters.Store).Name("ielts.starters.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("ielts-starters"))

	reports := route.Middleware(gate.Can(permissions.ReportsHandle))
	reports.Get("/reports", adminreports.Index).Name("reports.index")
	reports.Put("/reports/{report}", adminreports.Update).Name("reports.update")

	ai := route.Middleware(gate.Can(permissions.AIDrafts), gate.InContentScope(permissions.AIDrafts))
	ai.Get("/ai", aidrafts.Create).Name("ai.create")
	ai.Post("/ai", aidrafts.Store).Name("ai.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("ai-drafts"))
	ai.Get("/ai/{batch}", aidrafts.Show).Name("ai.show")
	ai.Post("/ai/{batch}/bookmarks", aibatchbookmarks.Store).Name("ai.bookmarks.store")
	ai.Delete("/ai/{batch}/bookmarks", aibatchbookmarks.Destroy).Name("ai.bookmarks.destroy")
	ai.Get("/saved", adminbookmarks.Index).Name("saved.index")

	imports := route.Middleware(gate.Can(permissions.QuestionsImport))
	imports.Get("/imports/new", questionimports.Create).Name("imports.create")
	imports.Post("/imports", questionimports.Store).Name("imports.store")
	imports.Get("/imports/template", questiontemplates.Show).Name("imports.template")
	// A pack can change every subject, so its handler also asks for the right to publish everywhere.
	imports.Get("/question-packs", adminquestionpacks.Index).Name("question-packs.index")
	imports.Post("/question-packs", adminquestionpacks.Store).Name("question-packs.store").
		Limits(web.Limits{Uploads: (adminquestionpacks.MaxMB + 1) << 20})
	imports.Put("/question-packs/{pack}", adminquestionpacks.Update).Name("question-packs.update")
	imports.Get("/answer-checks", adminanswerchecks.Index).Name("answer-checks.index")
	imports.Post("/answer-checks", adminanswerchecks.Store).Name("answer-checks.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("answer-checks"))
	imports.Put("/answer-checks", adminanswerchecks.Update).Name("answer-checks.update").Middleware(middleware.ThrottlePerMinute(10).WithBucket("answer-checks-now"))
	imports.Delete("/answer-checks/{answer_check}", adminanswerchecks.Destroy).Name("answer-checks.destroy")
	imports.Get("/paper-imports/new", paperimports.Create).Name("paper-imports.create")
	imports.Post("/paper-imports", paperimports.Store).Name("paper-imports.store")
	imports.Post("/paper-previews", paperpreviews.Store).Name("paper-previews.store")

	papers := route.Middleware(gate.Can(permissions.QuestionsImport, permissions.QuestionsPublish))
	papers.Resource("question-papers", routing.Resource{
		Index:  adminquestionpapers.Index,
		Show:   adminquestionpapers.Show,
		Create: adminquestionpapers.Create,
		Store:  adminquestionpapers.Store,
		Edit:   adminquestionpapers.Edit,
		Update: adminquestionpapers.Update,
	})
	papers.Post("/paper-drafts", paperdrafts.Store).Name("paper-drafts.store").Limits(web.Limits{Uploads: (paperdrafts.MaxMB + 1) << 20})
	papers.Put("/question-papers/{question_paper}/draft", paperdrafts.Update).Name("question-papers.draft.update")
	papers.Post("/question-papers/{question_paper}/publication", adminquestionpapers.Publish).Name("question-papers.publication.store")
	papers.Delete("/question-papers/{question_paper}/publication", adminquestionpapers.Unpublish).Name("question-papers.publication.destroy")
	papers.Post("/question-papers/{question_paper}/questions", adminquestionpapers.AddQuestion).Name("question-papers.questions.store")
	papers.Put("/question-papers/{question_paper}/questions/{source}", adminquestionpapers.MoveQuestion).Name("question-papers.questions.update")
	papers.Delete("/question-papers/{question_paper}/questions/{source}", adminquestionpapers.RemoveQuestion).Name("question-papers.questions.destroy")

	syllabus := route.Middleware(gate.Can(permissions.SyllabusEdit), gate.InContentScope(permissions.SyllabusEdit))
	syllabus.Get("/syllabus", adminchapters.Index).Name("syllabus")
	syllabus.Put("/tracks/{track}/switch", trackswitches.Update).Name("tracks.switch.update")
	syllabus.Post("/levels", adminlevels.Store).Name("levels.store")
	syllabus.Put("/levels/{level}", adminlevels.Update).Name("levels.update")
	syllabus.Post("/tracks", admintracks.Store).Name("tracks.store")
	syllabus.Put("/tracks/{track}", admintracks.Update).Name("tracks.update")
	syllabus.Put("/tracks/{track}/placement", trackplacements.Update).Name("tracks.placement.update")
	syllabus.Get("/current-affairs", admincurrentaffairs.Index).Name("current-affairs.index")
	syllabus.Post("/current-affairs", admincurrentaffairs.Store).Name("current-affairs.store")
	syllabus.Post("/subjects", adminsubjects.Store).Name("subjects.store")
	syllabus.Put("/subjects/{subject}", adminsubjects.Update).Name("subjects.update")
	syllabus.Post("/chapters", adminchapters.Store).Name("chapters.store")
	syllabus.Put("/chapters/{chapter}", adminchapters.Update).Name("chapters.update")
	syllabus.Get("/chapters/{chapter}/sheet", adminchaptersheets.Edit).Name("chapters.sheet.edit")
	syllabus.Put("/chapters/{chapter}/sheet", adminchaptersheets.Update).Name("chapters.sheet.update")
	syllabus.Get("/reading", adminreading.Index).Name("reading.index")
	syllabus.Get("/textbooks", admintextbooks.Index).Name("textbooks.index")
	// A textbook is far larger than the usual upload limit.
	syllabus.Post("/textbooks/{subject}/{version}", admintextbooks.Store).Name("textbooks.store").
		Limits(web.Limits{Uploads: (admintextbooks.MaxMB + 1) << 20})
	syllabus.Delete("/textbooks/{subject}/{version}", admintextbooks.Destroy).Name("textbooks.destroy")
	syllabus.Get("/subjects/{subject}/pages", adminbookpages.Edit).Name("subjects.pages.edit")
	syllabus.Put("/subjects/{subject}/pages", adminbookpages.Update).Name("subjects.pages.update")
	syllabus.Get("/chapters/{chapter}/reading", adminreading.Edit).Name("chapters.reading.edit")
	syllabus.Put("/chapters/{chapter}/reading", adminreading.Update).Name("chapters.reading.update")
	lessons := middleware.ThrottlePerMinute(20).WithBucket("lesson-drafts")
	syllabus.Post("/chapters/{chapter}/lesson-draft", adminlessondrafts.Store).Name("chapters.lesson-draft.store").Middleware(lessons)
	syllabus.Post("/subjects/{subject}/lesson-drafts", adminlessondrafts.StoreAll).Name("subjects.lesson-drafts.store").Middleware(lessons)
	syllabus.Post("/topics", admintopics.Store).Name("topics.store")
	syllabus.Put("/topics/{topic}", admintopics.Update).Name("topics.update")
	syllabus.Delete("/topics/{topic}", admintopics.Destroy).Name("topics.destroy")
	syllabus.Post("/topics/{topic}/card", conceptcards.Store).Name("topics.card.store")
	syllabus.Delete("/topics/{topic}/card", conceptcards.Destroy).Name("topics.card.destroy")
	syllabus.Get("/curriculum", admincurriculum.Index).Name("curriculum.index")
	syllabus.Post("/tracks/{track}/versions", admincurriculum.Store).Name("tracks.versions.store")
	syllabus.Put("/tracks/{track}/move", admincurriculum.Move).Name("tracks.move.update")
	syllabus.Post("/chapter-maps", admincurriculum.Map).Name("chapter-maps.store")
	syllabus.Post("/topics/{topic}/video", topicvideos.Store).Name("topics.video.store")
	syllabus.Delete("/topics/{topic}/video", topicvideos.Destroy).Name("topics.video.destroy")
	syllabus.Resource("mock-templates", routing.Resource{
		Index:   adminmocktemplates.Index,
		Store:   adminmocktemplates.Store,
		Update:  adminmocktemplates.Update,
		Destroy: adminmocktemplates.Destroy,
	})

	exams := route.Middleware(gate.Can(permissions.ExamsManage), gate.InContentScope(permissions.ExamsManage))
	exams.Resource("exams", routing.Resource{
		Index:   adminexams.Index,
		Show:    adminexams.Show,
		Create:  adminexams.Create,
		Store:   adminexams.Store,
		Edit:    adminexams.Edit,
		Update:  adminexams.Update,
		Destroy: adminexams.Destroy,
	})
	exams.Post("/exams/{exam}/publication", exampublications.Store).Name("exams.publication.store")
	exams.Delete("/exams/{exam}/publication", exampublications.Destroy).Name("exams.publication.destroy")
	exams.Post("/exams/{exam}/merit", exammerits.Store).Name("exams.merit.store")
	exams.Resource("routines", routing.Resource{
		Index:   adminroutines.Index,
		Store:   adminroutines.Store,
		Update:  adminroutines.Update,
		Destroy: adminroutines.Destroy,
	})
	exams.Post("/exams/{exam}/questions", examquestions.Store).Name("exams.questions.store")
	exams.Put("/exams/{exam}/questions/{question}", examquestions.Update).Name("exams.questions.update")
	exams.Delete("/exams/{exam}/questions/{question}", examquestions.Destroy).Name("exams.questions.destroy")

	route.Middleware(gate.Can(permissions.NoticesManage)).Resource("notices", routing.Resource{
		Index:   adminnotices.Index,
		Store:   adminnotices.Store,
		Update:  adminnotices.Update,
		Destroy: adminnotices.Destroy,
	})
	notify := route.Middleware(gate.Can(permissions.NoticesManage))
	notify.Get("/official", adminofficial.Index).Name("official.index")
	notify.Post("/official/sources", adminofficial.Store).Name("official.sources.store")
	notify.Put("/official/sources/{source}", adminofficial.Update).Name("official.sources.update")
	notify.Delete("/official/sources/{source}", adminofficial.Destroy).Name("official.sources.destroy")
	notify.Post("/official/sources/{source}/check", adminofficial.Check).Name("official.sources.check").Middleware(middleware.ThrottlePerMinute(10).WithBucket("official-checks"))
	notify.Put("/official/items/{item}", adminofficial.UpdateItem).Name("official.items.update")
	notify.Post("/official/papers", adminpaperlinks.Store).Name("official.papers.store")
	notify.Put("/official/papers/{paper}", adminpaperlinks.Update).Name("official.papers.update")
	notify.Get("/notifications", adminnotifications.Edit).Name("notifications.edit")
	notify.Put("/notifications", adminnotifications.Update).Name("notifications.update")
	notify.Post("/campaigns/audience", admincampaigns.Audience).Name("campaigns.audience")
	notify.Resource("campaigns", routing.Resource{
		Index:   admincampaigns.Index,
		Store:   admincampaigns.Store,
		Destroy: admincampaigns.Destroy,
	})

	circulars := route.Middleware(gate.Can(permissions.CircularsManage))
	circulars.Resource("circulars", routing.Resource{
		Index:   admincirculars.Index,
		Store:   admincirculars.Store,
		Update:  admincirculars.Update,
		Destroy: admincirculars.Destroy,
	})
	circulars.Resource("job-categories", routing.Resource{
		Store:   adminjobcategories.Store,
		Update:  adminjobcategories.Update,
		Destroy: adminjobcategories.Destroy,
	})

	admission := route.Middleware(gate.Can(permissions.CircularsManage))
	admission.Get("/admission", adminadmission.Index).Name("admission.index")
	admission.Post("/admission", adminadmission.Store).Name("admission.store")
	admission.Put("/admission/{unit}", adminadmission.Update).Name("admission.update")
	admission.Post("/admission/{unit}/papers", adminadmission.StorePaper).Name("admission.papers.store")
	admission.Put("/admission/papers/{paper}", adminadmission.UpdatePaper).Name("admission.papers.update")

	results := route.Middleware(gate.Can(permissions.ResultsManage))
	results.Resource("results", routing.Resource{
		Index:   adminresults.Index,
		Store:   adminresults.Store,
		Edit:    adminresults.Edit,
		Update:  adminresults.Update,
		Destroy: adminresults.Destroy,
	})
	results.Post("/results/{result}/rolls", resultrolls.Store).Name("results.rolls.store")

	people := route.Middleware(gate.Can(permissions.StudentsView, permissions.StaffManage))
	people.Get("/users", adminusers.Index).Name("users.index")
	people.Post("/users/{user}/roles", userroles.Store).Name("users.roles.store")
	people.Delete("/users/{user}/roles/{role}", userroles.Destroy).Name("users.roles.destroy")
	people.Post("/users/{user}/block", userblocks.Store).Name("users.block.store")
	people.Delete("/users/{user}/block", userblocks.Destroy).Name("users.block.destroy")
	people.Post("/users/{user}/password", userpasswords.Store).Name("users.password.store")
	people.Post("/users/{user}/login", userlogins.Store).Name("users.login.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("user-logins"))
	people.Put("/users/{user}/two-factor", adminusers.UpdateTwoFactor).Name("users.two-factor.update")

	students := route.Middleware(gate.Can(permissions.StudentsView))
	students.Get("/students", adminstudents.Index).Name("students.index")
	students.Put("/students/{user}", adminstudents.Update).Name("students.update")
	students.Post("/users/{user}/streak", userstreaks.Store).Name("users.streak.store")

	activity := route.Middleware(gate.Can(permissions.StudentsActivity))
	activity.Get("/student-activity", adminstudentactivity.Index).Name("student-activity.index")
	activity.Get("/student-activity/{user}", adminstudentactivity.Show).Name("student-activity.show")
	activity.Get("/student-activity/{user}/export", studentactivityexports.Show).Name("student-activity.export").Middleware(middleware.ThrottlePerMinute(10).WithBucket("student-activity-exports"))
	route.Middleware(gate.Can(permissions.SettingsEdit)).Put("/student-activity", adminstudentactivity.Update).Name("student-activity.update")

	studyChanges := route.Middleware(gate.Can(permissions.StudentsEdit))
	studyChanges.Get("/student-profile-changes", adminstudentprofilechanges.Index).Name("student-profile-changes.index")
	studyChanges.Put("/student-profile-changes/{change}", adminstudentprofilechanges.Update).Name("student-profile-changes.update")

	community := route.Middleware(gate.Can(permissions.StudentsEdit), gate.InGroupScope(permissions.StudentsEdit))
	community.Get("/study-groups", adminstudygroups.Index).Name("study-groups.index")
	community.Delete("/study-groups/{study_group}", adminstudygroups.Destroy).Name("study-groups.destroy")
	community.Put("/study-groups/{study_group}", adminstudygroups.Update).Name("study-groups.update")
	community.Delete("/study-groups/{study_group}/members/{user}", admingroupmembers.Destroy).Name("study-groups.members.destroy")
	community.Put("/group-posts/{post}", admingroupposts.Update).Name("group-posts.update")
	community.Post("/study-groups/{study_group}/ban", admingroupbans.Store).Name("study-groups.ban.store")
	community.Delete("/study-groups/{study_group}/ban", admingroupbans.Destroy).Name("study-groups.ban.destroy")
	community.Put("/study-groups/{study_group}/files", admingroupfiles.Update).Name("study-groups.files.update")
	community.Get("/group-files/{file}", admingroupfiles.Show).Name("group-files.show")
	community.Put("/group-rules", admingroups.Update).Name("group-rules.update")
	community.Put("/community", admincommunity.Update).Name("community.update")
	community.Put("/battles", adminbattles.Update).Name("battles.update")
	community.Put("/user-reports/{user}", adminuserreports.Update).Name("user-reports.update")

	schools := route.Middleware(gate.Can(permissions.SchoolsManage))
	schools.Resource("schools", routing.Resource{
		Index:   adminschools.Index,
		Store:   adminschools.Store,
		Update:  adminschools.Update,
		Destroy: adminschools.Destroy,
	})
	schools.Post("/school-imports", schoolimports.Store).Name("school-imports.store")
	schools.Post("/schools/{school}/merge", schoolmerges.Store).Name("schools.merge.store")

	teach := route.Middleware(gate.Can(permissions.ClassesTeach))
	marking := route.Middleware(gate.Can(permissions.AISettings))
	marking.Get("/ai-services", adminaiservices.Edit).Name("ai-services.edit")
	marking.Put("/ai-services", adminaiservices.Update).Name("ai-services.update")
	marking.Get("/ai-services/people", adminaiservices.People).Name("ai-services.people")
	marking.Post("/ai-services/test", adminaiservices.CheckKey).Name("ai-services.test").Middleware(middleware.ThrottlePerMinute(10).WithBucket("ai-service-tests"))
	marking.Get("/cq-marking", admincqmarking.Edit).Name("cq-marking.edit")
	marking.Put("/cq-marking", admincqmarking.Update).Name("cq-marking.update")
	marking.Put("/asked-topics", adminaskedtopics.Update).Name("asked-topics.limit")
	marking.Post("/asked-topics/{subject}", adminaskedtopics.Store).Name("asked-topics.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("asked-topics"))
	marking.Get("/question-pools", adminquestionpools.Index).Name("question-pools.index")
	marking.Put("/question-pools", adminquestionpools.Update).Name("question-pools.update")
	marking.Post("/question-pools/{chapter}/book", adminbooknotes.Store).Name("question-pools.book").Middleware(middleware.ThrottlePerMinute(20).WithBucket("question-pools"))
	marking.Post("/question-pools/{chapter}", adminquestionpools.Store).Name("question-pools.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("question-pools"))
	approvals := route.Middleware(gate.Can(permissions.TeachersApprove))
	approvals.Get("/teachers", adminteachers.Index).Name("teachers.index")
	approvals.Put("/teachers/{teacher}", adminteachers.Update).Name("teachers.update")
	approvals.Resource("classes", routing.Resource{Index: adminclasses.Index, Show: adminclasses.Show})

	staff := route.Middleware(gate.Can(permissions.StaffManage))
	staff.Get("/staff", adminstaff.Index).Name("staff.index")
	staff.Post("/staff", adminstaff.Store).Name("staff.store")
	staff.Put("/staff/{user}", adminstaff.Update).Name("staff.update")
	staff.Post("/staff/{user}/password", staffpasswords.Store).Name("staff.password.store")

	roles := route.Middleware(gate.Can(permissions.RolesManage))
	roles.Resource("roles", routing.Resource{
		Index:   adminroles.Index,
		Store:   adminroles.Store,
		Update:  adminroles.Update,
		Destroy: adminroles.Destroy,
	})

	analytics := route.Middleware(gate.Can(permissions.AnalyticsView))
	analytics.Get("/success", adminsuccess.Index).Name("success.index")
	analytics.Get("/costs", admincosts.Index).Name("costs.index")
	analytics.Get("/success/export", successexports.Show).Name("success.export").Middleware(middleware.ThrottlePerMinute(10).WithBucket("success-exports"))
	analytics.Post("/metric-runs", adminmetricruns.Store).Name("metric-runs.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("metric-runs"))

	payments := route.Middleware(gate.Can(permissions.PaymentsManage))
	payments.Get("/plans", adminplans.Edit).Name("plans.edit")
	payments.Put("/plans", adminplans.Update).Name("plans.update")
	payments.Get("/payments", adminpayments.Index).Name("payments.index")
	payments.Get("/payments/received", adminreceipts.Index).Name("receipts.index")
	payments.Post("/payments/received", adminreceipts.Store).Name("receipts.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("receipts"))
	payments.Delete("/payments/received/{receipt}", adminreceipts.Destroy).Name("receipts.destroy")
	payments.Post("/payment-phones", adminpaymentphones.Store).Name("payment-phones.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("payment-phones"))
	payments.Delete("/payment-phones/{phone}", adminpaymentphones.Destroy).Name("payment-phones.destroy")
	payments.Put("/payments/{payment}", adminpayments.Update).Name("payments.update")
	payments.Post("/plan-days", adminplandays.Store).Name("plan-days.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("plan-days"))

	route.Get("/account", adminaccount.Edit).Name("account.edit")
	route.Put("/account", adminaccount.Update).Name("account.update")
	route.Put("/account/email", adminaccount.UpdateEmail).Name("account.email.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(5).WithBucket("profile-emails"))
	route.Post("/account/phone", profilephones.Store).Name("account.phone.store").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(5).WithBucket("profile-phones"))
	route.Put("/account/phone", profilephones.Update).Name("account.phone.update").Middleware(gate.OwnerOnly{}, middleware.ThrottlePerMinute(10).WithBucket("profile-phone-codes"))
	route.Delete("/account/phone", profilephones.Destroy).Name("account.phone.destroy").Middleware(gate.OwnerOnly{})

	website := route.Middleware(gate.Can(permissions.WebsiteEdit))
	website.Get("/website", adminwebsite.Edit).Name("website.edit")
	website.Post("/website", adminwebsite.Update).Name("website.update")
	website.Get("/search", adminsearch.Edit).Name("search.edit")
	website.Put("/search", adminsearch.Update).Name("search.update")
	website.Put("/search/rules", adminsearchrules.Update).Name("search.rules.update")
	website.Post("/search/overrides", adminsearchoverrides.Store).Name("search.overrides.store")
	website.Delete("/search/overrides/{override}", adminsearchoverrides.Destroy).Name("search.overrides.destroy")
	website.Resource("guides", routing.Resource{
		Index:   adminguides.Index,
		Store:   adminguides.Store,
		Update:  adminguides.Update,
		Destroy: adminguides.Destroy,
	})
	website.Post("/search/picture", adminsharepictures.Update).Name("search.picture.update")

	settings := route.Middleware(gate.Can(permissions.SettingsEdit))
	settings.Put("/success", adminsuccess.Update).Name("success.update")
	settings.Put("/costs", admincosts.Update).Name("costs.update")
	settings.Get("/parents", adminparents.Edit).Name("parents.edit")
	settings.Put("/parents", adminparents.Update).Name("parents.update")
	settings.Resource("sponsors", routing.Resource{
		Store:   adminsponsors.Store,
		Update:  adminsponsors.Update,
		Destroy: adminsponsors.Destroy,
	})
	settings.Resource("experiments", routing.Resource{
		Store:   adminexperiments.Store,
		Update:  adminexperiments.Update,
		Destroy: adminexperiments.Destroy,
	})
	settings.Get("/settings", adminsettings.Edit).Name("settings.edit")
	settings.Put("/settings", adminsettings.Update).Name("settings.update")
	settings.Get("/study-settings", adminstudysettings.Edit).Name("study-settings.edit")
	settings.Put("/study-settings", adminstudysettings.Update).Name("study-settings.update")
	settings.Get("/student-portal", adminportal.Edit).Name("student-portal.edit")
	settings.Put("/student-portal", adminportal.Update).Name("student-portal.update")
	settings.Get("/leagues", adminleagues.Edit).Name("leagues.edit")
	settings.Put("/leagues", adminleagues.Update).Name("leagues.update")
	settings.Get("/public-pages", adminpublicpages.Edit).Name("public-pages.edit")
	settings.Get("/legal", adminlegal.Edit).Name("legal.edit")
	settings.Put("/legal", adminlegal.Update).Name("legal.update")
	settings.Get("/app", adminapp.Edit).Name("app.edit")
	settings.Put("/app", adminapp.Update).Name("app.update")
	settings.Put("/public-pages", adminpublicpages.Update).Name("public-pages.update")
	settings.Post("/email-tests", emailtests.Store).Name("email-tests.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("email-tests"))
	settings.Post("/sms-tests", smstests.Store).Name("sms-tests.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("sms-tests"))

	lab := route.Middleware(gate.Can(permissions.LabManage))
	lab.Get("/lab", adminlab.Edit).Name("lab.edit")
	lab.Put("/lab", adminlab.Update).Name("lab.update")
	lab.Get("/lab/preview", adminlabpreviews.Show).Name("lab.preview")
	lab.Put("/lab/experiments/{lab_experiment}", adminlabexperiments.Update).Name("lab.experiments.update")
	lab.Put("/lab/items/{lab_item}", adminlabitems.Update).Name("lab.items.update")

	route.Middleware(gate.Can(permissions.HelpManage)).Resource("help-articles", routing.Resource{
		Index:   adminhelp.Index,
		Store:   adminhelp.Store,
		Update:  adminhelp.Update,
		Destroy: adminhelp.Destroy,
	})

	tickets := route.Middleware(gate.Can(permissions.SupportHandle))
	tickets.Resource("tickets", routing.Resource{
		Index:  admintickets.Index,
		Show:   admintickets.Show,
		Update: admintickets.Update,
	})
	tickets.Post("/tickets/{ticket}/replies", ticketreplies.Store).Name("tickets.replies.store")

	route.Middleware(gate.Can(permissions.SupportHandle, permissions.ClassesTeach)).Get("/board", adminboard.Index).Name("board.index")
	tickets.Put("/board/{question}", adminboard.Update).Name("board.update")
	tickets.Put("/board-answers/{answer}", adminboard.Hide).Name("board.answers.update")
	tickets.Put("/board-settings", adminboard.Settings).Name("board.settings.update")
	teach.Post("/board/{question}/answers", adminboard.Answer).Name("board.answers.store")
	teach.Put("/board-answers/{answer}/check", boardanswerchecks.Update).Name("board.answers.check")
	tickets.Post("/board/{question}/ai-answer", boardaianswers.Store).Name("board.ai-answer.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("board-ai"))
	syllabus.Post("/board-answers/{answer}/card", adminboard.Card).Name("board.answers.card")

	fun := route.Middleware(gate.Can(permissions.QuestsManage))
	fun.Resource("quests", routing.Resource{
		Index:   adminquests.Index,
		Store:   adminquests.Store,
		Update:  adminquests.Update,
		Destroy: adminquests.Destroy,
	})
	fun.Resource("badges", routing.Resource{
		Store:   adminbadges.Store,
		Update:  adminbadges.Update,
		Destroy: adminbadges.Destroy,
	})

	route.Middleware(gate.Can(permissions.AuditView)).Get("/audit", auditlogs.Index).Name("audit.index")
}

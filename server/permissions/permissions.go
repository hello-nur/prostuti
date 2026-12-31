// Package permissions lists every named permission an admin can tick on a role. Routes and handlers check these keys, never a role's name.
package permissions

import "slices"

type Permission struct {
	Key   string `json:"key"`
	Group string `json:"group"`
	En    string `json:"en"`
	Bn    string `json:"bn"`
}

type Group struct {
	Key string `json:"key"`
	En  string `json:"en"`
	Bn  string `json:"bn"`
}

const (
	DashboardView    = "dashboard.view"
	QuestionsView    = "questions.view"
	QuestionsEdit    = "questions.edit"
	QuestionsPublish = "questions.publish"
	QuestionsImport  = "questions.import"
	ReportsHandle    = "reports.handle"
	AIDrafts         = "ai.drafts"
	SyllabusEdit     = "syllabus.edit"
	ExamsManage      = "exams.manage"
	NoticesManage    = "notices.manage"
	ResultsManage    = "results.manage"
	StudentsView     = "students.view"
	StudentsEdit     = "students.edit"
	StudentsBlock    = "students.block"
	StudentsActivity = "students.activity"
	StaffManage      = "staff.manage"
	RolesManage      = "roles.manage"
	SettingsEdit     = "settings.edit"
	AISettings       = "ai.settings"
	AuditView        = "audit.view"
	LabManage        = "lab.manage"
	HelpManage       = "help.manage"
	SupportHandle    = "support.handle"
	AnalyticsView    = "analytics.view"
	QuestsManage     = "quests.manage"
	SchoolsManage    = "schools.manage"
	TeachersApprove  = "teachers.approve"
	ClassesTeach     = "classes.teach"
	CircularsManage  = "circulars.manage"
	AdaptiveManage   = "adaptive.manage"
	ChatsAnswer      = "chats.answer"
	ChatsCheck       = "chats.check"
	PaymentsManage   = "payments.manage"
	WebsiteEdit      = "website.edit"
	BooksPreview     = "books.preview"
)

// Groups are the areas the Roles screen sorts its tick boxes into, in this order.
var Groups = []Group{
	{Key: "panel", En: "Admin panel", Bn: "অ্যাডমিন প্যানেল"},
	{Key: "questions", En: "Questions", Bn: "প্রশ্ন"},
	{Key: "syllabus", En: "Syllabus", Bn: "সিলেবাস"},
	{Key: "exams", En: "Exams and results", Bn: "পরীক্ষা ও ফলাফল"},
	{Key: "people", En: "Students and staff", Bn: "শিক্ষার্থী ও স্টাফ"},
	{Key: "help", En: "Help and support", Bn: "সহায়তা"},
	{Key: "fun", En: "Quests and community", Bn: "কোয়েস্ট ও কমিউনিটি"},
	{Key: "site", En: "Site", Bn: "সাইট"},
}

// All is every permission. Later phases append their own keys here; the Super admin role holds them all without a database change.
var All = []Permission{
	{Key: DashboardView, Group: "panel", En: "Open the admin panel and dashboard", Bn: "অ্যাডমিন প্যানেল ও ড্যাশবোর্ড দেখা"},
	{Key: QuestionsView, Group: "questions", En: "See everyone's questions", Bn: "সবার প্রশ্ন দেখা"},
	{Key: QuestionsEdit, Group: "questions", En: "Write and edit questions", Bn: "প্রশ্ন লেখা ও সম্পাদনা"},
	{Key: QuestionsPublish, Group: "questions", En: "Review and publish questions", Bn: "প্রশ্ন যাচাই ও প্রকাশ"},
	{Key: QuestionsImport, Group: "questions", En: "Import questions from a file", Bn: "ফাইল থেকে প্রশ্ন আমদানি"},
	{Key: ReportsHandle, Group: "questions", En: "Handle students' reports on questions", Bn: "প্রশ্ন নিয়ে শিক্ষার্থীদের অভিযোগ দেখা"},
	{Key: AIDrafts, Group: "questions", En: "Make questions with AI", Bn: "এআই দিয়ে প্রশ্ন তৈরি"},
	{Key: SyllabusEdit, Group: "syllabus", En: "Edit levels, groups, subjects and chapters", Bn: "স্তর, বিভাগ, বিষয় ও অধ্যায় সম্পাদনা"},
	{Key: LabManage, Group: "syllabus", En: "Manage the 3D lab: its limits, experiments and results", Bn: "৩ডি ল্যাব পরিচালনা: সীমা, পরীক্ষা ও ফলাফল"},
	{Key: ExamsManage, Group: "exams", En: "Manage live exams", Bn: "লাইভ পরীক্ষা পরিচালনা"},
	{Key: NoticesManage, Group: "exams", En: "Manage notices", Bn: "নোটিশ পরিচালনা"},
	{Key: ResultsManage, Group: "exams", En: "Manage board results", Bn: "বোর্ড ফলাফল পরিচালনা"},
	{Key: StudentsView, Group: "people", En: "See students", Bn: "শিক্ষার্থীদের দেখা"},
	{Key: StudentsEdit, Group: "people", En: "Edit students and set temporary passwords", Bn: "শিক্ষার্থীর তথ্য ও অস্থায়ী পাসওয়ার্ড"},
	{Key: StudentsBlock, Group: "people", En: "Block and unblock accounts", Bn: "অ্যাকাউন্ট বন্ধ ও চালু করা"},
	{Key: StudentsActivity, Group: "people", En: "See each student's activity, day by day", Bn: "প্রতিটি শিক্ষার্থীর দিনভিত্তিক কার্যক্রম দেখা"},
	{Key: StaffManage, Group: "people", En: "Manage staff and give roles", Bn: "স্টাফ পরিচালনা ও রোল দেওয়া"},
	{Key: RolesManage, Group: "people", En: "Edit roles and their permissions", Bn: "রোল ও অনুমতি সম্পাদনা"},
	{Key: HelpManage, Group: "help", En: "Write help articles", Bn: "সহায়তা নিবন্ধ লেখা"},
	{Key: SupportHandle, Group: "help", En: "Answer support tickets", Bn: "সহায়তা টিকিটের উত্তর"},
	{Key: PaymentsManage, Group: "site", En: "Check payments, give free days, set plans and prices", Bn: "পেমেন্ট যাচাই, ফ্রি দিন দেওয়া, প্ল্যান ও দাম ঠিক করা"},
	{Key: SettingsEdit, Group: "site", En: "Change site settings", Bn: "সাইটের সেটিংস পরিবর্তন"},
	{Key: WebsiteEdit, Group: "site", En: "Change the website's name, logo and details", Bn: "ওয়েবসাইটের নাম, লোগো ও তথ্য পরিবর্তন"},
	{Key: AISettings, Group: "site", En: "Change AI keys and limits", Bn: "এআই কী ও সীমা পরিবর্তন"},
	{Key: AuditView, Group: "site", En: "Read the audit log", Bn: "অডিট লগ দেখা"},
	{Key: AnalyticsView, Group: "site", En: "See analytics", Bn: "অ্যানালিটিক্স দেখা"},
	{Key: QuestsManage, Group: "fun", En: "Build quests and badges", Bn: "কোয়েস্ট ও ব্যাজ তৈরি"},
	{Key: SchoolsManage, Group: "people", En: "Manage the schools list", Bn: "স্কুলের তালিকা পরিচালনা"},
	{Key: TeachersApprove, Group: "people", En: "Approve teachers and see every class", Bn: "শিক্ষক অনুমোদন ও সব ক্লাস দেখা"},
	{Key: ClassesTeach, Group: "people", En: "Run own classes and set homework", Bn: "নিজের ক্লাস চালানো ও কাজ দেওয়া"},
	{Key: CircularsManage, Group: "exams", En: "Post admission and job circulars", Bn: "ভর্তি ও চাকরির বিজ্ঞপ্তি প্রকাশ"},
	{Key: ChatsAnswer, Group: "people", En: "Get messages from teachers, and write to any teacher or student", Bn: "শিক্ষকদের বার্তা পাওয়া ও যেকোনো শিক্ষক বা শিক্ষার্থীকে লেখা"},
	{Key: ChatsCheck, Group: "people", En: "Check reported chat messages, read all chats, set chat rules", Bn: "রিপোর্ট করা বার্তা দেখা, সব চ্যাট পড়া, চ্যাটের নিয়ম ঠিক করা"},
	{Key: AdaptiveManage, Group: "questions", En: "Tune adaptive difficulty and switch it on per group", Bn: "অ্যাডাপ্টিভ কাঠিন্য ঠিক করা ও বিভাগে চালু করা"},
	{Key: BooksPreview, Group: "syllabus", En: "Preview books and subjects by class/group", Bn: "শ্রেণি/বিভাগ অনুযায়ী বই ও বিষয় প্রিভিউ করা"},
}

// WholeSite are the permissions over things that belong to no level, subject, district or school. A role limited to some of
// those does not carry them.
var WholeSite = []string{SettingsEdit, AISettings, RolesManage, StaffManage, AuditView, PaymentsManage}

// Keys lists every permission key.
func Keys() []string {
	keys := make([]string, len(All))
	for i, p := range All {
		keys[i] = p.Key
	}

	return keys
}

func Exists(key string) bool {
	return slices.ContainsFunc(All, func(p Permission) bool { return p.Key == key })
}

// Except lists every key but the ones given.
func Except(left ...string) []string {
	return slices.DeleteFunc(Keys(), func(k string) bool { return slices.Contains(left, k) })
}

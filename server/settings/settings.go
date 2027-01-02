// Package settings holds the site settings that admins change in the panel: sign-in methods, the SMS gateway, AI keys and limits.
package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Settings struct {
	GoogleLogin      bool     `json:"google_login"`
	AndroidClientIDs []string `json:"android_client_ids"`

	// Registration lets new students make an account with their phone and a password.
	Registration bool `json:"registration"`
	// SMSVerify asks new students for a code texted to their phone before they study.
	SMSVerify bool `json:"sms_verify"`
	// EmailVerify makes email part of registration and asks students to open a link sent to it.
	EmailVerify bool `json:"email_verify"`
	// EmailReset sends a link for a forgotten password to a student's confirmed email, which stays optional.
	EmailReset bool `json:"email_reset"`
	// MailKey is the site's Resend API key, and MailFrom the address its emails come from.
	MailKey  string `json:"mail_key"`
	MailFrom string `json:"mail_from"`

	PhoneLogin  bool   `json:"phone_login"`
	SMSGateway  string `json:"sms_gateway"`
	SMSURL      string `json:"sms_url"`
	SMSMethod   string `json:"sms_method"`
	SMSBody     string `json:"sms_body"`
	SMSAPIKey   string `json:"sms_api_key"`
	SMSSenderID string `json:"sms_sender_id"`
	OTPMessage  string `json:"otp_message"`
	OTPMinutes  int    `json:"otp_minutes"`
	OTPPerDay   int    `json:"otp_per_day"`

	StudentAI bool `json:"student_ai"`
	// ShareSiteAI let everyone without a key of their own use the site's. AIServices reads it until an admin saves AI.
	ShareSiteAI      bool     `json:"share_site_ai"`
	GroqKey          string   `json:"groq_key"`
	GeminiKey        string   `json:"gemini_key"`
	ClaudeKey        string   `json:"claude_key"`
	GroqModels       []string `json:"groq_models"`
	GeminiModels     []string `json:"gemini_models"`
	ClaudeModel      string   `json:"claude_model"`
	AIPracticePerDay int      `json:"ai_practice_per_day"`
	TutorPerDay      int      `json:"tutor_per_day"`
	AIMonthlyTokens  int      `json:"ai_monthly_tokens"`
	AILimits         AILimits `json:"ai_limits"`
	// AITextOnly keeps photos and voice for students with a key of their own: the site's keys only answer their text.
	AITextOnly bool `json:"ai_text_only"`
	// AI holds who may use each AI service; read it with AIServices, because it is nil until an admin saves it.
	AI *AIServices `json:"ai_services,omitempty"`
	// AddedAI are the services an admin added beside the built-in ones.
	AddedAI []AddedAI `json:"added_ai"`
	// AIParts are the services an admin chose for parts of the site (ai.Parts), the first one asked first. A part that is not
	// here asks whichever service is there.
	AIParts map[string][]string `json:"ai_parts"`
	// ClaudeMonthlyDollars is the most the site's Claude key may spend in a calendar month.
	ClaudeMonthlyDollars float64 `json:"claude_monthly_dollars"`
	// TakaPerDollar turns Claude's prices, which are in US dollars, into taka.
	TakaPerDollar float64 `json:"taka_per_dollar"`
	// AITakaPerMillion is what a million Groq or Gemini tokens cost in taka, for the success dashboard's cost estimate.
	AITakaPerMillion float64 `json:"ai_taka_per_million"`
	// SMSTaka is what one SMS part costs; ServerTakaPerMonth is the owner's monthly server bill, spread over the days.
	SMSTaka            float64 `json:"sms_taka"`
	ServerTakaPerMonth float64 `json:"server_taka_per_month"`

	StaffTwoFactor bool `json:"staff_two_factor"`
	// LoginAsFull lets a Super admin who is logged in as someone else use everything, to try the site. Off, they only look.
	LoginAsFull bool `json:"login_as_full"`
	// StaffSessionMinutes signs staff out after this many minutes without a request; 0 keeps them signed in like students.
	StaffSessionMinutes int    `json:"staff_session_minutes"`
	SupportEmail        string `json:"support_email"`
	SupportPhone        string `json:"support_phone"`
	// ShowSupportEmail and ShowSupportPhone put them on the website; until then they only receive alerts.
	ShowSupportEmail bool `json:"show_support_email"`
	ShowSupportPhone bool `json:"show_support_phone"`
	// SupportForm lets signed-in people send a new message to support. Reports already sent stay open either way.
	SupportForm bool `json:"support_form"`
	// ContactForm lets people who cannot sign in write to support, leaving a mobile number or email for the answer.
	ContactForm bool   `json:"contact_form"`
	Notice      string `json:"notice"`
	// Font is the font of the whole site, one of look.Fonts.
	Font string `json:"font"`
	// ResultSMSNumber is where students text "SSC DHA <roll> <year>" for a board result.
	ResultSMSNumber string `json:"result_sms_number"`

	// Curricula are the NCTB curriculum years a subject or chapter can follow.
	Curricula []string `json:"curricula"`
	// CoverageTarget is how many published questions each chapter should have; the coverage page colours chapters against it.
	CoverageTarget int `json:"coverage_target"`
	// QualitySamplePercent is the share of each group's published questions sent back to a second reviewer every month.
	QualitySamplePercent int `json:"quality_sample_percent"`

	// DeleteAfterDays is the undo period after a student asks to delete their account.
	DeleteAfterDays int `json:"delete_after_days"`

	// AlertThreshold is how many server errors and failed jobs in five minutes send an alert; 0 turns alerts off.
	AlertThreshold int `json:"alert_threshold"`
	// AlertContact is an email or a mobile number for alerts; empty falls back to the support email, then phone.
	AlertContact string `json:"alert_contact"`

	// Website is the site's name, logo, icon and details.
	Website Website `json:"website"`

	// Study holds the Daily Dose, XP, streak, spaced review and mastery rules, edited on their own admin page.
	Study Study `json:"study"`

	// App is the Android app's newest and oldest allowed version, by versionCode, and where to update it.
	App AppVersions `json:"app"`

	// Public holds the pages anyone, including search engines, can read without signing in.
	Search Search      `json:"search"`
	Public PublicPages `json:"public"`

	// Trial sets what visitors can try on the front page without an account.
	Trial Trial `json:"trial"`

	// Community limits friends' challenges and study groups.
	Community Community `json:"community"`

	// Activity sets what is kept about the pages students open.
	Activity Activity `json:"activity"`

	// Groups sets what students can do in study groups.
	Groups Groups `json:"groups"`
	// Chats sets who can write to whom in private, and with their own words or not.
	Chats Chats `json:"chats"`

	// Battles sets the live quiz battles: whether they are on, and their limits.
	Battles Battles `json:"battles"`

	Lab Lab `json:"lab"`

	// Plans sets the paid plans, how people pay, and what helping others earns.
	Plans Plans `json:"plans"`

	// Leagues sets the size of weekly leagues, how many move up and down each Saturday, and the tiers' names.
	Leagues Leagues `json:"leagues"`

	// Notifications holds quiet hours, the daily reminder's wording and the push keys.
	Notifications Notifications `json:"notifications"`

	// CQMarking sets how many written creative answers the AI marks for a student a day, its budget, and the rubric.
	CQMarking CQMarking `json:"cq_marking"`

	// Pool keeps every chapter stocked with AI-written questions, so students keep getting ones they have not seen.
	Pool Pool `json:"pool"`

	// MediaURL, when set, is the CDN address question pictures and sound clips are served from, such as
	// https://cdn.example.com; the CDN fetches them from this site's /storage.
	MediaURL string `json:"media_url"`

	// IELTSPerDay is how many IELTS Writing answers a student may have scored in 24 hours; 0 turns scoring off.
	IELTSPerDay int `json:"ielts_per_day"`
	// SpeakingPerDay is how many IELTS Speaking tests a student may take in 24 hours; 0 turns the speaking partner off.
	SpeakingPerDay int `json:"speaking_per_day"`
	// SpeakingSeconds is the longest recording, in seconds, a student may send for one Speaking question.
	SpeakingSeconds int `json:"speaking_seconds"`
	// TranscribeModel is the Groq speech-to-text model that writes down Speaking answers.
	TranscribeModel string `json:"transcribe_model"`

	// IELTSForAll shows IELTS practice in the menu of every student from SSC up, not only those who picked IELTS.
	IELTSForAll bool `json:"ielts_for_all"`

	// Portal sets what a student's menu and Home show: the new student's checklist and which pages hide while empty.
	Portal Portal `json:"portal"`

	// Parents sets the weekly summary parents get about a linked child.
	Parents Parents `json:"parents"`

	// Board sets the Ask a teacher board and topic video uploads.
	Board Board `json:"board"`

	// Adaptive holds the thresholds of the nightly question statistics and adaptive Daily Dose picking.
	Adaptive Adaptive `json:"adaptive"`

	// SnapPerDay is how many photographed questions a student may have explained in 24 hours; 0 turns it off.
	SnapPerDay int `json:"snap_per_day"`

	// AskedPapersPerDay is how many real board papers the AI looks up on the web by itself in 24 hours, to learn which
	// topics boards ask; 0 turns it off. One takes 10,000 to 30,000 tokens, and a free Groq key has 200,000 a day for everything.
	AskedPapersPerDay int `json:"asked_papers_per_day"`

	// StudyChangeFreeLimit is how many times a student may change their class or study group on their own within
	// StudyChangeWindowDays (0 days counts every change ever); after that each change waits for an admin.
	// A limit of 0 sends every change to an admin.
	StudyChangeFreeLimit  int `json:"study_change_free_limit"`
	StudyChangeWindowDays int `json:"study_change_window_days"`
}

// How a student menu page is shown: hidden while it has nothing for the student, always shown, or always hidden.
const (
	PageAuto = "auto"
	PageShow = "show"
	PageHide = "hide"
)

// Portal sets the student portal's Home checklist and menu.
type Portal struct {
	// Language is bn or en: what everyone who has not chosen a language reads the site in.
	Language string `json:"language"`
	// Theme is auto, light or dark: what everyone who has not chosen sees.
	Theme string `json:"theme"`
	// GettingStarted shows new students a short checklist on Home until they finish or close it.
	GettingStarted bool `json:"getting_started"`
	// The checklist's steps, in order.
	StepGroup     Wording `json:"step_group"`
	StepPlacement Wording `json:"step_placement"`
	StepDose      Wording `json:"step_dose"`
	StepSchool    Wording `json:"step_school"`
	// Pages is how each menu page is shown, by its address; a page not listed is PageAuto.
	Pages map[string]string `json:"pages"`
	// LeagueMin is how many students a weekly league needs before it is shown; smaller ones show the national board.
	LeagueMin int `json:"league_min"`
}

func DefaultPortal() Portal {
	return Portal{
		Language:       "bn",
		Theme:          "auto",
		GettingStarted: true,
		StepGroup:      Wording{En: "Choose your class or exam", Bn: "শ্রেণি বা পরীক্ষা বেছে নাও"},
		StepPlacement:  Wording{En: "Take the short level test", Bn: "ছোট একটি টেস্ট দিয়ে নিজের অবস্থান জানো"},
		StepDose:       Wording{En: "Finish your first Daily Dose", Bn: "প্রথম ডেইলি ডোজ শেষ করো"},
		StepSchool:     Wording{En: "Add your school or college", Bn: "তোমার স্কুল বা কলেজ যোগ করো"},
		LeagueMin:      5,
	}
}

// Parents sets what parents get about a linked child.
type Parents struct {
	// WeeklySMS sends the weekly summary by text message to parents who asked for it; the link always works.
	WeeklySMS bool `json:"weekly_sms"`
	// MaxChildren is how many children one parent account may follow.
	MaxChildren int `json:"max_children"`
	// SMSEn and SMSBn are the weekly text, with {name}, {streak}, {mastered}, {mocks}, {answers} and {link}.
	SMSEn string `json:"sms_en"`
	SMSBn string `json:"sms_bn"`
}

func DefaultParents() Parents {
	return Parents{
		WeeklySMS: true, MaxChildren: 5,
		SMSEn: "Prostuti: {name} this week: {streak}-day streak, {mastered} chapters mastered, {mocks} mock tests, {answers} questions. {link}",
		SMSBn: "প্রস্তুতি: এ সপ্তাহে {name}: {streak} দিনের ধারা, {mastered}টি অধ্যায় আয়ত্ত, {mocks}টি মডেল টেস্ট, {answers}টি প্রশ্ন। {link}",
	}
}

// Board sets how often students may ask on the Ask a teacher board, and how large an uploaded topic video may be.
type Board struct {
	// QuestionsPerDay is how many questions a student may ask in 24 hours; 0 closes the board to new questions.
	QuestionsPerDay int `json:"questions_per_day"`
	// AIAnswers has the AI tutor answer new questions; teachers can still answer, and check what it wrote.
	AIAnswers bool `json:"ai_answers"`
	// VideoMB is the largest topic video, in megabytes, content managers may upload; longer explainers go on YouTube.
	VideoMB int `json:"video_mb"`
}

func DefaultBoard() Board {
	return Board{QuestionsPerDay: 3, AIAnswers: true, VideoMB: 40}
}

// Adaptive sets the nightly question statistics and how far above a student's ability the Daily Dose aims.
type Adaptive struct {
	// MinAnswers is how many answers a question needs before its statistics count.
	MinAnswers int `json:"min_answers"`
	// TooEasy and TooHard flag questions whose share of right answers is at least or at most these.
	TooEasy float64 `json:"too_easy"`
	TooHard float64 `json:"too_hard"`
	// MinDiscrimination flags questions whose discrimination is below it: strong students get them wrong as often as
	// weak ones.
	MinDiscrimination float64 `json:"min_discrimination"`
	// Above is how far above the student's ability, in logits, the Daily Dose aims: 0.5 gives about a 40% chance of a
	// wrong answer, which is hard enough to stretch and easy enough to keep going.
	Above float64 `json:"above"`
	// AbilityDays is how many days of answers a student's ability is estimated from.
	AbilityDays int `json:"ability_days"`
}

func DefaultAdaptive() Adaptive {
	return Adaptive{MinAnswers: 30, TooEasy: 0.95, TooHard: 0.20, MinDiscrimination: 0, Above: 0.5, AbilityDays: 180}
}

// Pool sets how many questions each chapter keeps ready. Nothing is written for a subject until it is switched on.
type Pool struct {
	// Subjects are the slugs of the subjects whose chapters the AI keeps stocked.
	Subjects []string `json:"subjects"`
	// MCQ and CQ are how many multiple-choice and creative questions a chapter starts with.
	MCQ int `json:"mcq"`
	CQ  int `json:"cq"`
	// Ahead is how many unseen questions the keenest student of a chapter should still have; the chapter grows to keep it.
	Ahead int `json:"ahead"`
	// Most is where a chapter stops growing.
	Most int `json:"most"`
	// Publish shows questions to students once the second AI agrees; otherwise they wait for a reviewer.
	Publish bool `json:"publish"`
	// MonthlyTokens caps the tokens pools may use in a month, inside the overall AI budget; 0 means no own cap.
	MonthlyTokens int `json:"monthly_tokens"`
	// DailyTokens leaves the rest of the AI provider's daily limit to students; 0 means no daily cap.
	DailyTokens int `json:"daily_tokens"`
}

// DefaultPool stocks 40 multiple-choice and 5 creative questions a chapter, for no subject until an admin picks some.
func DefaultPool() Pool {
	return Pool{Subjects: []string{}, MCQ: 40, CQ: 5, Ahead: 20, Most: 200, MonthlyTokens: 5_000_000, DailyTokens: 100_000}
}

// CQMarking is the AI marking of written creative-question answers.
type CQMarking struct {
	// PerDay is how many answers a student may send for marking in 24 hours; 0 turns marking off.
	PerDay int `json:"per_day"`
	// MonthlyTokens caps the tokens marking may use in a month, inside the overall AI budget; 0 means no own cap.
	MonthlyTokens int `json:"monthly_tokens"`
	// Rubric is how each part is marked, sent to the AI; Subjects holds extra wording for some subjects, by slug.
	Rubric   string            `json:"rubric"`
	Subjects map[string]string `json:"subjects"`
}

// DefaultCQMarking is three answers a day, marked against the board's four levels.
func DefaultCQMarking() CQMarking {
	return CQMarking{PerDay: 3, Rubric: `Mark like a Bangladesh board examiner.
ক (knowledge, 1 mark): 1 for the correct fact or definition, else 0.
খ (comprehension, 2 marks): 1 for the right idea, 1 more for explaining it in the student's own words.
গ (application, 3 marks): 1 for the idea, 1 for applying it to the stem's situation, 1 for a correct working or result.
ঘ (higher ability, 4 marks): 1 for the idea, 1 for applying it, 1 for analysing, 1 for a justified conclusion or decision.
Give credit for correct answers in other words or in either language. Never give more than a part's marks.`}
}

// Wording is one message in both languages.
type Wording struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

// Notifications sets when messages may arrive and what the daily reminder says.
type Notifications struct {
	// QuietStart and QuietEnd are Bangladesh times, such as 22:00 and 07:00: push and email wait until quiet hours end.
	QuietStart string `json:"quiet_start"`
	QuietEnd   string `json:"quiet_end"`
	// ReminderTime is the daily reminder for students who did not choose one; empty sends none until they do.
	ReminderTime string `json:"reminder_time"`
	// StopAfterDays stops daily reminders to a student who has not practised for this many days.
	StopAfterDays int `json:"stop_after_days"`
	// CircularDays is how many days before a circular's deadline its students are reminded; 0 sends none.
	CircularDays int `json:"circular_days"`
	// ExamDays is how many days before an exam its followers are reminded, and again the day before; 0 sends none.
	ExamDays int `json:"exam_days"`
	// Reminders are the daily reminder's wordings, one used each day in turn.
	Reminders []Wording `json:"reminders"`

	// FirebaseAccount is the Firebase service account JSON that sends to the Android app. It is a secret.
	FirebaseAccount string `json:"firebase_account"`
	// FirebaseAppID, FirebaseAPIKey and FirebaseSenderID are the app's public Firebase settings, sent to the app.
	FirebaseAppID    string `json:"firebase_app_id"`
	FirebaseAPIKey   string `json:"firebase_api_key"`
	FirebaseSenderID string `json:"firebase_sender_id"`
	// VAPIDPublic and VAPIDPrivate identify this site to browsers' push services; made on first use.
	VAPIDPublic  string `json:"vapid_public"`
	VAPIDPrivate string `json:"vapid_private"`
}

// DefaultNotifications are quiet hours from 10pm to 7am and a kind evening reminder at 7pm.
func DefaultNotifications() Notifications {
	return Notifications{
		QuietStart: "22:00", QuietEnd: "07:00", ReminderTime: "19:00", StopAfterDays: 14, CircularDays: 3, ExamDays: 7,
		Reminders: []Wording{
			{En: "Today's questions are ready whenever you are.", Bn: "আজকের প্রশ্নগুলো তৈরি, যখন ইচ্ছা শুরু করো।"},
			{En: "Five minutes of practice is a good day's work.", Bn: "পাঁচ মিনিটের অনুশীলনও দিনের ভালো কাজ।"},
			{En: "A fresh set of questions is waiting for you.", Bn: "তোমার জন্য নতুন প্রশ্ন অপেক্ষা করছে।"},
			{En: "Small steps every day add up. Ready for today's?", Bn: "প্রতিদিনের ছোট পদক্ষেপ অনেক দূর নিয়ে যায়। আজকেরটা শুরু করবে?"},
		},
	}
}

// Leagues are the weekly XP leagues: Size students of one group and tier, the top Promote move up, the bottom Demote move down.
type Leagues struct {
	Size    int    `json:"size"`
	Promote int    `json:"promote"`
	Demote  int    `json:"demote"`
	Tiers   []Tier `json:"tiers"`
}

type Tier struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

// TierName is the tier's name in English and Bangla, or the top tier's for a tier above the list.
func (l Leagues) TierName(tier int) Tier {
	if len(l.Tiers) == 0 {
		return Tier{En: "League", Bn: "লিগ"}
	}

	return l.Tiers[max(0, min(tier, len(l.Tiers)-1))]
}

// Community sets how many challenges a student may start a day and how many members a study group may have.
type Community struct {
	ChallengesPerDay int `json:"challenges_per_day"`
	GroupSize        int `json:"group_size"`
	// SchoolMinActive is how many students of a school must be active in a week before it is ranked.
	SchoolMinActive int `json:"school_min_active"`
	// BlockedWords are refused in students' names and group names. Words of three letters or fewer match only as a
	// whole word, so a short word does not catch ordinary names.
	BlockedWords []string `json:"blocked_words"`
}

// Battles are the rules of live quiz battles.
type Battles struct {
	On bool `json:"on"`
	// StudentList lets students see and search others, to invite them or to ask to be friends.
	StudentList bool `json:"student_list"`
	PerDay      int  `json:"per_day"`
	MaxPlayers  int  `json:"max_players"`
	// Questions is how many every battle has, so a student only picks a subject.
	Questions          int `json:"questions"`
	SecondsPerQuestion int `json:"seconds_per_question"`
}

func DefaultBattles() Battles {
	return Battles{On: true, StudentList: true, PerDay: 10, MaxPlayers: 5, Questions: 10, SecondsPerQuestion: 30}
}

func DefaultCommunity() Community {
	return Community{ChallengesPerDay: 5, GroupSize: 20, SchoolMinActive: 3, BlockedWords: DefaultBlockedWords()}
}

// Activity sets what is kept about the pages students open. Both start off, because the privacy policy promises a notice
// before something new is collected.
type Activity struct {
	// Pages keeps which pages a student opened and when.
	Pages bool `json:"pages"`
	// Area keeps the district or division they opened them from.
	Area bool `json:"area"`
	// KeepDays is how long both are kept.
	KeepDays int `json:"keep_days"`
}

// MostActivityDays is the longest page visits may be kept. The privacy policy names it.
const MostActivityDays = 90

func DefaultActivity() Activity {
	return Activity{KeepDays: MostActivityDays}
}

// DefaultBlockedWords is a short starting list of abuse in English, Bangla and Banglish; moderators add to it.
func DefaultBlockedWords() []string {
	return []string{"fuck", "shit", "bitch", "bastard", "porn", "sex", "nude", "rape", "slut", "whore", "dick",
		"chod", "choda", "chudi", "magi", "khanki", "bokachoda", "harami", "kuttar bachcha", "shuorer bachcha",
		"চোদ", "চুদ", "মাগি", "মাগী", "খানকি", "হারামি", "হারামজাদা", "কুত্তার বাচ্চা", "শুয়োরের বাচ্চা", "বোকাচোদা"}
}

// DefaultLeagues are leagues of 30 in five tiers, with 7 moving up and 5 moving down each week.
func DefaultLeagues() Leagues {
	return Leagues{Size: 30, Promote: 7, Demote: 5, Tiers: []Tier{
		{"Bronze", "ব্রোঞ্জ"}, {"Silver", "রুপা"}, {"Gold", "সোনা"}, {"Pearl", "মুক্তা"}, {"Diamond", "হীরা"},
	}}
}

// AppVersions tells the app when an update is out, and below MinVersion asks it to update before going on.
type AppVersions struct {
	LatestVersion int    `json:"latest_version"`
	LatestName    string `json:"latest_name"`
	MinVersion    int    `json:"min_version"`
	UpdateURL     string `json:"update_url"`
}

// DefaultApp points at the Play Store listing and blocks no version.
func DefaultApp() AppVersions {
	return AppVersions{UpdateURL: "https://play.google.com/store/apps/details?id=com.prostuti.app"}
}

// PublicPages switches each public section on or off. Their words are in package seo.
type PublicPages struct {
	Learn     PublicSection `json:"learn"`
	Routines  PublicSection `json:"routines"`
	Circulars PublicSection `json:"circulars"`
	// Papers are the past papers open to students, each on a page of its own.
	Papers PublicSection `json:"papers"`
}

type PublicSection struct {
	On bool `json:"on"`
}

// DefaultPublic opens every section.
func DefaultPublic() PublicPages {
	on := PublicSection{On: true}

	return PublicPages{Learn: on, Routines: on, Circulars: on, Papers: on}
}

// Search is what search engines, AI assistants and shared links get besides each page's words, which package seo holds.
type Search struct {
	// Share is the path on the public disk of the picture shown with a link to the site in Facebook, WhatsApp and other
	// apps. Empty shows the one the site came with.
	Share string `json:"share"`
	// Samples is how many questions with answers a chapter's public page shows.
	Samples int `json:"samples"`
	// FreeLessons is how many lessons of a published chapter anyone can read, after its opening. 0 closes those pages.
	FreeLessons int `json:"free_lessons"`
	// MinQuestions is how many published questions a chapter needs before search engines are sent to its page.
	MinQuestions int `json:"min_questions"`
	// Blocked are the keys of the robots in seo.Robots that may not read the site.
	Blocked []string `json:"blocked"`
	// GoogleCode and BingCode show Google Search Console and Bing Webmaster Tools whose site this is.
	GoogleCode string `json:"google_code"`
	BingCode   string `json:"bing_code"`
	// Announce tells Bing and the search engines it shares with about new and changed pages, through IndexNow.
	Announce bool `json:"announce"`
	// IndexNowKey is made by the site and shown at /indexnow.txt. It is no secret.
	IndexNowKey string `json:"indexnow_key"`
}

// DefaultSearch lets every robot in.
func DefaultSearch() Search {
	return Search{Samples: 10, FreeLessons: 2, MinQuestions: 3, Blocked: []string{}, Announce: true}
}

// Trial is the free taste of practice on the front page, before anyone makes an account.
type Trial struct {
	On bool `json:"on"`
	// Rounds is how many rounds a visitor may finish a day.
	Rounds int `json:"rounds"`
	// Questions is how many questions a normal round has.
	Questions int `json:"questions"`
	// SprintQuestions and SprintSeconds are the round against the clock.
	SprintQuestions int `json:"sprint_questions"`
	SprintSeconds   int `json:"sprint_seconds"`
}

func DefaultTrial() Trial {
	return Trial{On: true, Rounds: 3, Questions: 5, SprintQuestions: 10, SprintSeconds: 60}
}

// Study is how daily practice is put together and rewarded.
type Study struct {
	// DailyCount is how many questions a Daily Dose has.
	DailyCount int `json:"daily_count"`
	// ReviewShare is the most of a Daily Dose, in percent, that due review questions may fill.
	ReviewShare int `json:"review_share"`

	XPCorrect int `json:"xp_correct"`
	XPReview  int `json:"xp_review"`
	XPDaily   int `json:"xp_daily"`
	XPMock    int `json:"xp_mock"`

	// FreezeAfter is the run of days that earns a streak freeze; MaxFreezes is how many a student can hold.
	FreezeAfter int `json:"freeze_after"`
	MaxFreezes  int `json:"max_freezes"`

	// Mastery: answers before Practised; the score for Strong and Mastered over at least MasteryAnswers answers, on at
	// least MasteryDays different days for Mastered; scores fall DecayPerWeek points a week once a chapter is left
	// DecayAfterDays; XPLevel is paid for each level reached.
	PractisedAfter int `json:"practised_after"`
	StrongScore    int `json:"strong_score"`
	MasteredScore  int `json:"mastered_score"`
	MasteryAnswers int `json:"mastery_answers"`
	MasteryDays    int `json:"mastery_days"`
	DecayAfterDays int `json:"decay_after_days"`
	DecayPerWeek   int `json:"decay_per_week"`
	XPLevel        int `json:"xp_level"`

	// ReviewSteps are the gaps in days before a missed question comes back, one for each right answer in a row.
	ReviewSteps []int `json:"review_steps"`
}

// Steps are the review gaps, or the defaults when none are saved.
func (s Study) Steps() []int {
	if len(s.ReviewSteps) == 0 {
		return []int{1, 3, 7, 21}
	}

	return s.ReviewSteps
}

// SMSOn reports whether the site texts codes at all, for verifying numbers and for forgotten passwords.
func (s Settings) SMSOn() bool {
	return s.SMSVerify || s.PhoneLogin
}

// EmailOn reports whether the site sends links by email, for confirming an address and for forgotten passwords.
func (s Settings) EmailOn() bool {
	return s.EmailVerify || s.EmailReset
}

const (
	LogGateway  = "log"
	HTTPGateway = "http"
)

// Secrets names the fields of the settings page that never leave the server: it shows only whether each is set.
var Secrets = []string{"sms_api_key", "mail_key"}

func Defaults() Settings {
	return Settings{
		GoogleLogin:      true,
		Registration:     true,
		SMSGateway:       LogGateway,
		SMSMethod:        "GET",
		OTPMessage:       "Your Prostuti code is {code}. It expires in {minutes} minutes.",
		OTPMinutes:       5,
		OTPPerDay:        5,
		StudentAI:        true,
		AIPracticePerDay: 5,
		AITextOnly:       true,
		TutorPerDay:      30,
		Font:             "standard",
		ResultSMSNumber:  "16140",
		SupportForm:      true,
		ContactForm:      true,
		AlertThreshold:   10,
		// New installs ask every staff member for an authenticator code. Installs that saved settings before keep their choice.
		StaffTwoFactor:       true,
		LoginAsFull:          true,
		StaffSessionMinutes:  120,
		Curricula:            []string{"2012", "2027", "2028"},
		CoverageTarget:       30,
		AskedPapersPerDay:    3,
		QualitySamplePercent: 5,
		AITakaPerMillion:     60,
		ClaudeModel:          "claude-haiku-5-5",
		ClaudeMonthlyDollars: 5,
		TakaPerDollar:        125,
		SMSTaka:              0.35,
		DeleteAfterDays:      7,
		Website:              DefaultWebsite(),
		Study:                DefaultStudy(),
		Public:               DefaultPublic(),
		Search:               DefaultSearch(),
		Trial:                DefaultTrial(),
		App:                  DefaultApp(),
		Leagues:              DefaultLeagues(),
		Community:            DefaultCommunity(),
		Activity:             DefaultActivity(),
		Groups:               DefaultGroups(),
		Chats:                DefaultChats(),
		Plans:                DefaultPlans(),
		Battles:              DefaultBattles(),
		Lab:                  DefaultLab(),
		Notifications:        DefaultNotifications(),
		CQMarking:            DefaultCQMarking(),
		Pool:                 DefaultPool(),
		SnapPerDay:           5,
		IELTSPerDay:          2,
		// A student who picked the wrong group, or moves up a class, fixes it a few times a year without waiting.
		StudyChangeFreeLimit:  5,
		StudyChangeWindowDays: 365,
		Adaptive:              DefaultAdaptive(),
		Portal:                DefaultPortal(),
		Parents:               DefaultParents(),
		Board:                 DefaultBoard(),
		IELTSForAll:           true,
		SpeakingPerDay:        1,
		SpeakingSeconds:       150,
		TranscribeModel:       "whisper-large-v3-turbo",
	}
}

// DefaultStudy is ten questions a day, half of them at most review, and one streak freeze earned by a seven-day run.
func DefaultStudy() Study {
	return Study{
		DailyCount: 10, ReviewShare: 50,
		XPCorrect: 2, XPReview: 3, XPDaily: 20, XPMock: 30,
		FreezeAfter: 7, MaxFreezes: 1,
		ReviewSteps:    []int{1, 3, 7, 21},
		PractisedAfter: 10, StrongScore: 70, MasteredScore: 80, MasteryAnswers: 10, MasteryDays: 2,
		DecayAfterDays: 21, DecayPerWeek: 5, XPLevel: 15,
	}
}

const key = "app"

func cacheKey() string {
	return "settings:" + key
}

// Get returns the saved settings over the defaults. The cache holds only the ciphertext...
func Get(ctx context.Context) (Settings, error) {
	cipher, err := cache.Remember(ctx, cacheKey(), time.Minute, func(ctx context.Context) (string, error) {
		value, err := db.Table("settings").WhereEq("key", key).Value[string](ctx, "value")
		if db.IsNotFound(err) {
			return "", nil
		}

		return value, err
	})
	if err != nil {
		return Settings{}, fmt.Errorf("load settings: %w", err)
	}

	s := Defaults()
	if cipher == "" {
		return s, nil
	}

	plain, err := crypt.DecryptString(ctx, cipher)
	if err != nil {
		return Settings{}, fmt.Errorf("decrypt settings: %w", err)
	}
	if err := json.Unmarshal([]byte(plain), &s); err != nil {
		return Settings{}, fmt.Errorf("decode settings: %w", err)
	}

	return s, nil
}

// Site is what every page of the website knows about reaching Prostuti. The support email and phone are left out unless
// an admin shows them.
func (s Settings) Site() map[string]any {
	site := map[string]any{"notice": s.Notice, "support_email": "", "support_phone": "", "support_form": s.SupportForm, "contact_form": s.ContactForm,
		"learn": s.Public.Learn.On, "circulars": s.Public.Circulars.On,
		"lab": s.Lab.OpenToVisitors()}
	if s.ShowSupportEmail {
		site["support_email"] = s.SupportEmail
	}
	if s.ShowSupportPhone {
		site["support_phone"] = s.SupportPhone
	}

	return site
}

func Save(ctx context.Context, s Settings, by *models.User) error {
	s.AndroidClientIDs = clean(s.AndroidClientIDs)
	s.GroqModels = clean(s.GroqModels)
	s.GeminiModels = clean(s.GeminiModels)
	s.Curricula = clean(s.Curricula)

	plain, err := json.Marshal(s)
	if err != nil {
		return err
	}
	cipher, err := crypt.EncryptString(ctx, string(plain))
	if err != nil {
		return err
	}

	values := db.Values{"value": cipher, "updated_at": date.Now(ctx)}
	if by != nil {
		values["updated_by"] = by.ID
	}
	if err := db.Table("settings").UpdateOrInsert(ctx, db.Values{"key": key}, values); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}

	return cache.Forget(ctx, cacheKey())
}

func clean(list []string) []string {
	out := []string{}
	for _, item := range list {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}

	return out
}

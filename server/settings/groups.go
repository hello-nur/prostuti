package settings

// Groups are the rules of study groups.
type Groups struct {
	On bool `json:"on"`
	// Max is how many groups a student may be in.
	Max int `json:"max"`
	// Typed lets members of Class 6 and above write posts and comments. Without it they send ready-made messages only.
	Typed          bool `json:"typed"`
	PostsPerDay    int  `json:"posts_per_day"`
	CommentsPerDay int  `json:"comments_per_day"`
	// HideAfter is how many members must report a post before it is hidden for staff to check.
	HideAfter int `json:"hide_after"`
	// PauseAfter is how many members must report a group before nobody new can join.
	PauseAfter        int `json:"pause_after"`
	PracticeQuestions int `json:"practice_questions"`
	PracticesPerDay   int `json:"practices_per_day"`
	// Public lets students start public groups and find them. PublicSize is the most members one can have.
	Public     bool `json:"public"`
	PublicSize int  `json:"public_size"`
	// Files lets members of Class 6 and above put photos and files on their posts, only where they may also type. Staff
	// can decide otherwise for one group.
	Files        bool `json:"files"`
	FilesPerPost int  `json:"files_per_post"`
	// FilesFree and FilesPremium count the last 24 hours.
	FilesFree     int `json:"files_free"`
	FilesPremium  int `json:"files_premium"`
	FileMBFree    int `json:"file_mb_free"`
	FileMBPremium int `json:"file_mb_premium"`
	// FileDays is how long a photo or file stays; 0 keeps it.
	FileDays int `json:"file_days"`
	// Ready are the messages students send with one tap.
	Ready []ReadyMessage `json:"ready"`
	// WorryWords hide a post at once, show its writer HelpEn or HelpBn, and call staff.
	WorryWords []string `json:"worry_words"`
	HelpEn     string   `json:"help_en"`
	HelpBn     string   `json:"help_bn"`
}

type ReadyMessage struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

// DefaultGroups keeps typed posts, photos and files off until someone on the team checks reports every day.
func DefaultGroups() Groups {
	return Groups{
		On: true, Max: 5, PostsPerDay: 5, CommentsPerDay: 30, HideAfter: 2, PauseAfter: 3, PracticeQuestions: 10, PracticesPerDay: 5,
		Public: true, PublicSize: 100, FilesPerPost: 4, FilesFree: 5, FilesPremium: 20, FileMBFree: 5, FileMBPremium: 10, FileDays: 30,
		Ready: []ReadyMessage{
			{"Well done!", "দারুণ করেছ!"},
			{"Let's practise", "চলো অনুশীলন করি"},
			{"Who can battle now?", "এখন কে ব্যাটল খেলবে?"},
			{"I finished today's practice", "আমি আজকের অনুশীলন শেষ করেছি"},
			{"Don't give up, we can do it", "হাল ছেড়ো না, আমরা পারব"},
			{"Thank you!", "ধন্যবাদ!"},
		},
		WorryWords: []string{"suicide", "kill myself", "want to die", "end my life", "hurt myself", "self harm", "cut myself",
			"morte chai", "more jabo", "bachte chai na", "আত্মহত্যা", "মরে যেতে চাই", "মরতে চাই", "বাঁচতে চাই না", "নিজেকে শেষ"},
		HelpEn: "You matter, and you do not have to face this alone. Please talk to someone you trust today. You can call the Child Helpline on 1098, free, day and night. Kaan Pete Roi listens on 09612-119911. If you are in danger now, call 999.",
		HelpBn: "তুমি গুরুত্বপূর্ণ, আর তোমাকে একা এর মুখোমুখি হতে হবে না। আজই বিশ্বাসের কারও সাথে কথা বলো। চাইল্ড হেল্পলাইন ১০৯৮ নম্বরে দিনরাত বিনা খরচে ফোন করা যায়। কান পেতে রই শোনে ০৯৬১২-১১৯৯১১ নম্বরে। এখনই বিপদে থাকলে ৯৯৯ নম্বরে ফোন করো।",
	}
}

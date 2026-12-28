package settings

import "slices"

// ChatMaxMB is the largest file size an admin can allow.
const ChatMaxMB = 20

// ChatKeepDays is the longest a reported file or message may wait for staff after its time, as the privacy page says.
const ChatKeepDays = 7

// The kinds of files an admin can allow.
const (
	ChatPhotos = "photos"
	ChatPDF    = "pdf"
	ChatOffice = "office"
	ChatPlain  = "text"
)

var ChatFileKinds = []string{ChatPhotos, ChatPDF, ChatOffice, ChatPlain}

// ChatPlan is how much someone may send in a chat, and how long it stays.
type ChatPlan struct {
	// PerDay and FilesPerDay count the last 24 hours.
	PerDay      int  `json:"per_day"`
	Files       bool `json:"files"`
	FilesPerDay int  `json:"files_per_day"`
	FileMB      int  `json:"file_mb"`
	// FileHours is how long a photo or file stays before it is deleted.
	FileHours int `json:"file_hours"`
	// MessageDays is how long a message stays; 0 keeps it.
	MessageDays int `json:"message_days"`
}

// Chats are the rules of private chats. The words that mean a student needs help, and the help text, are those of Groups.
type Chats struct {
	// Friends lets students who are friends write to each other.
	Friends bool `json:"friends"`
	// Teachers lets a teacher and the students of their classes write to each other.
	Teachers bool `json:"teachers"`
	// Admins lets teachers and other staff write with admins: everyone who holds the chats.answer permission.
	Admins bool `json:"admins"`
	// Students lets those same admins write to any student. A student can answer, but not start the chat.
	Students bool `json:"students"`
	// Staff lets staff write to each other, and teachers to the other teachers of their school.
	Staff bool `json:"staff"`
	// TypedFriends and TypedTeachers let them write their own words. Without it, and always with a Class 1–5 student,
	// they send ready-made messages only.
	TypedFriends  bool `json:"typed_friends"`
	TypedTeachers bool `json:"typed_teachers"`
	// AdminYoung lets admins write their own words and send files to Class 1–5 students, who still answer with ready-made
	// messages.
	AdminYoung bool `json:"admin_young"`
	// FilesFriends and FilesTeachers let them send photos and files, only where they may also type. An admin's own files
	// follow Admin.Files alone, and a person an admin chose follows their ChatAllowance.
	FilesFriends  bool `json:"files_friends"`
	FilesTeachers bool `json:"files_teachers"`
	// TypesStudents and TypesStaff are the kinds of files each may send.
	TypesStudents []string `json:"types_students"`
	TypesStaff    []string `json:"types_staff"`
	// KeepReported keeps a reported file or message past its time until staff have checked it, for KeepDays at most.
	KeepReported bool `json:"keep_reported"`
	KeepDays     int  `json:"keep_days"`
	// ReadAll lets staff who check chats read every chat. The chat says so, and only messages sent after that are read.
	ReadAll bool `json:"read_all"`
	// Free and Premium are the limits of students on each plan, Team those of teachers and other staff, and Admin
	// those of admins: everyone who holds the chats.answer permission. What someone sends follows their own plan then.
	Free    ChatPlan `json:"free"`
	Premium ChatPlan `json:"premium"`
	Team    ChatPlan `json:"team"`
	Admin   ChatPlan `json:"admin"`
	// The messages sent with one tap: between friends, from a student to a teacher, and from a teacher to a student.
	ReadyFriends []ReadyMessage `json:"ready_friends"`
	ReadyStudent []ReadyMessage `json:"ready_student"`
	ReadyTeacher []ReadyMessage `json:"ready_teacher"`
}

// DefaultChats keeps typing and files off for students until someone on the team checks reported messages every day.
func DefaultChats() Chats {
	return Chats{
		Friends: true, Teachers: true, Admins: true, Students: true, Staff: true, KeepReported: true, KeepDays: ChatKeepDays, ReadAll: true,
		TypesStudents: []string{ChatPhotos, ChatPDF}, TypesStaff: slices.Clone(ChatFileKinds),
		Free:    ChatPlan{PerDay: 200, Files: true, FilesPerDay: 10, FileMB: 5, FileHours: 24},
		Premium: ChatPlan{PerDay: 1000, Files: true, FilesPerDay: 50, FileMB: 10, FileHours: 24},
		Team:    ChatPlan{PerDay: 1000, Files: true, FilesPerDay: 100, FileMB: 10, FileHours: 24},
		Admin:   ChatPlan{PerDay: 5000, Files: true, FilesPerDay: 500, FileMB: ChatMaxMB, FileHours: 24},
		ReadyFriends: []ReadyMessage{
			{"Hi! How is your study going?", "কেমন আছ? পড়াশোনা কেমন চলছে?"},
			{"Let's practise together", "চলো একসাথে অনুশীলন করি"},
			{"Shall we play a live battle?", "লাইভ ব্যাটল খেলবে?"},
			{"I finished today's practice", "আমি আজকের অনুশীলন শেষ করেছি"},
			{"Yes", "হ্যাঁ"},
			{"Not now, later", "এখন না, পরে"},
			{"Well done!", "দারুণ করেছ!"},
			{"Good luck in your exam!", "পরীক্ষার জন্য শুভকামনা!"},
			{"Thank you!", "ধন্যবাদ!"},
		},
		ReadyStudent: []ReadyMessage{
			{"I have a question about the homework", "বাড়ির কাজ নিয়ে আমার একটি প্রশ্ন আছে"},
			{"I did not understand this chapter", "এই অধ্যায়টি আমি বুঝিনি"},
			{"I finished the homework", "আমি বাড়ির কাজ শেষ করেছি"},
			{"I need more time for the homework", "বাড়ির কাজের জন্য আমার আরও সময় দরকার"},
			{"Yes", "হ্যাঁ"},
			{"No", "না"},
			{"Thank you!", "ধন্যবাদ!"},
		},
		ReadyTeacher: []ReadyMessage{
			{"Please finish your homework", "বাড়ির কাজ শেষ করো"},
			{"I will explain it in the next class", "পরের ক্লাসে বুঝিয়ে দেব"},
			{"Read the chapter once more, then practise", "অধ্যায়টি আরেকবার পড়ে অনুশীলন করো"},
			{"You can take more time", "তুমি আরও সময় নিতে পারো"},
			{"Did you understand it?", "বুঝতে পেরেছ?"},
			{"Well done!", "দারুণ করেছ!"},
			{"Yes", "হ্যাঁ"},
			{"No", "না"},
		},
	}
}

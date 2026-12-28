package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
	"app/settings"
)

// ChatRule is a chat rule someone ran into, in English and Bangla.
type ChatRule string

func (r ChatRule) Error() string { return string(r) }

const (
	ErrChatPerson = ChatRule("You cannot write to this person. · এই মানুষকে বার্তা পাঠানো যাবে না।")
	ErrChatClosed = ChatRule("You cannot write in this chat right now. · এই চ্যাটে এখন লেখা যাবে না।")
	ErrChatTyped  = ChatRule("Only ready-made messages can be sent here. · এখানে শুধু তৈরি বার্তা পাঠানো যায়।")
	ErrChatEmpty  = ChatRule("Write something first. · আগে কিছু লেখো।")
	ErrChatWords  = ChatRule("Please write without rude words. · অশোভন শব্দ ছাড়া লেখো।")
	ErrChatShare  = ChatRule("Phone numbers, emails and links are not allowed. This keeps everyone safe. · ফোন নম্বর, ইমেইল ও লিংক দেওয়া যাবে না। এতে সবাই নিরাপদ থাকে।")
	ErrChatSeen   = ChatRule("This message was already seen, so it cannot be changed. · বার্তাটি দেখা হয়ে গেছে, তাই আর বদলানো যাবে না।")
	ErrChatLimit  = ChatRule("You have sent enough messages for today. Come back tomorrow. · আজকের মতো যথেষ্ট বার্তা পাঠিয়েছ। কাল আবার এসো।")
)

const (
	chatShown    = 50
	chatMost     = 1000
	contactsMost = 50
)

// ages puts students in steps, so private chat never joins children with grown-ups. Only students on the same step or the
// next one can write to each other, and Class 1–5 students only among themselves.
const (
	ageYoung = iota
	ageSchool
	ageCollege
	ageAdmission
	ageGrown
	ageUnknown
)

func ageStep(level, track string) int {
	switch level {
	case YoungLevel, "ebtedayi":
		return ageYoung
	case "junior", "ssc", "dakhil", "ssc-voc":
		return ageSchool
	case "hsc", "alim", "hsc-voc", "hsc-bm":
		return ageCollege
	case "o-a-level":
		if strings.HasPrefix(track, "a-level") {
			return ageCollege
		}
		return ageSchool
	case "admission":
		return ageAdmission
	case "jobs", "diploma", "ielts":
		return ageGrown
	case "english":
		if track == "english-adult" {
			return ageGrown
		}
		return ageSchool
	}

	return ageUnknown
}

type studyPlace struct {
	Level string `db:"level"`
	Track string `db:"track"`
}

// agesFit reports whether two students are close enough in age. A level an admin added later fits only itself.
func agesFit(a, b studyPlace) bool {
	x, y := ageStep(a.Level, a.Track), ageStep(b.Level, b.Track)
	switch {
	case a.Level == "" || b.Level == "":
		return false
	case x == ageUnknown || y == ageUnknown:
		return a.Level == b.Level
	case x == ageYoung || y == ageYoung:
		return x == y
	}

	return max(x, y)-min(x, y) <= 1
}

func placeOf(ctx context.Context, userID int64) (studyPlace, error) {
	rows, err := db.Select[studyPlace](ctx, `select coalesce(level, '') as level, coalesce(track, '') as track from students where user_id = ?`, userID)
	if err != nil || len(rows) == 0 {
		return studyPlace{}, err
	}

	return rows[0], nil
}

// chatKind is how two people may write to each other right now, or "" when they may not.
func chatKind(ctx context.Context, cfg settings.Settings, a, b *models.User) (models.ChatKind, error) {
	if a.ID == b.ID || a.BlockedAt != nil || b.BlockedAt != nil {
		return "", nil
	}
	switch {
	case a.IsStaff() && b.IsStaff():
		ok, err := staffMayChat(ctx, cfg.Chats, a, b)
		if err != nil || !ok {
			return "", err
		}
		return models.ChatStaff, nil
	case a.IsStaff():
		return classChat(ctx, cfg.Chats, a, b)
	case b.IsStaff():
		return classChat(ctx, cfg.Chats, b, a)
	}

	if !cfg.Chats.Friends || !a.ChatWrites || !b.ChatWrites {
		return "", nil
	}
	friends, err := AreFriends(ctx, a.ID, b.ID)
	if err != nil || !friends {
		return "", err
	}
	reported, err := db.Table("user_reports").WhereRaw("(user_id = ? and reported_id = ?) or (user_id = ? and reported_id = ?)", a.ID, b.ID, b.ID, a.ID).Exists(ctx)
	if err != nil || reported {
		return "", err
	}
	mine, err := placeOf(ctx, a.ID)
	if err != nil {
		return "", err
	}
	theirs, err := placeOf(ctx, b.ID)
	if err != nil || !agesFit(mine, theirs) {
		return "", err
	}

	return models.ChatFriends, nil
}

// classChat lets a teacher write with the students of their classes, and an admin with any student.
func classChat(ctx context.Context, cfg settings.Chats, staff, student *models.User) (models.ChatKind, error) {
	if ok, err := WritesToStudents(ctx, cfg, staff); err != nil || ok {
		return models.ChatClass, err
	}
	if ok, err := teaches(ctx, cfg, staff, student); err != nil || !ok {
		return "", err
	}

	return models.ChatClass, nil
}

// teaches reports whether the student is in one of the teacher's classes, and the two may write to each other for that.
func teaches(ctx context.Context, cfg settings.Chats, teacher, student *models.User) (bool, error) {
	if !cfg.Teachers || !teacher.ChatWrites {
		return false, nil
	}
	access, err := teacher.Access(ctx)
	if err != nil || !access.Can(permissions.ClassesTeach, models.Anywhere) {
		return false, err
	}

	return db.SelectOne[bool](ctx, `select exists (select 1 from classrooms c join classroom_members m on m.classroom_id = c.id
		where c.teacher_id = ? and m.user_id = ?)`, teacher.ID, student.ID)
}

// WritesToStudents reports whether someone is an admin who may write to any student.
func WritesToStudents(ctx context.Context, cfg settings.Chats, user *models.User) (bool, error) {
	if !cfg.Students || !user.IsStaff() {
		return false, nil
	}
	access, err := user.Access(ctx)

	return err == nil && access.Can(permissions.ChatsAnswer, models.Anywhere), err
}

// staffMayChat lets everyone who works here write with admins, panel staff with each other, and teachers with the other
// teachers of their school. Teachers sign up themselves, so they do not reach the rest of the staff.
func staffMayChat(ctx context.Context, cfg settings.Chats, a, b *models.User) (bool, error) {
	x, err := a.Access(ctx)
	if err != nil {
		return false, err
	}
	y, err := b.Access(ctx)
	if err != nil {
		return false, err
	}
	switch {
	case x.Can(permissions.ChatsAnswer, models.Anywhere) || y.Can(permissions.ChatsAnswer, models.Anywhere):
		return cfg.Admins, nil
	case !cfg.Staff:
		return false, nil
	case !x.OnlyTeaches() && !y.OnlyTeaches():
		return true, nil
	case x.OnlyTeaches() && y.OnlyTeaches():
		return db.SelectOne[bool](ctx, `select exists (select 1 from teacher_applications p join teacher_applications q on q.school_id = p.school_id
			where p.user_id = ? and q.user_id = ? and p.status = ? and q.status = ?)`, a.ID, b.ID, models.Approved, models.Approved)
	}

	return false, nil
}

// ChatContact is someone the person can write to.
type ChatContact struct {
	UserID int64           `json:"user_id"`
	Name   string          `json:"name"`
	Kind   models.ChatKind `json:"kind"`
	// About tells who they are: a class name for teachers and students, a role for staff.
	About string `json:"about"`
}

// ChatContacts lists whom the person can start a chat with, narrowed by part of a name.
func ChatContacts(ctx context.Context, user *models.User, text string) ([]ChatContact, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(text)) + "%"
	type row struct {
		ID    int64  `db:"id"`
		About string `db:"about"`
	}
	// The query finds everyone who might do, and chatKind decides, so a list never offers what sending would refuse.
	query := `select u.id, '' as about from friendships f join users u on u.id = case when f.user_id = ? then f.friend_id else f.user_id end
			where (f.user_id = ? or f.friend_id = ?) and f.accepted_at is not null and u.blocked_at is null and u.name ilike ?
		union all select u.id, string_agg(distinct c.name, ', ') from classroom_members m join classrooms c on c.id = m.classroom_id
			join users u on u.id = c.teacher_id where m.user_id = ? and u.blocked_at is null and u.name ilike ? group by u.id`
	args := []any{user.ID, user.ID, user.ID, like, user.ID, like}
	if user.IsStaff() {
		query = `select u.id, string_agg(distinct r.name_en, ', ') as about, u.name from users u join user_roles ur on ur.user_id = u.id
				join roles r on r.id = ur.role_id and r.slug <> ? where u.role <> ? and u.id <> ? and u.blocked_at is null and u.name ilike ? group by u.id
			union all select u.id, string_agg(distinct c.name, ', '), u.name from classrooms c join classroom_members m on m.classroom_id = c.id
				join users u on u.id = m.user_id where c.teacher_id = ? and u.role = ? and u.blocked_at is null and u.name ilike ? group by u.id`
		query = "select id, about from (" + query + ") x order by name, id"
		args = []any{models.StudentRoleSlug, models.StudentRole, user.ID, like, user.ID, models.StudentRole, like}
		admin, err := WritesToStudents(ctx, cfg.Chats, user)
		if err != nil {
			return nil, err
		}
		// Only a search finds the other students, because there are too many to list.
		if admin && strings.TrimSpace(text) != "" {
			query = "(" + query + `) union all (select u.id, concat_ws(', ', l.name_en, t.name_en, coalesce(c.name_en, nullif(s.institution, '')))
				from users u left join students s on s.user_id = u.id left join levels l on l.slug = s.level
				left join tracks t on t.slug = s.track left join schools c on c.id = s.school_id
				where u.role = ? and u.blocked_at is null and u.name ilike ? and not exists (select 1 from classrooms k
					join classroom_members m on m.classroom_id = k.id where k.teacher_id = ? and m.user_id = u.id)
				order by u.name, u.id limit ?)`
			args = append(args, models.StudentRole, like, user.ID, contactsMost)
		}
	}
	rows, err := db.Select[row](ctx, query, args...)
	if err != nil {
		return nil, err
	}

	out := []ChatContact{}
	for _, r := range rows {
		other, err := model.Find[models.User](ctx, r.ID)
		if err != nil {
			return nil, err
		}
		kind, err := chatKind(ctx, cfg, user, &other)
		if err != nil {
			return nil, err
		}
		if kind == "" {
			continue
		}
		out = append(out, ChatContact{UserID: other.ID, Name: other.Name, Kind: kind, About: r.About})
		if len(out) == contactsMost {
			break
		}
	}
	slices.SortStableFunc(out, func(a, b ChatContact) int { return strings.Compare(a.Name, b.Name) })

	return out, nil
}

// OpenChat finds the chat with someone, or starts it when the two may write to each other.
func OpenChat(ctx context.Context, user *models.User, otherID int64) (models.Chat, error) {
	none := models.Chat{}
	other, err := model.Find[models.User](ctx, otherID)
	if db.IsNotFound(err) {
		return none, ErrChatPerson
	}
	if err != nil {
		return none, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return none, err
	}
	kind, err := chatKind(ctx, cfg, user, &other)
	if err != nil {
		return none, err
	}
	if kind == "" {
		return none, ErrChatPerson
	}
	if other.IsStaff() && !user.IsStaff() {
		if ok, err := mayStart(ctx, cfg.Chats, user, &other); err != nil {
			return none, err
		} else if !ok {
			return none, ErrChatPerson
		}
	}
	low, high, now := min(user.ID, otherID), max(user.ID, otherID), date.Now(ctx)

	var chat models.Chat
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("chats").InsertOrIgnore(ctx, db.Values{"kind": kind, "low_id": low, "high_id": high, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		chat, err = model.Query[models.Chat]().WhereEq("low_id", low).WhereEq("high_id", high).WhereEq("kind", kind).First(ctx)
		if err != nil {
			return err
		}
		for _, id := range []int64{low, high} {
			if _, err := db.Table("chat_members").InsertOrIgnore(ctx, db.Values{"chat_id": chat.ID, "user_id": id, "created_at": now, "updated_at": now}); err != nil {
				return err
			}
		}
		return nil
	})

	return chat, err
}

// mayStart reports whether a student may open the chat with someone on the staff: always with their teacher, and with an
// admin once that admin has opened it.
func mayStart(ctx context.Context, cfg settings.Chats, student, staff *models.User) (bool, error) {
	if ok, err := teaches(ctx, cfg, staff, student); err != nil || ok {
		return ok, err
	}

	return db.Table("chats").WhereEq("low_id", min(student.ID, staff.ID)).WhereEq("high_id", max(student.ID, staff.ID)).
		WhereEq("kind", models.ChatClass).Exists(ctx)
}

// ChatRow is one chat in a person's list.
type ChatRow struct {
	ID     int64                  `json:"id" db:"id"`
	Kind   models.ChatKind        `json:"kind" db:"kind"`
	Name   string                 `json:"name" db:"name"`
	Mine   bool                   `json:"mine" db:"mine"`
	Type   models.ChatMessageKind `json:"type" db:"type"`
	Body   string                 `json:"body" db:"body"`
	BodyBn *string                `json:"body_bn" db:"body_bn"`
	LastAt time.Time              `json:"last_at" db:"last_at"`
	Unread int                    `json:"unread" db:"unread"`
	Muted  bool                   `json:"muted" db:"muted"`
	// Shown is whether the reader may know when the other person is here, Online whether they are, and LastSeenAt when
	// they last were.
	Shown      bool       `json:"shown" db:"shown"`
	Online     bool       `json:"online" db:"online"`
	LastSeenAt *time.Time `json:"last_seen_at" db:"last_seen_at"`
}

// seenMessage is true for a message m that the reader may see: a hidden one is there only for its writer, a deleted one
// for nobody, and a reported one no longer for whoever reported it. It takes the reader's id twice.
const seenMessage = `(m.deleted_at is null and (m.expires_at is null or m.expires_at > now()) and (m.hidden_at is null or m.user_id = ?)
	and not exists (select 1 from chat_message_reports r where r.chat_message_id = m.id and r.user_id = ?))`

// ChatsOf lists the person's chats, the latest first.
func ChatsOf(ctx context.Context, user *models.User) ([]ChatRow, error) {
	admin, err := isChatAdmin(ctx, user)
	if err != nil {
		return nil, err
	}
	userID := user.ID
	rows, err := db.Select[ChatRow](ctx, `select c.id, c.kind, u.name, l.user_id = ? as mine, l.kind as type, l.body, l.body_bn, l.created_at as last_at, me.muted,
			u.last_seen_at, ? or (u.chat_presence and (c.kind <> ? or coalesce(s.listed, false))
				and not exists (select 1 from chat_members x where x.chat_id = c.id and x.blocked_at is not null)) as shown,
			cast((select count(*) from chat_messages m where m.chat_id = c.id and m.user_id <> ? and m.id > me.read_id and `+seenMessage+`) as integer) as unread
		from chat_members me join chats c on c.id = me.chat_id join users u on u.id = case when c.low_id = me.user_id then c.high_id else c.low_id end
		left join students s on s.user_id = u.id
		join lateral (select m.* from chat_messages m where m.chat_id = c.id and `+seenMessage+` order by m.id desc limit 1) l on true
		where me.user_id = ? order by l.id desc limit 200`, userID, admin, models.ChatFriends, userID, userID, userID, userID, userID, userID)
	for i := range rows {
		rows[i].Online, rows[i].LastSeenAt = presence(ctx, rows[i].Shown, rows[i].LastSeenAt)
	}

	return rows, err
}

// presence tells whether someone is online and when they were last here, when that may be shown.
func presence(ctx context.Context, shown bool, seen *time.Time) (bool, *time.Time) {
	if !shown || seen == nil {
		return false, nil
	}

	return seen.After(date.Now(ctx).Add(-OnlineFor)), seen
}

// isChatAdmin reports whether someone is an admin in chats, who sees when anyone was here and what they read.
func isChatAdmin(ctx context.Context, user *models.User) (bool, error) {
	if !user.IsStaff() {
		return false, nil
	}
	access, err := user.Access(ctx)

	return err == nil && access.Can(permissions.ChatsAnswer, models.Anywhere), err
}

// ChatPrivacy is what someone shows and allows in their chats.
type ChatPrivacy struct {
	Presence bool `json:"presence"`
	Receipts bool `json:"receipts"`
	Writes   bool `json:"writes"`
	// Whom says who writes to them, for the third choice: "friends", "students", or "" when it does not apply.
	Whom string `json:"whom"`
}

func ChatPrivacyOf(ctx context.Context, user *models.User) (ChatPrivacy, error) {
	p := ChatPrivacy{Presence: user.ChatPresence, Receipts: user.ChatReceipts, Writes: user.ChatWrites, Whom: "friends"}
	if !user.IsStaff() {
		return p, nil
	}
	access, err := user.Access(ctx)
	p.Whom = ""
	if err == nil && access.Can(permissions.ClassesTeach, models.Anywhere) {
		p.Whom = "students"
	}

	return p, err
}

// UnreadChats counts the chats with something new for the person. Muted ones do not count.
func UnreadChats(ctx context.Context, userID int64) (int, error) {
	return db.SelectOne[int](ctx, `select cast(count(*) as integer) from chat_members me where me.user_id = ? and not me.muted and exists (
		select 1 from chat_messages m where m.chat_id = me.chat_id and m.user_id <> ? and m.id > me.read_id and `+seenMessage+`)`, userID, userID, userID, userID)
}

type ChatMessageView struct {
	ID     int64                  `json:"id" db:"id"`
	Mine   bool                   `json:"mine" db:"mine"`
	Kind   models.ChatMessageKind `json:"kind" db:"kind"`
	Body   string                 `json:"body" db:"body"`
	BodyBn *string                `json:"body_bn" db:"body_bn"`
	// Hidden and Worry are told only to the writer.
	Hidden    bool          `json:"hidden" db:"hidden"`
	Worry     bool          `json:"worry" db:"worry"`
	CreatedAt time.Time     `json:"created_at" db:"created_at"`
	File      *ChatFileView `json:"file" db:"-"`
	// Seen is whether the other person has seen a message of the reader's own.
	Seen bool `json:"seen" db:"-"`
	// Edited is whether its writer changed it, and Editable whether the reader, who wrote it, still can.
	Edited   bool `json:"edited" db:"edited"`
	Editable bool `json:"editable" db:"-"`
}

// ChatView is an open chat as one of its two people sees it.
type ChatView struct {
	ID   int64           `json:"id"`
	Kind models.ChatKind `json:"kind"`
	Name string          `json:"name"`
	// Open is whether the person may write now. It does not say when the other side stopped the chat.
	Open bool `json:"open"`
	// Stopped is whether this person stopped messages themselves, and can allow them again.
	Stopped bool `json:"stopped"`
	Muted   bool `json:"muted"`
	// Team tells a student that this is an admin of Prostuti and not their teacher.
	Team bool `json:"team"`
	// TeamReads is whether admins can read this chat, which the chat has to say.
	TeamReads bool `json:"team_reads"`
	// Shown is whether the reader may know when the other person is here, Online whether they are, and LastSeenAt when
	// they last were.
	Shown      bool       `json:"shown"`
	Online     bool       `json:"online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	// Typing is whether the other person is writing right now.
	Typing bool                    `json:"typing"`
	Typed  bool                    `json:"typed"`
	Ready  []settings.ReadyMessage `json:"ready"`
	Files  *ChatFileRules          `json:"files"`
	// SeenID is the last message the other person has seen.
	SeenID   int64             `json:"seen_id"`
	HelpEn   string            `json:"help_en,omitempty"`
	HelpBn   string            `json:"help_bn,omitempty"`
	Messages []ChatMessageView `json:"messages"`
	More     bool              `json:"more"`
}

// chatSides is a chat with both people and what they set, and whether one may write to the other.
type chatSides struct {
	chat         *models.Chat
	me, them     models.ChatMember
	user, other  *models.User
	open         bool
	typed, staff bool
	// team is whether the other person is an admin, for a student who is not in a class of theirs.
	team  bool
	ready []settings.ReadyMessage
	// plan holds the limits of the person who opened the chat.
	plan settings.ChatPlan
	// admin is whether they are an admin, and allowed is what an admin decided for them alone, if anything.
	admin   bool
	allowed *models.ChatAllowance
}

// chatPlan is how much someone may send, and what was decided for them alone.
func chatPlan(ctx context.Context, cfg settings.Chats, user *models.User) (plan settings.ChatPlan, admin bool, allowed *models.ChatAllowance, err error) {
	if admin, err = isChatAdmin(ctx, user); err != nil {
		return plan, admin, nil, err
	}
	switch {
	case admin:
		plan = cfg.Admin
	case user.IsStaff():
		plan = cfg.Team
	case user.IsPremium(date.Now(ctx)):
		plan = cfg.Premium
	default:
		plan = cfg.Free
	}
	found, err := model.Query[models.ChatAllowance]().WhereEq("user_id", user.ID).First(ctx)
	if db.IsNotFound(err) {
		return plan, admin, nil, nil
	}
	if err != nil {
		return plan, admin, nil, err
	}
	for own, limit := range map[*int]*int{found.FilesPerDay: &plan.FilesPerDay, found.FileMB: &plan.FileMB, found.FileHours: &plan.FileHours} {
		if own != nil {
			*limit = *own
		}
	}

	return plan, admin, &found, nil
}

func openSides(ctx context.Context, cfg settings.Settings, user *models.User, chat *models.Chat) (chatSides, error) {
	plan, admin, allowed, err := chatPlan(ctx, cfg.Chats, user)
	if err != nil {
		return chatSides{}, err
	}
	// Someone chosen to send files may also write with them.
	chosen := allowed != nil && allowed.Files
	s := chatSides{chat: chat, plan: plan, admin: admin, allowed: allowed, user: user, staff: chat.Kind == models.ChatStaff, ready: []settings.ReadyMessage{}}
	other, err := model.Find[models.User](ctx, chat.Other(user.ID))
	if err != nil {
		return s, err
	}
	s.other = &other
	members, err := model.Query[models.ChatMember]().WhereEq("chat_id", chat.ID).Get(ctx)
	if err != nil {
		return s, err
	}
	for _, m := range members {
		if m.UserID == user.ID {
			s.me = m
		} else {
			s.them = m
		}
	}
	kind, err := chatKind(ctx, cfg, user, s.other)
	if err != nil {
		return s, err
	}
	s.open = kind == chat.Kind && s.me.BlockedAt == nil && s.them.BlockedAt == nil

	switch chat.Kind {
	case models.ChatStaff:
		s.typed = true
	case models.ChatFriends:
		s.ready = cfg.Chats.ReadyFriends
		s.typed, err = mayType(ctx, cfg.Chats.TypedFriends || chosen, user.ID, s.other.ID)
	case models.ChatClass:
		student, on := user.ID, cfg.Chats.TypedTeachers || chosen
		s.ready = cfg.Chats.ReadyStudent
		if user.IsStaff() {
			student, s.ready = s.other.ID, cfg.Chats.ReadyTeacher
			admin, err := WritesToStudents(ctx, cfg.Chats, user)
			if err != nil {
				return s, err
			}
			if admin && cfg.Chats.AdminYoung {
				s.typed = true
				return s, nil
			}
			on = on || admin
		} else {
			taught, err := teaches(ctx, cfg.Chats, s.other, user)
			if err != nil {
				return s, err
			}
			s.team = !taught && kind == models.ChatClass
		}
		s.typed, err = mayType(ctx, on, student)
	}

	return s, err
}

// mayType reports whether a chat with these students takes their own words: never with one of Class 1–5, or one whose
// class is not known.
func mayType(ctx context.Context, on bool, students ...int64) (bool, error) {
	if !on {
		return false, nil
	}
	for _, id := range students {
		place, err := placeOf(ctx, id)
		if err != nil || place.Level == "" || ageStep(place.Level, place.Track) == ageYoung {
			return false, err
		}
	}

	return true, nil
}

// ViewChat opens a chat and marks it read.
func ViewChat(ctx context.Context, user *models.User, chat *models.Chat, shown int) (ChatView, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return ChatView{}, err
	}
	s, err := openSides(ctx, cfg, user, chat)
	if err != nil {
		return ChatView{}, err
	}
	v := ChatView{
		ID: chat.ID, Kind: chat.Kind, Name: s.other.Name, Open: s.open, Stopped: s.me.BlockedAt != nil, Muted: s.me.Muted,
		Typed: s.typed, Ready: s.ready, Team: s.team, TeamReads: cfg.Chats.ReadAll,
	}
	admin, err := isChatAdmin(ctx, user)
	if err != nil {
		return v, err
	}
	if admin || s.other.ChatReceipts {
		v.SeenID = s.them.ReadID
	}
	if v.Shown, err = s.showsPresence(ctx, admin); err != nil {
		return v, err
	}
	v.Online, v.LastSeenAt = presence(ctx, v.Shown, s.other.LastSeenAt)
	if s.filesOn(cfg.Chats) {
		v.Files = &ChatFileRules{Types: chatTypes(cfg.Chats, user), MB: s.plan.FileMB, Hours: s.plan.FileHours}
	}
	if s.open {
		if _, v.Typing, err = cache.Get[bool](ctx, typingKey(chat.ID, s.other.ID)); err != nil {
			return v, err
		}
	}
	limit := min(max(shown, 0)+chatShown, chatMost)
	v.Messages, err = db.Select[ChatMessageView](ctx, `select m.id, m.user_id = ? as mine, m.kind, m.body, m.body_bn, m.created_at,
			m.hidden_at is not null as hidden, m.edited_at is not null as edited, m.worry and m.user_id = ? as worry
		from chat_messages m where m.chat_id = ? and `+seenMessage+` order by m.id desc limit ?`, user.ID, user.ID, chat.ID, user.ID, user.ID, limit+1)
	if err != nil {
		return v, err
	}
	if len(v.Messages) > limit {
		v.Messages, v.More = v.Messages[:limit], limit < chatMost
	}
	slices.Reverse(v.Messages)
	var withFile []int64
	for _, m := range v.Messages {
		if m.Worry {
			v.HelpEn, v.HelpBn = cfg.Groups.HelpEn, cfg.Groups.HelpBn
		}
		if m.Kind == models.ChatWithFile {
			withFile = append(withFile, m.ID)
		}
	}
	files, err := chatFilesOf(ctx, withFile, false)
	if err != nil {
		return v, err
	}
	for i, m := range v.Messages {
		v.Messages[i].File = files[m.ID]
		v.Messages[i].Seen = m.Mine && m.ID <= v.SeenID
		v.Messages[i].Editable = m.Mine && s.mayEdit(admin) && m.ID > s.them.ReadID && !m.Hidden && !m.Worry
	}
	if n := len(v.Messages); n > 0 && v.Messages[n-1].ID > s.me.ReadID {
		if _, err := db.Table("chat_members").WhereEq("id", s.me.ID).WhereLt("read_id", v.Messages[n-1].ID).
			Update(ctx, db.Values{"read_id": v.Messages[n-1].ID}); err != nil {
			return v, err
		}
	}

	return v, ReadMessagesFor(ctx, user.ID, chatURL(ctx, user, chat.ID))
}

// typingFor is how long someone counts as typing after the last sign of it. Their page sends one every few seconds.
const typingFor = 7 * time.Second

func typingKey(chatID, userID int64) string { return fmt.Sprintf("chat-typing:%d:%d", chatID, userID) }

// ChatTyping notes that the person is writing in the chat.
func ChatTyping(ctx context.Context, userID int64, chat *models.Chat) error {
	return cache.Put(ctx, typingKey(chat.ID, userID), true, typingFor)
}

// showsPresence reports whether the reader may know when the other person is here. A friend also has to be in the list of
// students, and nobody knows it in a stopped chat.
func (s chatSides) showsPresence(ctx context.Context, admin bool) (bool, error) {
	switch {
	case admin:
		return true, nil
	case !s.other.ChatPresence || s.me.BlockedAt != nil || s.them.BlockedAt != nil:
		return false, nil
	case s.chat.Kind != models.ChatFriends:
		return true, nil
	}

	return db.Table("students").WhereEq("user_id", s.other.ID).WhereEq("listed", true).Exists(ctx)
}

// chatURL is where a person reads a chat: the student site, the teacher panel or the admin panel.
func chatURL(ctx context.Context, user *models.User, chatID int64) string {
	return fmt.Sprintf("%s/%d", ChatHome(ctx, user), chatID)
}

// ChatHome is where a person's chats are.
func ChatHome(ctx context.Context, user *models.User) string {
	if !user.IsStaff() {
		return "/chats"
	}
	if access, err := user.Access(ctx); err == nil && access.OnlyTeaches() && access.Can(permissions.ClassesTeach, models.Anywhere) {
		return "/teacher/chats"
	}

	return "/admin/chats"
}

// ChatInput is what someone sends. Ready is the number of a ready-made message, counted from 0. A file may come with
// words of their own.
type ChatInput struct {
	Body  string
	Ready *int
	File  *ChatUpload
	// Language is bn or en, for a ready-made message. It stays in it for everyone.
	Language string
	// Told is whether the writer's page says so when admins can read the chat. Older apps do not.
	Told bool
}

// SendChat sends a message. A student's words about self-harm always call staff; between friends the message is hidden
// too, and a teacher still sees it.
func SendChat(ctx context.Context, user *models.User, chat *models.Chat, in ChatInput) (*models.ChatMessage, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	s, err := openSides(ctx, cfg, user, chat)
	if err != nil {
		return nil, err
	}
	if !s.open {
		return nil, ErrChatClosed
	}
	if err := cache.Forget(ctx, typingKey(chat.ID, user.ID)); err != nil {
		return nil, err
	}
	message := models.ChatMessage{ChatID: chat.ID, UserID: user.ID, StaffOpen: cfg.Chats.ReadAll && in.Told}
	if err := fillChat(ctx, cfg, s, &message, in); err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	if days := s.plan.MessageDays; days > 0 {
		message.ExpiresAt = new(now.AddDate(0, 0, days))
	}
	var file *models.ChatFile
	if in.File != nil {
		if !s.filesOn(cfg.Chats) {
			return nil, ErrChatFiles
		}
		read, data, err := readChatFile(chatTypes(cfg.Chats, user), in.File, s.plan.FileMB)
		if err != nil {
			return nil, err
		}
		read.ExpiresAt = now.Add(time.Duration(s.plan.FileHours) * time.Hour)
		if read.Path, err = keepChatFile(ctx, chatDir, data); err != nil {
			return nil, err
		}
		file = &read
	}

	var waiting bool
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Holding the sender's own row keeps a burst of requests inside the daily limits.
		if _, err := db.Exec(ctx, `select 1 from users where id = ? for no key update`, user.ID); err != nil {
			return err
		}
		sent, err := db.SelectOne[struct {
			Messages int `db:"messages"`
			Files    int `db:"files"`
		}](ctx, `select cast(count(*) as integer) as messages, cast(count(*) filter (where kind = ?) as integer) as files
			from chat_messages where user_id = ? and created_at >= ?`, models.ChatWithFile, user.ID, now.Add(-24*time.Hour))
		if err != nil {
			return err
		}
		if sent.Messages >= s.plan.PerDay {
			return ErrChatLimit
		}
		if file != nil && sent.Files >= s.plan.FilesPerDay {
			return ErrChatFileDay
		}
		waiting, err = db.SelectOne[bool](ctx, `select exists (select 1 from chat_messages m where m.chat_id = ? and m.user_id = ? and m.id > ? and `+seenMessage+`)`,
			chat.ID, user.ID, s.them.ReadID, s.other.ID, s.other.ID)
		if err != nil {
			return err
		}
		if err := model.Create(ctx, &message); err != nil {
			return err
		}
		if file != nil {
			file.ChatMessageID = message.ID
			if err := model.Create(ctx, file); err != nil {
				return err
			}
		}
		return model.Update(ctx, chat, db.Values{"last_at": now})
	})
	if err != nil {
		if file != nil {
			err = errors.Join(err, dropChatFile(ctx, file.Path))
		}
		return nil, err
	}
	if message.Worry {
		if err := callChatStaff(ctx, user, message.ID); err != nil {
			return nil, err
		}
	}
	// One notification is enough until they open the chat.
	if waiting || message.HiddenAt != nil || s.them.Muted {
		return &message, nil
	}

	return &message, Notify(ctx, []int64{s.other.ID}, Note{
		Kind: models.NoteChat, TitleEn: "New message", TitleBn: "নতুন বার্তা",
		BodyEn: user.Name + " sent you a message.", BodyBn: user.Name + " একটি বার্তা পাঠিয়েছে।",
		URL: chatURL(ctx, s.other, chat.ID), Dedupe: fmt.Sprintf("chat:%d", message.ID),
	})
}

// mayEdit reports whether the person may change messages here that were not seen yet. Someone who hides what they read
// would give it away by an edit that is refused, so only an admin edits what is sent to them.
func (s chatSides) mayEdit(admin bool) bool {
	return s.open && s.typed && (admin || s.other.ChatReceipts)
}

// EditChat changes the words of the person's own message until the other person has seen it. They follow the same rules
// as a new message. A message staff are called for stays as it is.
func EditChat(ctx context.Context, user *models.User, chat *models.Chat, message *models.ChatMessage, body string) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	s, err := openSides(ctx, cfg, user, chat)
	if err != nil {
		return err
	}
	switch {
	case !s.open:
		return ErrChatClosed
	case !s.typed:
		return ErrChatTyped
	case !s.mayEdit(s.admin) || message.HiddenAt != nil || message.Worry:
		return ErrChatSeen
	}
	in := ChatInput{Body: body}
	if message.Kind == models.ChatWithFile {
		in.File = &ChatUpload{} // the file stays, so its words may be empty
	}
	edited := models.ChatMessage{}
	if err := fillChat(ctx, cfg, s, &edited, in); err != nil {
		return err
	}
	if edited.Body == message.Body {
		return nil
	}
	// The other person may open the chat at this very moment, so the database decides.
	changed, err := db.Exec(ctx, `update chat_messages m set body = ?, body_bn = null, kind = ?, worry = ?, hidden_at = ?, edited_at = ?, updated_at = ?,
			first_body = coalesce(m.first_body, m.body)
		where m.id = ? and m.deleted_at is null and m.hidden_at is null and not m.worry
			and not exists (select 1 from chat_members r where r.chat_id = m.chat_id and r.user_id <> m.user_id and r.read_id >= m.id)`,
		edited.Body, edited.Kind, edited.Worry, edited.HiddenAt, date.Now(ctx), date.Now(ctx), message.ID)
	if err != nil {
		return err
	}
	if n, err := changed.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrChatSeen
	}
	if edited.Worry {
		return callChatStaff(ctx, user, message.ID)
	}

	return nil
}

// fillChat works out what kind of message it is and checks its words. Staff writing to each other are not checked.
func fillChat(ctx context.Context, cfg settings.Settings, s chatSides, message *models.ChatMessage, in ChatInput) error {
	if in.Ready != nil {
		if *in.Ready < 0 || *in.Ready >= len(s.ready) {
			return ErrChatEmpty
		}
		m := s.ready[*in.Ready]
		message.Kind, message.Body = models.ChatReady, m.En
		if in.Language == "bn" {
			message.Body = m.Bn
		}

		return nil
	}
	message.Kind, message.Body = models.ChatText, strings.TrimSpace(in.Body)
	if in.File != nil {
		message.Kind = models.ChatWithFile
	}
	switch {
	case !s.typed:
		return ErrChatTyped
	case message.Body == "" && in.File == nil:
		return ErrChatEmpty
	case s.staff:
		return nil
	case !s.user.IsStaff() && HasBlockedWord(message.Body, cfg.Groups.WorryWords):
		message.Worry = true
		if s.chat.Kind == models.ChatFriends {
			message.HiddenAt = new(date.Now(ctx))
		}
		return nil
	case HasBlockedWord(message.Body, cfg.Community.BlockedWords):
		return ErrChatWords
	case HasContact(message.Body):
		return ErrChatShare
	}

	return nil
}

const chatChecks = "/admin/chat-checks"

// callChatStaff asks everyone who checks chats to look after a student, at any hour.
func callChatStaff(ctx context.Context, user *models.User, messageID int64) error {
	return NotifyStaff(ctx, permissions.ChatsCheck, user.ID, Note{
		Kind: models.NoteStaff, Urgent: true, TitleEn: "A student may need help now", TitleBn: "একজন শিক্ষার্থীর এখনই সাহায্য লাগতে পারে",
		BodyEn: user.Name + " wrote something worrying in a private chat. Please read it and contact them.",
		BodyBn: user.Name + " ব্যক্তিগত চ্যাটে উদ্বেগজনক কিছু লিখেছে। পড়ে তার সাথে যোগাযোগ করুন।",
		URL:    chatChecks, Dedupe: fmt.Sprintf("chat-worry:%d", messageID),
	})
}

// SetChat changes what the person set for the chat: no notifications, or no messages at all.
func SetChat(ctx context.Context, userID int64, chat *models.Chat, muted, stopped *bool) error {
	values := db.Values{"updated_at": date.Now(ctx)}
	if muted != nil {
		values["muted"] = *muted
	}
	// Staff cannot shut out the people they work with.
	if stopped != nil && chat.Kind != models.ChatStaff {
		values["blocked_at"] = nil
		if *stopped {
			values["blocked_at"] = date.Now(ctx)
		}
	}
	_, err := db.Table("chat_members").WhereEq("chat_id", chat.ID).WhereEq("user_id", userID).Update(ctx, values)

	return err
}

// ReportChat notes a report on a message from the other person, takes it out of the reporter's sight and stops the chat
// until they allow it again. A report on a teacher reaches staff at once.
func ReportChat(ctx context.Context, user *models.User, chat *models.Chat, message *models.ChatMessage, reason string) error {
	now := date.Now(ctx)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("chat_message_reports").InsertOrIgnore(ctx, db.Values{
			"chat_message_id": message.ID, "user_id": user.ID, "reason": reason, "created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
		return SetChat(ctx, user.ID, chat, nil, new(true))
	})
	if err != nil || chat.Kind != models.ChatClass || user.IsStaff() {
		return err
	}

	return NotifyStaff(ctx, permissions.ChatsCheck, message.UserID, Note{
		Kind: models.NoteStaff, Urgent: true, TitleEn: "A student reported a teacher's message", TitleBn: "একজন শিক্ষার্থী শিক্ষকের বার্তা রিপোর্ট করেছে",
		BodyEn: "Please read the chat today.", BodyBn: "আজই চ্যাটটি পড়ে দেখুন।",
		URL: chatChecks, Dedupe: fmt.Sprintf("chat-report:%d", message.ID),
	})
}

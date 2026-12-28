package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/settings"
)

// waitingChats is true for messages staff still have to look at: worrying ones nobody checked, and those reported since
// the last look.
const waitingChats = `((m.worry and m.checked_at is null) or exists (select 1 from chat_message_reports r where r.chat_message_id = m.id
	and r.created_at > coalesce(m.checked_at, '-infinity')))`

// ChatsWaiting counts the messages waiting for staff.
func ChatsWaiting(ctx context.Context) (int, error) {
	return db.SelectOne[int](ctx, `select cast(count(*) as integer) from chat_messages m where `+waitingChats)
}

// ChatCheck is a message on the staff's list, with what was said around it.
type ChatCheck struct {
	ID      int64           `json:"id" db:"id"`
	ChatID  int64           `json:"chat_id" db:"chat_id"`
	Kind    models.ChatKind `json:"kind" db:"kind"`
	UserID  int64           `json:"user_id" db:"user_id"`
	Name    string          `json:"name" db:"name"`
	Staff   bool            `json:"staff" db:"staff"`
	Other   string          `json:"other" db:"other"`
	Hidden  bool            `json:"hidden" db:"hidden"`
	Worry   bool            `json:"worry" db:"worry"`
	Reasons *string         `json:"reasons" db:"reasons"`
	// Phone and Guardian are there only for a worrying message, to call the student.
	Phone    *string    `json:"phone" db:"phone"`
	Guardian *string    `json:"guardian_phone" db:"guardian_phone"`
	Around   []ChatLine `json:"around" db:"-"`
}

// ChatLine is one message as staff read it, deleted ones too.
type ChatLine struct {
	ID      int64  `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	Body    string `json:"body" db:"body"`
	Deleted bool   `json:"deleted" db:"deleted"`
	Hidden  bool   `json:"hidden" db:"hidden"`
	// First is what the message said before its writer changed it.
	First     *string   `json:"first" db:"first"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// Openable is whether staff may look at the file on the message.
	Openable bool          `json:"openable" db:"openable"`
	File     *ChatFileView `json:"file" db:"-"`
}

// chatLines takes the kind of class chats, whether admins read every chat, and the chat's id.
const chatLines = `select m.id, u.name, ` + staffMayOpen + ` as openable, m.body, m.deleted_at is not null as deleted, m.hidden_at is not null as hidden, m.first_body as first, m.created_at
	from chat_messages m join chats c on c.id = m.chat_id join users u on u.id = m.user_id where m.chat_id = ?`

// linesWithFiles puts on each line the file that was sent with it.
func linesWithFiles(ctx context.Context, lines []ChatLine) error {
	ids := make([]int64, len(lines))
	for i, l := range lines {
		ids[i] = l.ID
	}
	files, err := chatFilesOf(ctx, ids, true)
	for i, l := range lines {
		lines[i].File = files[l.ID]
	}

	return err
}

// ChatChecks lists the messages waiting for staff, worrying ones first.
func ChatChecks(ctx context.Context, page pagination.Page) (*pagination.Paginator[ChatCheck], error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	total, err := ChatsWaiting(ctx)
	if err != nil {
		return nil, err
	}
	list, err := db.Select[ChatCheck](ctx, `select m.id, m.chat_id, c.kind, m.user_id, u.name, u.role <> ? as staff, o.name as other,
			m.hidden_at is not null as hidden, m.worry,
			case when m.worry then u.phone end as phone, case when m.worry then s.guardian_phone end as guardian_phone,
			(select string_agg(nullif(r.reason, ''), ' · ') from chat_message_reports r where r.chat_message_id = m.id) as reasons
		from chat_messages m join chats c on c.id = m.chat_id join users u on u.id = m.user_id
		join users o on o.id = case when c.low_id = m.user_id then c.high_id else c.low_id end left join students s on s.user_id = u.id
		where `+waitingChats+` order by m.worry desc, staff desc, m.id limit ? offset ?`, models.StudentRole, page.Size, page.Offset())
	if err != nil {
		return nil, err
	}
	for i, c := range list {
		before, err := db.Select[ChatLine](ctx, chatLines+` and m.id <= ? order by m.id desc limit 11`, models.ChatClass, cfg.Chats.ReadAll, c.ChatID, c.ID)
		if err != nil {
			return nil, err
		}
		slices.Reverse(before)
		after, err := db.Select[ChatLine](ctx, chatLines+` and m.id > ? order by m.id limit 5`, models.ChatClass, cfg.Chats.ReadAll, c.ChatID, c.ID)
		if err != nil {
			return nil, err
		}
		list[i].Around = append(before, after...)
		if err := linesWithFiles(ctx, list[i].Around); err != nil {
			return nil, err
		}
	}

	return pagination.New(list, total, page), nil
}

// OpenChatRow is a chat staff may read, on their list.
type OpenChatRow struct {
	ID   int64           `json:"id" db:"id"`
	Kind models.ChatKind `json:"kind" db:"kind"`
	// One is the teacher in a chat with a student.
	One      string     `json:"one" db:"one"`
	Two      string     `json:"two" db:"two"`
	Messages int        `json:"messages" db:"messages"`
	LastAt   *time.Time `json:"last_at" db:"last_at"`
}

// OpenChats lists the latest chats staff may read to keep everyone safe: those of teachers with students, and all others
// from when the chat said so.
func OpenChats(ctx context.Context, text string, page pagination.Page) (*pagination.Paginator[OpenChatRow], error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	const found = ` from (select c.id, c.kind, c.last_at,
				case when a.role = ? and b.role <> ? then b.name else a.name end as one, case when a.role = ? and b.role <> ? then a.name else b.name end as two,
				cast((select count(*) from chat_messages m where m.chat_id = c.id and ` + staffMayOpen + `) as integer) as messages
			from chats c join users a on a.id = c.low_id join users b on b.id = c.high_id where c.last_at is not null
				and (c.kind = ? or (? and exists (select 1 from chat_messages m where m.chat_id = c.id and m.staff_open)))) x
		where ? = '' or strpos(lower(one), lower(?)) > 0 or strpos(lower(two), lower(?)) > 0`
	student, all := models.StudentRole, cfg.Chats.ReadAll
	args := []any{student, student, student, student, models.ChatClass, all, models.ChatClass, all, text, text, text}
	total, err := db.SelectOne[int](ctx, "select cast(count(*) as integer)"+found, args...)
	if err != nil {
		return nil, err
	}
	chats, err := db.Select[OpenChatRow](ctx, "select *"+found+" order by last_at desc, id desc limit ? offset ?", append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, err
	}

	return pagination.New(chats, total, page), nil
}

// ReadOpenChat gives staff the latest messages of a chat that they may read.
func ReadOpenChat(ctx context.Context, chatID int64) ([]ChatLine, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	lines, err := db.Select[ChatLine](ctx, chatLines+` and `+staffMayOpen+` order by m.id desc limit 500`,
		models.ChatClass, cfg.Chats.ReadAll, chatID, models.ChatClass, cfg.Chats.ReadAll)
	if err != nil {
		return nil, err
	}
	slices.Reverse(lines)

	return lines, linesWithFiles(ctx, lines)
}

// RestoreChat closes the reports on a message and shows it to the other person if it was hidden.
func RestoreChat(ctx context.Context, message *models.ChatMessage) error {
	return model.Update(ctx, message, db.Values{"hidden_at": nil, "checked_at": date.Now(ctx)})
}

// RemoveChat takes a message out of the chat for good. A file on it is deleted at the next clean-up.
func RemoveChat(ctx context.Context, message *models.ChatMessage) error {
	now := date.Now(ctx)
	if _, err := db.Table("chat_files").WhereEq("chat_message_id", message.ID).WhereGt("expires_at", now).Update(ctx, db.Values{"expires_at": now}); err != nil {
		return err
	}

	return model.Update(ctx, message, db.Values{"deleted_at": now, "checked_at": now})
}

// WarnChat tells the writer of a removed message that the team read it.
func WarnChat(ctx context.Context, userID int64) error {
	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteAccount, TitleEn: SiteName(ctx).En("A warning from the Prostuti team"), TitleBn: SiteName(ctx).Bn("প্রস্তুতি টিমের সতর্কবার্তা"),
		BodyEn: "We removed a message you sent in a chat. Please be kind and safe with everyone. If it happens again, your account may be blocked.",
		BodyBn: "চ্যাটে পাঠানো একটি বার্তা আমরা সরিয়ে দিয়েছি। সবার সাথে সদয় ও নিরাপদ আচরণ করা জরুরি। আবার হলে অ্যাকাউন্ট বন্ধ হতে পারে।",
		URL:    "/inbox",
	})
}

package actions

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/links"
	"app/look"
	"app/models"
	"app/push"
	"app/settings"
)

// PrefsOf is a student's notification choices, or the defaults when they never changed them.
func PrefsOf(ctx context.Context, userID int64) (models.NotificationPrefs, error) {
	p, err := model.Query[models.NotificationPrefs]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return models.NotificationPrefs{UserID: userID, Reminders: true, News: true, Social: true, Classes: true, Push: true, Email: true}, nil
	}

	return p, err
}

// SavePrefs stores a student's choices.
func SavePrefs(ctx context.Context, userID int64, p models.NotificationPrefs) error {
	now := date.Now(ctx)
	_, err := db.Table("notification_prefs").Upsert(ctx, []db.Values{{
		"user_id": userID, "reminder_time": p.ReminderTime, "reminders": p.Reminders, "news": p.News, "social": p.Social,
		"classes": p.Classes, "push": p.Push, "email": p.Email, "created_at": now, "updated_at": now,
	}}, []string{"user_id"}, []string{"reminder_time", "reminders", "news", "social", "classes", "push", "email", "updated_at"})

	return err
}

// clock turns "22:00" into minutes after midnight; ok is false for anything else.
func clock(hhmm string) (int, bool) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0, false
	}

	return t.Hour()*60 + t.Minute(), true
}

// QuietUntil is when a message made at t may go out: t itself, or the end of quiet hours (Bangladesh time) when t
// falls inside them. Quiet hours may run past midnight, as 22:00 to 07:00 does.
func QuietUntil(t time.Time, cfg settings.Notifications) time.Time {
	start, ok1 := clock(cfg.QuietStart)
	end, ok2 := clock(cfg.QuietEnd)
	if !ok1 || !ok2 || start == end {
		return t
	}
	local := t.In(Dhaka)
	now := local.Hour()*60 + local.Minute()
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Dhaka)
	quiet := (start < end && now >= start && now < end) || (start > end && (now >= start || now < end))
	if !quiet {
		return t
	}
	until := midnight.Add(time.Duration(end) * time.Minute)
	if !until.After(local) {
		until = until.AddDate(0, 0, 1)
	}

	return until.UTC()
}

// Note is a notification for anyone's inbox and bell, also sent as a push and, for some kinds, an email.
type Note struct {
	Kind    string
	TitleEn string
	TitleBn string
	BodyEn  string
	BodyBn  string
	URL     string
	// Dedupe, when set, stops a student getting the same message twice.
	Dedupe string
	// Urgent sends it at once, even in quiet hours.
	Urgent bool
}

// prefColumn is the notification_prefs column that turns a kind off, if any.
func prefColumn(kind string) string {
	switch kind {
	case models.NoteReminder:
		return "reminders"
	case models.NoteNews:
		return "news"
	case models.NoteSocial, models.NoteChat:
		return "social"
	case models.NoteClasses:
		return "classes"
	}

	return ""
}

// notifyWhere puts a note in the inbox of every user the condition selects (on users u, students s and prefs p),
// skipping those who turned its kind off. It returns how many got it.
func notifyWhere(ctx context.Context, n Note, campaignID *int64, where string, args ...any) (int, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	at := QuietUntil(now, cfg.Notifications)
	if n.Kind == models.NoteAI || n.Urgent {
		// The student asked for it minutes ago and is still up.
		at = now
	}
	if col := prefColumn(n.Kind); col != "" {
		where += " and coalesce(p." + col + ", true)"
	}
	var dedupe *string
	if n.Dedupe != "" {
		dedupe = &n.Dedupe
	}
	var url *string
	if n.URL != "" {
		url = &n.URL
	}
	query := `insert into inbox_messages (user_id, kind, title_en, title_bn, body_en, body_bn, url, campaign_id, dedupe, deliver_at, created_at, updated_at)
		select u.id, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		from users u left join students s on s.user_id = u.id left join notification_prefs p on p.user_id = u.id
		where u.blocked_at is null and ` + where + `
		on conflict (user_id, dedupe) do nothing`
	all := append([]any{n.Kind, short(n.TitleEn, 120), short(n.TitleBn, 200), n.BodyEn, n.BodyBn, url, campaignID, dedupe,
		at, now, now}, args...)
	res, err := db.Exec(ctx, query, all...)
	if err != nil {
		return 0, err
	}
	count, err := res.RowsAffected()

	return int(count), err
}

func short(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}

	return s
}

// Notify sends a note to some users, whatever their role: students, parents, teachers and other staff all have the same
// inbox behind their bell.
func Notify(ctx context.Context, userIDs []int64, n Note) error {
	if len(userIDs) == 0 {
		return nil
	}
	_, err := notifyWhere(ctx, n, nil, "u.id = any(?)", userIDs)

	return err
}

// NotifyStaff sends a note to every staff member who holds a permission, in any scope, except one person: usually whoever
// caused it.
func NotifyStaff(ctx context.Context, permission string, except int64, n Note) error {
	_, err := notifyWhere(ctx, n, nil, `u.id <> ? and exists (
			select 1 from user_roles ur join roles r on r.id = ur.role_id
			where ur.user_id = u.id and (r.slug = ? or exists (select 1 from role_permissions rp where rp.role_id = r.id and rp.permission = ?))
		)`, except, models.SuperAdminRole, permission)

	return err
}

// audienceWhere is the condition that picks a campaign's students.
func audienceWhere(a models.Audience) (string, []any) {
	where := []string{"s.id is not null"}
	args := []any{}
	if len(a.Levels) > 0 {
		where, args = append(where, "s.level = any(?)"), append(args, a.Levels)
	}
	if len(a.Tracks) > 0 {
		where, args = append(where, "s.track = any(?)"), append(args, a.Tracks)
	}
	if len(a.Districts) > 0 {
		where, args = append(where, "s.district = any(?)"), append(args, a.Districts)
	}
	if len(a.Schools) > 0 {
		where, args = append(where, "s.school_id = any(?)"), append(args, a.Schools)
	}

	return strings.Join(where, " and "), args
}

// AudienceSize counts the students a campaign would reach, before their own choices.
func AudienceSize(ctx context.Context, a models.Audience) (int, error) {
	where, args := audienceWhere(a)
	n, err := db.SelectOne[int](ctx, `select cast(count(*) as integer) from users u left join students s on s.user_id = u.id
		where u.blocked_at is null and `+where, args...)

	return n, err
}

// SendDueCampaigns puts every campaign whose time has come into its students' inboxes.
func SendDueCampaigns(ctx context.Context) error {
	due, err := model.Query[models.Campaign]().WhereNull("sent_at").WhereLe("send_at", date.Now(ctx)).Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range due {
		where, args := audienceWhere(c.Audience.V)
		n := Note{Kind: models.NoteNews, TitleEn: c.TitleEn, TitleBn: c.TitleBn, BodyEn: c.BodyEn, BodyBn: c.BodyBn,
			Dedupe: fmt.Sprintf("campaign:%d", c.ID)}
		if c.URL != nil {
			n.URL = *c.URL
		}
		count, err := notifyWhere(ctx, n, &c.ID, where, args...)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &c, db.Values{"sent_at": date.Now(ctx), "recipients": count}); err != nil {
			return err
		}
	}

	return nil
}

// SendReminders gives each student their daily reminder once their chosen time has passed, unless they already
// practised today, have gone quiet for a long while (so we stop rather than nag), or have no phone or browser to
// receive it.
func SendReminders(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	words := cfg.Notifications.Reminders
	if len(words) == 0 {
		return nil
	}
	now := date.Now(ctx).In(Dhaka)
	today := Today(ctx)
	w := words[now.YearDay()%len(words)]
	var fallback *string
	if _, ok := clock(cfg.Notifications.ReminderTime); ok {
		fallback = &cfg.Notifications.ReminderTime
	}
	stop := max(cfg.Notifications.StopAfterDays, 1)
	_, err = notifyWhere(ctx, Note{
		Kind: models.NoteReminder, TitleEn: cfg.Website.NameEn, TitleBn: cfg.Website.NameBn, BodyEn: w.En, BodyBn: w.Bn, URL: "/practice",
		Dedupe: "reminder:" + now.Format(time.DateOnly),
	}, nil, `s.id is not null and coalesce(p.reminder_time, ?) <= ?
		and exists (select 1 from push_subscriptions ps where ps.user_id = u.id)
		and coalesce(p.push, true)
		and not exists (select 1 from xp_events x where x.user_id = u.id and x.day = ?)
		and exists (select 1 from xp_events x where x.user_id = u.id and x.day >= ?)`,
		fallback, now.Format("15:04"), today, today.AddDate(0, 0, -stop))

	return err
}

// emailKinds are the messages also worth an email; reminders and friends' news stay on the phone.
var emailKinds = map[string]bool{models.NoteNews: true, models.NoteClasses: true, models.NoteAccount: true, models.NoteSupport: true}

// InboxEmail is an inbox message sent by email, with a one-click way to stop such emails.
type InboxEmail struct {
	Subject     string
	Body        string
	Unsubscribe string
	// Site is the site's name in both languages.
	Site string
}

func (m InboxEmail) Build() mail.Message {
	return mail.Message{Subject: m.Subject, Text: m.Body + "\n\n—\n" + m.Site + "\nStop these emails / ইমেইল বন্ধ করো: " + m.Unsubscribe}
}

// DeliverNotifications sends the push messages and emails of every inbox message that is due.
func DeliverNotifications(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	due, err := model.Query[models.InboxMessage]().WhereNull("delivered_at").WhereLe("deliver_at", date.Now(ctx)).
		OrderBy("deliver_at").Limit(500).Get(ctx)
	if err != nil {
		return err
	}
	var account *push.Account
	if cfg.Notifications.FirebaseAccount != "" {
		if a, err := push.ParseAccount(cfg.Notifications.FirebaseAccount); err == nil {
			account = &a
		}
	}
	for _, m := range due {
		if (m.Kind == models.NoteAI || m.Kind == models.NoteChat) && m.ReadAt != nil {
			// They were on the page when it came, so their phone need not ring.
			if err := model.Update(ctx, &m, db.Values{"delivered_at": date.Now(ctx)}); err != nil {
				return err
			}
			continue
		}
		if err := deliver(ctx, cfg, account, m); err != nil {
			slog.WarnContext(ctx, "could not deliver a notification", "message", m.ID, "error", err)
		}
		if err := model.Update(ctx, &m, db.Values{"delivered_at": date.Now(ctx)}); err != nil {
			return err
		}
	}

	return nil
}

func deliver(ctx context.Context, cfg settings.Settings, account *push.Account, m models.InboxMessage) error {
	prefs, err := PrefsOf(ctx, m.UserID)
	if err != nil {
		return err
	}
	user, err := model.Find[models.User](ctx, m.UserID)
	if err != nil {
		return err
	}
	// The server does not know which language a phone shows, so push messages are in Bangla, as most students read;
	// the inbox shows both.
	link := "/"
	if m.URL != nil {
		link = *m.URL
	}
	msg := push.Message{Title: m.TitleBn, Body: m.BodyBn, URL: link}
	if cfg.Website.Icon != "" {
		msg.Icon = look.Icon(ctx, cfg.Website, "192")
	}
	var errs []error
	if prefs.Push {
		subs, err := model.Query[models.PushSubscription]().WhereEq("user_id", m.UserID).Get(ctx)
		if err != nil {
			return err
		}
		for _, sub := range subs {
			err := sendPush(ctx, cfg, account, sub, pushFor(ctx, sub, m.ID, msg))
			if errors.Is(err, push.ErrGone) {
				err = model.Delete(ctx, &sub)
			}
			if err != nil {
				errs = append(errs, err)
			}
		}
	}
	if prefs.Email && emailKinds[m.Kind] && user.Email != nil && user.EmailVerifiedAt != nil {
		link, err := urls.SignedRoute(ctx, "notifications.unsubscribe", "user", user.ID)
		if err != nil {
			return err
		}
		body := m.BodyBn + "\n\n" + m.BodyEn
		if m.URL != nil {
			body += "\n\n" + absolute(ctx, *m.URL)
		}
		if err := mail.To(user).Queue(ctx, InboxEmail{Subject: m.TitleBn + " · " + m.TitleEn, Body: body, Unsubscribe: link, Site: cfg.Website.NameEn + " · " + cfg.Website.NameBn}); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// pushFor opens a browser's message through the inbox, which marks it read. The app opens known pages itself, so it gets
// the page's own address.
func pushFor(ctx context.Context, sub models.PushSubscription, id int64, msg push.Message) push.Message {
	if sub.Platform == "web" {
		msg.URL = links.Path(ctx, fmt.Sprintf("/inbox/%d", id))
	} else {
		msg.URL = links.AppPath(ctx, msg.URL)
	}

	return msg
}

// absolute turns a site path into a full link for an email.
func absolute(ctx context.Context, path string) string {
	if strings.HasPrefix(path, "http") {
		return path
	}
	home := urls.To(ctx, "/")

	return strings.TrimSuffix(home, "/") + links.Path(ctx, path)
}

func sendPush(ctx context.Context, cfg settings.Settings, account *push.Account, sub models.PushSubscription, m push.Message) error {
	switch sub.Platform {
	case "android":
		if account == nil {
			return nil
		}
		return push.Android(ctx, *account, sub.Endpoint, m)
	case "web":
		keys, err := VAPIDKeys(ctx)
		if err != nil || sub.Keys == nil {
			return err
		}
		var s push.Subscription
		s.Endpoint = sub.Endpoint
		s.Keys.P256dh, s.Keys.Auth = sub.Keys.V["p256dh"], sub.Keys.V["auth"]
		contact := "mailto:" + cmp.Or(cfg.SupportEmail, "help@prostuti.com")
		return push.Web(ctx, s, m, contact, keys.VAPIDPublic, keys.VAPIDPrivate)
	}

	return nil
}

// VAPIDKeys returns the site's web push keys, making and saving them the first time.
func VAPIDKeys(ctx context.Context) (settings.Notifications, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return settings.Notifications{}, err
	}
	if cfg.Notifications.VAPIDPublic != "" && cfg.Notifications.VAPIDPrivate != "" {
		return cfg.Notifications, nil
	}
	cfg.Notifications.VAPIDPublic, cfg.Notifications.VAPIDPrivate, err = push.NewVAPIDKeys()
	if err != nil {
		return settings.Notifications{}, err
	}

	return cfg.Notifications, settings.Save(ctx, cfg, nil)
}

// Subscribe records a phone or browser for a student; the same token moves to whoever signed in last.
func Subscribe(ctx context.Context, userID int64, platform, endpoint string, keys map[string]string) error {
	now := date.Now(ctx)
	values := db.Values{"user_id": userID, "platform": platform, "endpoint": endpoint, "keys": nil, "created_at": now, "updated_at": now}
	if keys != nil {
		raw, err := json.Marshal(keys)
		if err != nil {
			return err
		}
		values["keys"] = string(raw)
	}
	_, err := db.Table("push_subscriptions").Upsert(ctx, []db.Values{values}, []string{"endpoint"}, []string{"user_id", "platform", "keys", "updated_at"})

	return err
}

// NotificationsTick runs every minute: campaigns that are due, daily reminders, then delivery.
func NotificationsTick(ctx context.Context) error {
	return errors.Join(SendDueCampaigns(ctx), SendReminders(ctx), SendCircularReminders(ctx), SendExamReminders(ctx), DeliverNotifications(ctx))
}

// Inbox is a user's latest messages, newest first, with how many are unread.
func Inbox(ctx context.Context, userID int64) ([]models.InboxMessage, int, error) {
	list, err := model.Query[models.InboxMessage]().WhereEq("user_id", userID).OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	unread, err := UnreadInbox(ctx, userID)

	return list, unread, err
}

// UnreadInbox counts a user's unread messages.
func UnreadInbox(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.InboxMessage]().WhereEq("user_id", userID).WhereNull("read_at").Count(ctx)

	return int(n), err
}

// MarkMessage marks one of the user's messages read or unread. It reports whether the message is theirs.
func MarkMessage(ctx context.Context, userID, id int64, read bool) (bool, error) {
	var at *time.Time
	if read {
		at = new(date.Now(ctx))
	}
	n, err := db.Table("inbox_messages").WhereEq("user_id", userID).WhereEq("id", id).Update(ctx, db.Values{"read_at": at})

	return n > 0, err
}

// ReadMessagesFor marks read the user's messages that lead to a page, once they open that page another way.
func ReadMessagesFor(ctx context.Context, userID int64, urls ...string) error {
	if len(urls) == 0 {
		return nil
	}
	_, err := db.Table("inbox_messages").WhereEq("user_id", userID).WhereIn("url", urls).WhereNull("read_at").
		Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}

// ReadStaffMessagesFor marks read everyone's messages that lead to a page of the admin panel, once its work is done.
func ReadStaffMessagesFor(ctx context.Context, url string) error {
	_, err := db.Table("inbox_messages").WhereEq("kind", models.NoteStaff).WhereEq("url", url).WhereNull("read_at").
		Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}

// ReadInbox marks every message read.
func ReadInbox(ctx context.Context, userID int64) error {
	_, err := db.Table("inbox_messages").WhereEq("user_id", userID).WhereNull("read_at").Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}

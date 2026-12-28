// Package tutorchats is the student's AI tutor: separate chats by subject or topic, each one bookmarkable.
package tutorchats

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/models"
)

type listedChat struct {
	UUID       string    `db:"uuid" json:"uuid"`
	Subject    *string   `db:"subject" json:"subject"`
	Topic      *string   `db:"topic" json:"topic"`
	Title      string    `db:"title" json:"title"`
	Bookmarked bool      `db:"bookmarked" json:"bookmarked"`
	Shared     bool      `db:"shared" json:"shared"`
	Messages   int       `db:"messages" json:"messages"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type subjectOption struct {
	Slug   string  `json:"slug"`
	NameEn string  `json:"name_en"`
	NameBn string  `json:"name_bn"`
	Icon   *string `json:"icon"`
}

type Query struct {
	// Chat is the chat's uuid.
	Chat string `json:"chat"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	chats, err := db.Select[listedChat](r, `select c.uuid, c.subject, c.topic, c.title, c.bookmarked, c.share_token is not null as shared, c.updated_at,
			cast(count(m.id) as integer) as messages
		from tutor_chats c left join tutor_messages m on m.chat_id = c.id
		where c.user_id = ?
		group by c.id
		order by c.bookmarked desc, c.updated_at desc, c.id desc
		limit 200`, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	var chat *models.TutorChat
	if q.Chat != "" {
		found, err := model.Query[models.TutorChat]().WhereEq("user_id", user.ID).WhereEq("uuid", q.Chat).First(r)
		if err != nil {
			return web.Fail(err)
		}
		chat = &found
	} else if chat, err = actions.LatestTutorChat(r, user.ID, false); err != nil {
		return web.Fail(err)
	}

	messages := []models.TutorMessage{}
	if chat != nil {
		if messages, err = Messages(r, chat.ID, 200); err != nil {
			return web.Fail(err)
		}
		if err := actions.SeeTutorChat(r, chat); err != nil {
			return web.Fail(err)
		}
	}

	subjects := []subjectOption{}
	if user.HasProfile() {
		_, list, err := catalog.TrackSubjects(r, user.TrackSlug())
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		for _, s := range list {
			subjects = append(subjects, subjectOption{Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon})
		}
	}

	access, left, err := actions.Tutor(r, user)
	enabled := err == nil || errors.Is(err, actions.ErrAILimit)
	if !enabled && !errors.Is(err, actions.ErrStudyAIOff) {
		return web.Fail(err)
	}
	saved, err := model.Query[models.TutorMessage]().WhereEq("user_id", user.ID).WhereEq("bookmarked", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	friends, _, err := actions.FriendsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if friends == nil {
		friends = []actions.Friend{}
	}

	titles := make([]*string, 0, len(chats)+1)
	for i := range chats {
		titles = append(titles, &chats[i].Title)
	}
	if chat != nil {
		titles = append(titles, &chat.Title)
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tutor/Index", inertia.Props{
		"chats":    chats,
		"chat":     chat,
		"messages": messages,
		"subjects": subjects,
		"enabled":  enabled,
		"ownKey":   access.OwnKey,
		"limit":    left.Limit,
		"used":     left.Used,
		"saved":    saved,
		"friends":  friends,
	})
}

// Messages returns the chat's last messages, oldest first.
func Messages(r *web.Request, chatID int64, limit int) ([]models.TutorMessage, error) {
	recent, err := model.Query[models.TutorMessage]().WhereEq("chat_id", chatID).OrderByDesc("id").Limit(limit).Get(r)
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	return recent, nil
}

// Own returns one of the signed-in student's chats from the route, or a 404.
func Own(r *web.Request) (models.TutorChat, error) {
	return model.Query[models.TutorChat]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "chat")
}

type NewChat struct {
	Subject *string `json:"subject"`
	Topic   *string `json:"topic"`
}

func (f *NewChat) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Max(60)),
		rule.Field(&f.Topic, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewChat]()
	if err != nil {
		return web.Fail(err)
	}

	chat := models.NewTutorChat(models.CurrentUser(r).ID)
	var names []string
	if slug := trimmed(form.Subject); slug != nil {
		subject, err := model.Query[models.Subject]().WhereEq("slug", *slug).First(r)
		if db.IsNotFound(err) {
			return web.Invalid("subject", "Pick a subject from the list.")
		}
		if err != nil {
			return web.Fail(err)
		}
		chat.Subject = slug
		names = append(names, subject.NameEn)
	}
	if topic := trimmed(form.Topic); topic != nil {
		chat.Topic = topic
		names = append(names, *topic)
	}
	if len(names) > 0 {
		chat.Title = strings.Join(names, " — ")
	}
	if err := model.Create(r, &chat); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/tutor?chat=" + chat.UUID)
}

type ChatChange struct {
	Title      *string `json:"title"`
	Bookmarked *bool   `json:"bookmarked"`
}

func (f *ChatChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Max(120)))
}

// Update renames the chat or bookmarks it; bookmarked chats stay at the top of the list.
func Update(r *web.Request) *web.Response {
	chat, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChatChange]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}
	if form.Title != nil {
		title := trimmed(form.Title)
		if title == nil {
			return web.Invalid("title", "Give the chat a name.")
		}
		values["title"] = *title
	}
	if form.Bookmarked != nil {
		values["bookmarked"] = *form.Bookmarked
	}
	// A plain update keeps updated_at, so renaming or bookmarking does not move the chat to the top of the list.
	if len(values) > 0 {
		if _, err := db.Table("tutor_chats").WhereEq("id", chat.ID).Update(r, values); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	chat, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &chat); err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Chat deleted.")
	return web.RedirectRoute("tutor.index")
}

func trimmed(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}

	return &t
}

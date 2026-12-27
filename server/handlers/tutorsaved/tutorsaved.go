// Package tutorsaved lists the tutor answers a student bookmarked, each with the question it answered, to search and
// page through.
package tutorsaved

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

const perPage = 20

type savedAnswer struct {
	ID        int64     `db:"id" json:"id"`
	ChatUUID  string    `db:"chat_uuid" json:"chat_uuid"`
	ChatTitle string    `db:"chat_title" json:"chat_title"`
	Subject   *string   `db:"subject" json:"subject"`
	Question  *string   `db:"question" json:"question"`
	Answer    string    `db:"answer" json:"answer"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type subjectOption struct {
	Slug   string `db:"slug" json:"slug"`
	NameEn string `db:"name_en" json:"name_en"`
	NameBn string `db:"name_bn" json:"name_bn"`
}

type Filters struct {
	Search  string `json:"search"`
	Subject string `json:"subject"`
	Page    int    `json:"page"`
}

// saved is every bookmarked answer of the student, with the question asked just before it in the same chat.
const saved = `with saved as (
	select a.id, c.uuid as chat_uuid, c.title as chat_title, c.subject, a.content as answer, a.created_at,
		(select q.content from tutor_messages q
			where q.chat_id = a.chat_id and q.role = 'user' and q.id < a.id order by q.id desc limit 1) as question
	from tutor_messages a join tutor_chats c on c.id = a.chat_id
	where a.user_id = ? and a.bookmarked and a.role = 'assistant'
)`

const matching = ` from saved
	where (cast(? as text) = '' or answer ilike ? or question ilike ? or chat_title ilike ?)
		and (cast(? as text) = '' or subject = ?)`

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	filters.Search = strings.TrimSpace(filters.Search)
	page := max(filters.Page, 1)
	user := models.CurrentUser(r)
	like := "%" + filters.Search + "%"
	args := []any{user.ID, filters.Search, like, like, like, filters.Subject, filters.Subject}

	totals, err := db.Select[int](r, saved+` select cast(count(*) as integer)`+matching, args...)
	if err != nil {
		return web.Fail(err)
	}
	total := totals[0]
	lastPage := max(1, (total+perPage-1)/perPage)
	page = min(page, lastPage)

	answers, err := db.Select[savedAnswer](r, saved+` select *`+matching+` order by id desc limit ? offset ?`,
		append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		return web.Fail(err)
	}

	titles := make([]*string, len(answers))
	for i := range answers {
		titles[i] = &answers[i].ChatTitle
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}

	// Subjects the student has saved answers in, for the filter.
	subjects, err := db.Select[subjectOption](r, `select distinct s.slug, s.name_en, s.name_bn
		from tutor_messages a join tutor_chats c on c.id = a.chat_id join subjects s on s.slug = c.subject
		where a.user_id = ? and a.bookmarked and a.role = 'assistant' order by s.name_en`, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tutor/Saved", inertia.Props{
		"answers": map[string]any{
			"data":          answers,
			"current_page":  page,
			"last_page":     lastPage,
			"total":         total,
			"prev_page_url": pageURL(filters, page-1, lastPage),
			"next_page_url": pageURL(filters, page+1, lastPage),
		},
		"filters":  filters,
		"subjects": subjects,
	})
}

// pageURL links to another page of the same search, or nil past the first or last page.
func pageURL(f Filters, page, last int) *string {
	if page < 1 || page > last {
		return nil
	}
	q := url.Values{}
	if f.Search != "" {
		q.Set("search", f.Search)
	}
	if f.Subject != "" {
		q.Set("subject", f.Subject)
	}
	q.Set("page", fmt.Sprint(page))
	link := "/tutor/saved?" + q.Encode()

	return &link
}

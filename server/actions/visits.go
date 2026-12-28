package actions

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/area"
	"app/models"
	"app/settings"
)

// AppPage is the page kept for the Android app, which does not say which screen is open.
const AppPage = "app"

// PageNames are the pages whose visits are kept, by route name, in English and Bangla. A page that is not here leaves no
// trace: a test or an AI chat shows in the activity by itself, and whom a student writes to is nobody's business.
var PageNames = map[string][2]string{
	AppPage:                 {"Android app", "অ্যান্ড্রয়েড অ্যাপ"},
	"dashboard":             {"Home", "হোম"},
	"today.show":            {"Daily Dose", "ডেইলি ডোজ"},
	"mistakes.index":        {"My mistakes", "আমার ভুল"},
	"current-affairs.index": {"Current affairs", "সাম্প্রতিক বিষয়াবলি"},
	"lab.index":             {"3D lab", "৩ডি ল্যাব"},
	"placement.show":        {"Level test", "লেভেল টেস্ট"},
	"subjects.show":         {"Subject", "বিষয়"},
	"books.index":           {"Textbooks", "পাঠ্যবই"},
	"books.show":            {"Textbook", "পাঠ্যবই"},
	"books.whole":           {"Whole textbook", "পুরো পাঠ্যবই"},
	"reading.show":          {"Chapter reading", "অধ্যায় পড়া"},
	"attempts.index":        {"Tests", "পরীক্ষা"},
	"attempts.create":       {"New test", "নতুন পরীক্ষা"},
	"bank.index":            {"Question bank", "প্রশ্নব্যাংক"},
	"creative.index":        {"Creative questions", "সৃজনশীল প্রশ্ন"},
	"snap.index":            {"Photo of a question", "প্রশ্নের ছবি"},
	"ielts.writing.index":   {"IELTS Writing", "আইইএলটিএস রাইটিং"},
	"ielts.speaking.index":  {"IELTS Speaking", "আইইএলটিএস স্পিকিং"},
	"ask.index":             {"Ask a teacher", "শিক্ষককে জিজ্ঞাসা"},
	"bookmarks.index":       {"Bookmarks", "বুকমার্ক"},
	"progress.show":         {"Progress", "অগ্রগতি"},
	"ai-practice.create":    {"AI practice", "এআই অনুশীলন"},
	"tutor.index":           {"AI tutor", "এআই শিক্ষক"},
	"exams.index":           {"Exams", "পরীক্ষাসমূহ"},
	"papers.index":          {"Past papers", "বিগত প্রশ্নপত্র"},
	"papers.show":           {"Past paper", "বিগত প্রশ্নপত্র"},
	"admission.index":       {"Admission", "ভর্তি"},
	"admission.show":        {"Admission unit", "ভর্তি ইউনিট"},
	"leaderboard":           {"Leaderboard", "লিডারবোর্ড"},
	"plus.show":             {"Prostuti Plus", "প্রস্তুতি প্লাস"},
	"exam-plan.show":        {"Exam plan", "পরীক্ষার পরিকল্পনা"},
	"quests.index":          {"Quests", "কোয়েস্ট"},
	"school-battle.index":   {"School battle", "স্কুলের লড়াই"},
	"classes.index":         {"Classes", "ক্লাস"},
	"battles.index":         {"Live battles", "লাইভ ব্যাটল"},
	"groups.index":          {"Study groups", "স্টাডি গ্রুপ"},
	"notices.index":         {"Notices", "নোটিশ"},
	"official.index":        {"Board notices", "বোর্ডের নোটিশ"},
	"exam-calendar.index":   {"Exam calendar", "পরীক্ষার ক্যালেন্ডার"},
	"results.index":         {"Results", "ফলাফল"},
}

const (
	// samePageFor is how long opening the same page again adds nothing, so a reload is not a second visit.
	samePageFor = 5 * time.Minute
	// sameAppFor is the same for the app, which asks the server for something every few seconds.
	sameAppFor = 30 * time.Minute
)

// RecordVisit keeps the page a student opened and the district they opened it from, each only when an admin turned it on.
// The internet address is looked up and forgotten.
func RecordVisit(r *web.Request, user *models.User) error {
	if user.Role != models.StudentRole || user.Student == nil {
		return nil
	}
	page, again := AppPage, sameAppFor
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		page, again = r.Route().Name, samePageFor
		if _, ok := PageNames[page]; !ok || r.Method != http.MethodGet || r.IsPrefetch() || r.Header.Get("X-Inertia-Partial-Component") != "" {
			return nil
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return err
	}
	if !cfg.Activity.Pages && !cfg.Activity.Area {
		return nil
	}

	var where, kept *string
	if cfg.Activity.Area {
		if place := area.Of(r.IP()); place != "" {
			where = &place
		}
	}
	// Subject and chapter are looked up inside the insert, so a page costs one query.
	var subject string
	var chapter int64
	if cfg.Activity.Pages {
		kept = &page
		switch page {
		case "subjects.show", "books.show", "books.whole":
			subject = r.PathValue("subject")
		case "reading.show":
			chapter, _ = strconv.ParseInt(r.PathValue("chapter"), 10, 64)
		}
	} else if where == nil {
		return nil
	} else {
		again = sameAppFor
	}

	now := date.Now(r).UTC()
	_, err = db.Exec(r, `insert into page_visits (user_id, page, subject_id, chapter_id, area, visited_at)
		select v.user_id, v.page, v.subject_id, v.chapter_id, v.area, v.at
		from (select cast(? as bigint) as user_id, cast(? as varchar) as page,
			(select id from subjects where slug = ? union all select subject_id from chapters where id = ? limit 1) as subject_id,
			(select id from chapters where id = ?) as chapter_id, cast(? as varchar) as area, cast(? as timestamp) as at) v
		where not exists (select 1 from page_visits p where p.user_id = v.user_id and p.visited_at > ?
			and p.page is not distinct from v.page and p.subject_id is not distinct from v.subject_id
			and p.chapter_id is not distinct from v.chapter_id and p.area is not distinct from v.area)`,
		user.ID, kept, subject, chapter, chapter, where, now, now.Add(-again))
	if err != nil {
		return fmt.Errorf("record visit: %w", err)
	}

	return nil
}

// SweepVisits deletes the page visits that are older than admins keep them. It runs hourly.
func SweepVisits(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `delete from page_visits where visited_at < ?`, date.Now(ctx).AddDate(0, 0, -cfg.Activity.KeepDays))
	if err != nil {
		return fmt.Errorf("sweep visits: %w", err)
	}

	return nil
}

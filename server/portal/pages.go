// Package portal decides what a student's own part of the site shows them: which menu pages have something for their
// group, and the checklist that walks a new student through the first visit.
package portal

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/settings"
)

// Page is a menu page that admins can show or hide.
type Page struct {
	// Path is the page's address, which also names it in the settings.
	Path string `json:"path"`
	En   string `json:"en"`
	Bn   string `json:"bn"`
	// Who is which students the menu offers it to.
	Who string `json:"who"`
	// Rule is when the page shows while it is on automatic.
	Rule string `json:"rule"`

	// off reports that the page is switched off for everyone by another setting.
	off func(cfg settings.Settings, ai bool) bool
	// filled reports whether the page has something for a group; nil means it always does.
	filled func(ctx context.Context, track string) (bool, error)
}

const (
	everyone = "Every student"
	older    = "SSC, HSC, admission and job students"
	board    = "SSC, HSC and admission students"
)

// Pages are the menu pages admins can show or hide, in menu order. Subjects, Mock test, My tests, Progress, Profile and
// Help are always there.
var Pages = []Page{
	{
		Path: "/books", En: "Books", Bn: "পাঠ্যবই", Who: everyone, Rule: "A subject of the group has a textbook",
		filled: func(ctx context.Context, track string) (bool, error) {
			_, subjects, err := catalog.TrackSubjects(ctx, track)

			return slices.ContainsFunc(subjects, func(s models.Subject) bool { return len(s.Books(models.BanglaVersion)) > 0 }), err
		},
	},
	{
		Path: "/bank", En: "Board questions", Bn: "বোর্ড প্রশ্ন", Who: board,
		Rule: "The group has a published past question from an approved paper",
		filled: func(ctx context.Context, track string) (bool, error) {
			ids, err := subjectIDs(ctx, track)
			if err != nil || len(ids) == 0 {
				return false, err
			}

			return catalog.BankQuestions(models.StudyVersion(ctx), ids, catalog.BankFilters{}).Exists(ctx)
		},
	},
	{
		Path: "/papers", En: "Past papers", Bn: "বিগত প্রশ্নপত্র", Who: older,
		Rule: "A whole past paper is published for the group, or a link to its board papers is shown",
		filled: func(ctx context.Context, track string) (bool, error) {
			if whole, err := actions.OpenPapers(track).Exists(ctx); whole || err != nil {
				return whole, err
			}

			return actions.HasPaperLinks(ctx, track)
		},
	},
	{
		Path: "/admission", En: "Admission", Bn: "ভর্তি প্রস্তুতি", Who: "HSC and admission students",
		Rule: "The group is in HSC or admission and a university unit is switched on",
		filled: func(ctx context.Context, track string) (bool, error) {
			older, err := db.Select[int64](ctx, `select t.id from tracks t join levels l on l.id = t.level_id
				where t.slug = ? and l.slug in ('hsc', 'admission')`, track)
			if err != nil || len(older) == 0 {
				return false, err
			}

			return model.Query[models.AdmissionUnit]().WhereEq("active", true).Exists(ctx)
		},
	},
	{
		Path: "/admission/medical", En: "Medical and dental admission", Bn: "মেডিকেল ও ডেন্টাল ভর্তি", Who: "HSC Science and medical admission students",
		Rule: "The medical unit in Admission is switched on and lists the group",
		filled: func(ctx context.Context, track string) (bool, error) {
			return model.Query[models.AdmissionUnit]().WhereEq("slug", "medical").WhereEq("active", true).
				WhereRaw("jsonb_exists(tracks, ?)", track).Exists(ctx)
		},
	},
	{
		Path: "/creative", En: "Creative questions", Bn: "সৃজনশীল প্রশ্ন", Who: board,
		Rule: "The group has a published written question",
		filled: func(ctx context.Context, track string) (bool, error) {
			ids, err := subjectIDs(ctx, track)
			if err != nil || len(ids) == 0 {
				return false, err
			}

			return catalog.CreativeQuestions(models.StudyVersion(ctx), ids, catalog.BankFilters{}).Exists(ctx)
		},
	},
	{
		Path: "/lab", En: "3D lab", Bn: "৩ডি ল্যাব", Who: "Science students of SSC, HSC and admission",
		Rule: "The lab is open and has a subject for the group",
		off:  func(cfg settings.Settings, _ bool) bool { return cfg.Lab.Who == settings.ForNobody },
		filled: func(ctx context.Context, track string) (bool, error) {
			cfg, err := settings.Get(ctx)

			return len(cfg.Lab.For(track)) > 0, err
		},
	},
	{
		Path: "/tutor", En: "AI tutor", Bn: "AI শিক্ষক", Who: older, Rule: "AI for students is on",
		off: func(_ settings.Settings, ai bool) bool { return !ai },
	},
	{Path: "/ask", En: "Ask a question", Bn: "প্রশ্ন করো", Who: everyone, Rule: "Always"},
	{
		Path: "/ielts/writing", En: "IELTS Writing", Bn: "IELTS রাইটিং", Who: "IELTS students, and SSC and up while IELTS is open to all",
		Rule: "AI for students is on and the daily limit is above 0",
		off:  func(cfg settings.Settings, ai bool) bool { return !ai || cfg.IELTSPerDay <= 0 },
	},
	{
		Path: "/ielts/speaking", En: "IELTS Speaking", Bn: "IELTS স্পিকিং", Who: "IELTS students, and SSC and up while IELTS is open to all",
		Rule: "AI for students is on and the daily limit is above 0",
		off:  func(cfg settings.Settings, ai bool) bool { return !ai || cfg.SpeakingPerDay <= 0 },
	},
	{
		Path: "/snap", En: "Snap a question", Bn: "ছবি তুলে প্রশ্ন", Who: "School students",
		Rule: "AI for students is on and the daily limit is above 0",
		off:  func(cfg settings.Settings, ai bool) bool { return !ai || cfg.SnapPerDay <= 0 },
	},
	{
		Path: "/current-affairs", En: "Current affairs", Bn: "সাম্প্রতিক ঘটনা", Who: "Job students",
		Rule: "The group has a month of current affairs",
		filled: func(ctx context.Context, track string) (bool, error) {
			ids, err := subjectIDs(ctx, track)
			if err != nil {
				return false, err
			}
			topics, err := actions.CurrentAffairs(ctx, ids)

			return len(topics) > 0, err
		},
	},
	{
		Path: "/ai-practice", En: "AI practice", Bn: "AI অনুশীলন", Who: older, Rule: "AI for students is on",
		off: func(_ settings.Settings, ai bool) bool { return !ai },
	},
	{
		Path: "/exam-plan", En: "My exam plan", Bn: "আমার পরীক্ষার প্ল্যান", Who: "Class 6 and up", Rule: "The plan is not off in Plans and prices",
		off: func(cfg settings.Settings, _ bool) bool {
			return !cfg.Plans.Student.On || cfg.Plans.Student.ExamPlan == settings.ForNobody
		},
		filled: classSixUp,
	},
	{
		Path: "/plus", En: "Prostuti Plus", Bn: "প্রস্তুতি প্লাস", Who: "Class 6 and up", Rule: "Plus is on in Plans and prices",
		off:    func(cfg settings.Settings, _ bool) bool { return !cfg.Plans.Student.On },
		filled: classSixUp,
	},
	{Path: "/bookmarks", En: "Saved", Bn: "সংরক্ষিত", Who: everyone, Rule: "Always"},
	{Path: "/friends", En: "Friends", Bn: "বন্ধু", Who: everyone, Rule: "Always"},
	{
		Path: "/groups", En: "Study groups", Bn: "স্টাডি গ্রুপ", Who: everyone, Rule: "Students can use study groups",
		off: func(cfg settings.Settings, _ bool) bool { return !cfg.Groups.On },
	},
	{
		Path: "/chats", En: "Messages", Bn: "বার্তা", Who: everyone, Rule: "Students can chat with friends or teachers",
		off: func(cfg settings.Settings, _ bool) bool { return !cfg.Chats.Friends && !cfg.Chats.Teachers },
	},
	{
		Path: "/quests", En: "Quests", Bn: "লক্ষ্য ও ব্যাজ", Who: everyone, Rule: "A quest is running",
		filled: func(ctx context.Context, _ string) (bool, error) {
			quests, err := model.Query[models.Quest]().WhereEq("active", true).Get(ctx)
			now := date.Now(ctx)

			return slices.ContainsFunc(quests, func(q models.Quest) bool {
				_, _, _, running := actions.QuestWindow(q, now)
				return running
			}), err
		},
	},
	{Path: "/school-battle", En: "School battle", Bn: "স্কুলের লড়াই", Who: "School students", Rule: "Always"},
	{
		Path: "/exams", En: "Live and model exams", Bn: "লাইভ পরীক্ষা", Who: older, Rule: "An exam is published for the group",
		filled: func(ctx context.Context, track string) (bool, error) {
			return model.Query[models.Exam]().WhereEq("status", models.ExamPublished).
				WhereGroup(func(q *model.Builder[models.Exam]) *model.Builder[models.Exam] {
					return q.WhereNull("track_id").OrWhereRelationEq("track", "slug", track)
				}).Exists(ctx)
		},
	},
	{
		Path: "/exam-calendar", En: "Exam calendar", Bn: "পরীক্ষার ক্যালেন্ডার", Who: older,
		Rule: "A circular for the group has an exam date or is open for applications",
		filled: func(ctx context.Context, track string) (bool, error) {
			list, err := actions.ExamCalendar(ctx, 0, track)

			return len(list) > 0, err
		},
	},
	{Path: "/results", En: "Results", Bn: "ফলাফল", Who: older, Rule: "Always, as it links to the official result sites"},
	{Path: "/notices", En: "Notices", Bn: "নোটিশ", Who: older, Rule: "Always"},
	{Path: "/official", En: "Board notices and routines", Bn: "বোর্ডের নোটিশ ও রুটিন", Who: board, Rule: "Always, as it links to the official sites"},
	{
		Path: "/circulars", En: "Circulars", Bn: "বিজ্ঞপ্তি", Who: "Admission and job students",
		Rule: "The group has an open circular, and circulars are on in Public pages",
		off:  func(cfg settings.Settings, _ bool) bool { return !cfg.Public.Circulars.On },
		filled: func(ctx context.Context, track string) (bool, error) {
			list, err := actions.OpenCirculars(ctx, track, "")

			return len(list) > 0, err
		},
	},
	{Path: "/leaderboard", En: "Leaderboard", Bn: "লিডারবোর্ড", Who: older, Rule: "Always"},
	{Path: "/classes", En: "My classes", Bn: "আমার ক্লাস", Who: "School students", Rule: "Always"},
}

// classSixUp reports whether a group is above Class 5, whose students are never offered a paid plan.
func classSixUp(ctx context.Context, track string) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (select 1 from tracks t join levels l on l.id = t.level_id where t.slug = ? and l.slug <> ?)`, track, actions.YoungLevel)
}

// Mode is how a page is shown: settings.PageAuto unless an admin chose otherwise.
func Mode(cfg settings.Portal, path string) string {
	if mode := cfg.Pages[path]; mode == settings.PageShow || mode == settings.PageHide {
		return mode
	}

	return settings.PageAuto
}

// Hidden lists the menu pages a group's students do not see now.
func Hidden(ctx context.Context, track string) ([]string, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	empty, err := emptyPages(ctx, track)
	if err != nil {
		return nil, err
	}
	ai := actions.StudyAIOn(ctx)
	hidden := []string{}
	for _, p := range Pages {
		switch Mode(cfg.Portal, p.Path) {
		case settings.PageShow:
			continue
		case settings.PageAuto:
			if (p.off == nil || !p.off(cfg, ai)) && !slices.Contains(empty, p.Path) {
				continue
			}
		}
		hidden = append(hidden, p.Path)
	}

	return hidden, nil
}

// emptyPages lists the pages with nothing for a group, remembered for a minute because every page load asks.
func emptyPages(ctx context.Context, track string) ([]string, error) {
	return cache.Remember(ctx, "portal.empty."+track, time.Minute, func(ctx context.Context) ([]string, error) {
		empty := []string{}
		for _, p := range Pages {
			if p.filled == nil {
				continue
			}
			ok, err := p.filled(ctx, track)
			if err != nil {
				return nil, fmt.Errorf("check %s for %s: %w", p.Path, track, err)
			}
			if !ok {
				empty = append(empty, p.Path)
			}
		}

		return empty, nil
	})
}

func subjectIDs(ctx context.Context, track string) ([]int64, error) {
	return db.Select[int64](ctx, `select st.subject_id from subject_track st join tracks t on t.id = st.track_id where t.slug = ?`, track)
}

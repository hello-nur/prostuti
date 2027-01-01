package admission

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/models"
)

const (
	// recency is how much less a paper says about this year's test for every year of its age.
	recency = 0.85
	// likelyShown is the most chapters the list of likely ones has.
	likelyShown = 15
)

// near lists the subjects that test the same thing, so one can stand in when another runs out of questions.
var near = [][]string{{"hsc_ban1", "ban", "job_ban"}, {"eng", "job_eng"}, {"gk_bd", "job_bd"}, {"gk_int", "job_int"}}

// pastSession is one year of the unit's test, with the shifts of that year together.
type pastSession struct {
	Session string `json:"session"`
	// Asked is the number of questions counted, and Chapters how many chapters they came from.
	Asked    int `json:"asked"`
	Chapters int `json:"chapters"`

	parts []models.TemplatePart
}

// likelyChapter is a chapter that past tests asked from, the ones asked most and most recently first.
type likelyChapter struct {
	SubjectID int64 `json:"subject_id"`
	ChapterID int64 `json:"chapter_id"`
	Asked     int   `json:"asked"`
	Years     int   `json:"years"`
}

// slot is where a pattern's questions come from: a chapter, or a whole subject when chapter is 0.
type slot struct{ subject, chapter int64 }

func slotOf(p models.TemplatePart) slot {
	if len(p.ChapterIDs) == 0 {
		return slot{subject: p.SubjectID}
	}

	return slot{p.SubjectID, p.ChapterIDs[0]}
}

// openPapers are the unit's papers that staff have not hidden, the newest first.
func openPapers(r *web.Request, unitID int64) ([]models.AdmissionPaper, error) {
	return model.Query[models.AdmissionPaper]().WhereEq("admission_unit_id", unitID).WhereEq("hidden", false).
		WhereNotNull("session").OrderByDesc("session").OrderBy("id").Get(r)
}

// sessions puts the counted papers together by year. A part whose subject or chapter the unit no longer has is left out.
func sessions(papers []models.AdmissionPaper, subjects []catalog.AdmissionSubject) []pastSession {
	list := []pastSession{}
	for _, paper := range papers {
		var parts []models.TemplatePart
		for _, part := range paper.Pattern.V {
			i := slices.IndexFunc(subjects, func(s catalog.AdmissionSubject) bool { return s.ID == part.SubjectID })
			at := slotOf(part)
			if i >= 0 && (at.chapter == 0 || slices.ContainsFunc(subjects[i].Chapters, func(c models.Chapter) bool { return c.ID == at.chapter })) {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			continue
		}
		if len(list) == 0 || list[len(list)-1].Session != *paper.Session {
			list = append(list, pastSession{Session: *paper.Session})
		}
		s := &list[len(list)-1]
		s.parts = append(s.parts, parts...)
	}
	for i, s := range list {
		chapters := map[int64]bool{}
		for _, part := range s.parts {
			list[i].Asked += part.Count
			if at := slotOf(part); at.chapter != 0 {
				chapters[at.chapter] = true
			}
		}
		list[i].Chapters = len(chapters)
	}

	return list
}

// weigh gives each slot its share of the tests. A year counts the same however many questions its papers had, and less
// the older it is.
func weigh(list []pastSession) map[slot]float64 {
	weights := map[slot]float64{}
	for _, s := range list {
		age := year(list[0].Session) - year(s.Session)
		for _, part := range s.parts {
			weights[slotOf(part)] += float64(part.Count) / float64(s.Asked) * math.Pow(recency, float64(age))
		}
	}

	return weights
}

// year is the first year of a session such as 2025-26.
func year(session string) int {
	y, _ := strconv.Atoi(session[:min(4, len(session))])

	return y
}

// likely lists the chapters asked most, weighing recent years more.
func likely(list []pastSession) []likelyChapter {
	weights := weigh(list)
	chapters := []likelyChapter{}
	for at := range weights {
		if at.chapter == 0 {
			continue
		}
		c := likelyChapter{SubjectID: at.subject, ChapterID: at.chapter}
		for _, s := range list {
			asked := 0
			for _, part := range s.parts {
				if slotOf(part) == at {
					asked += part.Count
				}
			}
			if asked > 0 {
				c.Asked += asked
				c.Years++
			}
		}
		chapters = append(chapters, c)
	}
	slices.SortFunc(chapters, func(a, b likelyChapter) int {
		return cmp.Or(
			cmp.Compare(weights[slot{b.SubjectID, b.ChapterID}], weights[slot{a.SubjectID, a.ChapterID}]),
			cmp.Compare(a.ChapterID, b.ChapterID),
		)
	})

	return chapters[:min(len(chapters), likelyShown)]
}

// share divides total questions among the slots by weight, in the unit's order of subjects and chapters.
func share(total int, weights map[slot]float64, subjects []catalog.AdmissionSubject) []models.TemplatePart {
	var slots []slot
	sum := 0.0
	for _, s := range subjects {
		for _, c := range s.Chapters {
			if at := (slot{s.ID, c.ID}); weights[at] > 0 {
				slots = append(slots, at)
				sum += weights[at]
			}
		}
		if at := (slot{subject: s.ID}); weights[at] > 0 {
			slots = append(slots, at)
			sum += weights[at]
		}
	}
	counts, left := map[slot]int{}, total
	rest := map[slot]float64{}
	for _, at := range slots {
		exact := weights[at] / sum * float64(total)
		counts[at] = int(exact)
		rest[at] = exact - math.Floor(exact)
		left -= counts[at]
	}
	// The questions left after rounding down go to the slots that lost most by it.
	byRest := slices.Clone(slots)
	slices.SortStableFunc(byRest, func(a, b slot) int { return cmp.Compare(rest[b], rest[a]) })
	for _, at := range byRest[:min(max(left, 0), len(byRest))] {
		counts[at]++
	}
	var parts []models.TemplatePart
	for _, at := range slots {
		if counts[at] == 0 {
			continue
		}
		part := models.TemplatePart{SubjectID: at.subject, Count: counts[at]}
		if at.chapter != 0 {
			part.ChapterIDs = []int64{at.chapter}
		}
		parts = append(parts, part)
	}

	return parts
}

// bySplit gives each subject the circular's number of questions and shares those by weight. A subject no past test was
// counted for, such as a new one, takes its questions from all its chapters.
func bySplit(split map[string]int, weights map[slot]float64, subjects []catalog.AdmissionSubject) []models.TemplatePart {
	var parts []models.TemplatePart
	for _, s := range subjects {
		own := map[slot]float64{}
		for at, weight := range weights {
			if at.subject == s.ID {
				own[at] = weight
			}
		}
		if len(own) == 0 {
			own[slot{subject: s.ID}] = 1
		}
		if n := split[s.Slug]; n > 0 {
			parts = append(parts, share(n, own, subjects)...)
		}
	}

	return parts
}

// NewPattern asks for a test made like the one of a session, or like this year's likely one when session is empty.
type NewPattern struct {
	Session string `json:"session"`
}

func (f *NewPattern) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Session, rule.Max(20)))
}

// StorePattern starts a test from the site's own questions, with as many from each chapter as past tests asked.
func StorePattern(r *web.Request) *web.Response {
	unit, err := openUnit(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewPattern]()
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := catalog.AdmissionSubjects(r, unit)
	if err != nil {
		return web.Fail(err)
	}
	papers, err := openPapers(r, unit.ID)
	if err != nil {
		return web.Fail(err)
	}
	list, title := sessions(papers, subjects), "সম্ভাব্য প্রশ্ন"
	if form.Session != "" {
		list = slices.DeleteFunc(list, func(s pastSession) bool { return s.Session != form.Session })
		title = form.Session + " এর ধাঁচে"
	}
	if len(list) == 0 {
		return web.Invalid("parts", "এই শিক্ষাবর্ষের প্রশ্নের হিসাব এখনো নেই। অন্য একটি বেছে নাও।")
	}

	parts := share(unit.Questions, weigh(list), subjects)
	// A past year keeps the parts it had. This year's test follows the circular.
	if form.Session == "" && len(unit.Split.V) > 0 {
		parts = bySplit(unit.Split.V, weigh(list), subjects)
	}

	in := actions.NewAttempt{
		Mode: models.Mock, Version: models.BanglaVersion, Title: unit.Title() + ": " + title, BankOnly: unit.BankOnly(),
		Minutes: unit.Minutes, NegativeMark: unit.NegativeMark, Near: standIns(subjects),
		Template: &models.MockTemplate{Distribution: db.JSON[[]models.TemplatePart]{V: parts}},
	}

	return begin(r, in)
}

// standIns are, for each subject, the unit's other subjects that test the same thing.
func standIns(subjects []catalog.AdmissionSubject) map[int64][]int64 {
	out := map[int64][]int64{}
	for _, s := range subjects {
		for _, group := range near {
			if !slices.Contains(group, s.Slug) {
				continue
			}
			for _, other := range subjects {
				if other.ID != s.ID && slices.Contains(group, other.Slug) {
					out[s.ID] = append(out[s.ID], other.ID)
				}
			}
		}
	}

	return out
}

// begin starts the attempt for the student's group and opens it.
func begin(r *web.Request, in actions.NewAttempt) *web.Response {
	user := models.CurrentUser(r)
	if track, err := model.Query[models.Track]().WhereEq("slug", user.TrackSlug()).First(r); err == nil {
		in.TrackID = &track.ID
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	attempt, err := actions.StartAttempt(r, user, in)
	if errors.Is(err, actions.ErrNoQuestions) {
		return web.Invalid("parts", "এই বাছাইয়ে এখনো প্রশ্ন নেই। অন্য বিষয় বা অধ্যায় বেছে নাও।")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}

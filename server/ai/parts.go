package ai

import "slices"

// The parts of the site whose AI an admin can choose. Some jobs are not here because only one company does them: searching
// the web for board papers and turning speech into text (Groq), and reading textbooks (Gemini).
const (
	// What people ask AI for themselves.
	PartTutor   = "tutor"
	PartSets    = "sets"
	PartPhotos  = "photos"
	PartMarking = "marking"
	PartBoard   = "board"
	PartIELTS   = "ielts"
	// What the site does by itself or for staff.
	PartPoolWrite = "pool-write"
	PartPoolCheck = "pool-check"
	PartPacks     = "packs"
	PartFixFirst  = "fix-first"
	PartFixSecond = "fix-second"
	PartExplain   = "explain"
	PartLessons   = "lessons"
	PartTranslate = "translate"
)

// SiteParts are the parts that are the site's own work, so its keys do them whoever a service is shared with.
var SiteParts = []string{
	PartPoolWrite, PartPoolCheck, PartPacks, PartFixFirst, PartFixSecond, PartExplain, PartLessons, PartTranslate,
}

// Parts are all of them.
var Parts = append([]string{PartTutor, PartSets, PartPhotos, PartMarking, PartBoard, PartIELTS}, SiteParts...)

// partOf is the part that a request with this purpose belongs to, unless the request names one.
var partOf = map[string]string{
	"tutor": PartTutor,
	"write": PartSets, "examine": PartSets,
	"snap": PartPhotos, "snap-reading": PartPhotos,
	"cq-marking": PartMarking, "cq-reading": PartMarking,
	"board-answer": PartBoard, "board-check": PartBoard,
	"ielts-writing": PartIELTS, "ielts-speaking": PartIELTS,
	PoolWrite: PartPoolWrite, PoolExamine: PartPoolCheck, PackCheck: PartPacks, PackExplain: PartExplain,
	LessonWrite: PartLessons, "translate": PartTranslate,
}

// route lists the models to ask for a part. Where an admin chose services for it, they come first, in the order chosen, and
// after them only the person's own keys. When the client has none of them, or none reads the photos, every service it may use
// for anything is asked as if nothing was chosen.
func (c *Client) route(part string, images bool) (calls []call, chosen bool) {
	choice := c.Parts[part]
	all := c.calls(images)
	place := func(one call) int {
		at := slices.Index(choice, one.provider)
		if kept, only := c.KeptFor[one.provider]; at >= 0 && only && !slices.Contains(kept, part) {
			return -1
		}
		return at
	}
	if !slices.ContainsFunc(all, func(one call) bool { return place(one) >= 0 }) {
		return slices.DeleteFunc(all, func(one call) bool { return c.kept(one.provider) }), false
	}
	all = slices.DeleteFunc(all, func(one call) bool { return place(one) < 0 && !c.Own[one.provider] })
	slices.SortStableFunc(all, func(a, b call) int {
		last := len(choice)
		at, bt := place(a), place(b)
		if at < 0 {
			at = last
		}
		if bt < 0 {
			bt = last
		}
		return at - bt
	})

	return all, true
}

func (c *Client) kept(provider string) bool {
	_, only := c.KeptFor[provider]

	return only
}

// Can reports whether the client has a service for every one of the parts.
func (c *Client) Can(parts ...string) bool {
	return !slices.ContainsFunc(parts, func(part string) bool {
		calls, _ := c.route(part, false)
		return len(calls) == 0
	})
}

// Uses reports whether one of the parts may be done by one of the providers.
func (c *Client) Uses(providers []string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(part string) bool {
		calls, _ := c.route(part, false)
		return slices.ContainsFunc(calls, func(one call) bool { return slices.Contains(providers, one.provider) })
	})
}

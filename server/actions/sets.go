package actions

import (
	"cmp"
	"context"
	"fmt"
	"math/rand/v2"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Difficulty bands of a set, from the questions' 1 to 5 difficulty.
const (
	easy = iota
	standard
	hard
)

func band(difficulty int) int {
	switch {
	case difficulty <= 2:
		return easy
	case difficulty == 3:
		return standard
	}

	return hard
}

// testMix and practiceMix are the shares of easy, standard and hard questions: a test is mixed like a board paper, and practice follows
// how well the student knows the chapters, from not started to mastered.
var (
	testMix      = [3]float64{0.3, 0.5, 0.2}
	practiceMix  = [5][3]float64{{0.4, 0.5, 0.1}, {0.4, 0.5, 0.1}, {0.25, 0.5, 0.25}, {0.1, 0.5, 0.4}, {0.1, 0.4, 0.5}}
	reviewShare  = 0.3
	weakerWeight = 2.0
)

// candidate is one question a set could use, with what the student did with it before.
type candidate struct {
	ID         int64 `db:"id"`
	SubjectID  int64 `db:"subject_id"`
	ChapterID  int64 `db:"chapter_id"`
	Difficulty int   `db:"difficulty"`
	// LastSeen is the place of the student's latest meeting with it, 0 when it is new to them.
	LastSeen int64 `db:"last_seen"`
	// Missed is whether they got it wrong that time; Due whether spaced review brings it back today.
	Missed bool `db:"missed"`
	Due    bool `db:"due"`
	// Past is whether it came in a real exam that students may see named.
	Past bool `db:"past"`
}

// composeSet picks a set without any AI. Practice brings back up to three in ten mistakes that are due for review; the
// rest are questions the student has never met, shared among the chapters with more from the weaker ones, in a
// difficulty mix that suits their level. A test has only new questions, shared evenly and mixed like a board paper.
// When new questions run out, past mistakes come first and then the ones met longest ago. With pastFirst, new
// questions from real exams come before all others.
func composeSet(ctx context.Context, user *models.User, version string, base *model.Builder[models.Question], mode models.AttemptMode, count int, pastFirst bool) ([]int64, error) {
	pool, level, err := candidates(ctx, user, version, base)
	if err != nil || len(pool) == 0 || count <= 0 {
		return nil, err
	}

	return choose(pool, level, mode == models.Practice, count, pastFirst), nil
}

// candidates loads the questions of base with the student's history, and their level in each chapter.
func candidates(ctx context.Context, user *models.User, version string, base *model.Builder[models.Question]) ([]candidate, map[int64]int, error) {
	ids, err := models.InVersion(base, version).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, nil, fmt.Errorf("load questions for a set: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil, nil
	}
	pool, err := db.Select[candidate](ctx, `select q.id, q.subject_id, q.chapter_id, q.difficulty, coalesce(last.id, 0) as last_seen,
			coalesce(not last.is_correct, false) as missed,
			exists (select 1 from review_items r where r.question_id = q.id and r.user_id = ? and r.done_at is null and r.due_on <= ?) as due,
			exists (select 1 from question_sources where question_sources.question_id = q.id and `+models.ShownSourceSQL+`) as past
		from questions q
		left join lateral (select aa.id, aa.is_correct from attempt_answers aa join attempts a on a.id = aa.attempt_id
			where aa.question_id = q.id and a.user_id = ? order by aa.id desc limit 1) last on true
		where q.id = any(cast(? as bigint[]))`, user.ID, Today(ctx), user.ID, ids)
	if err != nil {
		return nil, nil, fmt.Errorf("load the student's history for a set: %w", err)
	}
	var chapters []int64
	for _, c := range pool {
		chapters = append(chapters, c.ChapterID)
	}
	levels, err := ChapterLevels(ctx, user.ID, uniq(chapters))
	if err != nil {
		return nil, nil, err
	}
	level := map[int64]int{}
	for id, m := range levels {
		level[id] = int(m.Level)
	}

	return pool, level, nil
}

// choose is composeSet's choice, apart from the database.
func choose(pool []candidate, level map[int64]int, practice bool, count int, pastFirst bool) []int64 {
	var picked []int64
	if pastFirst {
		var past []candidate
		for _, c := range pool {
			if c.Past && c.LastSeen == 0 {
				past = append(past, c)
			}
		}
		picked = arrange(past, level, practice, count)
		pool = slices.DeleteFunc(pool, func(c candidate) bool { return slices.Contains(picked, c.ID) })
	}

	return append(picked, arrange(pool, level, practice, count-len(picked))...)
}

// composePattern picks each part's questions from its own chapters. What those lack comes from the rest of the part's
// subject and then from the subjects near it, so the test keeps its length and each subject its share.
func composePattern(ctx context.Context, user *models.User, version string, base *model.Builder[models.Question], parts []models.TemplatePart, near map[int64][]int64, pastFirst bool) ([]int64, error) {
	var subjects []int64
	for _, part := range parts {
		subjects = append(append(subjects, part.SubjectID), near[part.SubjectID]...)
	}
	pool, level, err := candidates(ctx, user, version, base.WhereIn("subject_id", uniq(subjects)))
	if err != nil {
		return nil, err
	}

	return choosePattern(pool, level, parts, near, pastFirst), nil
}

func choosePattern(pool []candidate, level map[int64]int, parts []models.TemplatePart, near map[int64][]int64, pastFirst bool) []int64 {
	taken := map[int64]bool{}
	picked := make([][]int64, len(parts))
	take := func(i int, from func(candidate) bool) {
		var fitting []candidate
		for _, c := range pool {
			if !taken[c.ID] && from(c) {
				fitting = append(fitting, c)
			}
		}
		for _, id := range choose(fitting, level, false, parts[i].Count-len(picked[i]), pastFirst) {
			picked[i] = append(picked[i], id)
			taken[id] = true
		}
	}
	// Every part takes from its own chapters before any part takes from another's.
	for i, part := range parts {
		if len(part.ChapterIDs) > 0 {
			take(i, func(c candidate) bool { return slices.Contains(part.ChapterIDs, c.ChapterID) })
		}
	}
	for i, part := range parts {
		take(i, func(c candidate) bool { return c.SubjectID == part.SubjectID })
	}
	for i, part := range parts {
		take(i, func(c candidate) bool { return slices.Contains(near[part.SubjectID], c.SubjectID) })
	}

	return slices.Concat(picked...)
}

// arrange picks count questions in the mix that composeSet describes.
func arrange(pool []candidate, level map[int64]int, practice bool, count int) []int64 {
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	var picked []candidate
	taken := map[int64]bool{}
	take := func(c candidate) {
		picked = append(picked, c)
		taken[c.ID] = true
	}

	if practice {
		most := int(float64(count) * reviewShare)
		for _, c := range pool {
			if len(picked) < most && c.Due {
				take(c)
			}
		}
	}

	fresh := map[int64]*[3][]candidate{}
	var chapters []int64
	for _, c := range pool {
		if c.LastSeen != 0 {
			continue
		}
		if fresh[c.ChapterID] == nil {
			fresh[c.ChapterID] = &[3][]candidate{}
			chapters = append(chapters, c.ChapterID)
		}
		b := band(c.Difficulty)
		fresh[c.ChapterID][b] = append(fresh[c.ChapterID][b], c)
	}
	given := map[int64]float64{}
	var used [3]float64
	for len(picked) < count && len(chapters) > 0 {
		// The chapter furthest behind its share goes next; the shuffle decides between equals.
		next := slices.MinFunc(chapters, func(a, b int64) int {
			return cmp.Compare(given[a]/weight(level[a], practice), given[b]/weight(level[b], practice))
		})
		mix := testMix
		if practice {
			mix = practiceMix[min(max(level[next], 0), 4)]
		}
		want := -1
		for b := range used {
			if len(fresh[next][b]) > 0 && (want < 0 || used[b]/mix[b] < used[want]/mix[want]) {
				want = b
			}
		}
		if want < 0 {
			chapters = slices.DeleteFunc(chapters, func(id int64) bool { return id == next })
			continue
		}
		list := fresh[next][want]
		take(list[0])
		fresh[next][want] = list[1:]
		given[next]++
		used[want]++
	}

	if len(picked) < count {
		var seen []candidate
		for _, c := range pool {
			if c.LastSeen != 0 && !taken[c.ID] {
				seen = append(seen, c)
			}
		}
		slices.SortFunc(seen, func(a, b candidate) int {
			if a.Missed != b.Missed {
				if a.Missed {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.LastSeen, b.LastSeen)
		})
		for _, c := range seen[:min(len(seen), count-len(picked))] {
			take(c)
		}
	}

	rand.Shuffle(len(picked), func(i, j int) { picked[i], picked[j] = picked[j], picked[i] })
	if practice {
		// Practice warms up: easy questions first, hard ones last.
		slices.SortStableFunc(picked, func(a, b candidate) int { return band(a.Difficulty) - band(b.Difficulty) })
	}
	ids := make([]int64, len(picked))
	for i, c := range picked {
		ids[i] = c.ID
	}

	return ids
}

func weight(level int, practice bool) float64 {
	if practice && level < models.Strong {
		return weakerWeight
	}

	return 1
}

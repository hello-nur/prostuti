package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
)

const (
	// askedYears is how many years back papers are looked for.
	askedYears = 4
	// askAgainAfter is when a paper that no page showed is looked for again, and tryAgainAfter when the search itself failed,
	// such as on a used-up AI plan.
	askAgainAfter = 30 * 24 * time.Hour
	tryAgainAfter = 24 * time.Hour
	// readingLost is when a reading that never ended counts as lost.
	readingLost = time.Hour
)

// AskedExam is the board exam a subject belongs to, SSC or HSC, or "" when boards hold none on it.
func AskedExam(ctx context.Context, subjectID int64) (string, error) {
	target, err := models.SubjectTarget(ctx, subjectID)
	switch {
	case err != nil:
		return "", err
	case slices.Contains(target.Levels, "ssc"):
		return "SSC", nil
	case slices.Contains(target.Levels, "hsc"):
		return "HSC", nil
	}

	return "", nil
}

// NextAskedPaper reserves the next paper of a subject for the AI to read, the newest year first: nil when all were read or
// tried lately. Two readings never get the same paper.
func NextAskedPaper(ctx context.Context, subjectID int64) (*models.AskedPaper, error) {
	exam, err := AskedExam(ctx, subjectID)
	if err != nil || exam == "" {
		return nil, err
	}
	now := date.Now(ctx)
	papers, err := model.Query[models.AskedPaper]().WhereEq("subject_id", subjectID).WhereEq("exam", exam).Get(ctx)
	if err != nil {
		return nil, err
	}
	for back := range askedYears {
		for _, board := range models.GeneralBoards {
			year := now.Year() - back
			i := slices.IndexFunc(papers, func(p models.AskedPaper) bool { return p.Board == board && p.Year == year })
			if i < 0 {
				n, err := db.Table("asked_papers").InsertOrIgnore(ctx, db.Values{
					"subject_id": subjectID, "exam": exam, "board": board, "year": year, "status": models.BatchQueued, "tried_at": now, "created_at": now, "updated_at": now,
				})
				if err != nil {
					return nil, fmt.Errorf("reserve a board paper: %w", err)
				}
				if n == 0 {
					continue
				}
				paper, err := model.Query[models.AskedPaper]().WhereEq("subject_id", subjectID).WhereEq("exam", exam).
					WhereEq("board", board).WhereEq("year", year).First(ctx)
				return &paper, err
			}
			p := papers[i]
			wait := tryAgainAfter
			if p.Error != nil && strings.HasPrefix(*p.Error, ai.ErrNoPaper.Error()) {
				wait = askAgainAfter
			}
			failed := p.Status == models.BatchFailed && now.Sub(p.TriedAt) > wait
			lost := (p.Status == models.BatchQueued || p.Status == models.BatchRunning) && now.Sub(p.TriedAt) > readingLost
			if p.Hidden || !failed && !lost {
				continue
			}
			n, err := db.Table("asked_papers").WhereEq("id", p.ID).WhereEq("status", p.Status).WhereEq("tried_at", p.TriedAt).
				Update(ctx, db.Values{"status": models.BatchQueued, "error": nil, "tried_at": now, "updated_at": now})
			if err != nil {
				return nil, err
			}
			if n > 0 {
				return &p, nil
			}
		}
	}

	return nil, nil
}

// AskedPapersToday counts the papers the AI read, or tried to, in the last 24 hours.
func AskedPapersToday(ctx context.Context) (int, error) {
	n, err := model.Query[models.AskedPaper]().WhereGe("tried_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)

	return int(n), err
}

// PaperChapters are the subject's chapters with the topics known for each, for the AI to sort a paper's questions into.
func PaperChapters(ctx context.Context, subjectID int64) ([]models.Chapter, []ai.PaperChapter, error) {
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subjectID).OrderBy("number").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]ai.PaperChapter, len(chapters))
	for i, c := range chapters {
		names, err := model.Query[models.AskedTopic]().WhereEq("chapter_id", c.ID).OrderBy("id").Limit(25).Pluck[string](ctx, "name")
		if err != nil {
			return nil, nil, err
		}
		out[i] = ai.PaperChapter{Number: c.Number, Name: c.In(models.BanglaVersion).Name, Topics: names}
	}

	return chapters, out, nil
}

// SaveAskedTopics records what a paper asked. A topic that is known under nearly the same name is not added again.
func SaveAskedTopics(ctx context.Context, paper *models.AskedPaper, chapters []models.Chapter, found ai.PaperTopics) error {
	ids := make(map[int]int64, len(chapters))
	for _, c := range chapters {
		ids[c.Number] = c.ID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("asked_paper_topics").WhereEq("asked_paper_id", paper.ID).Delete(ctx); err != nil {
			return err
		}
		known := map[int64][]models.AskedTopic{}
		for _, t := range found.Topics {
			chapter, ok := ids[t.Chapter]
			if !ok {
				continue
			}
			if _, loaded := known[chapter]; !loaded {
				topics, err := model.Query[models.AskedTopic]().WhereEq("chapter_id", chapter).Get(ctx)
				if err != nil {
					return err
				}
				known[chapter] = topics
			}
			i := slices.IndexFunc(known[chapter], func(k models.AskedTopic) bool { return ai.TooSimilar(t.Topic, []string{k.Name}) })
			if i < 0 {
				topic := models.AskedTopic{ChapterID: chapter, Name: t.Topic}
				if err := model.Create(ctx, &topic); err != nil {
					return fmt.Errorf("save asked topic: %w", err)
				}
				known[chapter] = append(known[chapter], topic)
				i = len(known[chapter]) - 1
			}
			if _, err := db.Table("asked_paper_topics").InsertOrIgnore(ctx, db.Values{
				"asked_paper_id": paper.ID, "asked_topic_id": known[chapter][i].ID,
			}); err != nil {
				return err
			}
		}

		return model.Update(ctx, paper, db.Values{"status": models.BatchDone, "url": found.URL, "title": found.Title, "error": nil})
	})
}

// AskedTopicRank is a topic with how many board papers asked it.
type AskedTopicRank struct {
	ID     int64  `db:"id"`
	Name   string `db:"name"`
	Papers int    `db:"papers"`
}

// TopicsAsked are the chapter's topics that board papers of these years asked, the most asked first. Without years, papers
// of any year count.
func TopicsAsked(ctx context.Context, chapterID int64, from, to *int) ([]AskedTopicRank, error) {
	return db.Select[AskedTopicRank](ctx, `select t.id, t.name, cast(count(*) as integer) as papers from asked_topics t
		join asked_paper_topics pt on pt.asked_topic_id = t.id
		join asked_papers p on p.id = pt.asked_paper_id and p.status = 'done' and not p.hidden
		where t.chapter_id = ? and not t.hidden
			and p.year >= coalesce(?::integer, p.year) and p.year <= coalesce(?::integer, p.year)
		group by t.id, t.name
		order by count(*) desc, max(p.year) desc, t.id`, chapterID, from, to)
}

// AskedYear is how many topics of a chapter the board papers of one year asked.
type AskedYear struct {
	ChapterID int64 `json:"chapter_id" db:"chapter_id"`
	Year      int   `json:"year" db:"year"`
	Topics    int   `json:"topics" db:"topics"`
}

func AskedYears(ctx context.Context) ([]AskedYear, error) {
	return db.Select[AskedYear](ctx, `select t.chapter_id, p.year, cast(count(distinct t.id) as integer) as topics from asked_topics t
		join asked_paper_topics pt on pt.asked_topic_id = t.id
		join asked_papers p on p.id = pt.asked_paper_id and p.status = 'done' and not p.hidden
		where not t.hidden group by t.chapter_id, p.year order by t.chapter_id, p.year`)
}

// TopicsToWrite are the chapter's topics that board papers asked, those with the fewest questions for the number of papers
// that asked them first, so often-asked ones get more questions without every set repeating them.
func TopicsToWrite(ctx context.Context, chapterID int64) ([]AskedTopicRank, error) {
	return db.Select[AskedTopicRank](ctx, `select t.id, t.name, cast(count(*) as integer) as papers from asked_topics t
		join asked_paper_topics pt on pt.asked_topic_id = t.id
		join asked_papers p on p.id = pt.asked_paper_id and p.status = 'done' and not p.hidden
		where t.chapter_id = ? and not t.hidden
		group by t.id, t.name
		order by (select count(*) from questions q where q.asked_topic_id = t.id and q.status <> 'rejected')::float / count(*), count(*) desc, t.id`, chapterID)
}

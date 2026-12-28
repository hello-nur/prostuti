package catalog

import (
	"cmp"
	"context"
	"math/rand/v2"
	"net/url"
	"reflect"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/settings"
)

type SheetOption struct {
	ID        int64   `json:"id"`
	Text      string  `json:"text"`
	Image     *string `json:"image,omitempty"`
	IsCorrect *bool   `json:"is_correct,omitempty"`
	// Match is the item this option pairs with, shown once the answer is revealed.
	Match *string `json:"match,omitempty"`
}

// SheetSource is a real exam that a question came in, such as Dhaka board 2023 or DU 2022.
type SheetSource struct {
	Exam        string  `json:"exam"`
	Board       *string `json:"board"`
	Institution *string `json:"institution"`
	Unit        *string `json:"unit"`
	Year        *int    `json:"year"`
}

// AskedIn is a real board paper that asked about the same topic as a question the AI wrote, and the page that shows it.
type AskedIn struct {
	TopicID int64  `json:"-" db:"topic_id"`
	Exam    string `json:"exam" db:"exam"`
	Board   string `json:"board" db:"board"`
	Year    int    `json:"year" db:"year"`
	URL     string `json:"url" db:"url"`
}

// askedIn lists the board papers that asked each of the topics, the newest first.
func askedIn(ctx context.Context, topicIDs []int64) (map[int64][]AskedIn, error) {
	out := map[int64][]AskedIn{}
	if len(topicIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[AskedIn](ctx, `select t.id as topic_id, p.exam, p.board, p.year, p.url from asked_topics t
		join asked_paper_topics pt on pt.asked_topic_id = t.id
		join asked_papers p on p.id = pt.asked_paper_id and p.status = 'done' and p.url is not null and not p.hidden
		where t.id = any(?) and not t.hidden order by p.year desc, p.board`, topicIDs)
	for _, row := range rows {
		out[row.TopicID] = append(out[row.TopicID], row)
	}

	return out, err
}

type SheetQuestion struct {
	ID       int64               `json:"id"`
	Type     models.QuestionType `json:"type"`
	Position int                 `json:"position"`
	Stem     string              `json:"stem"`
	Image    *string             `json:"image"`
	Audio    *string             `json:"audio,omitempty"`
	// Pairs are a match question's second list, shuffled, for the student to pick from.
	Pairs []string `json:"pairs,omitempty"`
	// Response is what the student typed, arranged or paired.
	Response *models.Response `json:"response,omitempty"`
	Chapter  string           `json:"chapter"`
	// Importance is staff's label on the chapter: 0 for none, 1 important, 2 most important.
	Importance int `json:"importance"`
	Difficulty int `json:"difficulty"`
	// Sources are the real exams this question came in, never ones the AI named.
	Sources []SheetSource `json:"sources,omitempty"`
	// AskedIn are the board papers that asked about the topic of a question the AI wrote. The question itself came in none.
	AskedIn []AskedIn `json:"asked_in,omitempty"`
	TopicID *int64    `json:"topic_id"`
	FromAI  bool      `json:"from_ai"`
	// Unchecked marks a question from someone else's collection that no reviewer of ours has approved. Students are not shown it.
	Unchecked   bool          `json:"unchecked"`
	Options     []SheetOption `json:"options"`
	Chosen      *int64        `json:"chosen"`
	IsCorrect   *bool         `json:"is_correct,omitempty"`
	Explanation *string       `json:"explanation,omitempty"`
	BookmarkID  *int64        `json:"bookmark_id"`
	// CheckedBy names the reviewer who approved the question, when they chose to be credited.
	CheckedBy *string `json:"checked_by,omitempty"`
}

// Sheet hides answer keys until the student may see them: after each practice answer, after a mock is submitted, or
// after a live exam ends, so students who finish early cannot pass the answers on.
func Sheet(ctx context.Context, attempt *models.Attempt, answers []models.AttemptAnswer) ([]SheetQuestion, error) {
	finished, err := ResultsVisible(ctx, attempt)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(answers))
	for i, a := range answers {
		ids[i] = a.QuestionID
	}
	saved, err := Bookmarked(ctx, attempt.UserID, ids)
	if err != nil {
		return nil, err
	}
	credits, err := CheckedBy(ctx, ids)
	if err != nil {
		return nil, err
	}

	var topics []int64
	for _, a := range answers {
		if a.Question.AskedTopicID != nil {
			topics = append(topics, *a.Question.AskedTopicID)
		}
	}
	asked, err := askedIn(ctx, topics)
	if err != nil {
		return nil, err
	}

	link := MediaLinker(ctx)
	version := cmp.Or(attempt.Settings.V.Version, models.StudyVersion(ctx))
	sheet := make([]SheetQuestion, 0, len(answers))
	for _, a := range answers {
		q := a.Question.In(version)
		reveal := finished || (attempt.RevealsAtOnce() && a.AnsweredAt != nil)

		item := SheetQuestion{
			ID: q.ID, Type: q.Type, Position: a.Position, Stem: q.Stem, Image: link(q.ImagePath), Audio: link(q.AudioPath),
			FromAI: q.Origin == models.FromAI, Unchecked: q.Origin == models.FromImport && q.ReviewedBy == nil, Chosen: a.OptionID, BookmarkID: saved[q.ID], TopicID: q.TopicID,
			Difficulty: q.Difficulty,
		}
		if a.Response != nil {
			item.Response = &a.Response.V
		}
		if q.Chapter != nil {
			item.Chapter, item.Importance = q.Chapter.Name, q.Chapter.Importance
		}
		// A running test does not say where a question is from, since its answer could be looked up. A question the AI wrote
		// came in no exam, whatever was typed in the editor.
		if !item.FromAI && (reveal || attempt.RevealsAtOnce()) {
			for _, s := range q.Sources {
				item.Sources = append(item.Sources, SheetSource{s.Exam, s.Board, s.Institution, s.Unit, s.Year})
			}
		}
		if q.AskedTopicID != nil && (reveal || attempt.RevealsAtOnce()) {
			item.AskedIn = asked[*q.AskedTopicID]
		}
		options := inOrder(q.Options, a.OptionOrder)
		if !reveal && q.Type == models.Order {
			options = Shuffled(options, attempt.ID+q.ID)
		}
		for _, o := range options {
			opt := SheetOption{ID: o.ID, Text: o.Text, Image: link(o.ImagePath)}
			if reveal {
				opt.IsCorrect, opt.Match = &o.IsCorrect, o.MatchText
			}
			item.Options = append(item.Options, opt)
		}
		switch q.Type {
		case models.Fill:
			// The options are the accepted answers.
			if !reveal {
				item.Options = nil
			}
		case models.Match:
			for _, o := range Shuffled(q.Options, attempt.ID*7+q.ID) {
				if o.MatchText != nil {
					item.Pairs = append(item.Pairs, *o.MatchText)
				}
			}
		}
		if reveal {
			item.IsCorrect = a.IsCorrect
			item.Explanation = q.Explanation
			if name, ok := credits[q.ID]; ok {
				item.CheckedBy = &name
			}
		}
		sheet = append(sheet, item)
	}

	return sheet, nil
}

// Shuffled mixes items in an order fixed by seed, so a page shows the same order each time it loads, and never the
// right order when there is more than one item.
func Shuffled[T any](items []T, seed int64) []T {
	out := slices.Clone(items)
	rng := rand.New(rand.NewPCG(uint64(seed), 0x9e3779b97f4a7c15))
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	if len(out) > 1 && reflect.DeepEqual(out, items) {
		out = append(out[1:], out[0])
	}

	return out
}

// SheetAnswers loads an attempt's questions in order, with what the sheet shows of each.
// inOrder puts the options in the order this student was given, when the exam shuffled them.
func inOrder(options []models.QuestionOption, order *db.JSON[[]int64]) []models.QuestionOption {
	if order == nil || len(order.V) == 0 {
		return options
	}
	place := make(map[int64]int, len(order.V))
	for i, id := range order.V {
		place[id] = i
	}
	sorted := slices.Clone(options)
	slices.SortStableFunc(sorted, func(a, b models.QuestionOption) int {
		pa, okA := place[a.ID]
		pb, okB := place[b.ID]
		if !okA {
			pa = len(place) + a.Position
		}
		if !okB {
			pb = len(place) + b.Position
		}
		return pa - pb
	})

	return sorted
}

func SheetAnswers(ctx context.Context, attemptID int64) ([]models.AttemptAnswer, error) {
	return model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", attemptID).
		WithQuery("question.options", byPosition).
		WithQuery("question.sources", func(q *model.Builder[models.QuestionSource]) *model.Builder[models.QuestionSource] {
			return q.WhereRaw(models.ShownSourceSQL).OrderByDesc("year").OrderBy("id")
		}).
		With("question.chapter", "question.translation").
		OrderBy("position").
		Get(ctx)
}

// Bookmarked maps each of the questions the user saved to its bookmark's ID.
func Bookmarked(ctx context.Context, userID int64, questionIDs []int64) (map[int64]*int64, error) {
	out := map[int64]*int64{}
	if len(questionIDs) == 0 {
		return out, nil
	}

	marks, err := model.Query[models.Bookmark]().WhereEq("user_id", userID).WhereIn("question_id", questionIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range marks {
		out[b.QuestionID] = &b.ID
	}

	return out, nil
}

// ImageURL is the public address of a question's picture, or nil when it has none.
func ImageURL(ctx context.Context, path *string) *string {
	return MediaLinker(ctx)(path)
}

// MediaLinker gives the public address of stored pictures and sound clips, through the media CDN when one is set.
// Make one per request: it reads the settings once.
func MediaLinker(ctx context.Context) func(path *string) *string {
	base := ""
	if cfg, err := settings.Get(ctx); err == nil {
		base = cfg.MediaURL
	}

	return func(path *string) *string {
		if path == nil || *path == "" {
			return nil
		}
		link, err := storage.Use("public").URL(ctx, *path)
		if err != nil {
			return nil
		}
		if base != "" {
			if u, err := url.Parse(link); err == nil {
				link = base + u.Path
			}
		}

		return &link
	}
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

// HideScore blanks a sitting's score while its live exam is still running, so it shows only once ranks open.
func HideScore(attempt *models.Attempt, visible bool) {
	if attempt.IsFinished() && !visible {
		attempt.Correct, attempt.Wrong, attempt.Score = 0, 0, 0
	}
}

// ResultsVisible reports whether a finished attempt may show its answers: always, unless it is a live exam still running.
func ResultsVisible(ctx context.Context, attempt *models.Attempt) (bool, error) {
	if !attempt.IsFinished() {
		return false, nil
	}
	if attempt.ExamID == nil {
		return true, nil
	}
	exam, err := model.Find[models.Exam](ctx, *attempt.ExamID)
	if err != nil {
		return false, err
	}

	return exam.ResultsOpen(date.Now(ctx)), nil
}

// CheckedBy maps questions to the names of the reviewers who approved them and chose to be credited.
func CheckedBy(ctx context.Context, questionIDs []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(questionIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}](ctx, `select q.id, u.name from questions q join users u on u.id = q.reviewed_by
		where q.id = any(?) and u.reviewer_credit`, questionIDs)
	for _, row := range rows {
		out[row.ID] = row.Name
	}

	return out, err
}

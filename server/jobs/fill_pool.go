package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// FillPool writes the questions of one pool batch: each is written, then a second AI checks it.
type FillPool struct {
	BatchID int64
}

func (FillPool) JobName() string { return "questions.fill-pool" }

func (FillPool) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 25 * time.Minute}
}

// QueuePool records the order and queues it.
func QueuePool(ctx context.Context, o actions.PoolOrder, by *models.User) error {
	batch := models.AIBatch{ChapterID: o.ChapterID, Type: o.Type, Count: o.Count, Difficulty: 3, Language: models.BanglaVersion, Status: models.BatchQueued}
	if by != nil {
		batch.UserID = &by.ID
	}
	if err := model.Create(ctx, &batch); err != nil {
		return fmt.Errorf("create pool batch: %w", err)
	}
	if _, err := queue.Dispatch(ctx, FillPool{BatchID: batch.ID}); err != nil {
		message := err.Error()
		_ = model.Update(ctx, &batch, db.Values{"status": models.BatchFailed, "error": &message, "finished_at": date.Now(ctx)})
		return err
	}

	return nil
}

// TopUpPools is the scheduled task: it orders questions for a few chapters at a time, so a big subject fills over hours
// instead of blocking the queue that students' own AI sets use. It also has one more chapter's textbook pages read, when a
// chapter has nothing to ask from yet.
func TopUpPools(ctx context.Context) error {
	// Two at a time leave the worker and the AI's limit a minute free for students.
	running, err := model.Query[models.AIBatch]().WhereNull("user_id").WhereIn("status", []models.AIBatchStatus{models.BatchQueued, models.BatchRunning}).
		WhereGe("created_at", date.Now(ctx).Add(-time.Hour)).Count(ctx)
	if err != nil {
		return err
	}
	orders, err := actions.PlanPools(ctx, 2-int(running))
	if err != nil {
		return err
	}
	for _, o := range orders {
		if err := QueuePool(ctx, o, nil); err != nil {
			return err
		}
	}
	chapter, err := actions.NextBookChapter(ctx)
	if err != nil || chapter == nil {
		return err
	}

	return QueueReading(ctx, *chapter)
}

func (j FillPool) Handle(ctx context.Context) error {
	batch, err := model.Find[models.AIBatch](ctx, j.BatchID)
	if err != nil {
		return err
	}
	if batch.Status != models.BatchQueued {
		return nil
	}
	if err := model.Update(ctx, &batch, db.Values{"status": models.BatchRunning, "started_at": date.Now(ctx)}); err != nil {
		return err
	}
	saved, err := fill(ctx, &batch)
	values := db.Values{"status": models.BatchDone, "saved": saved, "finished_at": date.Now(ctx)}
	if err != nil {
		message := err.Error()
		values["error"] = &message
		if saved == 0 {
			values["status"] = models.BatchFailed
		}
	}

	return model.Update(ctx, &batch, values)
}

// Failed closes the batch when the job was cut off, keeping the count of what it saved.
func (j FillPool) Failed(ctx context.Context, err error) error {
	return GenerateDrafts{BatchID: &j.BatchID}.Failed(ctx, err)
}

// poolsInBothVersions also writes each question in English for subjects that have an English version. It is off until the
// English side is written from NCTB's English books: a translation of the Bangla is not good enough for students.
const poolsInBothVersions = false

// perRound is how many questions one call writes: small enough for a free AI plan's limit on tokens a minute.
var perRound = map[models.QuestionType]int{models.MCQ: 4, models.CQ: 1}

func fill(ctx context.Context, batch *models.AIBatch) (int, error) {
	client, err := services.AI(ctx)
	if err != nil {
		return 0, err
	}
	if !client.Can(ai.PartPoolWrite, ai.PartPoolCheck) {
		return 0, ai.ErrNotConfigured
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return 0, err
	}
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, batch.ChapterID)
	if err != nil {
		return 0, err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return 0, err
	}
	facts, err := chapterFacts(ctx, chapter.ID)
	if err != nil {
		return 0, err
	}
	existing, err := model.Query[models.Question]().WhereEq("chapter_id", chapter.ID).WhereEq("type", batch.Type).
		Latest("created_at").Limit(500).Pluck[string](ctx, "stem")
	if err != nil {
		return 0, err
	}

	brief := ai.PoolBrief{
		Subject: chapter.Subject.NameEn, Level: level, Chapter: chapter.BothNames(models.EnglishVersion),
		Both: poolsInBothVersions && !chapter.Subject.OneVersion, Only: questionLanguage(chapter), BatchID: &batch.ID,
	}
	status := models.InReview
	if cfg.Pool.Publish {
		status = models.Published
	}
	size := perRound[batch.Type]
	rounds := 2*(batch.Count/size+1) + 2
	saved := 0
	var lastErr error
	for round := 0; round < rounds && saved < batch.Count; round++ {
		if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool, ai.PartPoolWrite, ai.PartPoolCheck); err != nil || over {
			if err == nil {
				err = ai.ErrBudget
			}
			return saved, err
		}
		if err := actions.PartTurn(ctx, client, cfg.Pool, ai.PartPoolWrite, ai.PartPoolCheck); err != nil {
			return saved, err
		}
		if len(facts) > 0 {
			// Each round asks about the next part, so questions cover the whole chapter.
			brief.Facts = facts[(len(existing)/size+round)%len(facts)]
		}
		brief.Count, brief.Seen = size, recent(ai.About(brief.Facts, existing), 12)

		inputs, err := writePool(ctx, client, brief, batch.Type)
		if errors.Is(err, ai.ErrBudget) {
			return saved, err
		}
		if err != nil {
			lastErr = err
			continue
		}
		for _, in := range inputs {
			if saved >= batch.Count {
				break
			}
			if ai.TooSimilar(in.Stem, existing) {
				continue
			}
			in.SubjectID, in.ChapterID, in.Status, in.Origin, in.AIBatchID = chapter.SubjectID, chapter.ID, status, models.FromAI, &batch.ID
			in.ExaminerNote = "A second AI answered it without seeing the key and agreed."
			if in.Type == models.CQ {
				in.ExaminerNote = "A second AI checked every part and model answer."
			}
			if err := in.CheckTranslation(); err != nil {
				lastErr = err
				continue
			}
			if _, err := actions.CreateQuestion(ctx, in); err != nil {
				lastErr = err
				continue
			}
			existing = append([]string{in.Stem}, existing...)
			saved++
			// Staff follow the count while the AI writes.
			if err := model.Update(ctx, batch, db.Values{"saved": saved}); err != nil {
				return saved, err
			}
		}
	}
	if saved == 0 && lastErr == nil {
		lastErr = errors.New("the AI wrote no questions that passed the checks")
	}
	if saved == batch.Count {
		lastErr = nil
	}

	return saved, lastErr
}

// questionLanguage is the language a chapter's questions are written in: Bangla, or the only one its subject has.
func questionLanguage(chapter models.Chapter) string {
	if chapter.Subject.OneVersion {
		return actions.Language(chapter.Name)
	}

	return models.BanglaVersion
}

// writePool has the AI write one round and a second AI check it, and returns what passed, Bangla first.
func writePool(ctx context.Context, client *ai.Client, b ai.PoolBrief, t models.QuestionType) ([]actions.QuestionInput, error) {
	var out []actions.QuestionInput
	if t == models.CQ {
		drafts, err := client.WritePoolCQs(ctx, b)
		if err != nil {
			return nil, err
		}
		checked, err := client.ExaminePoolCQs(ctx, b, drafts)
		if err != nil {
			return nil, err
		}
		for _, q := range checked {
			out = append(out, poolInput(b, t, q.Bn, q.En, q.Difficulty, 0))
		}

		return out, nil
	}

	drafts, err := client.WritePoolMCQs(ctx, b)
	if err != nil {
		return nil, err
	}
	checked, err := client.ExaminePoolMCQs(ctx, b, drafts)
	if err != nil {
		return nil, err
	}
	for _, q := range checked {
		out = append(out, poolInput(b, t, q.Bn, q.En, q.Difficulty, q.Answer))
	}

	return out, nil
}

func poolInput(b ai.PoolBrief, t models.QuestionType, bn, en ai.QuestionText, difficulty, answer int) actions.QuestionInput {
	main := bn
	if !b.Both && b.Only == models.EnglishVersion {
		main = en
	}
	in := actions.QuestionInput{Type: t, Stem: main.Stem, Options: main.Options, Correct: answer, Explanation: main.Explanation, Difficulty: difficulty}
	for i, p := range main.Parts {
		in.Parts = append(in.Parts, actions.PartInput{Prompt: p.Prompt, ModelAnswer: p.ModelAnswer, Marks: i + 1})
	}
	if b.Both {
		tr := actions.TranslationInput{Stem: en.Stem, Options: en.Options, Explanation: en.Explanation}
		for _, p := range en.Parts {
			tr.Parts = append(tr.Parts, models.TranslatedPart(p))
		}
		in.Translation = &tr
	}

	return in
}

// factsSize is about how many letters of the chapter go with one call.
const factsSize = 3000

// chapterFacts is what questions are written from, in parts: the chapter's saved text, whether or not students can read it,
// unless the AI wrote it and nobody checked it; else the AI's notes from the textbook. The Bangla text comes first, because its terms are the ones most students meet.
func chapterFacts(ctx context.Context, chapterID int64) ([]string, error) {
	texts, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapterID).WhereEq("by_ai", false).OrderBy("version").Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		note, err := model.Query[models.ChapterNote]().WhereEq("chapter_id", chapterID).WhereEq("status", models.BatchDone).First(ctx)
		if db.IsNotFound(err) {
			return nil, nil
		}
		return splitFacts(note.Body, factsSize), err
	}

	return splitFacts(texts[0].Facts(), factsSize), nil
}

// splitFacts cuts a text at its sections, joining short ones and cutting long ones at a paragraph.
func splitFacts(body string, size int) []string {
	var parts []string
	var part strings.Builder
	length := 0
	flush := func() {
		if text := strings.TrimSpace(part.String()); text != "" {
			parts = append(parts, text)
		}
		part.Reset()
		length = 0
	}
	for _, block := range strings.Split(body, "\n\n") {
		n := len([]rune(block))
		if length > 0 && (length+n > size || (strings.HasPrefix(block, "## ") && length > size/2)) {
			flush()
		}
		part.WriteString(block + "\n\n")
		length += n
	}
	flush()
	// A short tail is no use to ask from alone.
	if n := len(parts); n > 1 && len([]rune(parts[n-1])) < size/5 {
		parts[n-2] += "\n\n" + parts[n-1]
		parts = parts[:n-1]
	}

	return parts
}

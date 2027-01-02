package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/actions"
	"app/ai"
	"app/models"
)

// ImportPack saves the questions of an uploaded pack. Questions we already have are left out. Every step is saved together
// with how far the pack was read, so a run that was cut off is taken up where it stopped.
type ImportPack struct {
	PackID int64
}

func (ImportPack) JobName() string { return "questions.import-pack" }

func (ImportPack) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Timeout: 30 * time.Minute}
}

// packStep is how many questions are saved at a time.
const packStep = 200

// packTally counts what became of the questions of a step that were not added.
type packTally struct{ repeats, unfit, explained, corrected int }

// packHeld is a question that the import compares with. One the import adds has no id until its step is saved, only its note.
type packHeld struct {
	id   int64
	note string
}

// packMet is a question the site already had, with the past exams the pack says it came in.
type packMet struct {
	packHeld
	exams []actions.PackExam
}

type packPlace struct{ subjectID, chapterID int64 }

func (j ImportPack) Handle(ctx context.Context) error {
	pack, err := model.Find[models.QuestionPack](ctx, j.PackID)
	if err != nil {
		return err
	}
	if pack.Status == models.BatchDone {
		return nil
	}
	file, err := storage.ReadStream(ctx, pack.File())
	if err != nil {
		return fmt.Errorf("open the pack: %w", err)
	}
	defer file.Close()
	header, questions, err := actions.ReadPack(file)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &pack, db.Values{"status": models.BatchRunning, "total": len(questions)}); err != nil {
		return err
	}
	if err := actions.PreparePackPapers(ctx, pack, header.Papers); err != nil {
		return err
	}
	places, err := packPlaces(ctx)
	if err != nil {
		return err
	}
	saved, err := db.Select[struct {
		ID   int64  `db:"id"`
		Note string `db:"source_note"`
	}](ctx, "select id, source_note from questions where pack_id = ? and source_note is not null", pack.ID)
	if err != nil {
		return err
	}
	have := make(map[string]int64, len(saved))
	for _, q := range saved {
		have[q.Note] = q.ID
	}

	// A pack lists its subjects one after another, so only one subject's questions are in memory at a time.
	var bank *ai.Bank
	var held []packHeld
	var bankOf int64
	for start := pack.Read; start < len(questions); start += packStep {
		step := questions[start:min(start+packStep, len(questions))]
		var inputs []actions.QuestionInput
		var met []packMet
		var tally packTally
		for _, q := range step {
			place, known := places[fmt.Sprintf("%s:%d", q.Subject, q.Chapter)]
			in := actions.QuestionInput{
				SubjectID: place.subjectID, ChapterID: place.chapterID, Type: models.MCQ, Stem: q.Stem, Options: q.Options, Correct: q.Answer,
				Explanation: q.Explanation, Difficulty: q.Difficulty, Status: models.Published, Origin: models.FromImport,
				SourceNote: actions.PackNote(pack, q.ID), CreatedBy: pack.CreatedBy, PackID: &pack.ID, Sources: q.Sources,
			}
			if !known || in.Check() != nil {
				tally.unfit++
				continue
			}
			if q.Translation != nil {
				in.Translation = &actions.TranslationInput{Stem: q.Translation.Stem, Options: q.Translation.Options}
				// A question is worth having in one language when its other version does not fit.
				if in.CheckTranslation() != nil {
					in.Translation = nil
				}
			}
			if id, ok := have[in.SourceNote]; ok {
				tally.repeats++
				corrected, err := actions.CorrectPackQuestion(ctx, id, q)
				if err != nil {
					return err
				}
				if corrected {
					tally.corrected++
				}
				added, err := actions.ExplainPackQuestion(ctx, id, q)
				if err != nil {
					return err
				}
				if added {
					tally.explained++
				}
				continue
			}
			if bank == nil || bankOf != place.subjectID {
				var ids []int64
				if bank, ids, err = actions.SubjectQuestions(ctx, place.subjectID); err != nil {
					return err
				}
				held = make([]packHeld, len(ids))
				for i, id := range ids {
					held[i].id = id
				}
				bankOf = place.subjectID
			}
			asked := ai.Asked{Stem: in.Stem, Answer: in.Options[in.Correct]}
			if bank.Has(asked) {
				tally.repeats++
				if len(q.Exams) > 0 {
					if i := bank.Twin(asked); i >= 0 {
						met = append(met, packMet{held[i], q.Exams})
					}
				}
				continue
			}
			bank.Add(asked)
			held = append(held, packHeld{note: in.SourceNote})
			if q.Check {
				in.Status = models.Draft
			}
			if q.Doubt != "" {
				in.Status, in.ExaminerNote, in.Explanation = models.InReview, actions.Shorten(q.Doubt, 500), ""
			}
			inputs = append(inputs, in)
		}
		if err := savePackStep(ctx, &pack, inputs, met, len(step), tally); err != nil {
			return err
		}
	}
	if err := actions.FillPackPapers(ctx, header.Papers); err != nil {
		return err
	}
	if err := model.Update(ctx, &pack, db.Values{"status": models.BatchDone, "error": nil}); err != nil {
		return err
	}

	return storage.Delete(ctx, pack.File())
}

func savePackStep(ctx context.Context, pack *models.QuestionPack, inputs []actions.QuestionInput, met []packMet, read int, tally packTally) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Updating the pack first holds its row, so it is not hidden or shown while questions go in.
		_, err := db.Table("question_packs").WhereEq("id", pack.ID).Update(ctx, db.Values{
			"read": db.Raw("read + ?", read), "added": db.Raw("added + ?", len(inputs)),
			"repeats": db.Raw("repeats + ?", tally.repeats), "unfit": db.Raw("unfit + ?", tally.unfit),
			"explained": db.Raw("explained + ?", tally.explained), "corrected": db.Raw("corrected + ?", tally.corrected), "updated_at": date.Now(ctx),
		})
		if err != nil {
			return fmt.Errorf("save the pack's progress: %w", err)
		}
		for _, in := range inputs {
			if _, err := actions.CreateQuestion(ctx, in); err != nil {
				return err
			}
		}
		for _, m := range met {
			if m.id == 0 {
				added, err := model.Query[models.Question]().WhereEq("pack_id", pack.ID).WhereEq("source_note", m.note).First(ctx)
				if err != nil {
					return fmt.Errorf("find the question a pack repeats: %w", err)
				}
				m.id = added.ID
			}
			if err := actions.NotePackExams(ctx, m.id, m.exams); err != nil {
				return err
			}
		}
		now, err := model.Find[models.QuestionPack](ctx, pack.ID)
		if err != nil || now.HiddenAt == nil {
			return err
		}

		return actions.HidePublished(ctx, pack.ID)
	})
}

// packPlaces finds each chapter by its subject's code and its number.
func packPlaces(ctx context.Context) (map[string]packPlace, error) {
	chapters, err := model.Query[models.Chapter]().With("subject").Get(ctx)
	if err != nil {
		return nil, err
	}
	places := make(map[string]packPlace, len(chapters))
	for _, c := range chapters {
		places[fmt.Sprintf("%s:%d", c.Subject.Slug, c.Number)] = packPlace{c.SubjectID, c.ID}
	}

	return places, nil
}

// Failed tells staff why the import stopped. Uploading the file again goes on from there.
func (j ImportPack) Failed(ctx context.Context, err error) error {
	pack, findErr := model.Find[models.QuestionPack](ctx, j.PackID)
	if findErr != nil || pack.Status == models.BatchDone {
		return findErr
	}
	message := err.Error()

	return model.Update(ctx, &pack, db.Values{"status": models.BatchFailed, "error": &message})
}

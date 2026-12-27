package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/ai"
	"app/models"
	"app/settings"
)

var ErrCQOff = errors.New("written answer marking is turned off right now")

// CQDisk keeps photos of handwritten answers private: only the student and their teachers can open them.
const CQDisk = "local"

// CQInput is one part's answer: typed text, a photo, or both.
type CQInput struct {
	Part   models.CQPart
	Answer string
	Image  *ai.Image
}

// CQMarkingUsed counts the answers a student sent for marking in the last 24 hours, failed ones aside.
func CQMarkingUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.CQAnswer]().WhereEq("user_id", userID).WhereNe("status", models.CQFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)

	return int(n), err
}

// CQMonthTokens is what marking used this month.
func CQMonthTokens(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	used, err := model.Query[models.AIRequest]().WhereEq("purpose", "cq-marking").WhereGe("created_at", start).Sum[*int64](ctx, "tokens")
	if err != nil || used == nil {
		return 0, err
	}

	return int(*used), nil
}

// CQMarkingOpen returns what is left for today when a student may send an answer now, or why not, and whether the answer
// may have photos.
func CQMarkingOpen(ctx context.Context, userID int64) (left Allowance, photos bool, err error) {
	access, cfg, err := StudentAI(ctx, userID)
	if err != nil {
		return Allowance{}, false, err
	}
	m := cfg.CQMarking
	if m.PerDay <= 0 {
		return Allowance{}, false, ErrCQOff
	}
	if !access.OwnKey && m.MonthlyTokens > 0 {
		used, err := CQMonthTokens(ctx)
		if err != nil {
			return Allowance{}, false, err
		}
		if used >= m.MonthlyTokens {
			return Allowance{}, false, ErrCQOff
		}
	}

	left, err = access.allowance(ctx, userID, m.PerDay, CQMarkingUsed)

	return left, access.Client.ReadsPhotos(), err
}

// StartCQAnswer saves a student's answers and photos; jobs.MarkCQAnswer then marks them.
func StartCQAnswer(ctx context.Context, user *models.User, question models.Question, inputs []CQInput) (*models.CQAnswer, error) {
	_, photos, err := CQMarkingOpen(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if !photos && slices.ContainsFunc(inputs, func(in CQInput) bool { return in.Image != nil }) {
		return nil, ErrNoPhotoAnswers
	}
	answer := models.CQAnswer{UserID: user.ID, QuestionID: question.ID, Status: models.CQPending}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &answer); err != nil {
			return err
		}
		now := date.Now(ctx)
		for _, in := range inputs {
			values := db.Values{"cq_answer_id": answer.ID, "cq_part_id": in.Part.ID, "created_at": now, "updated_at": now}
			if in.Answer != "" {
				values["answer"] = in.Answer
			}
			if in.Image != nil {
				path, err := storeCQImage(ctx, user.ID, *in.Image)
				if err != nil {
					return err
				}
				values["image_path"] = path
			}
			if err := db.Table("cq_answer_parts").Insert(ctx, values); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("save answer: %w", err)
	}

	return &answer, nil
}

func storeCQImage(ctx context.Context, userID int64, img ai.Image) (string, error) {
	return storePrivateImage(ctx, "cq-answers", userID, img)
}

// storePrivateImage keeps a student's photo on the private disk under dir/userID.
func storePrivateImage(ctx context.Context, dir string, userID int64, img ai.Image) (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	ext := map[string]string{"image/png": ".png", "image/webp": ".webp"}[img.MIME]
	if ext == "" {
		ext = ".jpg"
	}
	path := fmt.Sprintf("%s/%d/%s%s", dir, userID, hex.EncodeToString(b), ext)

	return path, storage.Use(CQDisk).Put(ctx, path, img.Data)
}

// CQImage reads a part's photo back, for the marker and for the student or their teacher to see.
func CQImage(ctx context.Context, path string) (ai.Image, error) {
	data, err := storage.Use(CQDisk).Get(ctx, path)
	if err != nil {
		return ai.Image{}, err
	}
	mime := "image/jpeg"
	switch {
	case len(data) > 4 && string(data[1:4]) == "PNG":
		mime = "image/png"
	case len(data) > 12 && string(data[8:12]) == "WEBP":
		mime = "image/webp"
	}

	return ai.Image{MIME: mime, Data: data}, nil
}

// MarkCQAnswer asks the AI to mark every part, keeping each mark between 0 and the part's marks.
func MarkCQAnswer(ctx context.Context, answerID int64) error {
	answer, err := model.Query[models.CQAnswer]().With("parts.part", "question.subject", "question.translation", "question.parts").Find(ctx, answerID)
	if err != nil {
		return err
	}
	if answer.Status != models.CQPending {
		return nil
	}
	if err := startAI(ctx, AIMarking, answer.ID); err != nil {
		return err
	}
	fail := func(err error) error { return endAI(ctx, AIMarking, answer.ID, answer.UserID, nil, err) }

	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	rubric := cfg.CQMarking.Rubric
	if answer.Question.Subject != nil {
		if extra := cfg.CQMarking.Subjects[answer.Question.Subject.Slug]; extra != "" {
			rubric += "\nFor this subject: " + extra
		}
	}

	// Mark the question as the student read it, in their version.
	student, err := model.Query[models.User]().With("student").Find(ctx, answer.UserID)
	if err != nil {
		return err
	}
	slices.SortFunc(answer.Question.Parts, func(a, b models.CQPart) int { return a.Part - b.Part })
	question := answer.Question.In(student.Version())
	texts := map[int]models.CQPart{}
	for _, p := range question.Parts {
		texts[p.Part] = p
	}

	var parts []ai.CQPart
	var images []ai.Image
	for _, p := range answer.Parts {
		if p.Part == nil {
			continue
		}
		in := ai.CQPart{Number: p.Part.Part, Prompt: texts[p.Part.Part].Prompt, Marks: p.Part.Marks, Answer: deref(p.Answer)}
		in.Label = models.PartLabel(answer.Question.Type, p.Part.Part)
		in.ModelAnswer = deref(texts[p.Part.Part].ModelAnswer)
		if p.ImagePath != nil {
			img, err := CQImage(ctx, *p.ImagePath)
			if err != nil {
				return fail(err)
			}
			images = append(images, img)
			in.Photo = len(images)
		}
		parts = append(parts, in)
	}

	access, _, err := StudentAI(ctx, answer.UserID)
	if err != nil {
		return fail(err)
	}
	marks, err := access.Client.MarkCQ(ctx, question.Stem, question.Language, rubric, parts, images, &answer.UserID)
	if err != nil {
		return fail(err)
	}
	byPart := map[int]ai.CQMark{}
	for _, m := range marks {
		byPart[m.Number] = m
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, p := range answer.Parts {
			if p.Part == nil {
				continue
			}
			m := byPart[p.Part.Part]
			given := min(max(m.Marks, 0), p.Part.Marks)
			if p.Answer == nil && p.ImagePath == nil {
				given = 0
			}
			err := model.Update(ctx, &p, db.Values{"ai_marks": given, "read": m.Read, "missing": m.Missing, "feedback": m.Feedback})
			if err != nil {
				return err
			}
		}
		return endAI(ctx, AIMarking, answer.ID, answer.UserID, db.Values{"status": models.CQMarked, "marked_at": date.Now(ctx)}, nil)
	})
}

// TeachesStudent reports whether a teacher runs a class the student joined.
func TeachesStudent(ctx context.Context, teacherID, studentID int64) (bool, error) {
	return db.Table("classroom_members").Join("classrooms", "classrooms.id", "=", "classroom_members.classroom_id").
		WhereEq("classrooms.teacher_id", teacherID).WhereEq("classroom_members.user_id", studentID).Exists(ctx)
}

// OverrideCQMark lets the student's teacher set a part's mark, within the part's marks.
func OverrideCQMark(ctx context.Context, teacherID int64, part *models.CQAnswerPart, marks int) error {
	if part.Part == nil || marks < 0 || marks > part.Part.Marks {
		return fmt.Errorf("the mark must be between 0 and %d", partMarks(part))
	}

	return model.Update(ctx, part, db.Values{"teacher_marks": marks, "teacher_id": teacherID})
}

func partMarks(p *models.CQAnswerPart) int {
	if p.Part == nil {
		return 0
	}

	return p.Part.Marks
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

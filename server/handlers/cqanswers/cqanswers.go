// Package cqanswers lets a student write (or photograph) an answer to each part of a creative question, has the AI
// mark it against the model answer and rubric, and shows the marks, what was missing and the model answer.
package cqanswers

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/catalog"
	"app/jobs"
	"app/lang"
	"app/models"
)

// creative is a published creative question with its parts.
func creative(r *web.Request) (models.Question, error) {
	return model.Query[models.Question]().With("parts").WhereEq("status", models.Published).WhereIn("type", models.WrittenTypes).FromRoute(r, "question")
}

func Create(r *web.Request) *web.Response {
	question, err := catalog.LoadBody(model.Query[models.Question]()).WhereEq("status", models.Published).WhereIn("type", models.WrittenTypes).FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	question = question.In(user.Version())
	left, photos, open := actions.CQMarkingOpen(r, user.ID)
	past, err := model.Query[models.CQAnswer]().WhereEq("user_id", user.ID).WhereEq("question_id", question.ID).OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// The parts' model answers stay hidden until the answer is marked.
	for i := range question.Parts {
		question.Parts[i].ModelAnswer = nil
	}
	reason := ""
	if open != nil {
		reason = lang.Text(r, open.Error())
	}

	return inertia.Render("Creative/Answer", inertia.Props{
		"question": question, "image": catalog.ImageURL(r, question.ImagePath), "used": left.Used, "limit": left.Limit,
		"photos": photos, "closed": reason, "past": past, "past_exams": question.PastExams(),
	})
}

// Form holds a typed answer and a photo for each part: four for a creative question, up to eight for a structured one.
type Form struct {
	Answer1 string      `json:"answer_1"`
	Answer2 string      `json:"answer_2"`
	Answer3 string      `json:"answer_3"`
	Answer4 string      `json:"answer_4"`
	Answer5 string      `json:"answer_5"`
	Answer6 string      `json:"answer_6"`
	Answer7 string      `json:"answer_7"`
	Answer8 string      `json:"answer_8"`
	Image1  *web.Upload `json:"image_1"`
	Image2  *web.Upload `json:"image_2"`
	Image3  *web.Upload `json:"image_3"`
	Image4  *web.Upload `json:"image_4"`
	Image5  *web.Upload `json:"image_5"`
	Image6  *web.Upload `json:"image_6"`
	Image7  *web.Upload `json:"image_7"`
	Image8  *web.Upload `json:"image_8"`
}

func (f *Form) Rules() validation.Rules {
	photo := []validation.Rule{rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(6144)}
	var fields []validation.FieldRules
	for _, a := range f.answers() {
		fields = append(fields, rule.Field(a, rule.Max(5000)))
	}
	for _, img := range f.images() {
		fields = append(fields, rule.Field(img, rule.When(*img != nil, photo...)))
	}

	return validation.For(f, fields...)
}

func (f *Form) answers() []*string {
	return []*string{&f.Answer1, &f.Answer2, &f.Answer3, &f.Answer4, &f.Answer5, &f.Answer6, &f.Answer7, &f.Answer8}
}

func (f *Form) images() []**web.Upload {
	return []**web.Upload{&f.Image1, &f.Image2, &f.Image3, &f.Image4, &f.Image5, &f.Image6, &f.Image7, &f.Image8}
}

func read(u *web.Upload) (*ai.Image, error) {
	if u == nil {
		return nil, nil
	}
	data, err := os.ReadFile(u.Path())
	if err != nil {
		return nil, err
	}

	return &ai.Image{MIME: u.ContentType(), Data: data}, nil
}

// Start saves the answers and queues the marking, for the website and the app.
func Start(r *web.Request, question models.Question, answers map[int]string, images map[int]*ai.Image) (*models.CQAnswer, *web.Response) {
	var inputs []actions.CQInput
	for _, p := range question.Parts {
		text := strings.TrimSpace(answers[p.Part])
		if text == "" && images[p.Part] == nil {
			continue
		}
		inputs = append(inputs, actions.CQInput{Part: p, Answer: text, Image: images[p.Part]})
	}
	if len(inputs) == 0 {
		return nil, web.Invalid("answer_1", "Write or photograph an answer to at least one part.")
	}
	answer, err := actions.StartCQAnswer(r, models.CurrentUser(r), question, inputs)
	if errors.Is(err, actions.ErrAILimit) || errors.Is(err, actions.ErrCQOff) || errors.Is(err, actions.ErrStudyAIOff) {
		return nil, web.Invalid("answer_1", err.Error())
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.MarkCQAnswer{AnswerID: answer.ID}); err != nil {
		return nil, web.Fail(err)
	}

	return answer, nil
}

func Store(r *web.Request) *web.Response {
	question, err := creative(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	answers, images := map[int]string{}, map[int]*ai.Image{}
	for i, u := range form.images() {
		img, err := read(*u)
		if err != nil {
			return web.Fail(err)
		}
		images[i+1], answers[i+1] = img, *form.answers()[i]
	}
	answer, resp := Start(r, question, answers, images)
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/cq-answers/%d", answer.ID))
}

// Data is a marked (or still pending) answer, for its owner or their teacher.
func Data(r *web.Request, answer models.CQAnswer) (map[string]any, error) {
	question, err := catalog.LoadBody(model.Query[models.Question]()).Find(r, answer.QuestionID)
	if err != nil {
		return nil, err
	}
	question = question.In(models.StudyVersion(r))
	parts, err := model.Query[models.CQAnswerPart]().WhereEq("cq_answer_id", answer.ID).Get(r)
	if err != nil {
		return nil, err
	}
	total, max, done := 0, 0, answer.Status == models.CQMarked
	for i := range parts {
		parts[i].HasImage = parts[i].ImagePath != nil
		if m := parts[i].Marks(); m != nil {
			total += *m
		}
	}
	for _, p := range question.Parts {
		max += p.Marks
	}
	if !done {
		// Until marking ends, the model answers stay hidden.
		for i := range question.Parts {
			question.Parts[i].ModelAnswer = nil
		}
	}

	return map[string]any{
		"answer": answer, "question": question, "image": catalog.ImageURL(r, question.ImagePath),
		"parts": parts, "total": total, "max": max, "past_exams": question.PastExams(),
	}, nil
}

// own finds the signed-in student's answer.
func own(r *web.Request) (models.CQAnswer, error) {
	return model.Query[models.CQAnswer]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "answer")
}

func Show(r *web.Request) *web.Response {
	answer, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	data, err := Data(r, answer)
	if err != nil {
		return web.Fail(err)
	}

	data["wait"], data["problem"], err = actions.AIPage(r, actions.AIMarking, answer.ID, answer.UserID, answer.Status, answer.CreatedAt,
		answer.AIStartedAt, answer.Error)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Creative/Marked", inertia.Props(data))
}

// Image shows a part's photo to the student who took it, or to a teacher of their class.
func Image(r *web.Request) *web.Response {
	answer, err := model.FromRoute[models.CQAnswer](r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if answer.UserID != user.ID {
		teaches, err := actions.TeachesStudent(r, user.ID, answer.UserID)
		if err != nil {
			return web.Fail(err)
		}
		if !teaches {
			return web.Abort(http.StatusNotFound)
		}
	}
	part, err := model.Query[models.CQAnswerPart]().WhereEq("cq_answer_id", answer.ID).FromRoute(r, "part")
	if err != nil {
		return web.Fail(err)
	}
	if part.ImagePath == nil {
		return web.Abort(http.StatusNotFound)
	}
	img, err := actions.CQImage(r, *part.ImagePath)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(img.Data)).WithHeader("Content-Type", img.MIME).WithHeader("Cache-Control", "private, max-age=3600")
}

// DecodeImage reads a photo the app sent as a data: URL or plain base64; only JPEG, PNG and WebP up to 6 MB.
func DecodeImage(s string) (*ai.Image, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if _, rest, ok := strings.Cut(s, ";base64,"); ok {
		s = rest
	}
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, errors.New("the photo could not be read")
	}
	if len(data) > 6<<20 {
		return nil, errors.New("the photo is larger than 6 MB")
	}
	mime := http.DetectContentType(data)
	if !slices.Contains([]string{"image/jpeg", "image/png", "image/webp"}, mime) {
		return nil, errors.New("send the photo as JPEG, PNG or WebP")
	}

	return &ai.Image{MIME: mime, Data: data}, nil
}

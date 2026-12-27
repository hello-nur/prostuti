// Package ieltsspeakings is the AI speaking partner: a three-part IELTS Speaking practice test that the student
// answers aloud. A speech-to-text model writes the answers down and the AI estimates the four bands.
package ieltsspeakings

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/jobs"
	"app/lang"
	"app/models"
	"app/settings"
)

// studentError reports a limit or a closed test as a message on field, and anything else as a failure.
func studentError(field string, err error) *web.Response {
	for _, known := range []error{actions.ErrAILimit, actions.ErrSpeakingOff, actions.ErrStudyAIOff, actions.ErrSpeakingNoPrompts,
		actions.ErrSpeakingClosed, actions.ErrSpeakingEmpty, actions.ErrSpeakingTooLong, ai.ErrNoSpeechKey} {
		if errors.Is(err, known) {
			return web.Invalid(field, err.Error())
		}
	}

	return web.Fail(err)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	past, err := model.Query[models.IELTSSpeaking]().WhereEq("user_id", user.ID).WhereNe("status", models.SpeakingRecording).
		OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	open, err := model.Query[models.IELTSSpeaking]().WhereEq("user_id", user.ID).WhereEq("status", models.SpeakingRecording).
		OrderByDesc("id").First(r)
	var current *int64
	if err == nil {
		current = &open.ID
	}
	used, err := actions.SpeakingUsed(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	limit, why := actions.SpeakingOpen(r, user.ID)
	closed := ""
	ready, err := actions.SpeakingReady(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ready {
		closed = lang.Text(r, actions.ErrSpeakingNoPrompts.Error())
	} else if why != nil {
		closed = lang.Text(r, why.Error())
	}

	return inertia.Render("IELTS/Speaking", inertia.Props{"past": past, "current": current, "used": used, "limit": limit, "closed": closed, "ready": ready})
}

// Start begins a test, for the website and the app.
func Start(r *web.Request) (*models.IELTSSpeaking, *web.Response) {
	test, err := actions.StartSpeaking(r, models.CurrentUser(r))
	if err != nil {
		return nil, studentError("test", err)
	}
	return test, nil
}

func Store(r *web.Request) *web.Response {
	test, resp := Start(r)
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/ielts/speaking/%d", test.ID))
}

// Own finds the signed-in student's test.
func Own(r *web.Request) (models.IELTSSpeaking, error) {
	return model.Query[models.IELTSSpeaking]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "speaking")
}

// Data is a test with its questions and transcripts, without the recordings' private paths.
func Data(r *web.Request, test models.IELTSSpeaking) (map[string]any, error) {
	answers, err := model.Query[models.SpeakingAnswer]().With("question").WhereEq("ielts_speaking_id", test.ID).OrderBy("position").Get(r)
	if err != nil {
		return nil, err
	}
	for i := range answers {
		answers[i].Recorded = answers[i].AudioPath != nil
		if q := answers[i].Question; q != nil {
			answers[i].Question = &models.Question{ID: q.ID, Stem: q.Stem, Type: q.Type}
		}
	}
	test.Answers = answers
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}

	return map[string]any{"test": test, "max_seconds": cfg.SpeakingSeconds}, nil
}

func Show(r *web.Request) *web.Response {
	test, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	data, err := Data(r, test)
	if err != nil {
		return web.Fail(err)
	}

	data["wait"], data["problem"], err = actions.AIPage(r, actions.AISpeaking, test.ID, test.UserID, test.Status, test.UpdatedAt,
		test.AIStartedAt, test.Error)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("IELTS/SpeakingTest", inertia.Props(data))
}

// answer finds one question of the student's test.
func answer(r *web.Request, test models.IELTSSpeaking) (models.SpeakingAnswer, error) {
	return model.Query[models.SpeakingAnswer]().WhereEq("ielts_speaking_id", test.ID).FromRoute(r, "answer")
}

// Record saves the recording for one question; it replaces an earlier take.
func Record(r *web.Request, test models.IELTSSpeaking, audio []byte) *web.Response {
	a, err := answer(r, test)
	if err != nil {
		return web.Fail(err)
	}
	ext, _, ok := actions.AudioKind(audio)
	if !ok {
		return web.Invalid("audio", "Send the recording as WebM, Ogg, M4A, MP3 or WAV.")
	}
	if err := actions.SaveSpeakingAudio(r, test, a, audio, ext); err != nil {
		return studentError("audio", err)
	}

	return nil
}

type AudioForm struct {
	Audio *web.Upload `json:"audio"`
}

func (f *AudioForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Audio, rule.Required))
}

func StoreAudio(r *web.Request) *web.Response {
	test, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AudioForm]()
	if err != nil {
		return web.Fail(err)
	}
	audio, err := os.ReadFile(form.Audio.Path())
	if err != nil {
		return web.Fail(err)
	}
	if resp := Record(r, test, audio); resp != nil {
		return resp
	}

	return web.Back()
}

// DecodeAudio reads a recording the app sent as a data: URL or plain base64.
func DecodeAudio(s string) ([]byte, error) {
	if _, rest, ok := strings.Cut(strings.TrimSpace(s), ";base64,"); ok {
		s = rest
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(data) == 0 {
		return nil, errors.New("the recording could not be read")
	}

	return data, nil
}

type SubmitForm struct {
	Keep bool `json:"keep"`
}

func (f *SubmitForm) Rules() validation.Rules {
	return validation.For(f)
}

// Submit sends the test for scoring, for the website and the app.
func Submit(r *web.Request) (*models.IELTSSpeaking, *web.Response) {
	test, err := Own(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	form, err := r.Validate[SubmitForm]()
	if err != nil {
		return nil, web.Fail(err)
	}
	if err := actions.SubmitSpeaking(r, test, form.Keep); err != nil {
		return nil, studentError("test", err)
	}
	if _, err := queue.Dispatch(r, jobs.ScoreIELTSSpeaking{SpeakingID: test.ID}); err != nil {
		return nil, web.Fail(err)
	}
	fresh, err := model.Find[models.IELTSSpeaking](r, test.ID)
	if err != nil {
		return nil, web.Fail(err)
	}

	return &fresh, nil
}

func StoreSubmission(r *web.Request) *web.Response {
	test, resp := Submit(r)
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/ielts/speaking/%d", test.ID))
}

// Keep changes whether the test's recordings are kept after scoring.
func Keep(r *web.Request) *web.Response {
	test, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SubmitForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.KeepSpeaking(r, test, form.Keep); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(map[string]any{"keep": form.Keep})
	}

	return web.Back()
}

// Audio plays a kept or not-yet-scored recording back to its owner.
func Audio(r *web.Request) *web.Response {
	test, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}
	a, err := answer(r, test)
	if err != nil {
		return web.Fail(err)
	}
	if a.AudioPath == nil {
		return web.Abort(http.StatusNotFound)
	}
	data, err := actions.SpeakingAudio(r, *a.AudioPath)
	if err != nil {
		return web.Fail(err)
	}
	_, mime, _ := actions.AudioKind(data)

	return web.Text(string(data)).WithHeader("Content-Type", mime).WithHeader("Cache-Control", "private, max-age=600")
}

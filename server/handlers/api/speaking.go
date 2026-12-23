package api

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/ieltsspeakings"
)

// StartSpeaking begins an IELTS Speaking test and returns its questions.
func StartSpeaking(r *web.Request) *web.Response {
	test, resp := ieltsspeakings.Start(r)
	if resp != nil {
		return resp
	}
	data, err := ieltsspeakings.Data(r, *test)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data).WithStatus(201)
}

func Speaking(r *web.Request) *web.Response {
	test, err := ieltsspeakings.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	data, err := ieltsspeakings.Data(r, test)
	if err != nil {
		return web.Fail(err)
	}

	data["wait"], data["problem"], err = actions.AIPage(r, actions.AISpeaking, test.ID, test.UserID, test.Status, test.UpdatedAt,
		test.AIStartedAt, test.Error)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

type SpeakingAudioForm struct {
	// Audio is the recording as a data: URL or plain base64.
	Audio string `json:"audio"`
}

func (f *SpeakingAudioForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Audio, rule.Required))
}

// RecordSpeaking saves the app's recording for one question.
func RecordSpeaking(r *web.Request) *web.Response {
	test, err := ieltsspeakings.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SpeakingAudioForm]()
	if err != nil {
		return web.Fail(err)
	}
	audio, err := ieltsspeakings.DecodeAudio(form.Audio)
	if err != nil {
		return web.Invalid("audio", err.Error())
	}
	if resp := ieltsspeakings.Record(r, test, audio); resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"recorded": true})
}

// SubmitSpeaking sends the test for scoring; the app then polls Speaking.
func SubmitSpeaking(r *web.Request) *web.Response {
	test, resp := ieltsspeakings.Submit(r)
	if resp != nil {
		return resp
	}
	data, err := ieltsspeakings.Data(r, *test)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

package ai

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// ErrNoSpeechKey means speech-to-text needs a Groq key, which is the only provider set up for it.
var ErrNoSpeechKey = errors.New("speaking practice needs a Groq key, because only Groq writes down speech. Add one on your profile")

// Transcript is what the speech-to-text model heard: the words, how long the recording was, and how sure it was.
type Transcript struct {
	Text    string
	Seconds float64
	// Confidence is the model's average certainty about the words, from 0 to 1; mumbled or unclear speech is lower.
	Confidence float64
}

// Transcribe writes down a spoken answer with Groq's Whisper model.
func (c *Client) Transcribe(ctx context.Context, audio []byte, name, model string, userID *int64) (Transcript, error) {
	if c.GroqKey == "" {
		return Transcript{}, ErrNoSpeechKey
	}
	whisper := call{provider: "groq", model: model}
	if _, err := c.within(ctx, []call{whisper}, userID); err != nil {
		return Transcript{}, err
	}
	started := date.Now(ctx)
	res, err := httpclient.Token(c.GroqKey).Timeout(2*time.Minute).
		Form(map[string][]string{"model": {model}, "language": {"en"}, "response_format": {"verbose_json"}, "temperature": {"0"}}).
		Attach("file", httpclient.AttachData(audio, name)).
		Post(ctx, "https://api.groq.com/openai/v1/audio/transcriptions")
	if err == nil && res.Status == 429 {
		err = rateLimit(res)
	} else if err == nil && res.Failed() {
		err = failure(res)
	}
	var out Transcript
	if err == nil {
		var body whisperReply
		body, err = res.JSON[whisperReply]()
		out = Transcript{Text: strings.TrimSpace(body.Text), Seconds: body.Duration, Confidence: 1}
		if len(body.Segments) > 0 {
			sum := 0.0
			for _, s := range body.Segments {
				sum += s.AvgLogprob
			}
			out.Confidence = math.Round(math.Exp(sum/float64(len(body.Segments)))*100) / 100
		}
	}
	// Speech-to-text is billed by audio length, not tokens: the log keeps the seconds heard in place of tokens.
	c.log(ctx, Request{Purpose: "ielts-speaking-transcribe", UserID: userID}, whisper, started, usage{tokens: int(math.Ceil(out.Seconds))}, err)

	return out, err
}

type whisperReply struct {
	Text     string  `json:"text"`
	Duration float64 `json:"duration"`
	Segments []struct {
		AvgLogprob float64 `json:"avg_logprob"`
	} `json:"segments"`
}

// SpokenAnswer is one transcribed answer for scoring.
type SpokenAnswer struct {
	Part       int     `json:"part"`
	Question   string  `json:"question"`
	Transcript string  `json:"transcript"`
	Seconds    float64 `json:"seconds"`
	// WordsPerMinute and Confidence help judge fluency and how clearly the student spoke.
	WordsPerMinute int     `json:"words_per_minute"`
	Confidence     float64 `json:"speech_recognition_confidence"`
}

// SpeakingScore is the AI's view of an IELTS Speaking test: a band for each public criterion and feedback in both
// languages.
type SpeakingScore struct {
	Fluency       float64 `json:"fluency"`
	Lexical       float64 `json:"lexical"`
	Grammar       float64 `json:"grammar"`
	Pronunciation float64 `json:"pronunciation"`
	FeedbackEn    string  `json:"feedback_en"`
	FeedbackBn    string  `json:"feedback_bn"`
}

// ScoreSpeaking estimates bands for a three-part Speaking test from its transcripts against the four public
// band descriptors.
func (c *Client) ScoreSpeaking(ctx context.Context, answers []SpokenAnswer, userID *int64) (SpeakingScore, error) {
	var lines []string
	for _, a := range answers {
		lines = append(lines, fmt.Sprintf("Part %d. Examiner: %s\nStudent (%.0f s, %d words a minute, recognition confidence %.2f): %s",
			a.Part, a.Question, a.Seconds, a.WordsPerMinute, a.Confidence, a.Transcript))
	}
	var out SpeakingScore
	_, err := c.JSON(ctx, Request{
		Purpose: "ielts-speaking",
		UserID:  userID,
		System: `You are an experienced IELTS Speaking examiner. You read transcripts of a student's spoken answers to the
three parts of the Speaking test, made by a speech-to-text model, with the length, speaking rate and how confidently the
words were recognised. Estimate a whole band from 0 to 9 for each public criterion: Fluency and Coherence, Lexical
Resource, Grammatical Range and Accuracy, and Pronunciation. Judge pronunciation from the recognition confidence, the
speaking rate and the words that look misheard, and be cautious: it is an estimate. Very short or empty answers cannot
score well. Be honest but encouraging: say what was done well, then the two or three changes that would raise the band
most. The student is Bangladeshi: point out common Bangla-speaker habits where you see them.`,
		Prompt: fmt.Sprintf(`The test:
%s

Return JSON {"fluency":0,"lexical":0,"grammar":0,"pronunciation":0,"feedback_en":"feedback in English, under 150 words","feedback_bn":"the same feedback in Bangla"}.`,
			strings.Join(lines, "\n\n")),
		Temperature: 0.1,
		Reasoning:   "medium",
		Timeout:     90 * time.Second,
	}, func(text string) error {
		var got SpeakingScore
		if err := decode(text, &got); err != nil {
			return err
		}
		for _, b := range []float64{got.Fluency, got.Lexical, got.Grammar, got.Pronunciation} {
			if b < 0 || b > 9 {
				return fmt.Errorf("band %v is outside 0 to 9", b)
			}
		}
		if strings.TrimSpace(got.FeedbackEn) == "" {
			return errors.New("no feedback")
		}
		out = got

		return nil
	})

	return out, err
}

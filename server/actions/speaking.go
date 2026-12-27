package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	mrand "math/rand/v2"
	"path"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/ai"
	"app/models"
	"app/settings"
)

var (
	ErrSpeakingOff       = errors.New("IELTS Speaking practice is turned off right now. · আইইএলটিএস স্পিকিং অনুশীলন এখন বন্ধ আছে।")
	ErrSpeakingNoPrompts = errors.New("We are still adding Speaking questions. Please come back soon. · স্পিকিং প্রশ্ন যোগ করা হচ্ছে, কিছুদিন পর আবার এসো।")
	ErrSpeakingClosed    = errors.New("this test was already sent for scoring")
	ErrSpeakingEmpty     = errors.New("record an answer to at least one question first")
	ErrSpeakingTooLong   = errors.New("this recording is too long")
)

// SpeakingSubject holds the Speaking questions: chapter 1 is Part 1, chapter 2 the Part 2 cue cards, chapter 3 Part 3.
const SpeakingSubject = "ielts_speaking"

// speakingParts is how many questions each part of a practice test asks, like the real test's timing allows.
var speakingParts = map[int]int{1: 4, 2: 1, 3: 3}

// speakingBytesPerSecond allows recordings up to 56 kbps, well above the 32 kbps the website and app record at, while
// refusing files far longer than the limit and keeping the app's base64 upload under the 2 MB request limit.
const speakingBytesPerSecond = 7_000

// SpeakingMaxBytes is the largest recording accepted for one question.
func SpeakingMaxBytes(cfg settings.Settings) int {
	return max(cfg.SpeakingSeconds, 30)*speakingBytesPerSecond + 64_000
}

// SpeakingUsed counts the tests a student started in the last 24 hours, failed ones aside.
func SpeakingUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.IELTSSpeaking]().WhereEq("user_id", userID).WhereNe("status", models.SpeakingFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)

	return int(n), err
}

// SpeakingOpen returns the daily limit (0 for none) when a student may start a test now, or why not.
func SpeakingOpen(ctx context.Context, userID int64) (int, error) {
	access, cfg, err := StudentAI(ctx, userID)
	if err != nil {
		return 0, err
	}
	if cfg.SpeakingPerDay <= 0 {
		return 0, ErrSpeakingOff
	}
	if access.Client.GroqKey == "" {
		return 0, ai.ErrNoSpeechKey
	}
	limit := access.limited(cfg.SpeakingPerDay)
	if limit == 0 {
		return 0, nil
	}
	used, err := SpeakingUsed(ctx, userID)
	if err == nil && used >= limit {
		err = ErrAILimit
	}

	return limit, err
}

// SpeakingReady reports whether every part has a published question, which a test needs.
func SpeakingReady(ctx context.Context) (bool, error) {
	parts, err := IELTSParts(ctx)
	if err != nil {
		return false, err
	}
	ready := 0
	for _, p := range parts {
		if p.Type == models.Speaking && p.Published > 0 {
			ready++
		}
	}

	return ready == len(speakingParts), nil
}

// StartSpeaking picks the questions of a three-part test at random from the published Speaking questions.
func StartSpeaking(ctx context.Context, user *models.User) (*models.IELTSSpeaking, error) {
	if _, err := SpeakingOpen(ctx, user.ID); err != nil {
		return nil, err
	}
	picked := map[int][]models.Question{}
	for part, count := range speakingParts {
		list, err := model.Query[models.Question]().WhereEq("type", models.Speaking).WhereEq("status", models.Published).
			WhereRaw("chapter_id in (select c.id from chapters c join subjects s on s.id = c.subject_id where s.slug = ? and c.number = ?)", SpeakingSubject, part).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nil, ErrSpeakingNoPrompts
		}
		mrand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
		picked[part] = list[:min(count, len(list))]
	}

	test := models.IELTSSpeaking{UserID: user.ID, Status: models.SpeakingRecording}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &test); err != nil {
			return err
		}
		position := 0
		for part := 1; part <= 3; part++ {
			for _, q := range picked[part] {
				position++
				a := models.SpeakingAnswer{IELTSSpeakingID: test.ID, QuestionID: q.ID, Part: part, Position: position}
				if err := model.Create(ctx, &a); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &test, nil
}

// SaveSpeakingAudio keeps a recording for one question on the private disk, replacing an earlier take.
func SaveSpeakingAudio(ctx context.Context, test models.IELTSSpeaking, answer models.SpeakingAnswer, audio []byte, ext string) error {
	if test.Status != models.SpeakingRecording {
		return ErrSpeakingClosed
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if len(audio) > SpeakingMaxBytes(cfg) {
		return ErrSpeakingTooLong
	}
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	path := fmt.Sprintf("ielts-speaking/%d/%s.%s", test.UserID, hex.EncodeToString(b), ext)
	if err := storage.Use(CQDisk).Put(ctx, path, audio); err != nil {
		return err
	}
	if answer.AudioPath != nil {
		_ = storage.Use(CQDisk).Delete(ctx, *answer.AudioPath)
	}

	return model.Update(ctx, &answer, db.Values{"audio_path": path, "transcript": nil, "seconds": 0})
}

// SubmitSpeaking sends a test for scoring; keep says whether the student wants their recordings kept afterwards.
func SubmitSpeaking(ctx context.Context, test models.IELTSSpeaking, keep bool) error {
	if test.Status != models.SpeakingRecording {
		return ErrSpeakingClosed
	}
	recorded, err := model.Query[models.SpeakingAnswer]().WhereEq("ielts_speaking_id", test.ID).WhereNotNull("audio_path").Count(ctx)
	if err != nil {
		return err
	}
	if recorded == 0 {
		return ErrSpeakingEmpty
	}

	return model.Update(ctx, &test, db.Values{"status": models.SpeakingPending, "keep": keep})
}

// KeepSpeaking changes whether a test's recordings are kept. Letting go of them after scoring deletes them at once.
func KeepSpeaking(ctx context.Context, test models.IELTSSpeaking, keep bool) error {
	if err := model.Update(ctx, &test, db.Values{"keep": keep}); err != nil {
		return err
	}
	if !keep && (test.Status == models.SpeakingScored || test.Status == models.SpeakingFailed) {
		return deleteSpeakingAudio(ctx, test.ID)
	}

	return nil
}

func deleteSpeakingAudio(ctx context.Context, testID int64) error {
	answers, err := model.Query[models.SpeakingAnswer]().WhereEq("ielts_speaking_id", testID).WhereNotNull("audio_path").Get(ctx)
	if err != nil {
		return err
	}
	for _, a := range answers {
		if err := storage.Use(CQDisk).Delete(ctx, *a.AudioPath); err != nil {
			return err
		}
		if err := model.Update(ctx, &a, db.Values{"audio_path": nil}); err != nil {
			return err
		}
	}

	return nil
}

// SpeakingAudio reads a recording back for its owner.
func SpeakingAudio(ctx context.Context, path string) ([]byte, error) {
	return storage.Use(CQDisk).Get(ctx, path)
}

// ScoreSpeaking transcribes each recording, has the AI estimate the four bands, then deletes the recordings unless
// the student keeps them.
func ScoreSpeaking(ctx context.Context, id int64) error {
	test, err := model.Query[models.IELTSSpeaking]().Find(ctx, id)
	if err != nil {
		return err
	}
	if test.Status != models.SpeakingPending {
		return nil
	}
	if err := startAI(ctx, AISpeaking, test.ID); err != nil {
		return err
	}
	if err := scoreSpeaking(ctx, test); err != nil {
		if err := endAI(ctx, AISpeaking, test.ID, test.UserID, nil, err); err != nil {
			return err
		}
	}
	if !test.Keep {
		return deleteSpeakingAudio(ctx, test.ID)
	}

	return nil
}

func scoreSpeaking(ctx context.Context, test models.IELTSSpeaking) error {
	access, cfg, err := StudentAI(ctx, test.UserID)
	if err != nil {
		return err
	}
	client := access.Client
	answers, err := model.Query[models.SpeakingAnswer]().With("question").WhereEq("ielts_speaking_id", test.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return err
	}

	var spoken []ai.SpokenAnswer
	for _, a := range answers {
		if a.AudioPath == nil || a.Question == nil {
			continue
		}
		audio, err := SpeakingAudio(ctx, *a.AudioPath)
		if err != nil {
			return err
		}
		heard, err := client.Transcribe(ctx, audio, path.Base(*a.AudioPath), cfg.TranscribeModel, &test.UserID)
		if err != nil {
			return fmt.Errorf("speech-to-text: %w", err)
		}
		if err := model.Update(ctx, &a, db.Values{"transcript": heard.Text, "seconds": heard.Seconds}); err != nil {
			return err
		}
		wpm := 0
		if heard.Seconds > 0 {
			wpm = int(math.Round(float64(len(strings.Fields(heard.Text))) / heard.Seconds * 60))
		}
		spoken = append(spoken, ai.SpokenAnswer{Part: a.Part, Question: a.Question.Stem, Transcript: heard.Text,
			Seconds: math.Round(heard.Seconds), WordsPerMinute: wpm, Confidence: heard.Confidence})
	}
	if len(spoken) == 0 {
		return ErrSpeakingEmpty
	}

	got, err := client.ScoreSpeaking(ctx, spoken, &test.UserID)
	if err != nil {
		return err
	}
	band := func(b float64) float64 { return math.Min(9, math.Max(0, math.Round(b))) }
	b := models.SpeakingBands{Fluency: band(got.Fluency), Lexical: band(got.Lexical), Grammar: band(got.Grammar), Pronunciation: band(got.Pronunciation)}
	b.Overall = OverallBand(b.Fluency, b.Lexical, b.Grammar, b.Pronunciation)

	return endAI(ctx, AISpeaking, test.ID, test.UserID, db.Values{
		"status": models.SpeakingScored, "bands": db.JSON[models.SpeakingBands]{V: b},
		"feedback_en": got.FeedbackEn, "feedback_bn": got.FeedbackBn, "scored_at": date.Now(ctx),
	}, nil)
}

// AudioKind names a recording's format from its first bytes, so a file's name or claimed type cannot mislead.
func AudioKind(data []byte) (ext, mime string, ok bool) {
	switch {
	case len(data) > 4 && string(data[:4]) == "\x1a\x45\xdf\xa3":
		return "webm", "audio/webm", true
	case len(data) > 4 && string(data[:4]) == "OggS":
		return "ogg", "audio/ogg", true
	case len(data) > 12 && string(data[4:8]) == "ftyp":
		return "m4a", "audio/mp4", true
	case len(data) > 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE":
		return "wav", "audio/wav", true
	case len(data) > 3 && (string(data[:3]) == "ID3" || (data[0] == 0xff && data[1]&0xe0 == 0xe0)):
		return "mp3", "audio/mpeg", true
	}

	return "", "", false
}

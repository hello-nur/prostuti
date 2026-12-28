package actions

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/ai"
	"app/models"
)

// Kinds of work a student can wait for the AI to do.
const (
	AISet      = "set"
	AISnap     = "snap"
	AIMarking  = "marking"
	AIWriting  = "writing"
	AISpeaking = "speaking"
	AITutor    = "tutor"
)

// aiWork is where each kind of request but a set lives, the column that says when it was asked, its status when done, its
// page, and the seconds it typically takes.
var aiWork = map[string]struct {
	table, asked, done, page string
	typical                  float64
}{
	AISnap:    {"snaps", "created_at", models.SnapDone, "/snap/%d", 25},
	AIMarking: {"cq_answers", "created_at", models.CQMarked, "/cq-answers/%d", 25},
	AIWriting: {"ielts_writings", "created_at", models.WritingScored, "/ielts/writing/%d", 20},
	// A Speaking test is created before the student records it, and changed when they send it.
	AISpeaking: {"ielts_speakings", "updated_at", models.SpeakingScored, "/ielts/speaking/%d", 45},
}

// queueWorkers is how many requests the worker handles at once, the default of queue:work.
const queueWorkers = 6

// AITask is one request the AI is working on, or will when its turn comes.
type AITask struct {
	Kind string `json:"kind"`
	// Title names a set or a tutor chat; the other kinds are called by their kind.
	Title   string `json:"title"`
	URL     string `json:"url"`
	Started bool   `json:"started"`
	// Ahead is how many requests, of any student, start before this one.
	Ahead int `json:"ahead"`
	// Ready of Count questions of a set are written.
	Ready       int `json:"ready"`
	Count       int `json:"count"`
	SecondsLeft int `json:"seconds_left"`
}

// tutorLongest is the most time the tutor takes for one answer.
const tutorLongest = 2 * time.Minute

// waitingRequests is the query for everything students wait for in the queue. Older rows are left out, because nothing
// works on them any more: a lost job must not show as running forever.
func waitingRequests(ctx context.Context) (string, []any) {
	since := date.Now(ctx).Add(-SetLongest)
	rows := []string{`select 'set' as kind, id, user_id, title, created_at as asked_at, ai_started_at as started_at from attempts
		where ai_status = 'pending' and submitted_at is null and created_at > ?`}
	args := []any{since}
	for _, kind := range []string{AISnap, AIMarking, AIWriting, AISpeaking} {
		w := aiWork[kind]
		rows = append(rows, fmt.Sprintf(`select '%s', id, user_id, '', %s, ai_started_at from %s where status = 'pending' and %[2]s > ?`,
			kind, w.asked, w.table))
		args = append(args, since)
	}

	return strings.Join(rows, " union all "), args
}

// tutorAnswering finds a student's questions the tutor is answering now: one whose answer failed is deleted.
const tutorAnswering = `from tutor_messages m join tutor_chats c on c.id = m.chat_id
	where m.user_id = ? and m.role = 'user' and m.created_at > ?
		and not exists (select 1 from tutor_messages a where a.chat_id = m.chat_id and a.id > m.id and a.role = 'assistant')`

// AIPendingCount is how many requests of a student the AI has not finished.
func AIPendingCount(ctx context.Context, userID int64) (int, error) {
	waiting, args := waitingRequests(ctx)

	return db.SelectOne[int](ctx, `select cast((select count(*) from (`+waiting+`) w where user_id = ?)
		+ (select count(*) `+tutorAnswering+`) as integer)`, append(args, userID, userID, date.Now(ctx).Add(-tutorLongest))...)
}

// aheadOf counts the requests that wait for a worker and were made before a moment.
func aheadOf(ctx context.Context, asked time.Time) (int, error) {
	waiting, args := waitingRequests(ctx)

	return db.SelectOne[int](ctx, `select cast(count(*) as integer) from (`+waiting+`) w where started_at is null and asked_at < ?`,
		append(args, asked)...)
}

// queueWait is about how many seconds the requests ahead take.
func queueWait(ahead int) float64 { return float64(ahead/queueWorkers) * 30 }

// AIQueue lists what the AI is doing for a student, the oldest request first.
func AIQueue(ctx context.Context, userID int64) ([]AITask, error) {
	type row struct {
		Kind      string     `db:"kind"`
		ID        int64      `db:"id"`
		Title     string     `db:"title"`
		Chat      string     `db:"chat"`
		AskedAt   time.Time  `db:"asked_at"`
		StartedAt *time.Time `db:"started_at"`
	}
	waiting, args := waitingRequests(ctx)
	rows, err := db.Select[row](ctx, `select kind, id, title, '' as chat, asked_at, started_at from (`+waiting+`) w where user_id = ?
		union all select 'tutor', m.id, c.title, cast(c.uuid as text), m.created_at, m.created_at `+tutorAnswering+`
		order by asked_at, id`, append(args, userID, userID, date.Now(ctx).Add(-tutorLongest))...)
	if err != nil {
		return nil, err
	}
	tasks := make([]AITask, 0, len(rows))
	for _, w := range rows {
		task := AITask{Kind: w.Kind, Title: w.Title, Started: w.StartedAt != nil}
		if w.Kind == AISet {
			attempt, err := model.Find[models.Attempt](ctx, w.ID)
			if err != nil {
				return nil, err
			}
			p, err := ProgressOf(ctx, &attempt)
			if err != nil {
				return nil, err
			}
			task.Ready, task.Count, task.SecondsLeft, task.Ahead = p.Ready, p.Count, p.SecondsLeft, p.Ahead
		} else if task.SecondsLeft, task.Ahead, err = aiWait(ctx, w.Kind, w.AskedAt, w.StartedAt); err != nil {
			return nil, err
		}
		if w.Kind == AITutor {
			task.URL = tutorURL(w.Chat)
		} else {
			task.URL = aiURL(w.Kind, w.ID)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// aiWait estimates the seconds left for anything but a set, and counts what is ahead of it.
func aiWait(ctx context.Context, kind string, asked time.Time, started *time.Time) (seconds, ahead int, err error) {
	usual, err := usualSeconds(ctx, kind)
	if err != nil {
		return 0, 0, err
	}
	if started != nil {
		usual -= date.Now(ctx).Sub(*started).Seconds()
	} else {
		if ahead, err = aheadOf(ctx, asked); err != nil {
			return 0, 0, err
		}
		usual += queueWait(ahead)
	}

	return int(math.Ceil(max(usual, 5))), ahead, nil
}

// usualSeconds is how long a kind of request took lately, or a typical time when there were none.
func usualSeconds(ctx context.Context, kind string) (float64, error) {
	w, ok := aiWork[kind]
	if !ok {
		return 15, nil
	}

	// A row changed long after the AI finished it would look slow, so those are left out.
	return db.SelectOne[float64](ctx, `select cast(coalesce(percentile_cont(0.6) within group (order by took), ?) as double precision) from (
		select extract(epoch from updated_at - ai_started_at) as took from `+w.table+`
		where status = ? and updated_at - ai_started_at between interval '1 second' and interval '5 minutes'
		order by id desc limit 30) t`, w.typical, w.done)
}

// AIPage is what the page of one request needs besides the request itself: the place in the queue and the time left
// while it is pending, or why it failed. Opening the page also marks its notification read.
func AIPage(ctx context.Context, kind string, id, userID int64, status string, asked time.Time, started *time.Time, failure *string) (*AITask, string, error) {
	if status != "pending" {
		return nil, AIProblem(failure), ReadMessagesFor(ctx, userID, aiURL(kind, id))
	}
	if date.Now(ctx).Sub(asked) > SetLongest {
		// Nothing works on it any more, such as after a restart of the server.
		return nil, "", FailAI(ctx, kind, id, context.DeadlineExceeded)
	}
	seconds, ahead, err := aiWait(ctx, kind, asked, started)
	if err != nil {
		return nil, "", err
	}

	return &AITask{Kind: kind, URL: aiURL(kind, id), Started: started != nil, Ahead: ahead, SecondsLeft: seconds}, "", nil
}

// AIProblem sorts why a request failed into what the student can do about it: no_key, key (not valid), limit, credit, today, off, photo
// (nothing to read in it) or other. It is empty when nothing went wrong.
func AIProblem(failure *string) string {
	switch {
	case failure == nil || *failure == "":
		return ""
	case *failure == ErrNoAIKey.Error(), *failure == ErrNoAIAge.Error():
		return "no_key"
	case strings.Contains(*failure, ErrAILimit.Error()):
		return "today"
	case *failure == ErrStudyAIOff.Error():
		return "off"
	case *failure == errNothingRead.Error():
		return "photo"
	}

	return ai.Problem(*failure)
}

// aiURL is the page of a request, also the address in its notification.
func aiURL(kind string, id int64) string {
	if kind == AISet {
		return fmt.Sprintf("/tests/%d", id)
	}

	return fmt.Sprintf(aiWork[kind].page, id)
}

func tutorURL(chat string) string { return "/tutor?chat=" + chat }

// aiNote is the heading of a notification: when the work is done, and when it failed.
type aiNote struct{ readyEn, readyBn, failedEn, failedBn string }

var aiNotes = map[string]aiNote{
	AISet: {"Your AI questions are ready", "তোমার AI প্রশ্ন তৈরি", "The AI could not make your questions", "AI তোমার প্রশ্ন বানাতে পারেনি"},
	AISnap: {"Your photo question is explained", "তোমার ছবির প্রশ্নের ব্যাখ্যা তৈরি", "The AI could not explain your photo",
		"AI তোমার ছবির প্রশ্ন ব্যাখ্যা করতে পারেনি"},
	AIMarking: {"Your written answer is marked", "তোমার লিখিত উত্তরের নম্বর দেওয়া হয়েছে", "The AI could not mark your answer",
		"AI তোমার উত্তরে নম্বর দিতে পারেনি"},
	AIWriting: {"Your IELTS Writing score is ready", "তোমার IELTS Writing স্কোর তৈরি", "The AI could not score your IELTS Writing",
		"AI তোমার IELTS Writing স্কোর করতে পারেনি"},
	AISpeaking: {"Your IELTS Speaking score is ready", "তোমার IELTS Speaking স্কোর তৈরি", "The AI could not score your IELTS Speaking",
		"AI তোমার IELTS Speaking স্কোর করতে পারেনি"},
	AITutor: {"The AI tutor has answered", "AI শিক্ষক উত্তর দিয়েছে", "The AI tutor could not answer", "AI শিক্ষক উত্তর দিতে পারেনি"},
}

// tellAIDone notifies a student that a request is done or has failed, since they may be on another page by now. The
// work itself is saved, so a notification that cannot be sent is only logged.
func tellAIDone(ctx context.Context, userID int64, kind string, id int64, url, about string, failed bool) {
	n := aiNotes[kind]
	note := Note{Kind: models.NoteAI, TitleEn: n.readyEn, TitleBn: n.readyBn, URL: url, Dedupe: fmt.Sprintf("ai:%s:%d", kind, id),
		BodyEn: "Tap to open it.", BodyBn: "খুলতে চাপ দাও।"}
	if failed {
		note.TitleEn, note.TitleBn = n.failedEn, n.failedBn
		note.BodyEn, note.BodyBn = "Tap to see why and try again.", "কারণ দেখতে ও আবার চেষ্টা করতে চাপ দাও।"
	}
	if about != "" {
		en, bn := about, about
		if kind == AISet {
			for bangla, title := range map[bool]*string{false: &en, true: &bn} {
				if err := SubjectsIn(ctx, bangla, title); err != nil {
					slog.WarnContext(ctx, "could not translate the subjects of a set", "id", id, "error", err)
				}
			}
			// The titles of sets are saved with an English beginning; pages translate it as they show it.
			bn = strings.NewReplacer("AI practice:", "AI অনুশীলন:", "AI test:", "AI টেস্ট:").Replace(bn)
		}
		note.BodyEn, note.BodyBn = en+". "+note.BodyEn, bn+"। "+note.BodyBn
	}
	if err := Notify(context.WithoutCancel(ctx), []int64{userID}, note); err != nil {
		slog.WarnContext(ctx, "could not notify a student about their AI request", "kind", kind, "id", id, "error", err)
	}
}

// startAI records that the AI began on a request.
func startAI(ctx context.Context, kind string, id int64) error {
	_, err := db.Table(aiWork[kind].table).WhereEq("id", id).Update(ctx, db.Values{"ai_started_at": date.Now(ctx)})

	return err
}

// endAI saves how a request ended, unless something else ended it first, and tells the student.
func endAI(ctx context.Context, kind string, id, userID int64, values db.Values, failed error) error {
	// The time may just have run out, but the outcome must be saved.
	ctx = context.WithoutCancel(ctx)
	if failed != nil {
		message := []rune(failed.Error())
		values = db.Values{"status": "failed", "error": string(message[:min(len(message), 480)])}
	}
	values["updated_at"] = date.Now(ctx)
	n, err := db.Table(aiWork[kind].table).WhereEq("id", id).WhereEq("status", "pending").Update(ctx, values)
	if err != nil || n == 0 {
		return err
	}
	tellAIDone(ctx, userID, kind, id, aiURL(kind, id), "", failed != nil)

	return nil
}

// FailAI ends a request whose job was cut off, so its page does not wait forever.
func FailAI(ctx context.Context, kind string, id int64, reason error) error {
	userID, err := db.SelectOne[int64](ctx, "select user_id from "+aiWork[kind].table+" where id = ?", id)
	if err != nil {
		return err
	}

	return endAI(ctx, kind, id, userID, nil, reason)
}

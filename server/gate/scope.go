package gate

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// contentOf finds the subject or track that each route parameter and form field of the content areas belongs to.
var contentOf = map[string]string{
	"subject":       "select id as subject_id, null as track_id from subjects where id = ?",
	"chapter":       "select subject_id, null as track_id from chapters where id = ?",
	"topic":         "select c.subject_id, null as track_id from topics t join chapters c on c.id = t.chapter_id where t.id = ?",
	"batch":         "select c.subject_id, null as track_id from ai_batches b join chapters c on c.id = b.chapter_id where b.id = ?",
	"track":         "select null as subject_id, id as track_id from tracks where id = ?",
	"exam":          "select null as subject_id, track_id from exams where id = ?",
	"routine":       "select null as subject_id, track_id from exam_routines where id = ?",
	"mock_template": "select null as subject_id, track_id from mock_templates where id = ?",
	"level":         "select null as subject_id, null as track_id from levels where id = ?",
}

// contentFields are the form fields that name the content a change is about.
var contentFields = map[string]string{
	"subject_id": "subject", "chapter_id": "chapter", "from_chapter_id": "chapter", "to_chapter_id": "chapter",
	"topic_id": "topic", "track_id": "track", "level_id": "level",
}

// InContentScope keeps someone whose permission covers only some levels, tracks or subjects to those: every record in the
// address and every record a change names must be inside. A change that names none is about the whole site.
func InContentScope(permission string) web.Middleware { return contentScope(permission) }

type contentScope string

func (c contentScope) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	access, err := user.Access(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, everywhere := access.Scopes(string(c)); everywhere {
		return next(r)
	}

	targets, err := contentTargets(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(targets) == 0 && r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Fail(auth.Allow(false))
	}
	for _, target := range targets {
		if !access.Can(string(c), target) {
			return web.Fail(auth.Allow(false))
		}
	}

	return next(r)
}

func contentTargets(r *web.Request) ([]models.Target, error) {
	var targets []models.Target
	add := func(kind string, id int64) error {
		target, found, err := contentTarget(r, kind, id)
		if found {
			if kind == "track" && r.PathValue("track") != "" {
				// The address of a track is the track itself, which someone who looks after one of its subjects may not change.
				target.Subjects = []string{""}
			}
			targets = append(targets, target)
		}

		return err
	}
	for part := range strings.SplitSeq(r.Route().URI, "/") {
		name, ok := strings.CutPrefix(part, "{")
		if name = strings.TrimSuffix(name, "}"); !ok || contentOf[name] == "" {
			continue
		}
		if id, err := strconv.ParseInt(r.PathValue(name), 10, 64); err == nil {
			if err := add(name, id); err != nil {
				return nil, err
			}
		}
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return targets, nil
	}

	form, err := r.Bind[struct {
		SubjectID     int64 `json:"subject_id"`
		ChapterID     int64 `json:"chapter_id"`
		FromChapterID int64 `json:"from_chapter_id"`
		ToChapterID   int64 `json:"to_chapter_id"`
		TrackID       int64 `json:"track_id"`
		LevelID       int64 `json:"level_id"`
		TopicID       int64 `json:"topic_id"`
	}]()
	if err != nil {
		return nil, err
	}
	for field, id := range map[string]int64{
		"subject_id": form.SubjectID, "chapter_id": form.ChapterID, "from_chapter_id": form.FromChapterID,
		"to_chapter_id": form.ToChapterID, "track_id": form.TrackID, "level_id": form.LevelID,
		"topic_id": form.TopicID,
	} {
		if id == 0 {
			continue
		}
		if err := add(contentFields[field], id); err != nil {
			return nil, err
		}
	}

	return targets, nil
}

// contentTarget is what a scope must cover to reach the record. A record of no track, such as an exam for everyone, is
// inside no scope.
func contentTarget(ctx context.Context, kind string, id int64) (models.Target, bool, error) {
	rows, err := db.Select[struct {
		SubjectID *int64 `db:"subject_id"`
		TrackID   *int64 `db:"track_id"`
	}](ctx, contentOf[kind], id)
	if err != nil || len(rows) == 0 {
		return models.Target{}, false, err
	}
	switch row := rows[0]; {
	case row.SubjectID != nil:
		target, err := models.SubjectTarget(ctx, *row.SubjectID)
		return target, true, err
	case row.TrackID != nil:
		target, err := models.TrackTarget(ctx, *row.TrackID)
		return target, true, err
	case kind == "level":
		slug, err := db.SelectOne[string](ctx, "select slug from levels where id = ?", id)
		return models.Target{Levels: []string{slug}, Tracks: []string{""}, Subjects: []string{""}}, true, err
	}

	return models.Target{Levels: []string{""}, Tracks: []string{""}, Subjects: []string{""}}, true, nil
}

// InGroupScope keeps staff whose permission covers only some students to the study groups that have one of them. The
// addresses without a group change the rules of every group.
func InGroupScope(permission string) web.Middleware { return groupScope(permission) }

type groupScope string

func (g groupScope) Handle(r *web.Request, next web.Next) *web.Response {
	where, args, err := actions.StudentsWithin(r, string(g), "m.user_id")
	if err != nil {
		return web.Fail(err)
	}
	if where == "" {
		return next(r)
	}

	uri := r.Route().URI
	group := ""
	param := ""
	switch {
	case strings.Contains(uri, "{study_group}"):
		group, param = "?", "study_group"
	case strings.Contains(uri, "{post}"):
		group, param = "(select study_group_id from study_group_posts where id = ?)", "post"
	case strings.Contains(uri, "{file}"):
		group, param = "(select p.study_group_id from study_group_files f join study_group_posts p on p.id = f.study_group_post_id where f.id = ?)", "file"
	case r.Method == http.MethodGet, strings.Contains(uri, "{user}"):
		return next(r)
	default:
		return web.Fail(auth.Allow(false))
	}
	id, err := r.PathInt(param)
	if err != nil {
		return web.Fail(err)
	}
	inside, err := db.SelectOne[bool](r, "select exists (select 1 from study_group_members m where m.study_group_id = "+group+" and "+where+")",
		append([]any{id}, args...)...)
	if err != nil {
		return web.Fail(err)
	}
	if !inside {
		return web.Fail(auth.DenyAsNotFound())
	}

	return next(r)
}

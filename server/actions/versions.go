package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrSameCurriculum = errors.New("the group already follows that curriculum")
	ErrHasVersion     = errors.New("the group already has a version for that curriculum")
	ErrMapSubject     = errors.New("map chapters between a subject and its new curriculum version only")
)

// VersionSlug is the address of a group's or subject's version for a curriculum, such as class-6-2028 or
// bangla_2028. Subjects use an underscore, as their addresses do.
func VersionSlug(slug, sep, curriculum string) string {
	return slug + sep + strings.ToLower(curriculum)
}

// NewVersion adds a parallel version of a group for a new curriculum: a hidden group of the same level with a
// version of each of its subjects, holding the old chapters' names as a start. A subject shared by several groups
// gets one version that the groups' versions share. Nothing moves to it until ScheduleMove's date comes.
func NewVersion(ctx context.Context, track models.Track, curriculum string) (models.Track, error) {
	if track.Curriculum == curriculum {
		return models.Track{}, ErrSameCurriculum
	}
	slug := VersionSlug(track.Slug, "-", curriculum)
	if exists, err := model.Query[models.Track]().WhereEq("slug", slug).Exists(ctx); err != nil || exists {
		if err == nil {
			err = ErrHasVersion
		}
		return models.Track{}, err
	}
	subjects, err := model.Query[models.Subject]().
		Join("subject_track", "subject_track.subject_id", "=", "subjects.id").
		WhereEq("subject_track.track_id", track.ID).OrderBy("subject_track.sort").
		With("chapters").Get(ctx)
	if err != nil {
		return models.Track{}, err
	}

	version := models.Track{
		LevelID: track.LevelID, Slug: slug, NegativeMark: track.NegativeMark, Sort: track.Sort,
		NameEn:         fmt.Sprintf("%s (%s curriculum)", track.NameEn, curriculum),
		NameBn:         fmt.Sprintf("%s (%s শিক্ষাক্রম)", track.NameBn, banglaDigits(curriculum)),
		PlacementCount: track.PlacementCount, PlacementMinutes: track.PlacementMinutes, Curriculum: curriculum,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &version); err != nil {
			return err
		}
		// The version is never a choice of its own: students reach it by picking the group after its move day.
		if err := model.Update(ctx, &version, db.Values{"active": false}); err != nil {
			return err
		}
		for i, s := range subjects {
			id, err := subjectVersion(ctx, s, curriculum)
			if err != nil {
				return err
			}
			if err := db.Table("subject_track").Insert(ctx, db.Values{"track_id": version.ID, "subject_id": id, "sort": i + 1}); err != nil {
				return err
			}
		}

		return nil
	})

	return version, err
}

// subjectVersion finds or adds a subject's version for the curriculum, with the old chapters' names to start from.
func subjectVersion(ctx context.Context, s models.Subject, curriculum string) (int64, error) {
	slug := VersionSlug(s.Slug, "_", curriculum)
	found, err := model.Query[models.Subject]().WhereEq("slug", slug).First(ctx)
	if err == nil {
		return found.ID, nil
	}
	if !db.IsNotFound(err) {
		return 0, err
	}
	version := models.Subject{Slug: slug, NameEn: s.NameEn, NameBn: s.NameBn, Icon: s.Icon, Sort: s.Sort, Curriculum: curriculum, OneVersion: s.OneVersion}
	if err := model.Create(ctx, &version); err != nil {
		return 0, err
	}
	for _, c := range s.Chapters {
		ch := models.Chapter{SubjectID: version.ID, Number: c.Number, Name: c.Name, NameBn: c.NameBn, NameEn: c.NameEn, Curriculum: curriculum}
		if err := model.Create(ctx, &ch); err != nil {
			return 0, err
		}
	}

	return version.ID, nil
}

// JoinTrack is the group a student who picks track starts on. A student already on the group or its new version
// stays where they are; anyone else picking a group whose move day has come starts on the new version.
func JoinTrack(ctx context.Context, picked models.Track, current string) (models.Track, error) {
	if current == picked.Slug || picked.ReplacedBy == nil {
		return picked, nil
	}
	next, err := model.Find[models.Track](ctx, *picked.ReplacedBy)
	if err != nil {
		return models.Track{}, err
	}
	if current == next.Slug {
		return next, nil
	}
	if picked.MovesOn == nil || Today(ctx).Before(*picked.MovesOn) {
		return picked, nil
	}

	return JoinTrack(ctx, next, current)
}

// MapChapter copies an old chapter's published questions into its new curriculum version's chapter, with their
// options, parts and sources, and the chapter's topics with their concept cards and videos. Questions already copied
// into that chapter are skipped, so a map can be applied again after the old chapter gets new questions. Copies are
// published straight away or wait in the review queue for a reviewer to confirm they still apply.
func MapChapter(ctx context.Context, from, to models.Chapter, publish bool, userID int64) (int, error) {
	if from.SubjectID == to.SubjectID {
		return 0, ErrMapSubject
	}
	copied := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		topics, err := copyTopics(ctx, from.ID, to.ID)
		if err != nil {
			return err
		}
		ids, err := db.Select[int64](ctx, `select q.id from questions q where q.chapter_id = ? and q.status = ?
			and not exists (select 1 from questions c where c.copied_from = q.id and c.chapter_id = ?) order by q.id`,
			from.ID, models.Published, to.ID)
		if err != nil {
			return err
		}
		status := models.InReview
		if publish {
			status = models.Published
		}
		now := date.Now(ctx)
		for _, id := range ids {
			if err := copyQuestion(ctx, id, to, topics, status, now); err != nil {
				return err
			}
		}
		copied = len(ids)

		return upsertMap(ctx, from.ID, to.ID, copied, userID, now)
	})

	return copied, err
}

func upsertMap(ctx context.Context, from, to int64, copied int, userID int64, now time.Time) error {
	n, err := db.Table("chapter_maps").WhereEq("from_chapter_id", from).WhereEq("to_chapter_id", to).
		Update(ctx, db.Values{"copied": db.Raw("copied + ?", copied), "mapped_by": userID, "updated_at": now})
	if err != nil || n > 0 {
		return err
	}

	return db.Table("chapter_maps").Insert(ctx, db.Values{"from_chapter_id": from, "to_chapter_id": to, "copied": copied,
		"mapped_by": userID, "created_at": now, "updated_at": now})
}

// copyTopics makes sure the new chapter has each old topic by name, copying a card and video the new one lacks, and
// returns the new topic id for each old one.
func copyTopics(ctx context.Context, from, to int64) (map[int64]int64, error) {
	old, err := model.Query[models.Topic]().WhereEq("chapter_id", from).With("card").Get(ctx)
	if err != nil {
		return nil, err
	}
	have, err := model.Query[models.Topic]().WhereEq("chapter_id", to).With("card").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := map[int64]int64{}
	now := date.Now(ctx)
	for _, t := range old {
		i := slices.IndexFunc(have, func(h models.Topic) bool { return strings.EqualFold(h.Name, t.Name) })
		var target models.Topic
		if i >= 0 {
			target = have[i]
		} else {
			target = models.Topic{ChapterID: to, Name: t.Name, VideoURL: t.VideoURL, VideoPath: t.VideoPath}
			if err := model.Create(ctx, &target); err != nil {
				return nil, err
			}
		}
		out[t.ID] = target.ID
		if t.Card != nil && target.Card == nil {
			err := db.Table("concept_cards").Insert(ctx, db.Values{"topic_id": target.ID, "body_en": t.Card.BodyEn,
				"body_bn": t.Card.BodyBn, "formula": t.Card.Formula, "image_path": t.Card.ImagePath,
				"updated_by": t.Card.UpdatedBy, "created_at": now, "updated_at": now})
			if err != nil {
				return nil, err
			}
		}
	}

	return out, nil
}

// fresh are the columns a copy starts again: its own statistics, reports and review.
var fresh = map[string]string{
	"report_count": "0", "answered_count": "0", "correct_count": "0", "stats_flag": "null", "difficulty_logit": "null",
	"discrimination": "null", "stats_at": "null", "merged_into": "null",
	"asked_topic_id": "null",
}

// copyQuestion copies one question row, with its options, parts and sources, into the new chapter.
func copyQuestion(ctx context.Context, id int64, to models.Chapter, topics map[int64]int64, status models.QuestionStatus, now time.Time) error {
	cols, err := columnsOf(ctx, "questions")
	if err != nil {
		return err
	}
	var topic *int64
	if old, err := db.Table("questions").WhereEq("id", id).Value[*int64](ctx, "topic_id"); err != nil {
		return err
	} else if old != nil {
		if t, ok := topics[*old]; ok {
			topic = &t
		}
	}
	names, exprs := []string{}, []string{}
	args := []any{}
	for _, c := range cols {
		names = append(names, c)
		switch c {
		case "subject_id", "chapter_id", "topic_id", "status", "copied_from", "created_at", "updated_at":
			exprs = append(exprs, "?")
			args = append(args, map[string]any{"subject_id": to.SubjectID, "chapter_id": to.ID, "topic_id": topic,
				"status": status, "copied_from": id, "created_at": now, "updated_at": now}[c])
		default:
			if v, ok := fresh[c]; ok {
				exprs = append(exprs, v)
			} else {
				exprs = append(exprs, `"`+c+`"`)
			}
		}
	}
	args = append(args, id)
	rows, err := db.Select[int64](ctx, `insert into questions ("`+strings.Join(names, `", "`)+`") select `+strings.Join(exprs, ", ")+
		` from questions where id = ? returning id`, args...)
	if err != nil {
		return err
	}
	for _, child := range []string{"question_options", "cq_parts", "question_sources", "question_translations"} {
		if err := copyChildren(ctx, child, id, rows[0]); err != nil {
			return err
		}
	}

	return nil
}

func copyChildren(ctx context.Context, table string, from, to int64) error {
	cols, err := columnsOf(ctx, table)
	if err != nil {
		return err
	}
	exprs := make([]string, len(cols))
	for i, c := range cols {
		exprs[i] = `"` + c + `"`
		switch c {
		case "question_id":
			exprs[i] = "?"
		case "paper_item":
			// A paper's item belongs to one question, so a copy keeps the paper but not its place on it.
			exprs[i] = "null"
		}
	}

	_, err = db.Exec(ctx, `insert into `+table+` ("`+strings.Join(cols, `", "`)+`") select `+strings.Join(exprs, ", ")+
		` from `+table+` where question_id = ? order by id`, to, from)

	return err
}

// columnsOf lists a table's own columns, without its id and any generated column.
func columnsOf(ctx context.Context, table string) ([]string, error) {
	return db.Select[string](ctx, `select column_name from information_schema.columns
		where table_schema = current_schema() and table_name = ? and column_name <> 'id' and is_generated = 'NEVER'
		and is_identity = 'NO' order by ordinal_position`, table)
}

func banglaDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '০' + (r - '0')
		}
		return r
	}, s)
}

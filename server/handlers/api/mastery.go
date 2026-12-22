package api

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type chapterLevel struct {
	Subject string  `json:"subject"`
	Chapter int     `json:"chapter"`
	Level   int     `json:"level"`
	Score   float64 `json:"score"`
}

// Mastery is the student's chapter map: the level of every chapter they have practised, by subject slug and chapter
// number as the packs name them, and the strong and mastered counts per subject.
func Mastery(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	chapters, err := db.Select[chapterLevel](r, `select s.slug as subject, coalesce(c.app_number, c.number) as chapter, m.level, m.score
		from mastery m join chapters c on c.id = m.chapter_id join subjects s on s.id = c.subject_id
		where m.user_id = ? and m.topic_id is null order by s.id, coalesce(c.app_number, c.number)`, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := actions.MasteryBySubject(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"levels": models.LevelNames, "chapters": chapters, "subjects": subjects})
}

// Routine is the student's group's papers still to come, the next first, for the app's countdown.
func Routine(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	papers, err := actions.Routine(r, user.TrackSlug())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"papers": papers})
}

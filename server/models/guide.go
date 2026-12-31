package models

import (
	"time"

	"go.laravel.com/db"
)

// AboutGuide is the guide that is about the site itself and shows at /about.
const AboutGuide = "about"

// Guide is a page anyone can read about an exam: its marks, its rules and how to prepare. Admins write it.
type Guide struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	TitleBn       string `json:"title_bn"`
	TitleEn       string `json:"title_en"`
	DescriptionBn string `json:"description_bn"`
	DescriptionEn string `json:"description_en"`
	// The bodies are written like the privacy policy: "## " starts a heading and "- " a bullet.
	BodyBn string `json:"body_bn"`
	BodyEn string `json:"body_en"`
	// Sources are where its facts come from.
	Sources db.JSON[[]GuideSource] `json:"sources"`
	// Practice is the page on this site where its questions are, such as /learn/jobs/job-bcs.
	Practice string `json:"practice"`
	// CheckedOn is the day someone last compared its facts with the sources.
	CheckedOn *time.Time `json:"checked_on"`
	Published bool       `json:"published"`
	Sort      int        `json:"sort"`
	// FileSum tells what the project last put in it, so that a deploy leaves a guide an admin changed alone. It is empty
	// for a guide an admin added.
	FileSum   string    `json:"file_sum"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GuideSource struct {
	Name string `json:"name"`
	Link string `json:"link"`
}

// Path is the guide's address.
func (g *Guide) Path() string {
	if g.Slug == AboutGuide {
		return "/about"
	}

	return "/guides/" + g.Slug
}

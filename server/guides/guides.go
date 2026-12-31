// Package guides holds the About page and the exam guides that come with the project. A deploy puts them in the
// database, and admins edit them there.
package guides

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"app/models"
)

//go:embed guides.json text/*.md
var files embed.FS

// checkedOn is when the facts in the files were last compared with their sources. Change it with them.
var checkedOn = time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)

// BuiltIn are the guides in the project's files, in the order they show.
func BuiltIn() ([]models.Guide, error) {
	list, err := files.ReadFile("guides.json")
	if err != nil {
		return nil, err
	}
	var all []models.Guide
	if err := json.Unmarshal(list, &all); err != nil {
		return nil, fmt.Errorf("read guides.json: %w", err)
	}
	for i := range all {
		g := &all[i]
		for language, body := range map[string]*string{"bn": &g.BodyBn, "en": &g.BodyEn} {
			text, err := files.ReadFile("text/" + g.Slug + "." + language + ".md")
			if err != nil {
				return nil, err
			}
			*body = strings.TrimSpace(string(text))
		}
		if g.Slug != models.AboutGuide {
			g.CheckedOn = &checkedOn
		}
		g.Published, g.Sort = true, i
		if g.FileSum, err = Sum(*g); err != nil {
			return nil, err
		}
	}

	return all, nil
}

// Sum changes when anything an admin can edit in the guide does.
func Sum(g models.Guide) (string, error) {
	day := ""
	if g.CheckedOn != nil {
		day = g.CheckedOn.Format(time.DateOnly)
	}
	text, err := json.Marshal([]any{
		g.Slug, g.TitleBn, g.TitleEn, g.DescriptionBn, g.DescriptionEn, g.BodyBn, g.BodyEn, g.Sources.V, g.Practice, day, g.Published, g.Sort,
	})
	sum := sha256.Sum256(text)

	return hex.EncodeToString(sum[:]), err
}

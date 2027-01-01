// Package legal holds the privacy policy and the terms of use. Each comes with a built-in text, which shows until an
// admin saves their own. A saved text is never changed again: the next save is a new row, so what the site promised at
// any time can still be read.
package legal

import (
	"context"
	_ "embed"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
)

const (
	Privacy = "privacy"
	Terms   = "terms"
)

var Pages = []string{Privacy, Terms}

// The built-in texts are written with {site} where the site's name goes. A heading's {#name} is the address links use.
var (
	//go:embed privacy.md
	privacy string
	//go:embed privacy.bn.md
	privacyBn string
	//go:embed terms.md
	terms string
	//go:embed terms.bn.md
	termsBn string
)

// builtInDay is when what the built-in texts say last changed. Change it with them, and keep both languages saying the same.
var builtInDay = time.Date(2026, time.December, 28, 0, 0, 0, 0, time.FixedZone("Asia/Dhaka", 6*60*60))

// Text is one version of a page. Bangla readers get the English text while BodyBn is empty.
type Text struct {
	BodyEn    string    `json:"body_en"`
	BodyBn    string    `json:"body_bn"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BuiltIn is the text the page came with.
func BuiltIn(page string) Text {
	en, bn := privacy, privacyBn
	if page == Terms {
		en, bn = terms, termsBn
	}

	return Text{BodyEn: strings.TrimSpace(en), BodyBn: strings.TrimSpace(bn), UpdatedAt: builtInDay}
}

// Current is the text everyone reads now.
func Current(ctx context.Context, page string) (Text, error) {
	saved, err := Saved(ctx, page, 1)
	if err != nil || len(saved) == 0 {
		return BuiltIn(page), err
	}

	return Text{BodyEn: saved[0].BodyEn, BodyBn: saved[0].BodyBn, UpdatedAt: saved[0].CreatedAt}, nil
}

// Saved lists the texts admins saved for a page, newest first, with who saved them.
func Saved(ctx context.Context, page string, most int) ([]models.LegalText, error) {
	return model.Query[models.LegalText]().With("user").WhereEq("page", page).OrderByDesc("id").Limit(most).Get(ctx)
}

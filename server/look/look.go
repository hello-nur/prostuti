// Package look is how the site looks to each person: light or dark, their panel color, the site's font, and the drawn
// picture on their profile.
package look

import (
	"slices"

	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

const (
	// Auto follows the light or dark setting of the person's phone or computer.
	Auto  = "auto"
	Light = "light"
	Dark  = "dark"
	// Cookie remembers a visitor's choice before they sign in.
	Cookie = "prostuti_theme"
)

var Themes = []string{Auto, Light, Dark}

const (
	// Green is Prostuti's own color, which everyone sees until they pick another.
	Green = "green"
	// StandardFont is Inter with Hind Siliguri, and Anek Bangla for headings.
	StandardFont = "standard"
)

// Colors are the panel colors a person can pick. Each is drawn in resources/css/app.css and named in ColorChoice.tsx.
var Colors = []string{Green, "blue", "purple", "pink", "orange", "gray"}

// Fonts are the fonts an admin can pick for the whole site, all with Bangla letters. Each is set in resources/css/app.css
// and named in the panel's Settings.tsx.
var Fonts = []string{StandardFont, "noto-sans", "baloo", "noto-serif"}

// Look is everything a page needs to draw itself for one person.
type Look struct {
	Theme string
	Color string
	Font  string
}

func Of(r *web.Request) Look {
	return Look{Theme: Theme(r), Color: Color(r), Font: Font(r)}
}

// Avatars are the pictures drawn in resources/js/components/AvatarArt.tsx. Students pick one instead of uploading a photo.
var Avatars = []string{"tiger", "owl", "panda", "elephant", "frog", "cat"}

// NoAvatar takes the drawn picture away again, back to the Google photo or first letter.
const NoAvatar = "none"

// Theme is the person's own choice, then this browser's, then the admin's default.
func Theme(r *web.Request) string {
	if user := models.CurrentUser(r); user != nil && user.Theme != nil {
		return *user.Theme
	}
	if chosen := r.CookieValue(Cookie); slices.Contains(Themes, chosen) {
		return chosen
	}
	if cfg, err := settings.Get(r); err == nil && slices.Contains(Themes, cfg.Portal.Theme) {
		return cfg.Portal.Theme
	}

	return Auto
}

// Color is the panel color the signed-in person picked. Visitors see Prostuti's green.
func Color(r *web.Request) string {
	if user := models.CurrentUser(r); user != nil && user.PanelColor != nil && slices.Contains(Colors, *user.PanelColor) {
		return *user.PanelColor
	}

	return Green
}

// Font is the admin's choice for everyone.
func Font(r *web.Request) string {
	if cfg, err := settings.Get(r); err == nil && slices.Contains(Fonts, cfg.Font) {
		return cfg.Font
	}

	return StandardFont
}

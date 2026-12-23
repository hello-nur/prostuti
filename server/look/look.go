// Package look is how the site looks to each person: light or dark, and the drawn picture on their profile.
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

package look

import (
	"context"
	"fmt"

	"app/catalog"
	"app/settings"
)

// Brand is the site's name, pictures and details as pages show them, with the addresses of the pictures. A picture's
// address is empty while the site uses the one it came with.
type Brand struct {
	settings.Website
	// Letters are drawn where there is no logo.
	Letters     string `json:"letters"`
	LogoURL     string `json:"logo_url"`
	LogoDarkURL string `json:"logo_dark_url"`
	// IconURL is the browser tab's icon.
	IconURL string `json:"icon_url"`
	// PhoneIconURL is the icon on a phone's home screen.
	PhoneIconURL string `json:"phone_icon_url"`
}

// The icons the site came with, by the size they are asked for in.
var builtInIcons = map[string]string{
	"192": "/icons/icon-192.png", "512": "/icons/icon-512.png", "maskable": "/icons/icon-maskable-512.png",
}

func BrandOf(ctx context.Context, site settings.Website) Brand {
	link := linker(ctx)

	return Brand{
		Website: site, Letters: site.Letters(),
		LogoURL: link(site.Logo), LogoDarkURL: link(site.LogoDark),
		IconURL: iconURL(link, site, "48"), PhoneIconURL: iconURL(link, site, "180"),
	}
}

// Icon is the address of the site's icon as "192", "512" or "maskable".
func Icon(ctx context.Context, site settings.Website, size string) string {
	if site.Icon == "" {
		return builtInIcons[size]
	}

	return iconURL(linker(ctx), site, size)
}

func iconURL(link func(string) string, site settings.Website, size string) string {
	if site.Icon == "" {
		return ""
	}

	return link(fmt.Sprintf("%s-%s.png", site.Icon, size))
}

func linker(ctx context.Context) func(string) string {
	media := catalog.MediaLinker(ctx)

	return func(path string) string {
		if link := media(&path); link != nil {
			return *link
		}

		return ""
	}
}

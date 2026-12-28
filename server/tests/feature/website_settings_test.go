package feature_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// picture is a PNG with a red box of w by h inside a transparent edge.
func picture(t *testing.T, field string, w, h, edge int) webtest.File {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w+2*edge, h+2*edge))
	for y := edge; y < h+edge; y++ {
		for x := edge; x < w+edge; x++ {
			img.Set(x, y, color.NRGBA{200, 20, 20, 255})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: field + ".png", Content: out.Bytes()}
}

func websiteForm(more url.Values) url.Values {
	form := url.Values{"name_en": {"Shikhon"}, "name_bn": {"শিখন"}, "tagline_en": {"Learn every day."}, "tagline_bn": {"প্রতিদিন শেখো।"}, "show_name": {"1"}}
	for k, v := range more {
		form[k] = v
	}

	return form
}

func TestOnlyASuperAdminChangesTheWebsitesNameAndLogo(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)

	client.ActingAs(&owner).Get("/admin/website").AssertOK().AssertInertia("Admin/Website").AssertProp("website.name_en", "Prostuti").AssertProp("website.letters", "প্র")
	for _, user := range []*models.User{&admin, &student} {
		client.ActingAs(user).Get("/admin/website").AssertForbidden()
		client.ActingAs(user).From("/dashboard").Post("/admin/website", websiteForm(nil)).AssertForbidden()
	}
}

func TestTheWebsitesNewNameShowsEverywhere(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	client.Get("/manifest.json").AssertOK().AssertJSONPath("name", "Prostuti · প্রস্তুতি").AssertJSONPath("icons.0.src", "/icons/icon-192.png")

	as := client.ActingAs(&owner).From("/admin/website")
	as.Post("/admin/website", websiteForm(url.Values{"address": {"Dhaka"}, "facebook": {"https://www.facebook.com/shikhon"}})).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.website_updated", "user_id": owner.ID})

	visitor := client.NewBrowser()
	visitor.Get("/login").AssertOK().AssertProp("brand.name_en", "Shikhon").AssertProp("brand.letters", "শ").AssertSee(`data-name-en="Shikhon"`).AssertSee(`data-name-bn="শিখন"`)
	learn := visitor.Get("/learn").AssertOK().AssertSee("প্রতিদিন শেখো।").AssertSee("https://www.facebook.com/shikhon").AssertSee("· Shikhon</title>")
	if strings.Contains(learn.Body, "Prostuti") {
		t.Error("the old name is still on /learn")
	}
	visitor.Get("/manifest.json").AssertOK().AssertJSONPath("name", "Shikhon · শিখন").AssertJSONPath("short_name", "Shikhon")
	visitor.Get("/api/v1/version").AssertOK().AssertJSONPath("app", "prostuti").AssertJSONPath("brand.name_bn", "শিখন")

	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cfg.OTPMessage, "Your Shikhon code") || !strings.HasPrefix(cfg.Parents.SMSBn, "শিখন: ") {
		t.Error(cfg.OTPMessage, cfg.Parents.SMSBn)
	}

	// Saving another settings page keeps the name.
	form := settings.Defaults()
	form.StaffTwoFactor = false
	client.ActingAs(&owner).From("/admin/settings").PutJSON("/admin/settings", form)
	visitor.Get("/login").AssertProp("brand.name_en", "Shikhon")
}

func TestTheWebsitesDetailsAreChecked(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&owner).From("/admin/website")

	for field, value := range map[string]string{
		"name_en": "", "name_bn": "<b>x</b>", "facebook": "javascript:alert(1)", "youtube": "http://youtube.com/x", "tagline_en": strings.Repeat("a", 161),
	} {
		as.Post("/admin/website", websiteForm(url.Values{field: {value}})).AssertRedirectBackWithErrors(field)
	}
	svg := webtest.File{Field: "logo_file", Name: "logo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}
	as.Upload("/admin/website", websiteForm(nil), svg).AssertRedirectBackWithErrors("logo_file")
	as.Upload("/admin/website", websiteForm(nil), picture(t, "icon_file", 100, 100, 0)).AssertRedirectBackWithErrors("icon_file")
	as.Upload("/admin/website", websiteForm(nil), picture(t, "icon_file", 600, 300, 0)).AssertRedirectBackWithErrors("icon_file")
	client.Get("/manifest.json").AssertJSONPath("short_name", "Prostuti")
}

func TestTheUploadedLogoAndIconAreUsed(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	as := client.ActingAs(&owner).From("/admin/website")
	size := func(path string) image.Point {
		t.Helper()
		data, err := storage.Use("public").Get(client.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		about, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}

		return image.Pt(about.Width, about.Height)
	}
	saved := func() settings.Website {
		t.Helper()
		cfg, err := settings.Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return cfg.Website
	}

	as.Upload("/admin/website", websiteForm(nil), picture(t, "logo_file", 1200, 400, 300), picture(t, "icon_file", 512, 512, 0)).AssertRedirectBackWithoutErrors()
	site := saved()
	if got := size(site.Logo); got != image.Pt(600, 200) {
		t.Errorf("the logo is %v", got)
	}
	for name, want := range map[string]int{"48": 48, "180": 180, "192": 192, "512": 512, "maskable": 512} {
		if got := size(site.Icon + "-" + name + ".png"); got != image.Pt(want, want) {
			t.Errorf("icon %s is %v", name, got)
		}
	}
	client.NewBrowser().Get("/learn").AssertOK().AssertSee(site.Logo).AssertSee(site.Icon + "-48.png").AssertSee(site.Icon + "-180.png")
	client.NewBrowser().Get("/login").AssertOK().AssertSee(site.Icon + "-48.png")
	var manifest struct{ Icons []struct{ Src string } }
	if err := json.Unmarshal([]byte(client.Get("/manifest.json").Body), &manifest); err != nil || !strings.HasSuffix(manifest.Icons[2].Src, site.Icon+"-maskable.png") {
		t.Error(err, manifest)
	}

	// Saving without files keeps them, and Remove takes one away.
	as.Post("/admin/website", websiteForm(url.Values{"remove[0]": {"icon"}})).AssertRedirectBackWithoutErrors()
	if now := saved(); now.Logo != site.Logo || now.Icon != "" {
		t.Error(now)
	}
	client.NewBrowser().Get("/login").AssertOK().AssertSee(`href="/favicon.ico"`)
}

func TestStaffChangeTheirOwnDetails(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	other := client.Create(factories.Student)
	student := client.Create(factories.Student)
	as := client.ActingAs(&reviewer).From("/admin/account")

	client.ActingAs(&student).Get("/admin/account").AssertForbidden()
	as.Get("/admin/account").AssertOK().AssertInertia("Admin/Account").AssertProp("email.locked", false)
	as.Put("/admin/account", url.Values{"name": {"Mita Rahman"}, "avatar_icon": {"owl"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": reviewer.ID, "name": "Mita Rahman", "avatar_icon": "owl"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "account.updated", "user_id": reviewer.ID})
	as.Put("/admin/account", url.Values{"name": {""}, "avatar_icon": {"dragon"}}).AssertRedirectBackWithErrors("name", "avatar_icon")

	email := func(address, password string) url.Values {
		return url.Values{"email": {address}, "current_password": {password}}
	}
	as.Put("/admin/account/email", email("mita@example.com", "wrong")).AssertRedirectBackWithErrors("current_password")
	as.Put("/admin/account/email", email(*other.Email, "password")).AssertRedirectBackWithErrors("email")
	// The owner's address makes whoever holds it Super admin.
	as.Put("/admin/account/email", email("OWNER@prostuti.test", "password")).AssertRedirectBackWithErrors("email")
	as.Put("/admin/account/email", email("Mita@example.com", "password")).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": reviewer.ID, "email": "mita@example.com", "email_verified_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "account.email_changed", "user_id": reviewer.ID})

	as.Post("/admin/account/phone", url.Values{"phone": {"01712345678"}, "current_password": {"password"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": reviewer.ID, "phone": "+8801712345678"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "account.phone_changed", "user_id": reviewer.ID})
	client.NewBrowser().From("/staff/login").Post("/staff/login", url.Values{"email": {"mita@example.com"}, "password": {"password"}}).AssertRedirect("/admin")
}

func TestTheOwnersEmailStaysAsTheServerSaysIt(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	address := "owner@prostuti.test"
	owner.Email = &address

	client.ActingAs(&owner).Get("/admin/account").AssertOK().AssertProp("email.locked", true)
	client.ActingAs(&owner).From("/admin/account").Put("/admin/account/email", url.Values{"email": {"new@example.com"}, "current_password": {"password"}}).AssertRedirectBackWithErrors("email")
}

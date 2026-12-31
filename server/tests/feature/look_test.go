package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/smstest"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestAStudentChoosesLightOrDark(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.SuperAdmin)

	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("theme", "auto").AssertSee(`data-theme="auto"`)

	// The admin sets what people who have not chosen see.
	form := settings.DefaultPortal()
	form.Theme = "light"
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form)
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("theme", "light")
	form.Theme = "pink"
	client.ActingAs(&admin).From("/admin/student-portal").PutJSON("/admin/student-portal", form).AssertUnprocessable()

	client.ActingAs(&student).From("/profile").Put("/theme", url.Values{"theme": {"dark"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "theme": "dark"})
	dark := "dark"
	student.Theme = &dark
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("theme", "dark").AssertSee(`data-theme="dark"`)
	client.ActingAs(&student).Get("/learn").AssertOK().AssertSee(`data-theme="dark"`)
	client.ActingAs(&student).From("/profile").Put("/theme", url.Values{"theme": {"pink"}}).AssertRedirectBackWithErrors("theme")
}

func TestAVisitorsThemeIsKeptInTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Put("/theme", url.Values{"theme": {"dark"}}).AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertProp("theme", "dark")
}

func TestStudentsTeachersAndAdminsEachPickTheirPanelColor(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))
	admin := client.Create(factories.SuperAdmin)
	color := func(c string) url.Values { return url.Values{"color": {c}} }

	client.From("/login").Put("/panel-color", color("blue")).AssertRedirect("/login")
	for _, person := range []struct {
		user        *models.User
		home, color string
	}{{&student, "/dashboard", "blue"}, {&teacher, "/teacher", "purple"}, {&admin, "/admin", "orange"}} {
		client.ActingAs(person.user).Get(person.home).AssertOK().AssertProp("panelColor", "green").AssertSee(`data-color="green"`)
		client.ActingAs(person.user).From(person.home).Put("/panel-color", color("plaid")).AssertRedirectBackWithErrors("color")
		client.ActingAs(person.user).From(person.home).Put("/panel-color", color(person.color)).AssertRedirect(person.home)
		client.AssertDatabaseHas("users", db.Values{"id": person.user.ID, "panel_color": person.color})
		person.user.PanelColor = &person.color
		client.ActingAs(person.user).Get(person.home).AssertOK().AssertProp("panelColor", person.color).AssertSee(`data-color="` + person.color + `"`)
	}
	client.ActingAs(&student).Get("/learn").AssertOK().AssertSee(`data-color="blue"`)
	client.NewBrowser().Get("/login").AssertOK().AssertProp("panelColor", "green")
}

func TestOnlyAnAdminChangesTheSiteFont(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	teacher := client.Create(factories.Staff(models.Teacher))
	admin := client.Create(factories.SuperAdmin)
	form := settings.Defaults()
	form.StaffTwoFactor = false
	form.Font = "baloo"

	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("siteFont", "standard")
	client.ActingAs(&student).From("/dashboard").PutJSON("/admin/settings", form).AssertForbidden()
	client.ActingAs(&teacher).From("/teacher").PutJSON("/admin/settings", form).AssertForbidden()

	client.ActingAs(&admin).From("/admin/settings").PutJSON("/admin/settings", form)
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("siteFont", "baloo").AssertSee(`data-font="baloo"`)
	client.NewBrowser().Get("/learn").AssertOK().AssertSee(`data-font="baloo"`)

	form.Font = "comic-sans"
	client.ActingAs(&admin).From("/admin/settings").PutJSON("/admin/settings", form).AssertUnprocessable()
}

func TestAStudentPicksADrawnPicture(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).From("/profile")

	as.Put("/profile", url.Values{"name": {"Rafi"}, "avatar_icon": {"tiger"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "avatar_icon": "tiger"})
	tiger := "tiger"
	student.AvatarIcon = &tiger
	client.ActingAs(&student).Get("/profile").AssertOK().AssertProp("auth.user.avatar_icon", "tiger")

	// Saving without a picture keeps it, none clears it, and only the drawn ones are allowed.
	as.Put("/profile", url.Values{"name": {"Rafi"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "avatar_icon": "tiger"})
	as.Put("/profile", url.Values{"name": {"Rafi"}, "avatar_icon": {"https://example.com/me.jpg"}}).AssertRedirectBackWithErrors("avatar_icon")
	as.Put("/profile", url.Values{"name": {"Rafi"}, "avatar_icon": {"none"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "avatar_icon": nil})
}

func TestStudentsChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	client.From("/register").Post("/register", signUp("01712345678")).AssertRedirect("/dashboard")
	client.Get("/profile/class").AssertOK()

	change := func(current, next, again string) url.Values {
		return url.Values{"current_password": {current}, "password": {next}, "password_confirmation": {again}}
	}
	client.From("/profile").Put("/profile/password", change("wrong-pass", "brand-new-pass", "brand-new-pass")).AssertRedirectBackWithErrors("current_password")
	client.From("/profile").Put("/profile/password", change("secret-pass", "short", "short")).AssertRedirectBackWithErrors("password")
	client.From("/profile").Put("/profile/password", change("secret-pass", "brand-new-pass", "another-pass")).AssertRedirectBackWithErrors("password")
	client.From("/profile").Put("/profile/password", change("secret-pass", "brand-new-pass", "brand-new-pass")).AssertRedirect("/profile")

	client.NewBrowser().From("/login").Post("/login", url.Values{"login": {"01712345678"}, "password": {"brand-new-pass"}}).AssertRedirect("/dashboard")

	// Staff keep their own page, which asks for a longer password.
	staff := client.Create(factories.Staff(models.Teacher))
	client.NewBrowser().ActingAs(&staff).Put("/profile/password", change("password", "tiny-pass", "tiny-pass")).AssertRedirect("/password")
}

func TestANewNumberIsSavedOnlyWithItsCode(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)
	client.From("/register").Post("/register", signUp("01712345678")).AssertRedirect("/dashboard")
	client.Create(factories.Student, func(u *models.User) { u.Phone = new("+8801612345678") })
	changeSettings(t, client, func(s *settings.Settings) { s.PhoneLogin = true })

	ask := func(phone, password string) url.Values {
		return url.Values{"phone": {phone}, "current_password": {password}}
	}
	as := client.From("/profile")
	as.Post("/profile/phone", ask("01812345678", "wrong-pass")).AssertRedirectBackWithErrors("current_password")
	as.Post("/profile/phone", ask("0171", "secret-pass")).AssertRedirectBackWithErrors("phone")
	as.Post("/profile/phone", ask("01612345678", "secret-pass")).AssertRedirectBackWithErrors("phone")
	texts.AssertSentTimes(0)

	// A code with no number waiting changes nothing.
	as.Put("/profile/phone", url.Values{"code": {"123456"}}).AssertRedirectBackWithErrors("code")

	as.Post("/profile/phone", ask("01812345678", "secret-pass")).AssertRedirectBackWithoutErrors()
	texts.AssertSentTimes(1)
	client.AssertDatabaseHas("users", db.Values{"phone": "+8801712345678"})
	client.AssertDatabaseMissing("users", db.Values{"phone": "+8801812345678"})

	as.Put("/profile/phone", url.Values{"code": {"000000"}}).AssertRedirectBackWithErrors("code")
	as.Put("/profile/phone", url.Values{"code": {lastCode(t, texts)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"phone": "+8801812345678"})
	client.AssertDatabaseMissing("users", db.Values{"phone": "+8801812345678", "phone_verified_at": nil})
	client.AssertDatabaseMissing("users", db.Values{"phone": "+8801712345678"})
}

func TestWithoutTextsANewNumberNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	changeSettings(t, client, func(s *settings.Settings) { s.SMSVerify, s.PhoneLogin = false, false })
	client.From("/register").Post("/register", signUp("01712345678")).AssertRedirect("/dashboard")

	as := client.From("/profile")
	as.Post("/profile/phone", url.Values{"phone": {"01812345678"}}).AssertRedirectBackWithErrors("current_password")
	as.Post("/profile/phone", url.Values{"phone": {"01812345678"}, "current_password": {"secret-pass"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"phone": "+8801812345678", "phone_verified_at": nil})
}

func TestHomeShowsTheRaceOfAFullLeague(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	changeSettings(t, client, func(s *settings.Settings) { s.StaffTwoFactor = false; s.Portal.LeagueMin = 4 })
	students := make([]models.User, 4)
	for i := range students {
		students[i] = client.Create(studentFrom("ssc-science", "Dhaka"))
	}
	for i := range 3 {
		earn(t, ctx, students[i].ID, 30-10*i, fmt.Sprint("t", i))
	}

	client.ActingAs(&students[0]).Get("/dashboard").AssertOK().AssertProp("race.board", "national").AssertProp("race.top", []any{})
	// Looking does not join a student who has not earned XP this week.
	client.ActingAs(&students[3]).Get("/dashboard").AssertOK().AssertProp("race.mine", nil)
	client.AssertDatabaseMissing("league_members", db.Values{"user_id": students[3].ID})

	earn(t, ctx, students[3].ID, 5, "t3")
	client.ActingAs(&students[3]).Get("/dashboard").AssertOK().AssertProp("race.board", "league").
		AssertProp("race.top.2.rank", float64(3)).
		AssertProp("race.top.0.name", students[0].Name).AssertProp("race.top.0.points", float64(30)).
		AssertProp("race.mine.rank", float64(4)).
		AssertProp("race.next.rank", float64(3)).AssertProp("race.next.gap", float64(6))
}

func TestSignedInStudentsKeepTheirMenuOnTheLearnAndCircularPages(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	for _, path := range []string{"/learn", "/learn/ssc/ssc-science/ssc_phy/1", "/circulars"} {
		client.ActingAs(&student).Get(path).AssertOK().AssertInertia("Learn").AssertProp("auth.user.name", student.Name)
	}
}

// The study pages are drawn by the server, so their header and footer are written twice. This fails when only one changes.
func TestVisitorsSeeTheSameMenuOnTheStudyPagesAsOnTheRestOfTheSite(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, nil)
	chrome, err := os.ReadFile("../../resources/js/components/SiteChrome.tsx")
	if err != nil {
		t.Fatal(err)
	}
	signedIn := []string{"/dashboard", "/profile"}
	want := map[string]bool{}
	for _, m := range regexp.MustCompile(`href(?:=|: )["'](/[^"']*)["']`).FindAllStringSubmatch(string(chrome), -1) {
		want[m[1]] = !slices.Contains(signedIn, m[1])
	}
	if len(want) < 10 {
		t.Fatalf("found only %d links in SiteChrome.tsx", len(want))
	}

	for _, path := range []string{"/learn", "/circulars", "/for-parents", "/"} {
		body := client.NewBrowser().Get(path).AssertOK().Body
		header, rest, _ := strings.Cut(body, "</header>")
		_, footer, _ := strings.Cut(rest, "<footer")
		found := map[string]bool{}
		for _, m := range regexp.MustCompile(`<a href="(/[^"]*)"`).FindAllStringSubmatch(header+footer, -1) {
			found[m[1]] = true
		}
		for href, visitor := range want {
			if visitor != found[href] {
				t.Errorf("%s: link %s shown is %v, want %v", path, href, found[href], visitor)
			}
		}
		for href := range found {
			if !want[href] {
				t.Errorf("%s: link %s is not in SiteChrome.tsx", path, href)
			}
		}
	}
}

func TestVisitorsChangeTheLanguageOfTheMenuOnTheStudyPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/learn").AssertOK().AssertSee("অভিভাবকদের জন্য").AssertSee(`<header lang="bn"`)
	client.From("/learn").Post("/language", url.Values{"_method": {"PUT"}, "language": {"en"}}).AssertRedirect("/learn")
	client.Get("/learn").AssertOK().AssertSee("For parents").AssertSee(`<header lang="en"`)
}

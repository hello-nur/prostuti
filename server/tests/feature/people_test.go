package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func named(name string) *factory.Factory[models.User] {
	return factories.Student.State(func(_ *factory.Faker, u *models.User) { u.Name = name })
}

func TestStudentsFindOthersByNameAndSchoolAndAskToBeFriends(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	school := models.School{NameEn: "Rajuk Uttara Model College", NameBn: "রাজউক উত্তরা মডেল কলেজ", District: "Dhaka"}
	if err := model.Create(ctx, &school); err != nil {
		t.Fatal(err)
	}
	me := client.Create(named("Nadia Islam"))
	rafi := client.Create(named("Rafi Hasan"))
	mitu := client.Create(named("Mitu Akter"))
	hidden := client.Create(named("Hidden Rahman"))
	child := client.Create(studentOf("primary", "class-5"))
	for _, u := range []models.User{rafi, hidden, child} {
		if _, err := db.Table("students").WhereEq("user_id", u.ID).Update(ctx, db.Values{"school_id": school.ID}); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&hidden).From("/friends").Put("/friend-settings", url.Values{"listed": {"0"}}).AssertRedirectBackWithoutErrors()
	find := func(q string) []int64 {
		ids := []int64{}
		for _, p := range client.ActingAs(&me).Get("/friends?q=" + url.QueryEscape(q)).AssertOK().Prop[[]actions.Person]("people") {
			ids = append(ids, p.UserID)
		}
		slices.Sort(ids)

		return ids
	}

	for q, want := range map[string][]int64{
		"": {rafi.ID, mitu.ID}, "rafi": {rafi.ID}, "uttara model": {rafi.ID}, "উত্তরা": {rafi.ID}, "Hidden": {}, "%": {},
	} {
		if got := find(q); !slices.Equal(got, want) {
			t.Fatalf("searching %q: want %v, got %v", q, want, got)
		}
	}

	// Someone who just opened a page is online and comes first; after a few minutes they are not.
	client.ActingAs(&mitu).Get("/friends").AssertOK()
	client.ActingAs(&me).Get("/friends").AssertProp("people.0.user_id", mitu.ID).AssertProp("people.0.online", true).AssertProp("people.1.online", false)
	client.Travel(actions.OnlineFor * 2)
	page := client.ActingAs(&me).Get("/friends").AssertProp("people.0.online", false)
	if strings.Contains(page.Body, *mitu.Email) {
		t.Fatal("want no email address in the list")
	}

	ask := func(u models.User) url.Values { return url.Values{"user_id": {id(u.ID)}} }
	for _, u := range []models.User{hidden, child, me} {
		client.ActingAs(&me).From("/friends").Post("/friends", ask(u)).AssertRedirectBackWithErrors("user_id")
	}
	client.ActingAs(&me).From("/friends").Post("/friends", ask(rafi)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&me).Get("/friends?q=rafi").AssertProp("people.0.asked", true)
	client.ActingAs(&rafi).Get("/friends").AssertProp("requests.0.user_id", me.ID)

	// A request can be taken back while it waits, and sent again.
	client.ActingAs(&rafi).From("/friends").Delete("/friend-requests/" + id(me.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&me).Get("/friends?q=rafi").AssertProp("sent.0.user_id", rafi.ID)
	client.ActingAs(&me).From("/friends").Delete("/friend-requests/" + id(rafi.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&me).Get("/friends?q=rafi").AssertProp("people.0.asked", false).AssertPropMissing("sent.0")
	client.ActingAs(&rafi).Get("/friends").AssertPropMissing("requests.0")
	client.ActingAs(&me).From("/friends").Post("/friends", ask(rafi)).AssertRedirectBackWithoutErrors()

	// After a report the two no longer find each other, by the list or by code.
	client.ActingAs(&mitu).From("/friends").Post("/users/"+id(me.ID)+"/reports", url.Values{"place": {"friends"}}).AssertRedirectBackWithoutErrors()
	if got := find("mitu"); len(got) != 0 {
		t.Fatalf("want nobody after a report, got %v", got)
	}
	code, _ := actions.FriendCode(ctx, mitu.ID)
	client.ActingAs(&me).From("/friends").Post("/friends", url.Values{"code": {code}}).AssertRedirectBackWithErrors("code")

	// The app searches the same list, and staff can turn it off.
	app := tokenBrowser(t, client, &me)
	app.GetJSON("/api/v1/friends?q=uttara").AssertOK().AssertJSONCount("people", 1).AssertJSONPath("people.0.school_en", school.NameEn)
	cfg, _ := settings.Get(ctx)
	cfg.Battles.StudentList = false
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	app.GetJSON("/api/v1/friends").AssertOK().AssertJSONCount("people", 0).AssertJSONPath("student_list", false)

	// Cancelling a request the other student has just accepted leaves the friendship alone.
	client.ActingAs(&rafi).From("/friends").Post("/friends", ask(me)).AssertRedirectBackWithoutErrors()
	app.DeleteJSON("/api/v1/friend-requests/"+id(rafi.ID)).AssertOK().AssertJSONPath("cancelled", false)
	client.ActingAs(&me).From("/friends").Delete("/friend-requests/" + id(rafi.ID)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&me).Get("/friends").AssertProp("friends.0.user_id", rafi.ID)
}

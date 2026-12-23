package feature_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// dhakaTime is a moment given in Bangladesh time.
func dhakaTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, actions.Dhaka).UTC()
}

func studentFrom(track, district string) *factory.Factory[models.User] {
	return factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track, s.District = new(strings.SplitN(track, "-", 2)[0]), new(track), new(district)
	}))
}

func messagesOf(t *testing.T, client *laraveltest.Client, userID int64) []models.InboxMessage {
	t.Helper()
	list, err := model.Query[models.InboxMessage]().WhereEq("user_id", userID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return list
}

func tick(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := actions.NotificationsTick(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestCampaignsReachTheirAudienceAndRespectEachStudentsChoices(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 13, 12, 0))
	emails := mailtest.New(client)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	dhaka := client.Create(studentFrom("ssc-science", "Dhaka"))
	sylhet := client.Create(studentFrom("ssc-science", "Sylhet"))
	business := client.Create(studentFrom("ssc-business", "Dhaka"))
	quiet := client.Create(studentFrom("ssc-science", "Dhaka"))

	// One student turned news off.
	client.ActingAs(&quiet).From("/inbox").Put("/notification-prefs", url.Values{
		"reminder_time": {"20:00"}, "reminders": {"true"}, "news": {"false"}, "social": {"true"}, "classes": {"true"}, "push": {"true"}, "email": {"true"},
	}).AssertRedirectBackWithoutErrors()

	campaign := url.Values{"title_en": {"Model test on Friday"}, "title_bn": {"শুক্রবার মডেল টেস্ট"}, "body_en": {"Join at 10am."},
		"body_bn": {"সকাল ১০টায় যোগ দাও।"}, "url": {"/exams"}, "audience[tracks][]": {"ssc-science"}, "audience[districts][]": {"Dhaka"}}
	client.ActingAs(&reviewer).From("/admin/campaigns").Post("/admin/campaigns", campaign).AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/campaigns")
	as.PostJSON("/admin/campaigns/audience", map[string]any{
		"title_en": "x", "title_bn": "x", "body_en": "x", "body_bn": "x", "audience": map[string]any{"tracks": []string{"ssc-science"}, "districts": []string{"Dhaka"}},
	}).AssertOK().AssertJSONPath("students", 2)
	as.Post("/admin/campaigns", url.Values{"title_en": {"x"}, "title_bn": {"x"}, "body_en": {"x"}, "body_bn": {"x"}, "audience[districts][]": {"Atlantis"}}).
		AssertRedirectBackWithErrors("audience.districts.0")
	as.Post("/admin/campaigns", campaign).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "campaign.created", "user_id": admin.ID})

	tick(t, client)
	if got := messagesOf(t, client, dhaka.ID); len(got) != 1 || got[0].TitleEn != "Model test on Friday" || got[0].DeliveredAt == nil {
		t.Fatalf("want the Dhaka science student to get the campaign, got %+v", got)
	}
	for _, u := range []models.User{sylhet, business, quiet} {
		if got := messagesOf(t, client, u.ID); len(got) != 0 {
			t.Fatalf("want no message for %s, got %d", u.Name, len(got))
		}
	}
	client.AssertDatabaseHas("campaigns", db.Values{"title_en": "Model test on Friday", "recipients": 1})
	emails.AssertQueuedTimes[actions.InboxEmail](1)

	// The inbox shows it, and opening it counts it read; the app reads the same list.
	client.ActingAs(&dhaka).Get("/dashboard").AssertProp("auth.user.unread_inbox", 1)
	tokenBrowser(t, client, &dhaka).GetJSON("/api/v1/inbox").AssertOK().AssertJSONPath("messages.0.title_bn", "শুক্রবার মডেল টেস্ট").AssertJSONPath("unread", 1)
	client.ActingAs(&dhaka).Get("/inbox").AssertOK().AssertInertia("Inbox").AssertProp("messages.data.0.url", "/exams")
	client.ActingAs(&dhaka).Get("/inbox/" + id(messagesOf(t, client, dhaka.ID)[0].ID)).AssertRedirect("/exams")
	client.ActingAs(&dhaka).Get("/dashboard").AssertProp("auth.user.unread_inbox", 0)

	// The email's link turns emails off, and only emails.
	link, err := urls.SignedRoute(client.Context(), "notifications.unsubscribe", "user", dhaka.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(strings.Replace(link, "signature=", "signature=x", 1)).AssertForbidden()
	client.Get(link).AssertOK()
	client.AssertDatabaseHas("notification_prefs", db.Values{"user_id": dhaka.ID, "email": false, "news": true})
	as.Post("/admin/campaigns", campaign).AssertRedirectBackWithoutErrors()
	tick(t, client)
	if got := messagesOf(t, client, dhaka.ID); len(got) != 2 {
		t.Fatalf("want the second campaign in the inbox, got %d", len(got))
	}
	emails.AssertQueuedTimes[actions.InboxEmail](1)
}

func firebaseAccount(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "prostuti-test", "client_email": "push@prostuti-test.iam.gserviceaccount.com",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), "token_uri": "https://oauth2.googleapis.com/token",
	})

	return string(raw)
}

func TestQuietHoursHoldPushMessagesUntilMorning(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/notifications").Put("/admin/notifications", url.Values{
		"quiet_start": {"22:00"}, "quiet_end": {"07:00"}, "reminder_time": {"19:00"}, "stop_after_days": {"14"},
		"reminders[0][en]": {"Ready when you are."}, "reminders[0][bn]": {"তুমি প্রস্তুত হলেই শুরু।"},
		"firebase_account": {firebaseAccount(t)}, "firebase_app_id": {"1:123:android:abc"}, "firebase_api_key": {"AIza-test"}, "firebase_sender_id": {"123"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.notifications_updated", "user_id": admin.ID})
	client.ActingAs(&admin).Get("/admin/notifications").AssertOK().AssertProp("firebase_project", "prostuti-test").AssertProp("notifications.firebase_account", "")

	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	app := tokenBrowser(t, client, &student)
	app.GetJSON("/api/v1/push-config").AssertOK().AssertJSONPath("enabled", true).AssertJSONPath("project_id", "prostuti-test")
	app.PostJSON("/api/v1/push-subscriptions", map[string]string{"platform": "android", "token": "phone-token-1"}).AssertNoContent()

	fake := httpclienttest.New(client).
		Respond("oauth2.googleapis.com/*", httpclienttest.JSON(map[string]any{"access_token": "ya29.test", "expires_in": 3600})).
		Respond("fcm.googleapis.com/*", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]string{"name": "projects/prostuti-test/messages/1"}),
			// The second send finds the app uninstalled.
			httpclienttest.JSON(map[string]any{"error": map[string]string{"status": "NOT_FOUND"}}).WithStatus(404),
		))

	// A message at 11:30pm waits for 7am.
	client.TravelTo(dhakaTime(2027, 1, 13, 23, 30))
	if err := actions.Notify(ctx, []int64{student.ID}, actions.Note{Kind: models.NoteClasses, TitleEn: "New assignment", TitleBn: "নতুন অ্যাসাইনমেন্ট", BodyEn: "Due Friday", BodyBn: "শুক্রবার"}); err != nil {
		t.Fatal(err)
	}
	tick(t, client)
	got := messagesOf(t, client, student.ID)
	if len(got) != 1 || got[0].DeliveredAt != nil || !got[0].DeliverAt.Equal(dhakaTime(2027, 1, 14, 7, 0)) {
		t.Fatalf("want the push held until 7am, got %+v", got)
	}
	fake.AssertNotSent(func(r *httpclienttest.Request) bool { return strings.Contains(r.URL, "fcm.googleapis.com") })

	client.TravelTo(dhakaTime(2027, 1, 14, 7, 1))
	tick(t, client)
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body, _ := r.JSON[map[string]map[string]any]()
		return strings.HasSuffix(r.URL, "/projects/prostuti-test/messages:send") && r.HasHeader("Authorization", "Bearer ya29.test") &&
			body["message"]["token"] == "phone-token-1"
	})
	if got := messagesOf(t, client, student.ID); got[0].DeliveredAt == nil {
		t.Fatal("want the message delivered after quiet hours")
	}

	// A phone that uninstalled the app is forgotten.
	if err := actions.Notify(ctx, []int64{student.ID}, actions.Note{Kind: models.NoteSocial, TitleEn: "x", TitleBn: "x", BodyEn: "x", BodyBn: "x"}); err != nil {
		t.Fatal(err)
	}
	tick(t, client)
	client.AssertDatabaseMissing("push_subscriptions", db.Values{"endpoint": "phone-token-1"})
}

func TestDailyRemindersComeAtEachStudentsTimeAndStopWhenNotWanted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	yesterday := dhakaTime(2027, 1, 12, 18, 0)
	today := dhakaTime(2027, 1, 13, 10, 0)

	subscribed := func() models.User {
		u := client.Create(studentFrom("ssc-science", "Dhaka"))
		if err := actions.Subscribe(ctx, u.ID, "android", "token-"+u.Name+time.Now().String(), nil); err != nil {
			t.Fatal(err)
		}
		return u
	}
	regular, late, done, off, unplugged, gone := subscribed(), subscribed(), subscribed(), subscribed(), client.Create(studentFrom("ssc-science", "Dhaka")), subscribed()
	client.TravelTo(dhakaTime(2026, 12, 20, 18, 0))
	earn(t, ctx, gone.ID, 5, "long-ago")
	client.TravelTo(yesterday)
	for _, u := range []models.User{regular, late, done, off, unplugged} {
		earn(t, ctx, u.ID, 5, "yesterday")
	}
	client.TravelTo(today)
	earn(t, ctx, done.ID, 5, "today")
	tokenBrowser(t, client, &late).PutJSON("/api/v1/me/notifications", map[string]any{
		"reminder_time": "21:00", "reminders": true, "news": true, "social": true, "classes": true, "push": true, "email": true,
	}).AssertNoContent()
	tokenBrowser(t, client, &off).PutJSON("/api/v1/me/notifications", map[string]any{
		"reminder_time": "19:00", "reminders": false, "news": true, "social": true, "classes": true, "push": true, "email": true,
	}).AssertNoContent()
	tokenBrowser(t, client, &off).PutJSON("/api/v1/me/notifications", map[string]any{"reminder_time": "7pm"}).AssertUnprocessable()

	httpclienttest.New(client)
	reminded := func() map[int64]int {
		out := map[int64]int{}
		for _, u := range []models.User{regular, late, done, off, unplugged, gone} {
			for _, m := range messagesOf(t, client, u.ID) {
				if m.Kind == models.NoteReminder {
					out[u.ID]++
				}
			}
		}
		return out
	}

	client.TravelTo(dhakaTime(2027, 1, 13, 18, 59))
	tick(t, client)
	if got := reminded(); len(got) != 0 {
		t.Fatalf("want no reminder before 7pm, got %v", got)
	}
	client.TravelTo(dhakaTime(2027, 1, 13, 19, 1))
	tick(t, client)
	tick(t, client)
	if got := reminded(); len(got) != 1 || got[regular.ID] != 1 {
		t.Fatalf("want one reminder, for the student with the default time, got %v", got)
	}
	client.TravelTo(dhakaTime(2027, 1, 13, 21, 0))
	tick(t, client)
	if got := reminded(); len(got) != 2 || got[late.ID] != 1 || got[regular.ID] != 1 {
		t.Fatalf("want the 9pm student reminded too, once each, got %v", got)
	}
	words := settings.DefaultNotifications().Reminders
	if msg := messagesOf(t, client, regular.ID)[0]; msg.BodyEn != words[13%len(words)].En {
		t.Fatalf("want the day's wording from settings, got %q", msg.BodyEn)
	}
}

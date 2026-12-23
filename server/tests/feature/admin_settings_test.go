package feature_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"app/database/factories"
	"app/settings"
	"app/tests"
)

// Question pools, the student menu, parents, IELTS and more are kept with the settings but have their own pages.
func TestSavingSettingsKeepsWhatOtherPagesManage(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	changeSettings(t, client, func(s *settings.Settings) {
		s.StaffTwoFactor = false
		s.Pool.Subjects = []string{"ssc_phy"}
		s.Board.QuestionsPerDay = 7
	})
	read := func() map[string]any {
		s, err := settings.Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]any{}
		if err := json.Unmarshal(body, &values); err != nil {
			t.Fatal(err)
		}
		return values
	}

	before := read()
	client.ActingAs(&admin).From("/admin/settings").
		Put("/admin/settings", settingsForm(map[string]string{"support_phone": "01712345678"})).
		AssertRedirectBackWithoutErrors()
	after := read()

	if after["support_phone"] != "01712345678" {
		t.Fatalf("the page's own field was not saved: %v", after["support_phone"])
	}
	for _, key := range []string{
		"study", "app", "public", "community", "leagues", "notifications", "cq_marking", "pool", "ielts_per_day",
		"speaking_per_day", "speaking_seconds", "transcribe_model", "ielts_for_all", "portal", "parents", "board",
		"adaptive", "snap_per_day", "ai_taka_per_million", "sms_taka", "server_taka_per_month",
	} {
		if before[key] == nil || !reflect.DeepEqual(before[key], after[key]) {
			t.Errorf("saving Settings changed %s from %v to %v", key, before[key], after[key])
		}
	}
}

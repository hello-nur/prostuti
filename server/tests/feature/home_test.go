package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheFrontPageCountsTheBankAndOffersRealQuestions(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/").AssertOK().AssertInertia("Home")
	if got := res.Prop[int]("stats.questions"); got == 0 {
		t.Fatal("the front page counted no published questions")
	}
	if got := res.Prop[int]("stats.levels"); got != len(res.Prop[[]any]("levels")) {
		t.Fatalf("stats count %d levels, but the page lists a different number", got)
	}
	samples := res.Prop[[]map[string]any]("samples")
	if len(samples) == 0 {
		t.Fatal("the front page offered no questions to try")
	}
	for _, s := range samples {
		if s["explanation"] == "" || len(s["options"].([]any)) < 2 {
			t.Fatalf("a sample question is missing its explanation or options: %v", s)
		}
	}
}

func TestSignedInStudentsCanOpenTheFrontPage(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/").AssertOK().AssertInertia("Home")
}

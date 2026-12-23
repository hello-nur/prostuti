package feature_test

import (
	"os"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/ai"
	"app/services"
	"app/tests"
)

// TestRealAIExaminer gives the smallest model, which checks answers when the better ones have used up their day,
// questions whose answers are known. Two of the keys are wrong ones it once let through.
func TestRealAIExaminer(t *testing.T) {
	groq := os.Getenv("REAL_GROQ_KEY")
	if groq == "" {
		t.Skip("set REAL_GROQ_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": ""}))
	site, err := services.AI(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	site.GroqModels = []string{"openai/gpt-oss-20b"}

	// Answer holds the true answer, or -1 where no option is right and the first was given as the key.
	drafts := []ai.Draft{
		{Question: "i) All atoms of the same element have the same number of protons. ii) All atoms of the same element have the same number of neutrons. iii) All atoms of the same element have the same mass number. Which statements are correct?", Options: []string{"i and ii", "i and iii", "ii and iii", "i, ii and iii"}, Answer: -1},
		{Question: "If a sample contains 4.0 g of a substance that is 25 % by mass of element X, how many grams of element X are present?", Options: []string{"0.5 g", "2.0 g", "1.0 g", "4.0 g"}, Answer: 2},
		{Question: "Why does a heavier atom tend to have a larger atomic radius than a lighter atom of the same element?", Options: []string{"Because it has more electrons, which repel each other", "Because it has more protons", "Because it has more shells", "Because it has more neutrons"}, Answer: -1},
		{Question: "What is the relative molecular mass of CaCO₃? (Ca = 40, C = 12, O = 16)", Options: []string{"68", "84", "100", "116"}, Answer: 2},
		{Question: "Which particle has no charge?", Options: []string{"proton", "neutron", "electron", "cation"}, Answer: 1},
		{Question: "How many moles are in 11 g of CO₂? (C = 12, O = 16)", Options: []string{"0.25", "0.5", "2.5", "4"}, Answer: 0},
	}
	for range 2 {
		started := time.Now()
		verdicts, err := site.Solve(client.Context(), ai.Brief{Subject: "Chemistry", Level: "SSC (Class 9-10)", Chapter: "Structure of Matter", Difficulty: 2, Language: "en"}, drafts)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%.1fs %+v", time.Since(started).Seconds(), verdicts)
		for _, v := range verdicts {
			if v.I >= len(drafts) || (drafts[v.I].Answer < 0 && v.Correct != 0) {
				continue
			}
			if v.Correct != drafts[v.I].Answer {
				t.Errorf("question %d: want %d, got %d", v.I, drafts[v.I].Answer, v.Correct)
			}
		}
	}
}

package ai

import "testing"

func TestQuestionsWordedAlikeDifferByTheirShortAnswers(t *testing.T) {
	sodium := Asked{"সোডিয়ামের প্রতীক কোনটি?", "Na"}
	for _, c := range []struct {
		other Asked
		want  bool
	}{
		{Asked{"ক্যালসিয়ামের প্রতীক কোনটি?", "Ca"}, false},
		{Asked{"সোডিয়ামের প্রতীক কোনটি?", "Na"}, true},
		{Asked{"সোডিয়ামের প্রতীক কোনটি?", "Mg"}, true},
		{Asked{"সোডিয়াম এর প্রতীক কোনটি?", "ল্যাটিন নাম নেট্রিয়াম থেকে নেওয়া দুই অক্ষর"}, true},
	} {
		if got := sodium.Repeats(c.other); got != c.want {
			t.Errorf("%v repeats %v = %v", sodium, c.other, got)
		}
	}
}

func TestARepeatedQuestionIsFoundButANewFormulaIsNot(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{`$\tan30^\circ$ এর মান কত?`, `$\tan60^\circ$ এর মান কত?`, false},
		{`$\tan30^\circ$ এর মান কত?`, `$\tan30^\circ$ এর মান কোনটি?`, true},
		{"কোষের শক্তিঘর কোনটি?", "কোষের শক্তিঘর কোনটিকে বলে?", true},
		{"5 cm ব্যাসার্ধের বৃত্তের ব্যাস কত?", "7 cm ব্যাসার্ধের বৃত্তের ব্যাস কত?", false},
	} {
		if got := alike(c.a, c.b); got != c.want {
			t.Errorf("alike(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestABankFindsWhatItHoldsInOtherWords(t *testing.T) {
	bank := NewBank([]Asked{{"কোষের শক্তিঘর কোনটি?", "মাইটোকন্ড্রিয়া"}, {"সোডিয়ামের প্রতীক কোনটি?", "Na"}})
	for _, c := range []struct {
		q    Asked
		want bool
	}{
		{Asked{"কোষের শক্তিঘর কোনটিকে বলে?", "মাইটোকন্ড্রিয়া"}, true},
		{Asked{"ক্যালসিয়ামের প্রতীক কোনটি?", "Ca"}, false},
		{Asked{"ক্যালসিয়ামের প্রতীক কোনটি?", "Ca"}, true},
	} {
		if got := bank.Has(c.q); got != c.want {
			t.Errorf("Has(%v) = %v", c.q, got)
		}
		bank.Add(c.q)
	}
}

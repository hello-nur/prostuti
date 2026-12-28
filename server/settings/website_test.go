package settings

import "testing"

func TestTheSitesNameGoesIntoItsOwnTexts(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"প্রস্তুতি", "প্রস্তুতির খবর", "প্রস্তুতির খবর"},
		{"পাঠশালা", "প্রস্তুতির খবর", "পাঠশালার খবর"},
		{"পাঠশালা", "প্রস্তুতিতে স্বাগতম!", "পাঠশালাতে স্বাগতম!"},
		{"শিখন", "প্রস্তুতির খবর", "শিখন-এর খবর"},
		{"শিখন", "প্রস্তুতিতে স্বাগতম!", "শিখন-এ স্বাগতম!"},
		{"শিখন", "প্রস্তুতি ফ্রি পরীক্ষার প্রস্তুতি", "শিখন ফ্রি পরীক্ষার প্রস্তুতি"},
	} {
		if got := (Website{NameBn: c.name}).Bn(c.text); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if got := (Website{NameEn: "Shikhon"}).En("Welcome to Prostuti!"); got != "Welcome to Shikhon!" {
		t.Error(got)
	}
}

func TestTheDrawnLogoHasTheNamesFirstLetters(t *testing.T) {
	for name, want := range map[string]string{"প্রস্তুতি": "প্র", "শিখন": "শ", "shikhon": "S", "": ""} {
		if got := (Website{NameBn: name}).Letters(); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestANewNameLeavesTextsAnAdminWrote(t *testing.T) {
	s := Defaults()
	s.Parents.SMSEn = "Prostuti report: {link}"
	old := s.Website
	s.Website.NameEn = "Shikhon"
	s.Rename(old)
	if s.OTPMessage != "Your Shikhon code is {code}. It expires in {minutes} minutes." || s.Parents.SMSEn != "Prostuti report: {link}" {
		t.Error(s.OTPMessage, s.Parents.SMSEn)
	}
}

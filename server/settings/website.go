package settings

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The name the site has in its own texts. Website puts the admin's name in its place.
const (
	builtInEn = "Prostuti"
	builtInBn = "প্রস্তুতি"
)

// Website is the site's name, pictures and details, edited on their own page by those who hold website.edit.
type Website struct {
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	// TaglineEn and TaglineBn are the line under the name in the footer and in installed copies of the site.
	TaglineEn string `json:"tagline_en"`
	TaglineBn string `json:"tagline_bn"`
	// ShowName writes the name beside the logo, for a logo that does not hold it already.
	ShowName bool `json:"show_name"`
	// Logo and LogoDark are paths on the public disk; LogoDark is for dark backgrounds. Empty shows the drawn one.
	Logo     string `json:"logo"`
	LogoDark string `json:"logo_dark"`
	// Icon is the start of the paths of the tab and home screen icon, which actions.StoreSiteIcon finishes with a size.
	Icon     string `json:"icon"`
	Address  string `json:"address"`
	Facebook string `json:"facebook"`
	YouTube  string `json:"youtube"`
}

func DefaultWebsite() Website {
	return Website{
		NameEn: builtInEn, NameBn: builtInBn, ShowName: true,
		TaglineEn: "Free exam preparation for students in Bangladesh.",
		TaglineBn: "বাংলাদেশের শিক্ষার্থীদের জন্য ফ্রি পরীক্ষার প্রস্তুতি।",
	}
}

// En puts the site's name into one of the site's own English texts, which are written with "Prostuti".
func (w Website) En(text string) string {
	if w.NameEn == "" || w.NameEn == builtInEn {
		return text
	}

	return strings.ReplaceAll(text, builtInEn, w.NameEn)
}

var nameBn = regexp.MustCompile(builtInBn + `(তে|র)?`)

// Bn puts the site's name into one of the site's own Bangla texts that names it. Only the first "প্রস্তুতি" is the name:
// it is also the word for preparation.
func (w Website) Bn(text string) string {
	if w.NameBn == "" || w.NameBn == builtInBn {
		return text
	}
	at := nameBn.FindStringSubmatchIndex(text)
	if at == nil {
		return text
	}
	ending := ""
	if at[2] >= 0 {
		ending = text[at[2]:at[3]]
	}

	return text[:at[0]] + w.NameBn + banglaEnding(w.NameBn, ending) + text[at[1]:]
}

// Letters are the start of the name, drawn where there is no logo: a consonant with those joined to it, such as "প্র".
func (w Website) Letters() string {
	name := []rune(strings.TrimSpace(w.NameBn))
	if len(name) == 0 {
		return ""
	}
	end := 1
	for end+1 < len(name) && name[end] == '্' {
		end += 2
	}

	return strings.ToUpper(string(name[:end]))
}

// banglaEnding fits "র" (of) and "তে" (on) to a name: after a consonant, or a name in English letters, they are "-এর"
// and "-এ". resources/js/lib/brand.ts does the same.
func banglaEnding(name, ending string) string {
	last, _ := utf8.DecodeLastRuneInString(name)
	if ending == "" || last >= 'া' && last <= 'ৌ' {
		return ending
	}
	if ending == "র" {
		return "-এর"
	}

	return "-এ"
}

// Rename puts the site's new name into the texts admins can edit, where they still are the ones the site came with.
func (s *Settings) Rename(from Website) {
	d := Defaults()
	for _, text := range []struct {
		saved   *string
		builtIn string
	}{{&s.OTPMessage, d.OTPMessage}, {&s.Parents.SMSEn, d.Parents.SMSEn}, {&s.Public.Learn.Description, d.Public.Learn.Description}} {
		if *text.saved == from.En(text.builtIn) {
			*text.saved = s.Website.En(text.builtIn)
		}
	}
	if s.Parents.SMSBn == from.Bn(d.Parents.SMSBn) {
		s.Parents.SMSBn = s.Website.Bn(d.Parents.SMSBn)
	}
}

package settings

import (
	"regexp"
	"slices"
)

// The subjects of the 3D lab, in the order of its tabs. Its experiments are in the database.
var LabNames = map[string][2]string{
	"chemistry":   {"Chemistry", "রসায়ন"},
	"physics":     {"Physics", "পদার্থবিজ্ঞান"},
	"biology":     {"Biology", "জীববিজ্ঞান"},
	"higher-math": {"Higher math", "উচ্চতর গণিত"},
}

// Lab is who may use the 3D lab, and how often. A limit of 0 is no limit.
type Lab struct {
	// Who is one of FeatureChoices for the whole lab.
	Who string `json:"who"`
	// FreePerDay and PlusPerDay are the finished practices a day in all subjects together.
	FreePerDay int          `json:"free_per_day"`
	PlusPerDay int          `json:"plus_per_day"`
	Subjects   []LabSubject `json:"subjects"`
	// Readings is how many readings a measuring experiment asks for before it gives a result.
	Readings int `json:"readings"`
	// Visitors opens the lab without an account while Who is everyone. VisitorsPerDay is always a limit.
	Visitors       bool `json:"visitors"`
	VisitorsPerDay int  `json:"visitors_per_day"`
}

// OpenToVisitors reports whether people without an account may practise, and so whether the public pages show the lab.
func (l Lab) OpenToVisitors() bool {
	return l.Who == ForEveryone && l.Visitors && slices.ContainsFunc(l.Subjects, func(s LabSubject) bool { return s.On })
}

type LabSubject struct {
	Key string `json:"key"`
	On  bool   `json:"on"`
	// Tracks are the slugs of the groups that see the subject.
	Tracks     []string `json:"tracks"`
	FreePerDay int      `json:"free_per_day"`
	PlusPerDay int      `json:"plus_per_day"`
}

var curriculumYear = regexp.MustCompile(`-\d{4}$`)

// For lists the lab's subjects that a group sees. A group's new curriculum version, such as ssc-science-2028, sees what
// the group sees.
func (l Lab) For(track string) []LabSubject {
	out := []LabSubject{}
	if l.Who == ForNobody {
		return out
	}
	group := curriculumYear.ReplaceAllString(track, "")
	for _, s := range l.Subjects {
		if s.On && (slices.Contains(s.Tracks, track) || slices.Contains(s.Tracks, group)) {
			out = append(out, s)
		}
	}

	return out
}

// DefaultLab keeps the lab closed until an admin has had its results checked.
func DefaultLab() Lab {
	all := []string{"ssc-science", "hsc-science", "du-a", "gst-sci", "agri", "med", "engg", "du-science-english"}
	without := func(track string) []string {
		return slices.DeleteFunc(slices.Clone(all), func(t string) bool { return t == track })
	}

	return Lab{Who: ForNobody, Visitors: true, VisitorsPerDay: 3, Readings: 3, Subjects: []LabSubject{
		{Key: "chemistry", On: true, Tracks: all},
		{Key: "physics", On: true, Tracks: all},
		{Key: "biology", On: true, Tracks: without("engg")},
		{Key: "higher-math", On: true, Tracks: without("med")},
	}}
}

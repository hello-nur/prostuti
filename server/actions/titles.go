package actions

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// madeTitle is how the titles Prostuti gives to tests of chosen subjects begin.
var madeTitle = regexp.MustCompile(`^(?:Practice|Mock test|AI practice|AI test|Battle|Group practice): `)

// SubjectsIn rewrites saved titles for a page in Bangla or in English. A title keeps the subject names of the day it was
// made, such as "Practice: Physics, Chemistry" or "Physics — Vectors", but the reader may use the other language now.
// Text that a person typed stays as it is.
func SubjectsIn(ctx context.Context, bangla bool, titles ...*string) error {
	if len(titles) == 0 {
		return nil
	}
	subjects, err := model.Query[models.Subject]().OrderBy("sort").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	shown := map[string]string{}
	for _, s := range subjects {
		from, to := s.NameBn, s.NameEn
		if bangla {
			from, to = to, from
		}
		if _, ok := shown[from]; !ok && from != "" && to != "" {
			shown[from] = to
		}
		// A name already in the reader's language must be recognised too, so the names after it are reached.
		if _, ok := shown[to]; !ok && to != "" {
			shown[to] = to
		}
	}
	names := make([]string, 0, len(shown))
	for name := range shown {
		names = append(names, name)
	}
	// The longest name first: "Higher Mathematics" before "Higher".
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(len(b)-len(a), strings.Compare(a, b)) })
	for _, title := range titles {
		*title = subjectsIn(*title, names, shown)
	}

	return nil
}

func subjectsIn(title string, names []string, shown map[string]string) string {
	start := madeTitle.FindString(title)
	rest := title[len(start):]
	ends := []string{" — "}
	if start != "" {
		ends = []string{", ", " and ", " ("}
	}
	out := start
	for {
		i := slices.IndexFunc(names, func(name string) bool {
			after, ok := strings.CutPrefix(rest, name)
			return ok && (after == "" || slices.ContainsFunc(ends, func(end string) bool { return strings.HasPrefix(after, end) }))
		})
		if i < 0 {
			return out + rest
		}
		out, rest = out+shown[names[i]], rest[len(names[i]):]
		if start == "" || !strings.HasPrefix(rest, ", ") {
			return out + rest
		}
		out, rest = out+", ", rest[len(", "):]
	}
}

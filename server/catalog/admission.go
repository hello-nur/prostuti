package catalog

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
)

// AdmissionSubject is a subject an admission unit tests, with its chapters. Admission is in Bangla only, so names and
// counts are the Bangla version's whatever version the student reads in.
type AdmissionSubject struct {
	ID       int64            `json:"id"`
	Slug     string           `json:"slug"`
	Name     string           `json:"name"`
	Icon     *string          `json:"icon"`
	Count    int              `json:"count"`
	Chapters []models.Chapter `json:"chapters"`
}

// AdmissionSubjects lists a unit's subjects in the unit's order.
func AdmissionSubjects(ctx context.Context, unit models.AdmissionUnit) ([]AdmissionSubject, error) {
	subjects, err := model.Query[models.Subject]().WhereIn("slug", unit.Subjects.V).Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(subjects, func(a, b models.Subject) int {
		return slices.Index(unit.Subjects.V, a.Slug) - slices.Index(unit.Subjects.V, b.Slug)
	})
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}
	chapters, err := SubjectChaptersIn(ctx, models.BanglaVersion, ids, unit.BankOnly())
	if err != nil {
		return nil, err
	}
	out := make([]AdmissionSubject, len(subjects))
	for i, s := range subjects {
		out[i] = AdmissionSubject{ID: s.ID, Slug: s.Slug, Name: s.NameBn, Icon: s.Icon, Chapters: []models.Chapter{}}
		for _, c := range chapters {
			if c.SubjectID != s.ID {
				continue
			}
			out[i].Chapters = append(out[i].Chapters, c)
			if c.QuestionsCount != nil {
				out[i].Count += *c.QuestionsCount
			}
		}
	}

	return out, nil
}

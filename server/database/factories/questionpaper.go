package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

func QuestionPaper(sourceKey string, subjectID int64, board string, year int) *factory.Factory[models.QuestionPaper] {
	return factory.New(func(fake *factory.Faker) models.QuestionPaper {
		verifiedAt := fake.Now()
		return models.QuestionPaper{
			SourceKey: sourceKey, Exam: "SSC", Board: &board, Year: &year, SubjectID: &subjectID,
			SourceURL: "https://example.test/authorized-paper.pdf", SourceHash: strings.Repeat("a", 64),
			RightsBasis: models.WrittenPermission, RightsReference: "test permission record",
			RightsStatus: models.PaperRightsAuthorized, RightsVerifiedAt: &verifiedAt,
		}
	})
}

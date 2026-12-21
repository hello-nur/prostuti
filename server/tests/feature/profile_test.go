package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaffCanSeeProfileWithLevels(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.Staff(models.Reviewer))

	client.ActingAs(&staff).Get("/profile").
		AssertOK().
		AssertInertia("Profile/Edit").
		AssertProp("levels.0.slug", "ssc").
		AssertProp("openTracks.0", "ssc-science")
}

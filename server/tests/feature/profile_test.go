package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaffCanSeeTheClassPageWithLevels(t *testing.T) {
	client := tests.New(t)
	staff := client.Create(factories.Staff(models.Reviewer))

	client.ActingAs(&staff).Get("/profile/class").
		AssertOK().
		AssertInertia("Profile/Class").
		AssertProp("levels.0.slug", "ssc").
		AssertProp("openTracks.0", "ssc-science")
}

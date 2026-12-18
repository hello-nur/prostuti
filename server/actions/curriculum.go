package actions

import (
	"context"
	"slices"

	"app/settings"
)

// AllowedCurriculum reports whether the curriculum year is one admins listed in Settings. Values already in use stay
// allowed when admins drop them from the list, so old subjects can still be saved.
func AllowedCurriculum(ctx context.Context, curriculum, current string) (bool, error) {
	if curriculum == current {
		return true, nil
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return false, err
	}

	return slices.Contains(cfg.Curricula, curriculum), nil
}

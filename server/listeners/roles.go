package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// GiveStartingRole gives every new account the named role that matches its legacy role column, inside the same transaction.
func GiveStartingRole(ctx context.Context, e model.Created[models.User]) error {
	return actions.StartingRole(ctx, &e.Model)
}

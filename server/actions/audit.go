package actions

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Audit records an admin change: who did it, to what, and the values that changed.
func Audit(r *web.Request, action, subjectType string, subjectID int64, changes map[string]any) error {
	return AuditIn(r, r, action, subjectType, subjectID, changes)
}

// AuditIn records an admin change inside the transaction ctx carries.
func AuditIn(ctx context.Context, r *web.Request, action, subjectType string, subjectID int64, changes map[string]any) error {
	entry := models.AuditLog{Action: action}
	if user := models.CurrentUser(r); user != nil {
		entry.UserID = &user.ID
	}
	if subjectType != "" {
		entry.SubjectType = &subjectType
		entry.SubjectID = &subjectID
	}
	if len(changes) > 0 {
		entry.Changes = &db.JSON[map[string]any]{V: changes}
	}
	if ip := r.IP(); ip != "" {
		entry.IP = &ip
	}

	if err := model.Create(ctx, &entry); err != nil {
		return fmt.Errorf("audit %s: %w", action, err)
	}

	return nil
}

// Login starts the user's session and notes when they last signed in. Staff sign-ins also go in the audit log.
func Login(r *web.Request, user *models.User, remember bool, method string) error {
	if err := auth.Login(r, user, remember); err != nil {
		return err
	}
	if err := model.Update(r, user, db.Values{"last_login_at": date.Now(r)}); err != nil {
		return err
	}
	if IsOwner(r, user) && !user.IsSuperAdmin(r) {
		if err := GrantOwner(r, user); err != nil {
			return err
		}
	}
	if !user.IsStaff() {
		return nil
	}

	return Audit(r, "staff.signed_in", "user", user.ID, map[string]any{"method": method})
}

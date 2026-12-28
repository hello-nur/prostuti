package actions

import (
	"context"
	"fmt"
	"maps"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

// Audit records an admin change: who did it, to what, and the values that changed.
func Audit(r *web.Request, action, subjectType string, subjectID int64, changes map[string]any) error {
	return AuditIn(r, r, action, subjectType, subjectID, changes)
}

// AuditIn records an admin change inside the transaction ctx carries. What an admin does while logged in as someone else
// is recorded under the admin's own name.
func AuditIn(ctx context.Context, r *web.Request, action, subjectType string, subjectID int64, changes map[string]any) error {
	entry := models.AuditLog{Action: action}
	if user := models.CurrentUser(r); user != nil {
		entry.UserID = &user.ID
		if admin := AdminBehind(r); admin != nil {
			entry.UserID = &admin.ID
			if subjectType != "user" || subjectID != user.ID {
				changes = maps.Clone(changes)
				if changes == nil {
					changes = map[string]any{}
				}
				changes["logged_in_as"] = user.Name
			}
		}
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

// StaffSeenAt is the session key that holds when a staff member last made a request, in Unix seconds (see gate.StaffSession).
const StaffSeenAt = "staff_seen_at"

// Login starts the user's session and notes when they last signed in. Staff sign-ins also go in the audit log.
// Staff are not remembered when their sessions expire, or the remember cookie would sign them straight back in.
func Login(r *web.Request, user *models.User, remember bool, method string) error {
	if user.IsStaff() {
		cfg, err := settings.Get(r)
		if err != nil {
			return err
		}
		if cfg.StaffSessionMinutes > 0 {
			remember = false
		}
	}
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
	if err := keepTrial(r, user); err != nil {
		// Signing in matters more than the answers from the front page.
		r.Report(err)
	}
	if !user.IsStaff() {
		return nil
	}
	r.Session().Put(StaffSeenAt, date.Now(r).Unix())

	return Audit(r, "staff.signed_in", "user", user.ID, map[string]any{"method": method})
}

// AuditFailedStaffSignIn notes a wrong password for a staff account typed on the student sign-in form, which takes staff
// emails too. Wrong passwords for students are not logged: there are too many and they are no risk to the panel.
func AuditFailedStaffSignIn(r *web.Request, login, method string) error {
	user, err := models.Users{}.FindForLogin(r, login)
	if err != nil || user == nil || !user.IsStaff() {
		return err
	}

	return Audit(r, "staff.sign_in_failed", "user", user.ID, map[string]any{"method": method})
}

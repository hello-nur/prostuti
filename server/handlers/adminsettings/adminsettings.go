// Package adminsettings lets admins change sign-in methods, the SMS gateway and limits without editing .env.
package adminsettings

import (
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/look"
	"app/mailer"
	"app/models"
	"app/services"
	"app/settings"
	"app/smsgateway"
)

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	env := services.From(r)

	return inertia.Render("Admin/Settings", inertia.Props{
		"canManageTwoFactorPolicy": models.CurrentUser(r).IsSuperAdmin(r),
		"settings":                 public(cfg),
		"secrets": map[string]string{
			"sms_api_key": hint(cfg.SMSAPIKey),
			"mail_key":    hint(cfg.MailKey),
		},
		"env": map[string]any{
			"google_ready": env.GoogleReady,
			"mail_ready":   mailReady(r),
		},
	})
}

// Form is the settings page. Secret fields left empty keep their saved value; Clear lists secrets to remove.
type Form struct {
	settings.Settings `json:",inline"`
	Clear             []string `json:"clear"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SMSGateway, rule.Required, rule.In(settings.LogGateway, settings.HTTPGateway)),
		rule.Field(&f.SMSURL, rule.When(f.SMSGateway == settings.HTTPGateway, rule.Required), rule.Max(1000)),
		// The address is a template with {phone} and other placeholders, so it is not a valid URL until filled in.
		rule.Field(&f.SMSURL, rule.When(f.SMSURL != "", rule.Regex(`^https?://\S+$`))),
		rule.Field(&f.SMSMethod, rule.Required, rule.In("GET", "POST")),
		rule.Field(&f.SMSBody, rule.Max(2000)),
		rule.Field(&f.SMSAPIKey, rule.Max(500)),
		rule.Field(&f.MailKey, rule.Max(500)),
		rule.Field(&f.MailFrom, rule.When(f.MailFrom != "", rule.Email), rule.Max(255)),
		rule.Field(&f.SMSSenderID, rule.Max(50)),
		rule.Field(&f.OTPMessage, rule.Required, rule.Max(160)),
		rule.Field(&f.OTPMinutes, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.OTPPerDay, rule.Required, rule.Between(1, 50)),
		rule.Field(&f.AndroidClientIDs, rule.Max(10), rule.Each(rule.Max(200))),
		rule.Field(&f.SupportEmail, rule.When(f.SupportEmail != "", rule.Email), rule.Max(255)),
		rule.Field(&f.SupportPhone, rule.Max(30)),
		rule.Field(&f.Notice, rule.Max(300)),
		rule.Field(&f.Font, rule.In(look.Fonts...)),
		rule.Field(&f.ResultSMSNumber, rule.When(f.ResultSMSNumber != "", rule.Regex(`^\d{3,10}$`))),
		rule.Field(&f.AlertThreshold, rule.Between(0, 100_000)),
		rule.Field(&f.AlertContact, rule.Max(255)),
		rule.Field(&f.StaffSessionMinutes, rule.Between(0, 7*24*60)),
		rule.Field(&f.Curricula, rule.Max(10), rule.Each(rule.Regex(`^\s*[0-9A-Za-z-]{1,20}\s*$`))),
		rule.Field(&f.CoverageTarget, rule.Between(0, 10_000)),
		rule.Field(&f.QualitySamplePercent, rule.Between(0, 100)),
		rule.Field(&f.DeleteAfterDays, rule.Between(0, 90)),
		rule.Field(&f.StudyChangeFreeLimit, rule.Between(0, 50)),
		rule.Field(&f.StudyChangeWindowDays, rule.Between(0, 3650)),
		rule.Field(&f.MediaURL, rule.Max(300), rule.When(f.MediaURL != "", rule.URLSchemes("https"))),
		rule.Field(&f.Clear, rule.Each(rule.In(settings.Secrets...))),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	old, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	next := keepSecrets(onPage(old, form.Settings), old, form.Clear)
	if next.StaffTwoFactor != old.StaffTwoFactor && !user.IsSuperAdmin(r) {
		return web.Abort(403)
	}
	if !user.IsSuperAdmin(r) {
		// Their page does not show this one.
		next.LoginAsFull = old.LoginAsFull
	}
	next.MediaURL = strings.TrimRight(strings.TrimSpace(next.MediaURL), "/")
	next.AlertContact = strings.TrimSpace(next.AlertContact)
	if len(next.Curricula) == 0 {
		next.Curricula = settings.Defaults().Curricula
	}
	if next.DeleteAfterDays == 0 {
		next.DeleteAfterDays = settings.Defaults().DeleteAfterDays
	}
	if next.CoverageTarget == 0 {
		next.CoverageTarget = settings.Defaults().CoverageTarget
	}
	if !validAlertContact(next.AlertContact) {
		return web.Invalid("alert_contact", "Enter an email address or a Bangladeshi mobile number, such as 01712345678.")
	}
	// Sites that already ask for a confirmed email can still save the page: their mail was set up before the key was.
	if !mailReady(r) && (next.MailKey == "" || next.MailFrom == "") {
		switch {
		case next.EmailReset:
			return web.Invalid("email_reset", "Fill in the Resend key and the sender address under Email first.")
		case next.EmailVerify && !old.EmailVerify:
			return web.Invalid("email_verify", "Fill in the Resend key and the sender address under Email first.")
		}
	}
	if next.StaffTwoFactor && !user.HasTwoFactor() {
		return web.Invalid("staff_two_factor", "Turn on two-factor for your own account first, so you are not locked out.")
	}

	if err := settings.Save(r, next, user); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.updated", "settings", 0, changes(old, next)); err != nil {
		return web.Fail(err)
	}

	// The page says it was saved beside its Save button, and keeps saying so.
	return web.Back()
}

// mailReady reports whether .env names a mailer that sends, so the site needs no key of its own.
func mailReady(r *web.Request) bool {
	return config.From(r).Mail.Mailer != mailer.Name
}

// onPage is the saved settings with only this page's fields taken from the form. Everything else, such as the study
// rules, leagues and question pools, has its own page and is not in the form, so it must stay as it was.
func onPage(saved, form settings.Settings) settings.Settings {
	next := saved
	next.GoogleLogin, next.AndroidClientIDs = form.GoogleLogin, form.AndroidClientIDs
	next.Registration, next.SMSVerify, next.EmailVerify = form.Registration, form.SMSVerify, form.EmailVerify
	next.EmailReset, next.MailKey, next.MailFrom = form.EmailReset, form.MailKey, strings.TrimSpace(form.MailFrom)
	next.PhoneLogin, next.SMSGateway, next.SMSURL = form.PhoneLogin, form.SMSGateway, form.SMSURL
	next.SMSMethod, next.SMSBody = form.SMSMethod, form.SMSBody
	next.SMSAPIKey, next.SMSSenderID = form.SMSAPIKey, form.SMSSenderID
	next.OTPMessage, next.OTPMinutes, next.OTPPerDay = form.OTPMessage, form.OTPMinutes, form.OTPPerDay
	next.StaffTwoFactor, next.StaffSessionMinutes = form.StaffTwoFactor, form.StaffSessionMinutes
	next.LoginAsFull = form.LoginAsFull
	next.Curricula, next.CoverageTarget = form.Curricula, form.CoverageTarget
	next.QualitySamplePercent, next.DeleteAfterDays = form.QualitySamplePercent, form.DeleteAfterDays
	next.StudyChangeFreeLimit, next.StudyChangeWindowDays = form.StudyChangeFreeLimit, form.StudyChangeWindowDays
	next.SupportEmail, next.SupportPhone, next.Notice = form.SupportEmail, form.SupportPhone, form.Notice
	next.ShowSupportEmail, next.ShowSupportPhone, next.SupportForm = form.ShowSupportEmail, form.ShowSupportPhone, form.SupportForm
	next.ContactForm = form.ContactForm
	next.ResultSMSNumber, next.MediaURL, next.Font = form.ResultSMSNumber, form.MediaURL, form.Font
	next.AlertThreshold, next.AlertContact = form.AlertThreshold, form.AlertContact

	return next
}

func validAlertContact(contact string) bool {
	if contact == "" || actions.IsEmail(contact) {
		return true
	}
	_, err := smsgateway.Normalize(contact)

	return err == nil
}

func keepSecrets(next, old settings.Settings, clear []string) settings.Settings {
	keep := func(value *string, saved, name string) {
		switch {
		case slices.Contains(clear, name):
			*value = ""
		case strings.TrimSpace(*value) == "":
			*value = saved
		default:
			*value = strings.TrimSpace(*value)
		}
	}
	keep(&next.SMSAPIKey, old.SMSAPIKey, "sms_api_key")
	keep(&next.MailKey, old.MailKey, "mail_key")

	return next
}

// changes lists what an admin changed for the audit log, never the secrets themselves.
func changes(old, next settings.Settings) map[string]any {
	before, after := public(old), public(next)
	out := map[string]any{}
	for key, value := range after {
		if !equal(before[key], value) {
			out[key] = map[string]any{"from": before[key], "to": value}
		}
	}
	if old.SMSAPIKey != next.SMSAPIKey {
		out["sms_api_key"] = "changed"
	}
	if old.MailKey != next.MailKey {
		out["mail_key"] = "changed"
	}

	return out
}

// public is the settings without their secrets, as the page and the audit log see them.
func public(s settings.Settings) map[string]any {
	return map[string]any{
		"google_login":             s.GoogleLogin,
		"android_client_ids":       s.AndroidClientIDs,
		"registration":             s.Registration,
		"sms_verify":               s.SMSVerify,
		"email_verify":             s.EmailVerify,
		"email_reset":              s.EmailReset,
		"mail_from":                s.MailFrom,
		"phone_login":              s.PhoneLogin,
		"sms_gateway":              s.SMSGateway,
		"sms_url":                  s.SMSURL,
		"sms_method":               s.SMSMethod,
		"sms_body":                 s.SMSBody,
		"sms_sender_id":            s.SMSSenderID,
		"otp_message":              s.OTPMessage,
		"otp_minutes":              s.OTPMinutes,
		"otp_per_day":              s.OTPPerDay,
		"staff_two_factor":         s.StaffTwoFactor,
		"login_as_full":            s.LoginAsFull,
		"staff_session_minutes":    s.StaffSessionMinutes,
		"curricula":                s.Curricula,
		"coverage_target":          s.CoverageTarget,
		"quality_sample_percent":   s.QualitySamplePercent,
		"delete_after_days":        s.DeleteAfterDays,
		"study_change_free_limit":  s.StudyChangeFreeLimit,
		"study_change_window_days": s.StudyChangeWindowDays,
		"support_email":            s.SupportEmail,
		"support_phone":            s.SupportPhone,
		"show_support_email":       s.ShowSupportEmail,
		"show_support_phone":       s.ShowSupportPhone,
		"support_form":             s.SupportForm,
		"contact_form":             s.ContactForm,
		"notice":                   s.Notice,
		"result_sms_number":        s.ResultSMSNumber,
		"alert_threshold":          s.AlertThreshold,
		"alert_contact":            s.AlertContact,
		"media_url":                s.MediaURL,
		"font":                     s.Font,
	}
}

func equal(a, b any) bool {
	as, aList := a.([]string)
	bs, bList := b.([]string)
	if aList || bList {
		return slices.Equal(as, bs)
	}

	return a == b
}

// hint shows enough of a saved secret to recognise it.
func hint(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 4 {
		return "••••"
	}

	return "••••" + secret[len(secret)-4:]
}

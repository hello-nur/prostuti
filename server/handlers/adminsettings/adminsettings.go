// Package adminsettings lets admins change sign-in methods, the SMS gateway, AI keys and limits without editing .env.
package adminsettings

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/look"
	"app/models"
	"app/permissions"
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
		"aiEditable":               models.CurrentUser(r).Can(r, permissions.AISettings, models.Anywhere),
		"canManageTwoFactorPolicy": models.CurrentUser(r).IsSuperAdmin(r),
		"settings":                 public(cfg),
		"secrets": map[string]string{
			"sms_api_key": hint(cfg.SMSAPIKey),
			"groq_key":    hint(cfg.GroqKey),
			"gemini_key":  hint(cfg.GeminiKey),
		},
		"env": map[string]any{
			"google_ready": env.GoogleReady,
			"groq_key":     env.EnvAI.GroqKey != "",
			"gemini_key":   env.EnvAI.GeminiKey != "",
			"groq_models":  env.EnvAI.GroqModels,
			"gemini":       env.EnvAI.GeminiModels,
		},
		"modelProblems": map[string]string{
			"groq_models":   groqModelProblem(cfg.GroqModels),
			"gemini_models": geminiModelProblem(cfg.GeminiModels),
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
		rule.Field(&f.SMSSenderID, rule.Max(50)),
		rule.Field(&f.OTPMessage, rule.Required, rule.Max(160)),
		rule.Field(&f.OTPMinutes, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.OTPPerDay, rule.Required, rule.Between(1, 50)),
		rule.Field(&f.AndroidClientIDs, rule.Max(10), rule.Each(rule.Max(200))),
		rule.Field(&f.GroqKey, rule.Max(500)),
		rule.Field(&f.GeminiKey, rule.Max(500)),
		rule.Field(&f.GroqModels, rule.Max(10), rule.Each(rule.Max(100))),
		rule.Field(&f.GeminiModels, rule.Max(10), rule.Each(rule.Max(100))),
		rule.Field(&f.AIPracticePerDay, rule.Between(0, 1000)),
		rule.Field(&f.TutorPerDay, rule.Between(0, 1000)),
		rule.Field(&f.AIMonthlyTokens, rule.Between(0, 2_000_000_000)),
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
	if !user.Can(r, permissions.AISettings, models.Anywhere) {
		next = keepAI(next, old)
	}
	// A wrong name saved before this check is shown on the page, and does not stop someone saving another setting.
	if problem := groqModelProblem(next.GroqModels); problem != "" && !slices.Equal(next.GroqModels, old.GroqModels) {
		return web.Invalid("groq_models", problem)
	}
	if problem := geminiModelProblem(next.GeminiModels); problem != "" && !slices.Equal(next.GeminiModels, old.GeminiModels) {
		return web.Invalid("gemini_models", problem)
	}
	if next.StaffTwoFactor != old.StaffTwoFactor && !user.IsSuperAdmin(r) {
		return web.Abort(403)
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

// onPage is the saved settings with only this page's fields taken from the form. Everything else, such as the study
// rules, leagues and question pools, has its own page and is not in the form, so it must stay as it was.
func onPage(saved, form settings.Settings) settings.Settings {
	next := saved
	next.GoogleLogin, next.AndroidClientIDs = form.GoogleLogin, form.AndroidClientIDs
	next.Registration, next.SMSVerify, next.EmailVerify = form.Registration, form.SMSVerify, form.EmailVerify
	next.PhoneLogin, next.SMSGateway, next.SMSURL = form.PhoneLogin, form.SMSGateway, form.SMSURL
	next.SMSMethod, next.SMSBody = form.SMSMethod, form.SMSBody
	next.SMSAPIKey, next.SMSSenderID = form.SMSAPIKey, form.SMSSenderID
	next.OTPMessage, next.OTPMinutes, next.OTPPerDay = form.OTPMessage, form.OTPMinutes, form.OTPPerDay
	next.StudentAI, next.ShareSiteAI, next.GroqKey, next.GeminiKey = form.StudentAI, form.ShareSiteAI, form.GroqKey, form.GeminiKey
	next.GroqModels, next.GeminiModels = form.GroqModels, form.GeminiModels
	next.AIPracticePerDay, next.TutorPerDay, next.AIMonthlyTokens = form.AIPracticePerDay, form.TutorPerDay, form.AIMonthlyTokens
	next.StaffTwoFactor, next.StaffSessionMinutes = form.StaffTwoFactor, form.StaffSessionMinutes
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

// keepAI leaves the AI keys and limits as they were, for staff who may change the other settings but not ai.settings.
func keepAI(next, old settings.Settings) settings.Settings {
	next.StudentAI, next.ShareSiteAI = old.StudentAI, old.ShareSiteAI
	next.GroqKey, next.GeminiKey = old.GroqKey, old.GeminiKey
	next.GroqModels, next.GeminiModels = old.GroqModels, old.GeminiModels
	next.AIPracticePerDay, next.TutorPerDay, next.AIMonthlyTokens = old.AIPracticePerDay, old.TutorPerDay, old.AIMonthlyTokens

	return next
}

var (
	groqModel   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
	geminiModel = regexp.MustCompile(`^(gemini|gemma)-[a-z0-9.-]+$`)
)

// groqModelProblem says what is wrong with the first line that cannot be a Groq model id, such as a model's display
// name; empty when every line can be one.
func groqModelProblem(models []string) string {
	return modelProblem(models, "Groq", "openai/gpt-oss-120b", func(id string) bool {
		return groqModel.MatchString(id) && !geminiModel.MatchString(id)
	})
}

// geminiModelProblem is groqModelProblem for Gemini.
func geminiModelProblem(models []string) string {
	return modelProblem(models, "Gemini", "gemini-flash-latest", geminiModel.MatchString)
}

func modelProblem(models []string, provider, example string, valid func(id string) bool) string {
	for _, id := range models {
		if id = strings.TrimSpace(id); id != "" && !valid(id) {
			return fmt.Sprintf("“%s” is not a %s model ID, so %s cannot use it. An ID has no spaces and looks like %s. "+
				"If you are not sure, leave this box empty.", id, provider, provider, example)
		}
	}

	return ""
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
	keep(&next.GroqKey, old.GroqKey, "groq_key")
	keep(&next.GeminiKey, old.GeminiKey, "gemini_key")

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
	for name, pair := range map[string][2]string{
		"sms_api_key": {old.SMSAPIKey, next.SMSAPIKey},
		"groq_key":    {old.GroqKey, next.GroqKey},
		"gemini_key":  {old.GeminiKey, next.GeminiKey},
	} {
		if pair[0] != pair[1] {
			out[name] = "changed"
		}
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
		"phone_login":              s.PhoneLogin,
		"sms_gateway":              s.SMSGateway,
		"sms_url":                  s.SMSURL,
		"sms_method":               s.SMSMethod,
		"sms_body":                 s.SMSBody,
		"sms_sender_id":            s.SMSSenderID,
		"otp_message":              s.OTPMessage,
		"otp_minutes":              s.OTPMinutes,
		"otp_per_day":              s.OTPPerDay,
		"student_ai":               s.StudentAI,
		"share_site_ai":            s.ShareSiteAI,
		"groq_models":              s.GroqModels,
		"gemini_models":            s.GeminiModels,
		"ai_practice_per_day":      s.AIPracticePerDay,
		"tutor_per_day":            s.TutorPerDay,
		"ai_monthly_tokens":        s.AIMonthlyTokens,
		"staff_two_factor":         s.StaffTwoFactor,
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

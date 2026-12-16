package actions

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/settings"
	"app/smsgateway"
)

// FindOrCreateUser finds the user by their provider account, then by verified email, or creates a new student.
// It returns nil when the provider did not confirm the email address.
func FindOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	user, err := model.Query[models.User]().
		With("student").
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &user, promote(ctx, &user)
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, nil
	}

	user, err = model.Query[models.User]().With("student").WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           &email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
			Avatar:          optional(profile.Avatar),
		}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}

		return &user, promote(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
	if user.EmailVerifiedAt == nil {
		values["password"] = nil
		values["email_verified_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, &user, values); err != nil {
		return nil, err
	}

	return &user, promote(ctx, &user)
}

// promote makes the owner's emails (ADMIN_EMAILS) admins, so the first admin needs no database edits.
func promote(ctx context.Context, user *models.User) error {
	if user.Role == models.Admin || user.Email == nil || !slices.Contains(services.From(ctx).AdminEmails, strings.ToLower(*user.Email)) {
		return nil
	}

	return model.Update(ctx, user, db.Values{"role": models.Admin})
}

var (
	ErrPhoneLoginOff = errors.New("phone sign-in is turned off")
	ErrTooManyCodes  = errors.New("too many codes were sent to this number today: try again tomorrow or sign in with Google")
	ErrResendTooSoon = errors.New("a code was sent less than a minute ago: wait a moment before asking again")
	ErrCodeExpired   = errors.New("this code has expired: ask for a new one")
	ErrWrongCode     = errors.New("that code is not right")
)

const maxCodeTries = 5

// SendPhoneCode texts a 6-digit sign-in code to phone, which must already be in +880 form.
func SendPhoneCode(ctx context.Context, phone, ip string) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if !cfg.PhoneLogin {
		return ErrPhoneLoginOff
	}

	return TextCode(ctx, phone, ip)
}

// TextCode texts a 6-digit code to phone in +880 form, within the daily limit, for signing in, verifying the number or resetting a password.
func TextCode(ctx context.Context, phone, ip string) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	recent, err := model.Query[models.PhoneCode]().WhereEq("phone", phone).WhereGe("created_at", now.Add(-24*time.Hour)).Latest("created_at").Get(ctx)
	if err != nil {
		return err
	}
	if len(recent) >= cfg.OTPPerDay {
		return ErrTooManyCodes
	}
	if len(recent) > 0 && now.Sub(recent[0].CreatedAt) < time.Minute {
		return ErrResendTooSoon
	}

	code, err := sixDigits()
	if err != nil {
		return err
	}
	entry := models.PhoneCode{
		Phone:     phone,
		CodeHash:  codeHash(phone, code),
		ExpiresAt: now.Add(time.Duration(cfg.OTPMinutes) * time.Minute),
		IP:        optional(ip),
	}
	if err := model.Create(ctx, &entry); err != nil {
		return err
	}

	text := strings.NewReplacer("{code}", code, "{minutes}", strconv.Itoa(cfg.OTPMinutes)).Replace(cfg.OTPMessage)
	if !strings.Contains(cfg.OTPMessage, "{code}") {
		text = cfg.OTPMessage + " " + code
	}
	if _, err := smsgateway.Send(ctx, cfg, phone, text); err != nil {
		return fmt.Errorf("send code: %w", err)
	}

	return nil
}

// LoginName turns what someone typed to sign in into a phone in +880 form or a lowercase email, or "" when it is neither.
func LoginName(typed string) string {
	typed = strings.TrimSpace(typed)
	if phone, err := smsgateway.Normalize(typed); err == nil {
		return phone
	}
	if strings.Contains(typed, "@") {
		return strings.ToLower(typed)
	}

	return ""
}

// CheckPhoneCode spends the latest code sent to phone if code matches it.
func CheckPhoneCode(ctx context.Context, phone, code string) error {
	entry, err := model.Query[models.PhoneCode]().WhereEq("phone", phone).WhereNull("used_at").Latest("created_at").First(ctx)
	if db.IsNotFound(err) {
		return ErrCodeExpired
	}
	if err != nil {
		return err
	}
	if date.Now(ctx).After(entry.ExpiresAt) || entry.Attempts >= maxCodeTries {
		return ErrCodeExpired
	}

	if subtle.ConstantTimeCompare([]byte(codeHash(phone, strings.TrimSpace(code))), []byte(entry.CodeHash)) != 1 {
		if _, err := db.Table("phone_codes").WhereEq("id", entry.ID).Increment(ctx, "attempts", 1); err != nil {
			return err
		}
		return ErrWrongCode
	}

	return model.Update(ctx, &entry, db.Values{"used_at": date.Now(ctx)})
}

// VerifyPhoneCode checks the latest code sent to phone and returns its user, creating a student on first sign-in.
func VerifyPhoneCode(ctx context.Context, phone, code string) (*models.User, error) {
	if err := CheckPhoneCode(ctx, phone, code); err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	user, err := model.Query[models.User]().With("student").WhereEq("phone", phone).First(ctx)
	if db.IsNotFound(err) {
		user = models.User{Name: strings.TrimPrefix(phone, "+88"), Phone: &phone, PhoneVerifiedAt: &now}
		if err := model.Create(ctx, &user); err != nil {
			return nil, err
		}
		return &user, nil
	}
	if err != nil {
		return nil, err
	}
	if user.PhoneVerifiedAt == nil {
		if err := model.Update(ctx, &user, db.Values{"phone_verified_at": now}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}

func codeHash(phone, code string) string {
	sum := sha256.Sum256([]byte(phone + ":" + code))
	return hex.EncodeToString(sum[:])
}

func sixDigits() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

// IssueToken creates an API token for the Android app and returns its only plain copy.
func IssueToken(ctx context.Context, user *models.User, device string) (string, error) {
	raw := make([]byte, 30)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := "pst_" + base64.RawURLEncoding.EncodeToString(raw)

	entry := models.APIToken{UserID: user.ID, Name: cmp.Or(strings.TrimSpace(device), "Android app"), TokenHash: TokenHash(token)}
	if err := model.Create(ctx, &entry); err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}
	if err := model.Update(ctx, user, db.Values{"last_login_at": date.Now(ctx)}); err != nil {
		return "", err
	}

	return token, nil
}

func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

var ErrBadGoogleToken = errors.New("Google did not accept this sign-in: try again")

// GoogleProfile checks an ID token the Android app got from Google Sign-In and returns whose it is.
func GoogleProfile(ctx context.Context, idToken string) (*social.Profile, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	audiences := append([]string{services.From(ctx).GoogleID}, cfg.AndroidClientIDs...)

	res, err := httpclient.Timeout(10*time.Second).QueryParam("id_token", idToken).Get(ctx, "https://oauth2.googleapis.com/tokeninfo")
	if err != nil {
		return nil, fmt.Errorf("google tokeninfo: %w", err)
	}
	if res.Failed() {
		return nil, ErrBadGoogleToken
	}

	type claims struct {
		Aud           string `json:"aud"`
		Iss           string `json:"iss"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		Exp           string `json:"exp"`
	}
	c, err := res.JSON[claims]()
	if err != nil {
		return nil, ErrBadGoogleToken
	}

	exp, _ := strconv.ParseInt(c.Exp, 10, 64)
	issuerOK := c.Iss == "accounts.google.com" || c.Iss == "https://accounts.google.com"
	if c.Sub == "" || !issuerOK || c.Aud == "" || !slices.Contains(audiences, c.Aud) || time.Unix(exp, 0).Before(date.Now(ctx)) {
		return nil, ErrBadGoogleToken
	}

	return &social.Profile{
		Provider:      social.Google,
		ID:            c.Sub,
		Name:          c.Name,
		Email:         c.Email,
		EmailVerified: c.EmailVerified == "true",
		Avatar:        c.Picture,
	}, nil
}

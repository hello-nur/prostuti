// Package smsgateway sends text messages through the gateway an admin set up in the panel.
package smsgateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/sms"

	"app/settings"
)

var ErrNotConfigured = errors.New("the SMS gateway has no URL: set it in Admin → Settings")

var bangladeshi = regexp.MustCompile(`^(?:\+?88)?(01[3-9]\d{8})$`)

// Normalize turns a Bangladeshi mobile number such as 01712-345678 into +8801712345678.
func Normalize(phone string) (string, error) {
	digits := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(phone))
	m := bangladeshi.FindStringSubmatch(digits)
	if m == nil {
		return "", fmt.Errorf("%q is not a Bangladeshi mobile number", phone)
	}

	return "+88" + m[1], nil
}

// Purposes of a text message, counted on the cost dashboard.
const (
	PurposeSignIn = "sign-in"
	PurposeAlert  = "alert"
	PurposeTest   = "test"
	// PurposeParents is the weekly summary a parent asked for about their child.
	PurposeParents = "parents"
)

// Send texts to a number in +880 form and counts the message for the cost dashboard. It returns the gateway's reply so
// an admin can check a test message.
func Send(ctx context.Context, cfg settings.Settings, purpose, to, text string) (string, error) {
	reply, err := send(ctx, cfg, to, text)
	now := date.Now(ctx)
	if logErr := db.Table("sms_sends").Insert(ctx, db.Values{
		"purpose": purpose, "segments": Segments(text), "ok": err == nil, "created_at": now, "updated_at": now,
	}); logErr != nil && err == nil {
		err = fmt.Errorf("count SMS: %w", logErr)
	}

	return reply, err
}

// Segments is how many parts a gateway bills for a message: 160 plain letters in one part (153 each when split), or 70
// Bangla or other Unicode letters (67 each when split).
func Segments(text string) int {
	n, unicode := 0, false
	for _, r := range text {
		n++
		if r > 127 {
			unicode = true
		}
	}
	one, each := 160, 153
	if unicode {
		one, each = 70, 67
	}
	if n <= one {
		return 1
	}

	return (n + each - 1) / each
}

func send(ctx context.Context, cfg settings.Settings, to, text string) (string, error) {
	if cfg.SMSGateway != settings.HTTPGateway {
		return "logged", sms.To(to).Send(ctx, text)
	}
	if cfg.SMSURL == "" {
		return "", ErrNotConfigured
	}

	fill := func(template string, escape func(string) string) string {
		return strings.NewReplacer(
			"{phone}", escape(strings.TrimPrefix(to, "+")),
			"{phone_local}", escape(strings.TrimPrefix(to, "+88")),
			"{message}", escape(text),
			"{api_key}", escape(cfg.SMSAPIKey),
			"{sender_id}", escape(cfg.SMSSenderID),
		).Replace(template)
	}

	target := fill(cfg.SMSURL, url.QueryEscape)
	req := httpclient.Timeout(15 * time.Second)

	var res *httpclient.Response
	var err error
	if strings.EqualFold(cfg.SMSMethod, "POST") {
		body := strings.TrimSpace(cfg.SMSBody)
		if strings.HasPrefix(body, "{") {
			res, err = req.Body([]byte(fill(body, jsonText)), "application/json").Post(ctx, target)
		} else {
			res, err = req.Body([]byte(fill(body, url.QueryEscape)), "application/x-www-form-urlencoded").Post(ctx, target)
		}
	} else {
		res, err = req.Get(ctx, target)
	}
	if err != nil {
		return "", fmt.Errorf("SMS gateway: %w", err)
	}

	reply := short(res.Text())
	if res.Failed() {
		return reply, fmt.Errorf("SMS gateway answered %d: %s", res.Status, reply)
	}

	return reply, nil
}

func jsonText(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}

func short(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		return s[:300] + "…"
	}

	return s
}

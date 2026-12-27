// Package paymentmessages takes the messages about money that arrived from a staff phone. An app on the phone passes on
// what bKash, Nagad, Rocket or a bank sent, signed with that phone's secret.
package paymentmessages

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

const maxBody = 16 << 10

type message struct {
	From string `json:"from"`
	Text string `json:"text"`
}

// Store answers 204 to every message with a right signature, so the phone does not send it again. Only money that
// arrived is kept, never the message itself.
func Store(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("phone"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}
	phone, err := model.Query[models.PaymentPhone]().Find(r, id)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}
	body, err := r.PeekBody(maxBody)
	if err != nil {
		return web.Fail(err)
	}
	mac := hmac.New(sha256.New, []byte(phone.Secret.Value))
	mac.Write(body)
	sent, err := hex.DecodeString(strings.TrimSpace(r.Header.Get("X-Signature")))
	if err != nil || !hmac.Equal(sent, mac.Sum(nil)) {
		return web.Abort(http.StatusUnauthorized)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	change := db.Values{"seen_at": now}
	var m message
	if err := json.Unmarshal(body, &m); err != nil {
		change["unread_at"] = now
	} else if method := cfg.Plans.Pay.MethodOf(m.From); method != "" {
		receipt, ok := actions.ReadReceipt(m.Text)
		if ok {
			if _, err := actions.AddReceipts(r, method, nil, receipt); err != nil {
				return web.Fail(err)
			}
		} else {
			change["unread_at"] = now
		}
	}
	if err := model.Update(r, &phone, change); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

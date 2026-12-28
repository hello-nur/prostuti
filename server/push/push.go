// Package push sends phone and browser notifications: Firebase Cloud Messaging (HTTP v1) for the Android app, and
// standard web push (RFC 8291 encryption with VAPID, RFC 8292) for the website. Both go through the framework's HTTP
// client, so tests fake them like any other outside call.
package push

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
)

// Message is what a notification shows: a title, a line of text and the page it opens.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	// Icon is the picture browsers show beside it; empty shows the one in sw.js.
	Icon string `json:"icon,omitempty"`
}

// ErrGone means the phone or browser no longer accepts notifications, so its token should be forgotten.
var ErrGone = errors.New("push: the device unsubscribed")

var b64 = base64.RawURLEncoding

// decode accepts base64url with or without padding, and standard base64, as browsers and libraries differ.
func decode(s string) ([]byte, error) {
	s = strings.TrimRight(strings.TrimSpace(s), "=")
	s = strings.NewReplacer("+", "-", "/", "_").Replace(s)

	return b64.DecodeString(s)
}

// NewVAPIDKeys makes the key pair that identifies this server to browsers' push services.
// The public key is the 65-byte uncompressed point and the private key the 32-byte scalar, both base64url.
func NewVAPIDKeys() (public, private string, err error) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}

	return b64.EncodeToString(key.PublicKey().Bytes()), b64.EncodeToString(key.Bytes()), nil
}

// Subscription is what a browser's PushManager.subscribe() returns.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

// Encrypt seals a payload for one browser with the aes128gcm content coding of RFC 8291.
func Encrypt(sub Subscription, payload []byte) ([]byte, error) {
	uaPublic, err := decode(sub.Keys.P256dh)
	if err != nil {
		return nil, fmt.Errorf("push: p256dh: %w", err)
	}
	authSecret, err := decode(sub.Keys.Auth)
	if err != nil {
		return nil, fmt.Errorf("push: auth: %w", err)
	}
	ua, err := ecdh.P256().NewPublicKey(uaPublic)
	if err != nil {
		return nil, fmt.Errorf("push: p256dh: %w", err)
	}
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	return seal(as, ua, authSecret, salt, payload)
}

func seal(as *ecdh.PrivateKey, ua *ecdh.PublicKey, authSecret, salt, payload []byte) ([]byte, error) {
	shared, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	asPublic := as.PublicKey().Bytes()
	info := append(append([]byte("WebPush: info\x00"), ua.Bytes()...), asPublic...)
	ikm, err := hkdf.Key(sha256.New, shared, authSecret, string(info), 32)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	out.Write(salt)
	_ = binary.Write(&out, binary.BigEndian, uint32(4096))
	out.WriteByte(byte(len(asPublic)))
	out.Write(asPublic)
	// One record, so the padding delimiter is 2 (the last record).
	out.Write(gcm.Seal(nil, nonce, append(append([]byte{}, payload...), 2), nil))

	return out.Bytes(), nil
}

// vapid signs the short-lived token that proves the message comes from this server (RFC 8292).
func vapid(endpoint, subject, public, private string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	d, err := decode(private)
	if err != nil {
		return "", fmt.Errorf("push: VAPID private key: %w", err)
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return "", fmt.Errorf("push: VAPID private key: %w", err)
	}
	claims := map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": now.Add(12 * time.Hour).Unix(), "sub": subject}
	signing, err := jwtBody(map[string]string{"typ": "JWT", "alg": "ES256"}, claims)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])

	return fmt.Sprintf("vapid t=%s.%s, k=%s", signing, b64.EncodeToString(sig), public), nil
}

func jwtBody(header map[string]string, claims map[string]any) (string, error) {
	h, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	return b64.EncodeToString(h) + "." + b64.EncodeToString(c), nil
}

// Web sends a message to one browser. subject is a mailto: or https: contact for the push service.
func Web(ctx context.Context, sub Subscription, m Message, subject, public, private string) error {
	payload, err := json.Marshal(m)
	if err != nil {
		return err
	}
	body, err := Encrypt(sub, payload)
	if err != nil {
		return err
	}
	auth, err := vapid(sub.Endpoint, subject, public, private, time.Now())
	if err != nil {
		return err
	}
	res, err := httpclient.Timeout(15*time.Second).
		Headers(map[string]string{"Authorization": auth, "TTL": "86400", "Content-Encoding": "aes128gcm", "Urgency": "normal"}).
		Body(body, "application/octet-stream").Post(ctx, sub.Endpoint)
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	if res.Status == 404 || res.Status == 410 {
		return ErrGone
	}
	if res.Failed() {
		return fmt.Errorf("push: the browser's push service answered %d: %.200s", res.Status, res.Text())
	}

	return nil
}

// Account is the Firebase service account JSON an admin downloads from the Firebase console.
type Account struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// ParseAccount reads and checks a service account JSON file.
func ParseAccount(raw string) (Account, error) {
	var a Account
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return a, errors.New("this is not a Firebase service account JSON file")
	}
	if a.ProjectID == "" || a.ClientEmail == "" || a.PrivateKey == "" {
		return a, errors.New("the service account needs project_id, client_email and private_key")
	}
	if _, err := a.key(); err != nil {
		return a, err
	}
	if a.TokenURI == "" {
		a.TokenURI = "https://oauth2.googleapis.com/token"
	}

	return a, nil
}

func (a Account) key() (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(a.PrivateKey))
	if block == nil {
		return nil, errors.New("the service account's private_key is not a PEM key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("the service account's private_key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("the service account's private_key is not an RSA key")
	}

	return key, nil
}

// accessToken trades a signed service-account token for a Google access token, kept for 50 minutes.
func (a Account) accessToken(ctx context.Context) (string, error) {
	return cache.Remember(ctx, "fcm-token:"+a.ClientEmail, 50*time.Minute, func(ctx context.Context) (string, error) {
		key, err := a.key()
		if err != nil {
			return "", err
		}
		now := time.Now()
		signing, err := jwtBody(map[string]string{"typ": "JWT", "alg": "RS256"}, map[string]any{
			"iss": a.ClientEmail, "scope": "https://www.googleapis.com/auth/firebase.messaging",
			"aud": a.TokenURI, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
		})
		if err != nil {
			return "", err
		}
		digest := sha256.Sum256([]byte(signing))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		if err != nil {
			return "", err
		}
		res, err := httpclient.Timeout(15*time.Second).Form(url.Values{
			"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
			"assertion":  {signing + "." + b64.EncodeToString(sig)},
		}).Post(ctx, a.TokenURI)
		if err != nil {
			return "", fmt.Errorf("firebase sign-in: %w", err)
		}
		if res.Failed() {
			return "", fmt.Errorf("firebase sign-in answered %d: %.200s", res.Status, res.Text())
		}
		body, err := res.JSON[struct {
			AccessToken string `json:"access_token"`
		}]()
		if err != nil || body.AccessToken == "" {
			return "", fmt.Errorf("firebase sign-in gave no access token: %.200s", res.Text())
		}

		return body.AccessToken, nil
	})
}

// Android sends a message to one copy of the app through Firebase Cloud Messaging.
func Android(ctx context.Context, a Account, token string, m Message) error {
	access, err := a.accessToken(ctx)
	if err != nil {
		return err
	}
	res, err := httpclient.Timeout(15*time.Second).Token(access).JSON(map[string]any{
		"message": map[string]any{
			"token":        token,
			"notification": map[string]string{"title": m.Title, "body": m.Body},
			"data":         map[string]string{"url": m.URL},
			"android":      map[string]any{"notification": map[string]string{"channel_id": "prostuti"}},
		},
	}).Post(ctx, "https://fcm.googleapis.com/v1/projects/"+url.PathEscape(a.ProjectID)+"/messages:send")
	if err != nil {
		return fmt.Errorf("firebase: %w", err)
	}
	if res.Status == 404 || (res.Status == 400 && strings.Contains(res.Text(), "UNREGISTERED")) {
		return ErrGone
	}
	if res.Failed() {
		return fmt.Errorf("firebase answered %d: %.200s", res.Status, res.Text())
	}

	return nil
}

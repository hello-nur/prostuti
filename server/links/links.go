// Package links keeps the numbers of records out of the website's addresses. A page such as /groups/12 is
// /groups/<17 letters>, made from the kind of record, its number and the app's key, so nobody can count up to someone
// else's page. The letters stay the same for a record, so a link can be saved and shared. Who may open a page is still
// decided by each handler; this only makes pages impossible to guess.
//
// Handlers, jobs and stored notifications keep using numbers. Middleware turns the numbers in what a page sends to the
// browser into letters, and the letters in what the browser sends back into numbers. The app's API keeps the numbers.
package links

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"math/bits"
	"strings"
	"sync"

	"go.laravel.com/config"
)

// size is how long a sealed number is.
const size = 17

// maxID is the largest number that fits.
const maxID = 1<<48 - 1

// A sealer seals with one key.
type sealer struct{ check, mask cipher.Block }

// Sealer seals and opens the numbers of records. The first key seals; older keys still open their links.
type Sealer struct{ keys []sealer }

// New makes a sealer from the app's key and the keys it had before.
func New(key string, previous ...string) *Sealer {
	s := &Sealer{}
	for _, k := range append([]string{key}, previous...) {
		s.keys = append(s.keys, sealer{check: block("links check " + k), mask: block("links mask " + k)})
	}

	return s
}

func block(secret string) cipher.Block {
	key := sha256.Sum256([]byte(secret))
	b, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}

	return b
}

var (
	sealersMu sync.Mutex
	sealers   = map[string]*Sealer{}
)

// From returns the sealer of the running app.
func From(ctx context.Context) *Sealer {
	app := config.From(ctx).App
	name := app.Key + "," + strings.Join(app.PreviousKeys, ",")
	sealersMu.Lock()
	defer sealersMu.Unlock()
	s := sealers[name]
	if s == nil {
		s = New(app.Key, app.PreviousKeys...)
		sealers[name] = s
	}

	return s
}

// tag is the check on a kind and number, which also hides the number.
func (s sealer) tag(kind string, id uint64) [6]byte {
	var in, out [aes.BlockSize]byte
	name := sha256.Sum256([]byte(kind))
	copy(in[:8], name[:])
	binary.BigEndian.PutUint64(in[8:], id)
	s.check.Encrypt(out[:], in[:])

	return [6]byte(out[:6])
}

// cover hides or shows the six bytes of a number under its check.
func (s sealer) cover(tag [6]byte, number []byte) {
	var in, out [aes.BlockSize]byte
	copy(in[:], tag[:])
	s.mask.Encrypt(out[:], in[:])
	subtle.XORBytes(number, number, out[:6])
}

// Seal is the text that stands for a record in an address. Zero and less, which no record has, are empty.
func (s *Sealer) Seal(kind Kind, id int64) string {
	if id <= 0 || id > maxID {
		return ""
	}
	key := s.keys[0]
	tag := key.tag(string(kind), uint64(id))
	var number [8]byte
	binary.BigEndian.PutUint64(number[:], uint64(id))
	key.cover(tag, number[2:])

	return encode([12]byte(append(tag[:], number[2:]...)))
}

// Open returns the number a text of this kind stands for.
func (s *Sealer) Open(kind Kind, text string) (int64, bool) {
	raw, ok := decode(text)
	if !ok {
		return 0, false
	}
	for _, key := range s.keys {
		if id := key.open(raw); check(key, kind, id, raw) {
			return int64(id), true
		}
	}

	return 0, false
}

// OpenAny opens a text of any kind, for forms, where the field already says what it is.
func (s *Sealer) OpenAny(text string) (int64, bool) {
	raw, ok := decode(text)
	if !ok {
		return 0, false
	}
	for _, key := range s.keys {
		id := key.open(raw)
		for _, kind := range kinds {
			if check(key, kind, id, raw) {
				return int64(id), true
			}
		}
	}

	return 0, false
}

// letters are all a link holds, so no chat app cuts a sign off its end.
const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func encode(raw [12]byte) string {
	high, low := uint64(binary.BigEndian.Uint32(raw[:4])), binary.BigEndian.Uint64(raw[4:])
	var out [size]byte
	for i := size - 1; i >= 0; i-- {
		rest := high % 62
		high /= 62
		low, rest = bits.Div64(rest, low, 62)
		out[i] = letters[rest]
	}

	return string(out[:])
}

func decode(text string) (raw [12]byte, ok bool) {
	if len(text) != size {
		return raw, false
	}
	var high, low uint64
	for i := range len(text) {
		digit := strings.IndexByte(letters, text[i])
		if digit < 0 {
			return raw, false
		}
		over, next := bits.Mul64(low, 62)
		sum, carry := bits.Add64(next, uint64(digit), 0)
		high, low = high*62+over+carry, sum
		if high > 1<<32-1 {
			return raw, false
		}
	}
	binary.BigEndian.PutUint32(raw[:4], uint32(high))
	binary.BigEndian.PutUint64(raw[4:], low)

	return raw, true
}

func (s sealer) open(raw [12]byte) uint64 {
	var number [8]byte
	copy(number[2:], raw[6:])
	s.cover([6]byte(raw[:6]), number[2:])

	return binary.BigEndian.Uint64(number[:])
}

func check(key sealer, kind Kind, id uint64, raw [12]byte) bool {
	tag := key.tag(string(kind), id)

	return subtle.ConstantTimeCompare(tag[:], raw[:6]) == 1
}

// digits reports whether text is a plain number.
func digits(text string) bool {
	if text == "" {
		return false
	}
	for i := range len(text) {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}

	return true
}

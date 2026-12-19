package push

import (
	"crypto/ecdh"
	"strings"
	"testing"
	"time"
)

// The example from RFC 8291, appendix A.
func TestEncryptMatchesTheRFCExample(t *testing.T) {
	asPrivate, _ := decode("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	uaPublic, _ := decode("BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4")
	authSecret, _ := decode("BTBZMqHH6r4Tts7J_aSIgg")
	salt, _ := decode("DGv6ra1nlYgDCS1FRnbzlw")
	as, err := ecdh.P256().NewPrivateKey(asPrivate)
	if err != nil {
		t.Fatal(err)
	}
	ua, err := ecdh.P256().NewPublicKey(uaPublic)
	if err != nil {
		t.Fatal(err)
	}
	out, err := seal(as, ua, authSecret, salt, []byte("When I grow up, I want to be a watermelon"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := b64.EncodeToString(out); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestVAPIDHeaderNamesThePushServiceAndThePublicKey(t *testing.T) {
	public, private, err := NewVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	header, err := vapid("https://fcm.googleapis.com/fcm/send/abc", "mailto:help@prostuti.com", public, private, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(header, "vapid t=") || !strings.HasSuffix(header, ", k="+public) || strings.Count(header, ".") != 2 {
		t.Fatalf("unexpected header %q", header)
	}
}

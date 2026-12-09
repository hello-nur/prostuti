package twofactor

import (
	"testing"
	"time"
)

func TestCodesMatchTheRFCTestVectors(t *testing.T) {
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	cases := map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"}

	for unix, want := range cases {
		got, err := Code(secret, time.Unix(unix, 0))
		if err != nil || got != want {
			t.Errorf("at %d: want %s, got %s (%v)", unix, want, got, err)
		}
	}
}

func TestValidAcceptsTheNeighbouringStepOnly(t *testing.T) {
	secret, err := NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	code, _ := Code(secret, now.Add(-30*time.Second))

	if !Valid(secret, code, now) {
		t.Fatal("the previous step's code should still work")
	}
	if Valid(secret, code, now.Add(2*time.Minute)) {
		t.Fatal("a code two minutes old should fail")
	}
	if Valid(secret, "12345", now) {
		t.Fatal("short codes should fail")
	}
}

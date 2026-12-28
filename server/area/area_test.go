package area

import "testing"

func TestListIsInOrder(t *testing.T) {
	list := spans()
	for i, s := range list {
		if s.last.Less(s.first) || (i > 0 && !list[i-1].last.Less(s.first)) {
			t.Fatalf("range %d (%s–%s) is out of order", i, s.first, s.last)
		}
	}
}

func TestAddressesOutsideTheListHaveNoArea(t *testing.T) {
	for _, ip := range []string{"", "nonsense", "127.0.0.1", "8.8.8.8", "::1"} {
		if got := Of(ip); got != "" {
			t.Errorf("Of(%q) = %q, want nothing", ip, got)
		}
	}
}

func TestAddressesOfBangladeshHaveADistrict(t *testing.T) {
	first := spans()[0]
	if got := Of("::ffff:" + first.first.String()); got != first.place || got == "" {
		t.Errorf("got %q, want %q", got, first.place)
	}
	if got := Of("14.1.100.7"); got != "Dhaka" {
		t.Errorf("got %q, want Dhaka", got)
	}
}

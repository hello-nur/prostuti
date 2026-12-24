package assets

import "testing"

func TestAccepts(t *testing.T) {
	for header, want := range map[string]bool{
		"gzip, deflate, br, zstd": true, "br": true, "gzip;q=1.0, br;q=0.8": true,
		"": false, "gzip": false, "br;q=0": false, "br; q=0.0, gzip": false,
	} {
		if got := accepts(header, "br"); got != want {
			t.Errorf("%q: got %v", header, got)
		}
	}
}

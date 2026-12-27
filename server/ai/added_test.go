package ai

import (
	"net/http"
	"strings"
	"testing"
)

func TestAnAddedServiceCannotReachTheServersOwnNetwork(t *testing.T) {
	for _, address := range []string{"127.0.0.1:1", "10.0.0.5:1", "169.254.169.254:1", "[::ffff:192.168.1.1]:1"} {
		res, err := (&http.Client{Transport: directly()}).Get("http://" + address)
		if err == nil {
			_ = res.Body.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "not a public website") {
			t.Errorf("%s: got %v", address, err)
		}
	}
}

// directly is outside without the proxy a developer's computer may use, which would connect in its place.
func directly() http.RoundTripper {
	transport := outside.(*http.Transport).Clone()
	transport.Proxy = nil

	return transport
}

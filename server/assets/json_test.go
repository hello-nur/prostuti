package assets

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"
)

func TestJSONIsCompressedForBrowsersThatReadIt(t *testing.T) {
	long := strings.Repeat("প্রশ্ন ", 500)
	answer := func(accepts string, res *web.Response) *web.Response {
		hr := httptest.NewRequest(http.MethodGet, "/", nil)
		hr.Header.Set("Accept-Encoding", accepts)

		return JSON{}.Handle(&web.Request{Request: hr}, func(*web.Request) *web.Response { return res })
	}

	res := answer("gzip, br", web.JSON(long))
	if res.Header.Get("Content-Encoding") != "gzip" || res.Header.Get("Vary") != "Accept-Encoding" || len(res.Body) > 1000 {
		t.Fatalf("want compressed JSON, got %v and %d bytes", res.Header, len(res.Body))
	}
	plain, err := gzip.NewReader(strings.NewReader(string(res.Body)))
	if err != nil {
		t.Fatal(err)
	}
	if body, err := io.ReadAll(plain); err != nil || string(body) != `"`+long+`"` {
		t.Fatalf("the answer changed on the way: %v", err)
	}

	for name, res := range map[string]*web.Response{
		"a browser that cannot read it": answer("", web.JSON(long)),
		"a short answer":                answer("gzip", web.JSON("ok")),
		"a page":                        answer("gzip", web.HTML(long)),
	} {
		if res.Header.Get("Content-Encoding") != "" {
			t.Errorf("%s was compressed", name)
		}
	}
}

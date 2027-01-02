package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/storage"

	"app/tests"
)

func TestBuiltFilesAreSentCompressedAndKeptByBrowsers(t *testing.T) {
	client := tests.New(t)
	dir := config.From(client.Context()).App.PublicPath("build", "assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"test-only.js": "plain", "test-only.js.br": "brotli", "test-only.js.gz": "gzip", "test-only.css": "alone"} {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(file) })
	}
	const year = "public, max-age=31536000, immutable"

	for accepted, want := range map[string][2]string{
		"gzip, deflate, br, zstd": {"br", "brotli"},
		"gzip":                    {"gzip", "gzip"},
	} {
		client.WithHeader("Accept-Encoding", accepted).Get("/build/assets/test-only.js").AssertOK().
			AssertHeader("Content-Encoding", want[0]).AssertHeader("Content-Type", "text/javascript; charset=utf-8").
			AssertHeader("Cache-Control", year).AssertHeader("Vary", "Accept-Encoding").AssertSee(want[1])
	}
	client.WithHeader("Accept-Encoding", "identity").Get("/build/assets/test-only.js").AssertOK().
		AssertHeaderMissing("Content-Encoding").AssertHeader("Cache-Control", year).AssertSee("plain")
	client.WithHeader("Accept-Encoding", "br").Get("/build/assets/test-only.css").AssertOK().
		AssertHeaderMissing("Content-Encoding").AssertHeader("Cache-Control", year).AssertSee("alone")
	client.WithHeader("Accept-Encoding", "br").Get("/build/assets/missing.js").AssertNotFound().AssertHeaderMissing("Content-Encoding")
}

func TestPicturesAreKeptByBrowsers(t *testing.T) {
	client := tests.New(t)
	if err := storage.Use("public").Put(client.Context(), "site/logo.png", []byte("logo")); err != nil {
		t.Fatal(err)
	}

	client.Get("/storage/site/logo.png").AssertOK().AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	client.Get("/images/home/desk/tall-day.webp").AssertOK().AssertHeader("Cache-Control", "public, max-age=604800")
	client.Get("/images/missing.webp").AssertNotFound().AssertHeaderMissing("Cache-Control")
	client.Get("/sw.js").AssertOK().AssertHeaderMissing("Cache-Control")
}

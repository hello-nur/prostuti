package sharecards_test

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	"app/sharecards"
)

func TestDrawMakesASquarePNG(t *testing.T) {
	out, err := sharecards.Draw(sharecards.Card{Headline: "30-day streak", Detail: "Practised every day for a month on Prostuti", Name: "Rahim Uddin", Site: "Prostuti"})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 1080 || b.Dy() != 1080 {
		t.Fatalf("want 1080×1080, got %v", b)
	}
	if path := os.Getenv("SHARECARD_OUT"); path != "" {
		_ = os.WriteFile(path, out, 0o644)
	}
}

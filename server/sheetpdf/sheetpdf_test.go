package sheetpdf

import (
	"bytes"
	"os"
	"strings"
	"testing"

	pdfread "github.com/ledongthuc/pdf"
)

const sample = `# গতির সমীকরণ
- v = u + at
- s = ut + ½at²
- v² = u² + 2as
## বল ও ভরবেগ
**নিউটনের দ্বিতীয় সূত্র:** F = ma, যেখানে θ কোণ এবং Δv বেগের পরিবর্তন।
ভরবেগ p = mv → একক kg·m/s
- কার্য W = Fs cosθ ≤ Fs
- H₂O, CO₂, 10⁻³ m

Plain English line with **bold** words that should wrap over more than one line when it is long enough to need it, like this.`

func TestRenderMakesOnePagePDF(t *testing.T) {
	out, err := Render(Sheet{Title: "Physics · Chapter 3: Motion", Subtitle: "পদার্থবিজ্ঞান · অধ্যায় ৩: গতি", Body: sample, Footer: "prostuti.example · free practice"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatal("not a PDF")
	}
	if os.Getenv("SHEET_OUT") != "" {
		os.WriteFile(os.Getenv("SHEET_OUT"), out, 0o644)
	}
	r, err := pdfread.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	if r.NumPage() != 1 {
		t.Fatalf("pages = %d", r.NumPage())
	}
	text, err := r.Page(1).GetPlainText(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Physics") {
		t.Fatalf("title missing from %q", text)
	}
}

func TestLongSheetStaysOnOnePage(t *testing.T) {
	out, err := Render(Sheet{Title: "Long", Body: strings.Repeat("- a long line of facts to remember for the exam\n", 200)})
	if err != nil {
		t.Fatal(err)
	}
	r, err := pdfread.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	if r.NumPage() != 1 {
		t.Fatalf("pages = %d", r.NumPage())
	}
}

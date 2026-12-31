package booktext

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const sample = "Opening *Oryza* and 2*3*4.\n\n> **Remember**\n> - a\n> - b\n\n## First\n\nTwo lines\nof one <b>paragraph</b>, `code`, **bold *both***.\n\n### Small\n\n" +
	"| A | B |\n| --- | --- |\n| 1 | $x^2$ |\n\n3. three\n4. four\n\n![Cell](/images/cell.svg)\n![Bad](//evil.test/x.svg)\n\n" +
	"```slider\nHow long?\nrange: 0 10 1 days\n<svg viewBox=\"0 0 9 9\">\n<rect width=\"{1..9}\"/>\n</svg>\n# 0 | Start\nNothing yet.\n# 5 | Half\n## not a lesson\n```\n\n## Second\n\nEnd."

func TestATextBecomesLessons(t *testing.T) {
	lessons := Lessons(sample)
	if len(lessons) != 3 || lessons[0].Name != "" || lessons[1].Name != "First" || lessons[2].Name != "Second" {
		t.Fatalf("got %d lessons: %+v", len(lessons), lessons)
	}
	if got, want := string(lessons[0].HTML()), "<p>Opening <em>Oryza</em> and 2*3*4.</p>\n<aside><p><strong>Remember</strong></p>\n<ul><li>a</li><li>b</li></ul>\n</aside>\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	first := string(lessons[1].HTML())
	for _, want := range []string{
		"<p>Two lines of one &lt;b&gt;paragraph&lt;/b&gt;, <code>code</code>, <strong>bold <em>both</em></strong>.</p>",
		"<h3>Small</h3>", "<tr><th>A</th><th>B</th></tr><tr><td>1</td><td>$x^2$</td></tr>", `<ol start="3"><li>three</li><li>four</li></ol>`,
		`<figure><img src="/images/cell.svg" alt="Cell" loading="lazy"><figcaption>Cell</figcaption></figure>`,
		"<section data-activity=\"```slider\nHow long?", "<p><strong>How long?</strong></p>", "%3Crect%20width=%221%22%2F%3E",
		"<dt>Start</dt><dd>Nothing yet.</dd><dt>Half</dt>",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("no %q in\n%s", want, first)
		}
	}
	if strings.Contains(first, `src="//evil`) {
		t.Error("a picture from another site is shown")
	}
}

func TestEveryStarterChapterIsDrawnWhole(t *testing.T) {
	files, err := filepath.Glob("../database/seeders/data/reading/*/*.md")
	if err != nil || len(files) == 0 {
		t.Fatal("no chapters", err)
	}
	source := regexp.MustCompile(`data-activity="[^"]*"`)
	left := regexp.MustCompile("\\*\\*|```|(?m)^#|^\\||!\\[")
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		activities := 0
		for _, l := range Lessons(string(body)) {
			html := string(l.HTML())
			activities += len(source.FindAllString(html, -1))
			if sign := left.FindString(source.ReplaceAllString(html, "")); sign != "" {
				t.Errorf("%s, %q: %q is not drawn", file, l.Name, sign)
			}
		}
		if want := len(regexp.MustCompile("(?m)^```(steps|try|slider|tap)").FindAllString(string(body), -1)); activities != want {
			t.Errorf("%s has %d activities, but %d are drawn", file, want, activities)
		}
	}
}

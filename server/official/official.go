// Package official reads the public notice pages of the education boards and NCTB: it finds the notices in a page and
// decides which of them a student would want.
package official

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/unicode/norm"
)

// Entry is one notice in a list: its title, the file or page it opens, and the day it was published when the page says.
type Entry struct {
	Title string
	Link  string
	Date  *time.Time
}

// Blocked reports a page that asks visitors to prove they are human, which a program must not get around.
func Blocked(body []byte) bool {
	return bytes.Contains(body, []byte("not a robot")) || bytes.Contains(body, []byte("cf-challenge"))
}

// Parse finds the dated notices of a page: boards list them in tables, lists or plain blocks, each with a title, a link and
// a date. With undated, it reads table rows and list items that have no date too, for pages that list only files.
func Parse(page string, body []byte, undated bool) ([]Entry, error) {
	base, err := url.Parse(page)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("read page: %w", err)
	}
	l := &list{base: base, seen: map[string]bool{}, undated: undated}
	l.visit(doc)

	return l.entries, nil
}

type list struct {
	base    *url.URL
	entries []Entry
	seen    map[string]bool
	undated bool
}

// visit takes the smallest block that is a whole notice, and reports whether n holds one.
func (l *list) visit(n *html.Node) bool {
	found := false
	for c := range n.ChildNodes() {
		found = l.visit(c) || found
	}
	if found || n.Type != html.ElementNode {
		return found
	}
	row := n.DataAtom == atom.Tr || n.DataAtom == atom.Li
	if !row && n.DataAtom != atom.Div {
		return false
	}
	e, ok := readRow(l.base, n)
	if !ok || e.Date == nil && !(l.undated && row) {
		return false
	}
	if !l.seen[e.Link] {
		l.seen[e.Link] = true
		l.entries = append(l.entries, e)
	}

	return true
}

// readRow takes the longest text that is not a date as the title, and prefers a PDF over a page as the link.
func readRow(base *url.URL, row *html.Node) (Entry, bool) {
	var e Entry
	for d := range row.Descendants() {
		switch {
		case d.Type == html.TextNode && !hidden(d):
			text := Clean(d.Data)
			if day := findDate(text); day != nil && utf8.RuneCountInString(text) < 40 {
				if e.Date == nil {
					e.Date = day
				}
				continue
			}
			if utf8.RuneCountInString(text) > utf8.RuneCountInString(e.Title) {
				e.Title = text
			}
		case d.Type == html.ElementNode && d.DataAtom == atom.A:
			link := absolute(base, attr(d, "href"))
			if link != "" && (e.Link == "" || isPDF(link) && !isPDF(e.Link)) {
				e.Link = link
			}
		}
	}

	return e, e.Link != "" && utf8.RuneCountInString(e.Title) >= 8
}

func hidden(n *html.Node) bool {
	p := n.Parent
	return p != nil && (p.DataAtom == atom.Script || p.DataAtom == atom.Style)
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}

	return ""
}

func absolute(base *url.URL, href string) string {
	if href == "" || strings.HasPrefix(href, "#") {
		return ""
	}
	u, err := base.Parse(href)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" {
		return ""
	}

	return u.String()
}

func isPDF(link string) bool { return strings.Contains(strings.ToLower(link), ".pdf") }

var joiners = strings.NewReplacer("\u200c", "", "\u200d", "", "\ufeff", "", "\u00a0", " ")

// Clean writes text one way: Bangla letters have more than one spelling in Unicode, and boards mix them.
func Clean(s string) string {
	return strings.Join(strings.Fields(joiners.Replace(norm.NFC.String(s))), " ")
}

var banglaDigits = strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9")

var (
	dayFirst  = regexp.MustCompile(`\b(\d{1,2})[-/.](\d{1,2})[-/.](20\d{2})\b`)
	yearFirst = regexp.MustCompile(`\b(20\d{2})[-/](\d{1,2})[-/](\d{1,2})\b`)
	monthName = regexp.MustCompile(`(?i)\b(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+(?:0\s+)?(\d{1,2}),?\s+(20\d{2})\b`)
	nameLast  = regexp.MustCompile(`(?i)\b(\d{1,2})[\s-]+(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?,?[\s-]+(20\d{2})\b`)
	months    = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
)

func findDate(s string) *time.Time {
	s = banglaDigits.Replace(s)
	month := func(name string) string { return strconv.Itoa(slices.Index(months, strings.ToLower(name)) + 1) }
	if m := yearFirst.FindStringSubmatch(s); m != nil {
		return day(m[1], m[2], m[3])
	}
	if m := dayFirst.FindStringSubmatch(s); m != nil {
		return day(m[3], m[2], m[1])
	}
	if m := monthName.FindStringSubmatch(s); m != nil {
		return day(m[3], month(m[1]), m[2])
	}
	if m := nameLast.FindStringSubmatch(s); m != nil {
		return day(m[3], month(m[2]), m[1])
	}

	return nil
}

func day(year, month, date string) *time.Time {
	y, _ := strconv.Atoi(year)
	m, _ := strconv.Atoi(month)
	d, _ := strconv.Atoi(date)
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if t.Month() != time.Month(m) || t.Day() != d {
		return nil
	}

	return &t
}

// Package booktext draws the short Markdown that chapters are written in as HTML, for pages that search engines and
// visitors read. resources/js/lib/bookText.ts reads the same text for the reader of signed-in students; change both together.
package booktext

import (
	"html/template"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Lesson is one part of a chapter. The opening, before the first lesson, has no name.
type Lesson struct {
	Name  string
	lines []string
}

var (
	opens    = regexp.MustCompile("^```(steps|try|slider|tap)\\s*$")
	lesson   = regexp.MustCompile(`^##\s+(.*\S)`)
	heading  = regexp.MustCompile(`^#{3,6}\s+(.*)$`)
	rule     = regexp.MustCompile(`^-{3,}$`)
	bullet   = regexp.MustCompile(`^\s*[-*•]\s+(.*)$`)
	numbered = regexp.MustCompile(`^\s*(\d+)[.)]\s+(.*)$`)
	figure   = regexp.MustCompile(`^!\[(.*)\]\(([^)\s]+)\)$`)
	divider  = regexp.MustCompile(`^:?-+:?$`)
	starts   = regexp.MustCompile("^(#{2,6}\\s|```(steps|try|slider|tap)|-{3,}\\s*$|>|\\||!\\[|\\s*[-*•]\\s|\\s*\\d+[.)]\\s)")
	safe     = regexp.MustCompile(`^(/([^/]|$)|https://)`)
	partName = regexp.MustCompile(`^#\s+(.+)$`)
	moving   = regexp.MustCompile(`\{(-?[\d.]+)\.\.-?[\d.]+(?:@-?[\d.]+\.\.-?[\d.]+)?\}`)
	marks    = regexp.MustCompile("\\*\\*((?:[^*]|\\*[^*]+\\*)+)\\*\\*|`([^`]+)`|\\*([^*\\s][^*]*)\\*")
)

func closes(line string) bool { return strings.HasPrefix(line, "```") }

// Lessons splits a chapter's text: "## " starts a lesson, and what comes before the first is the opening.
func Lessons(body string) []Lesson {
	var all []Lesson
	now, inside := Lesson{}, false
	end := func() {
		if now.Name != "" || strings.TrimSpace(strings.Join(now.lines, "")) != "" {
			all = append(all, now)
		}
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if inside && closes(line) || !inside && opens.MatchString(line) {
			inside = !inside
		}
		if m := lesson.FindStringSubmatch(line); m != nil && !inside {
			end()
			now = Lesson{Name: m[1]}
			continue
		}
		now.lines = append(now.lines, line)
	}
	end()

	return all
}

// HTML is the lesson without its name. The look of its parts is .book-text in resources/css/app.css.
func (l Lesson) HTML() template.HTML {
	var out strings.Builder
	draw(&out, l.lines)

	return template.HTML(out.String()) //nolint:gosec // Every part is escaped below.
}

func draw(out *strings.Builder, lines []string) {
	write := func(parts ...string) {
		for _, p := range parts {
			out.WriteString(p)
		}
	}
	for i := 0; i < len(lines); {
		line := strings.TrimRight(lines[i], " \t")
		pic := figure.FindStringSubmatch(strings.TrimSpace(line))
		switch {
		case strings.TrimSpace(line) == "" || rule.MatchString(line):
			i++
		case opens.MatchString(line):
			from := i
			for i++; i < len(lines) && !closes(lines[i]); i++ {
			}
			write(activity(opens.FindStringSubmatch(line)[1], lines[from+1:i]))
			i++
		case heading.MatchString(line):
			write("<h3>", inline(heading.FindStringSubmatch(line)[1]), "</h3>\n")
			i++
		case pic != nil && safe.MatchString(pic[2]):
			write("<figure>", image(pic[2], pic[1]), "<figcaption>", inline(pic[1]), "</figcaption></figure>\n")
			i++
		case strings.HasPrefix(line, ">"):
			var inside []string
			for ; i < len(lines) && strings.HasPrefix(lines[i], ">"); i++ {
				inside = append(inside, strings.TrimPrefix(lines[i][1:], " "))
			}
			write("<aside>")
			draw(out, inside)
			write("</aside>\n")
		case strings.HasPrefix(line, "|"):
			tag := "th"
			write(`<div class="book-table"><table>`)
			for ; i < len(lines) && strings.HasPrefix(lines[i], "|"); i++ {
				row, divides := cells(lines[i]), true
				for _, c := range row {
					divides = divides && divider.MatchString(c)
				}
				if divides {
					continue
				}
				write("<tr>")
				for _, c := range row {
					write("<", tag, ">", inline(c), "</", tag, ">")
				}
				write("</tr>")
				tag = "td"
			}
			write("</table></div>\n")
		case bullet.MatchString(line):
			write("<ul>")
			for ; i < len(lines) && bullet.MatchString(lines[i]); i++ {
				write("<li>", inline(bullet.FindStringSubmatch(lines[i])[1]), "</li>")
			}
			write("</ul>\n")
		case numbered.MatchString(line):
			write(`<ol start="`, escape(numbered.FindStringSubmatch(line)[1]), `">`)
			for ; i < len(lines) && numbered.MatchString(lines[i]); i++ {
				write("<li>", inline(numbered.FindStringSubmatch(lines[i])[2]), "</li>")
			}
			write("</ol>\n")
		default:
			words := []string{strings.TrimSpace(line)}
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "" && !starts.MatchString(lines[i]); i++ {
				words = append(words, strings.TrimSpace(lines[i]))
			}
			write("<p>", inline(strings.Join(words, " ")), "</p>\n")
		}
	}
}

func cells(line string) []string {
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return parts
}

type part struct{ name, text, src string }

// activity is a picture that moves with the student. Here it is its question, one picture and what each part says, with the
// text it is written in beside it, from which resources/js/public.ts builds the one that can be worked.
func activity(kind string, lines []string) string {
	all, svg := []part{{}}, ""
	for _, raw := range lines {
		line, now := strings.TrimSpace(raw), &all[len(all)-1]
		pic := figure.FindStringSubmatch(line)
		switch {
		case svg != "" || strings.HasPrefix(line, "<svg"):
			svg += line + "\n"
			if strings.HasSuffix(line, "</svg>") {
				// At the start of a slider, each {from..to} in its drawing is from.
				now.src, svg = "data:image/svg+xml,"+url.PathEscape(moving.ReplaceAllString(svg, "$1")), ""
			}
		case line == "" || kind == "slider" && strings.HasPrefix(line, "range:"):
		case partName.MatchString(line):
			name := partName.FindStringSubmatch(line)[1]
			if _, after, ok := strings.Cut(name, "|"); ok && (kind == "slider" || kind == "tap") {
				name = strings.TrimSpace(after)
			}
			all = append(all, part{name: name})
		case pic != nil:
			if safe.MatchString(pic[2]) {
				now.src = pic[2]
			}
		default:
			now.text = strings.TrimSpace(now.text + " " + line)
		}
	}
	head, parts := all[0], all[1:]
	if len(parts) == 0 {
		return ""
	}
	src, alt := head.src, head.text
	if src == "" {
		src, alt = parts[0].src, parts[0].name
	}

	var out strings.Builder
	out.WriteString(`<section data-activity="` + escape("```"+kind+"\n"+strings.Join(lines, "\n")+"\n```") + `">`)
	if head.text != "" {
		out.WriteString("<p><strong>" + inline(head.text) + "</strong></p>")
	}
	if src != "" {
		out.WriteString(image(src, alt))
	}
	out.WriteString("<dl>")
	for _, p := range parts {
		out.WriteString("<dt>" + inline(p.name) + "</dt><dd>" + inline(p.text) + "</dd>")
	}
	out.WriteString("</dl></section>\n")

	return out.String()
}

func image(src, alt string) string {
	return `<img src="` + escape(src) + `" alt="` + escape(alt) + `" loading="lazy">`
}

func escape(text string) string { return template.HTMLEscapeString(text) }

// inline draws the **bold**, *italic* and `code` words in a line, like Inline in resources/js/components/AIText.tsx. Math
// between dollar signs stays as it is written, and resources/js/public.ts typesets it.
func inline(text string) string {
	var out strings.Builder
	at := 0
	for from := 0; from < len(text); {
		m := marks.FindStringSubmatchIndex(text[from:])
		if m == nil {
			break
		}
		for i := range m {
			if m[i] >= 0 {
				m[i] += from
			}
		}
		if m[6] >= 0 && (joined(text[:m[0]], true) || joined(text[m[1]:], false)) {
			from = m[0] + 1 // A star inside a word or a sum, such as 2*3*4.
			continue
		}
		out.WriteString(escape(text[at:m[0]]))
		switch {
		case m[2] >= 0:
			out.WriteString("<strong>" + inline(text[m[2]:m[3]]) + "</strong>")
		case m[4] >= 0:
			out.WriteString("<code>" + escape(text[m[4]:m[5]]) + "</code>")
		default:
			out.WriteString("<em>" + escape(text[m[6]:m[7]]) + "</em>")
		}
		at, from = m[1], m[1]
	}
	out.WriteString(escape(text[at:]))

	return out.String()
}

// joined reports whether a word or a star touches the end of text, or its start.
func joined(text string, end bool) bool {
	c, _ := utf8.DecodeRuneInString(text)
	if end {
		c, _ = utf8.DecodeLastRuneInString(text)
	}

	return c == '*' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

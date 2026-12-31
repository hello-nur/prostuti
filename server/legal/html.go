package legal

import (
	"html/template"
	"regexp"
	"strings"
)

var (
	line    = regexp.MustCompile(`^(#{1,6}|[-*•])\s+(.*)$`)
	heading = regexp.MustCompile(`^(.*?)(?:\s*\{#([\w-]+)\})?$`)
	inline  = regexp.MustCompile(`\*\*(.+?)\*\*|\[([^\]]+)\]\(([^)\s]+)\)`)
	safe    = regexp.MustCompile(`(?i)^(https?://|mailto:|tel:|/[^/]|/$|#)`)
)

// HTML draws a text the way resources/js/components/LegalText.tsx does: "## " starts a heading, "- " a bullet, an empty
// line a paragraph; **bold** and [words](address) work inside.
func HTML(text, site string) template.HTML {
	var out strings.Builder
	open := ""
	end := func() {
		if open != "" {
			out.WriteString("</" + open + ">\n")
		}
		open = ""
	}
	begin := func(tag string) bool {
		if open == tag {
			return false
		}
		end()
		open = tag
		out.WriteString("<" + tag + ">")

		return true
	}
	for raw := range strings.SplitSeq(strings.ReplaceAll(text, "{site}", site), "\n") {
		raw = strings.TrimSpace(raw)
		m := line.FindStringSubmatch(raw)
		switch {
		case raw == "":
			end()
		case m == nil:
			if !begin("p") {
				out.WriteString("<br>")
			}
			out.WriteString(words(raw))
		case strings.HasPrefix(m[1], "#"):
			end()
			h := heading.FindStringSubmatch(m[2])
			out.WriteString(`<h2 id="` + template.HTMLEscapeString(h[2]) + `">` + words(h[1]) + "</h2>\n")
		default:
			begin("ul")
			out.WriteString("<li>" + words(m[2]) + "</li>")
		}
	}
	end()

	return template.HTML(strings.ReplaceAll(out.String(), ` id=""`, "")) //nolint:gosec // Every part is escaped above.
}

// words escapes a line's text and draws its links and bold words.
func words(text string) string {
	var out strings.Builder
	at := 0
	for _, m := range inline.FindAllStringSubmatchIndex(text, -1) {
		out.WriteString(template.HTMLEscapeString(text[at:m[0]]))
		at = m[1]
		if m[2] >= 0 {
			out.WriteString("<strong>" + words(text[m[2]:m[3]]) + "</strong>")
			continue
		}
		label, address := text[m[4]:m[5]], text[m[6]:m[7]]
		if !safe.MatchString(address) {
			out.WriteString(template.HTMLEscapeString(text[m[0]:m[1]]))
			continue
		}
		out.WriteString(`<a href="` + template.HTMLEscapeString(address) + `">` + template.HTMLEscapeString(label) + "</a>")
	}
	out.WriteString(template.HTMLEscapeString(text[at:]))

	return out.String()
}

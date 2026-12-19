// Package sheetpdf draws a chapter's formula and summary sheet as a one-page A4 PDF. Bangla is shaped with HarfBuzz
// (through go-text), so joined letters print correctly, and the fonts are embedded, so the PDF reads the same on any
// phone. Text that does not fit on one page is shrunk, and at the smallest size cut at the last whole line.
package sheetpdf

import (
	"bytes"
	"compress/zlib"
	"embed"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

// The fonts, in the order a letter is looked for: Hind Siliguri for Bangla and English, then Noto Sans for Greek
// letters and small raised and lowered numbers, then Noto Sans Math for arrows and maths signs.
var fontNames = []string{"HindSiliguri-Regular.ttf", "NotoSans-sub.ttf", "NotoSansMath-sub.ttf"}

type typeface struct {
	data []byte
	face *font.Face
	upem float64
	asc  float64
	desc float64
}

var (
	loadOnce sync.Once
	faces    []*typeface
	loadErr  error
)

func load() ([]*typeface, error) {
	loadOnce.Do(func() {
		for _, name := range fontNames {
			data, err := fontFiles.ReadFile("fonts/" + name)
			if err != nil {
				loadErr = err
				return
			}
			face, err := font.ParseTTF(bytes.NewReader(data))
			if err != nil {
				loadErr = fmt.Errorf("parse %s: %w", name, err)
				return
			}
			t := &typeface{data: data, face: face, upem: float64(face.Upem()), asc: 0.9 * float64(face.Upem()), desc: -0.3 * float64(face.Upem())}
			if ext, ok := face.FontHExtents(); ok {
				t.asc, t.desc = float64(ext.Ascender), float64(ext.Descender)
			}
			faces = append(faces, t)
		}
	})

	return faces, loadErr
}

// Sheet is what goes on the page.
type Sheet struct {
	// Title is the chapter, such as "Physics · Chapter 3: Motion"; Subtitle sits under it in grey.
	Title    string
	Subtitle string
	// Body is short Markdown: "# " and "## " headings, "- " bullets, **bold** and plain lines.
	Body string
	// Footer is printed small at the bottom, such as the website address.
	Footer string
}

const (
	pageW, pageH = 595.28, 841.89
	margin       = 40.0
	minScale     = 0.62
)

// glyph is one shaped glyph, in font units from the start of its word.
type glyph struct {
	font int
	id   font.GID
	x, y float64
	adv  float64
	text string
}

type word struct {
	glyphs []glyph
	width  float64 // font units at size 1000 per em
	bold   bool
}

type block struct {
	kind  string // title, subtitle, h1, h2, bullet, line, gap, footer
	words [][]word
}

// line is a laid-out line on the page.
type line struct {
	size   float64
	x, y   float64
	words  []word
	bullet bool
	gray   bool
}

// Render draws the sheet as a PDF.
func Render(s Sheet) ([]byte, error) {
	fs, err := load()
	if err != nil {
		return nil, err
	}
	shaper := &shaping.HarfbuzzShaper{}
	blocks := parse(s, fs, shaper)

	var lines []line
	var rules []float64
	for scale := 1.0; ; scale -= 0.04 {
		var fits bool
		lines, rules, fits = layout(blocks, scale)
		if fits || scale-0.04 < minScale {
			break
		}
	}
	bullet := shapeWord(fs, shaper, "•", false)

	return write(fs, lines, rules, bullet), nil
}

var sizes = map[string]float64{"title": 18, "subtitle": 10, "h1": 14, "h2": 12, "bullet": 10.5, "line": 10.5, "footer": 8}

func parse(s Sheet, fs []*typeface, shaper *shaping.HarfbuzzShaper) []block {
	var blocks []block
	add := func(kind, text string) {
		blocks = append(blocks, block{kind: kind, words: shapeText(fs, shaper, text)})
	}
	add("title", s.Title)
	if s.Subtitle != "" {
		add("subtitle", s.Subtitle)
	}
	for _, raw := range strings.Split(strings.ReplaceAll(s.Body, "\r\n", "\n"), "\n") {
		text := strings.TrimSpace(raw)
		switch {
		case text == "":
			blocks = append(blocks, block{kind: "gap"})
		case strings.HasPrefix(text, "## "):
			add("h2", "**"+strings.TrimSpace(text[3:])+"**")
		case strings.HasPrefix(text, "# "):
			add("h1", "**"+strings.TrimSpace(text[2:])+"**")
		case strings.HasPrefix(text, "- "), strings.HasPrefix(text, "* "):
			add("bullet", strings.TrimSpace(text[2:]))
		default:
			add("line", text)
		}
	}
	if s.Footer != "" {
		add("footer", s.Footer)
	}

	return blocks
}

// shapeText splits a line into words, each shaped on its own; "**" turns bold on and off.
func shapeText(fs []*typeface, shaper *shaping.HarfbuzzShaper, text string) [][]word {
	var out [][]word
	bold := false
	for _, field := range strings.Fields(text) {
		// A word may switch bold part way, as in "**v**=u+at".
		var parts []word
		for i, piece := range strings.Split(field, "**") {
			if i > 0 {
				bold = !bold
			}
			if piece != "" {
				parts = append(parts, shapeWord(fs, shaper, piece, bold))
			}
		}
		if len(parts) > 0 {
			out = append(out, parts)
		}
	}

	return out
}

// pick is the first font that has the letter; marks and joiners stay with the letter before them.
func pick(fs []*typeface, r rune) int {
	for i, f := range fs {
		if _, ok := f.face.NominalGlyph(r); ok {
			return i
		}
	}

	return 0
}

func shapeWord(fs []*typeface, shaper *shaping.HarfbuzzShaper, text string, bold bool) word {
	runes := []rune(text)
	w := word{bold: bold}
	start := 0
	cur := -1
	flush := func(end int) {
		if end <= start {
			return
		}
		w.glyphs, w.width = appendRun(fs, shaper, runes[start:end], max(cur, 0), w.glyphs, w.width)
		start = end
	}
	for i, r := range runes {
		f := cur
		if cur < 0 || !(unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || r == 0x200C || r == 0x200D || r == 0x09CD) {
			f = pick(fs, r)
		}
		if f != cur && cur >= 0 {
			flush(i)
		}
		cur = f
	}
	flush(len(runes))

	return w
}

func scriptOf(runes []rune) language.Script {
	for _, r := range runes {
		if s := language.LookupScript(r); s != language.Common && s != language.Inherited && s != language.Unknown {
			return s
		}
	}

	return language.Latin
}

// appendRun shapes runes in one font and adds the glyphs after x, in units of 1000 per em.
func appendRun(fs []*typeface, shaper *shaping.HarfbuzzShaper, runes []rune, fi int, out []glyph, x float64) ([]glyph, float64) {
	f := fs[fi]
	script := scriptOf(runes)
	lang := language.NewLanguage("en")
	if script == language.Bengali {
		lang = language.NewLanguage("bn")
	}
	res := shaper.Shape(shaping.Input{
		Text: runes, RunStart: 0, RunEnd: len(runes), Direction: di.DirectionLTR,
		Face: f.face, Size: fixed.I(int(f.upem)), Script: script, Language: lang,
	})
	unit := 1000 / f.upem / 64
	seen := map[int]bool{}
	for _, g := range res.Glyphs {
		text := ""
		if !seen[g.ClusterIndex] {
			seen[g.ClusterIndex] = true
			end := min(g.ClusterIndex+max(g.RuneCount, 1), len(runes))
			text = string(runes[g.ClusterIndex:end])
		}
		out = append(out, glyph{
			font: fi, id: g.GlyphID, text: text,
			x: x + float64(g.XOffset)*unit, y: float64(g.YOffset) * unit, adv: float64(g.XAdvance) * unit,
		})
		x += float64(g.XAdvance) * unit
	}

	return out, x
}

// layout places the blocks at a scale and reports whether all of them fit on the page.
func layout(blocks []block, scale float64) ([]line, []float64, bool) {
	var lines []line
	var rules []float64
	y := margin
	bottom := pageH - margin - 14
	fits := true
	for _, b := range blocks {
		size := sizes[b.kind] * scale
		if b.kind == "title" || b.kind == "subtitle" || b.kind == "footer" {
			size = sizes[b.kind]
		}
		lead := size * 1.5
		switch b.kind {
		case "gap":
			y += 5 * scale
			continue
		case "h1":
			y += 6 * scale
		case "h2":
			y += 3 * scale
		case "footer":
			lines = append(lines, line{size: size, x: margin, y: pageH - margin + 4, words: flat(b.words), gray: true})
			continue
		}
		left := margin
		if b.kind == "bullet" {
			left += size * 1.2
		}
		width := pageW - margin - left
		space := 0.28 * 1000
		var cur []word
		var curW float64
		first := true
		emit := func() {
			if y+lead > bottom {
				fits = false
				return
			}
			lines = append(lines, line{size: size, x: left, y: y + size, words: cur, bullet: b.kind == "bullet" && first, gray: b.kind == "subtitle"})
			first = false
			y += lead
			cur, curW = nil, 0
		}
		for _, parts := range b.words {
			ww := 0.0
			for _, p := range parts {
				ww += p.width
			}
			gap := 0.0
			if len(cur) > 0 {
				gap = space
			}
			if len(cur) > 0 && (curW+gap+ww)*size/1000 > width {
				emit()
				gap = 0
			}
			if !fits {
				break
			}
			for i, p := range parts {
				shift := curW
				if i == 0 {
					shift += gap
				}
				cur = append(cur, offset(p, shift))
				curW = shift + p.width
			}
		}
		if fits && (len(cur) > 0 || b.kind == "line") {
			emit()
		}
		if b.kind == "subtitle" || (b.kind == "title" && len(blocks) > 1 && blocks[1].kind != "subtitle") {
			rules = append(rules, y-lead*0.2)
			y += 6
		}
		if !fits {
			break
		}
	}
	return lines, rules, fits
}

func flat(words [][]word) []word {
	var out []word
	x := 0.0
	for _, parts := range words {
		for i, p := range parts {
			if i == 0 && x > 0 {
				x += 0.28 * 1000
			}
			out = append(out, offset(p, x))
			x += p.width
		}
	}

	return out
}

// offset moves a word's glyphs right by dx.
func offset(w word, dx float64) word {
	g := make([]glyph, len(w.glyphs))
	for i, x := range w.glyphs {
		x.x += dx
		g[i] = x
	}

	return word{glyphs: g, width: w.width, bold: w.bold}
}

// pdf writes numbered objects and the cross-reference table.
type pdf struct {
	buf     bytes.Buffer
	offsets []int
}

func (p *pdf) obj(n int, body string) {
	for len(p.offsets) <= n {
		p.offsets = append(p.offsets, 0)
	}
	p.offsets[n] = p.buf.Len()
	fmt.Fprintf(&p.buf, "%d 0 obj\n%s\nendobj\n", n, body)
}

func (p *pdf) stream(n int, dict string, data []byte, compress bool) {
	for len(p.offsets) <= n {
		p.offsets = append(p.offsets, 0)
	}
	if compress {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		w.Write(data)
		w.Close()
		data = z.Bytes()
		dict += " /Filter /FlateDecode"
	}
	p.offsets[n] = p.buf.Len()
	fmt.Fprintf(&p.buf, "%d 0 obj\n<< %s /Length %d >>\nstream\n", n, dict, len(data))
	p.buf.Write(data)
	p.buf.WriteString("\nendstream\nendobj\n")
}

func num(f float64) string {
	s := fmt.Sprintf("%.2f", f)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}

	return s
}

func write(fs []*typeface, lines []line, rules []float64, bullet word) []byte {
	used := make([]map[font.GID]glyph, len(fs))
	for i := range used {
		used[i] = map[font.GID]glyph{}
	}
	note := func(g glyph) {
		if old, ok := used[g.font][g.id]; !ok || (old.text == "" && g.text != "") {
			used[g.font][g.id] = g
		}
	}

	var c bytes.Buffer
	for _, y := range rules {
		fmt.Fprintf(&c, "0.82 0.85 0.9 RG 0.6 w %s %s m %s %s l S\n", num(margin), num(pageH-y), num(pageW-margin), num(pageH-y))
	}
	c.WriteString("BT\n")
	fontNow, sizeNow, boldNow, grayNow := -1, 0.0, false, false
	draw := func(g glyph, x, y, size float64, bold, gray bool) {
		note(g)
		if gray != grayNow {
			if gray {
				c.WriteString("0.4 0.43 0.48 rg 0.4 0.43 0.48 RG\n")
			} else {
				c.WriteString("0.07 0.09 0.13 rg 0.07 0.09 0.13 RG\n")
			}
			grayNow = gray
		}
		if bold != boldNow {
			if bold {
				fmt.Fprintf(&c, "2 Tr %s w\n", num(size*0.035))
			} else {
				c.WriteString("0 Tr\n")
			}
			boldNow = bold
		}
		if g.font != fontNow || size != sizeNow {
			fmt.Fprintf(&c, "/F%d %s Tf\n", g.font+1, num(size))
			fontNow, sizeNow = g.font, size
		}
		fmt.Fprintf(&c, "1 0 0 1 %s %s Tm <%04X> Tj\n", num(x+g.x*size/1000), num(pageH-y+g.y*size/1000), uint16(g.id))
	}
	c.WriteString("0.07 0.09 0.13 rg 0.07 0.09 0.13 RG\n")
	for _, l := range lines {
		if l.bullet {
			for _, g := range bullet.glyphs {
				draw(g, l.x-l.size*1.0, l.y, l.size, false, l.gray)
			}
		}
		for _, w := range l.words {
			for _, g := range w.glyphs {
				draw(g, l.x, l.y, l.size, w.bold, l.gray)
			}
		}
	}
	c.WriteString("ET\n")

	p := &pdf{}
	p.buf.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	// 1 catalog, 2 pages, 3 page, 4 content, then five objects per font used.
	fontRefs := ""
	next := 5
	type fontObjs struct{ fi, base int }
	var embeds []fontObjs
	for fi := range fs {
		if len(used[fi]) == 0 {
			continue
		}
		embeds = append(embeds, fontObjs{fi, next})
		fontRefs += fmt.Sprintf(" /F%d %d 0 R", fi+1, next)
		next += 5
	}
	p.obj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	p.obj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	p.obj(3, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /Font <<%s >> >> /Contents 4 0 R >>",
		num(pageW), num(pageH), fontRefs))
	p.stream(4, "", c.Bytes(), true)

	for _, e := range embeds {
		f := fs[e.fi]
		name := fmt.Sprintf("PS%c%s", 'A'+e.fi, strings.TrimSuffix(strings.TrimSuffix(fontNames[e.fi], ".ttf"), "-sub"))
		name = strings.ReplaceAll(name, "-", "")
		ids := make([]int, 0, len(used[e.fi]))
		for id := range used[e.fi] {
			ids = append(ids, int(id))
		}
		sort.Ints(ids)
		var widths, cmap strings.Builder
		pairs := 0
		for _, id := range ids {
			g := used[e.fi][font.GID(id)]
			fmt.Fprintf(&widths, "%d [%s] ", id, num(float64(f.face.HorizontalAdvance(g.id))*1000/f.upem))
			if g.text != "" {
				pairs++
			}
		}
		cmap.WriteString("/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def /CMapType 2 def\n1 begincodespacerange <0000> <FFFF> endcodespacerange\n")
		written := 0
		for _, id := range ids {
			g := used[e.fi][font.GID(id)]
			if g.text == "" {
				continue
			}
			if written%100 == 0 {
				if written > 0 {
					cmap.WriteString("endbfchar\n")
				}
				fmt.Fprintf(&cmap, "%d beginbfchar\n", min(100, pairs-written))
			}
			fmt.Fprintf(&cmap, "<%04X> <%s>\n", id, utf16hex(g.text))
			written++
		}
		if written > 0 {
			cmap.WriteString("endbfchar\n")
		}
		cmap.WriteString("endcmap CMapName currentdict /CMap defineresource pop end end\n")

		b := e.base
		p.obj(b, fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", name, b+1, b+4))
		p.obj(b+1, fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /CIDToGIDMap /Identity /DW 500 /W [%s] >>", name, b+2, widths.String()))
		asc, desc := f.asc*1000/f.upem, f.desc*1000/f.upem
		p.obj(b+2, fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [-600 %s 1600 %s] /ItalicAngle 0 /Ascent %s /Descent %s /CapHeight 700 /StemV 80 /FontFile2 %d 0 R >>",
			name, num(desc), num(asc), num(asc), num(desc), b+3))
		p.stream(b+3, fmt.Sprintf("/Length1 %d", len(f.data)), f.data, true)
		p.stream(b+4, "", []byte(cmap.String()), false)
	}

	xref := p.buf.Len()
	fmt.Fprintf(&p.buf, "xref\n0 %d\n0000000000 65535 f \n", next)
	for i := 1; i < next; i++ {
		fmt.Fprintf(&p.buf, "%010d 00000 n \n", p.offsets[i])
	}
	fmt.Fprintf(&p.buf, "trailer\n<< /Size %d /Root 1 0 R /Info << /Producer (Prostuti) >> >>\nstartxref\n%d\n%%%%EOF\n", next, xref)

	return p.buf.Bytes()
}

func utf16hex(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x10000 {
			r -= 0x10000
			fmt.Fprintf(&b, "%04X%04X", 0xD800+(r>>10), 0xDC00+(r&0x3FF))
			continue
		}
		fmt.Fprintf(&b, "%04X", r)
	}

	return b.String()
}

package ai

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Step is one step of a process, with a moving picture of it.
type Step struct {
	Name string `json:"name"`
	Text string `json:"text"`
	SVG  string `json:"svg"`
}

// DrawSteps picks the lesson that a process shown step by step helps most, and draws its steps. It returns that lesson's
// place in the list, or -1 when none of them has such a process.
func (c *Client) DrawSteps(ctx context.Context, b LessonBrief, lessons []Lesson) (int, []Step, error) {
	var text strings.Builder
	for i, l := range lessons {
		fmt.Fprintf(&text, "LESSON %d: %s\n%s\n\n", i, l.Title, l.Body)
	}
	language := "Bangla, with Bangla digits"
	if b.Language == "en" {
		language = "English"
	}
	prompt := fmt.Sprintf(`These lessons from the chapter "%s", subject "%s", are for %s students in Bangladesh:

"""
%s"""

Is there a process, a cycle, an experiment or a change in them that a student understands much better by watching it step by step? If so, pick the best one and draw it as 3 to 6 steps. The student taps a step and sees its picture change. If there is none, return {"lesson": -1, "steps": []}. Never force one onto a definition or a list.

For each step:
- "name": 1 to 3 words, without a number.
- "text": 1 or 2 sentences on what happens, only from the lesson.
- "svg": a flat, colourful drawing of the scene at this step, and correct in science.

Every svg:
1. starts with <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 400"> and fills it with a background.
2. shows the SAME scene in all steps, with things in the same places and colours, so only what this step changes is different.
3. moves what this step is about with <animate>, <animateTransform> or <animateMotion>, repeatCount="indefinite", 2 to 5 seconds, calm.
4. labels the important parts in %s, font-size 20 or more, in letters dark on a light part or light on a dark part. No text over other text. A label is about 0.6 × its font-size wide for each letter: keep all of it between x = 20 and x = 620, so a label near the right edge has text-anchor="end" or is short.
5. uses only svg, g, defs, linearGradient, radialGradient, stop, clipPath, path, rect, circle, ellipse, line, polyline, polygon, text, tspan, animate, animateTransform and animateMotion. No style element, script, link or image. Under 5000 letters.

names and texts are in %s. Return JSON: {"lesson": number of the lesson, "steps": [{"name": "...", "text": "...", "svg": "..."}]}.`,
		b.Chapter, b.Subject, b.Level, text.String(), language, language)

	lesson, steps := -1, []Step(nil)
	_, err := c.JSON(ctx, Request{
		Purpose: LessonWrite, System: "You are a science teacher and illustrator who draws clear, correct SVG animations.", Prompt: prompt,
		Temperature: 0.4, Reasoning: "low", Timeout: 5 * time.Minute, Prefer: "gemini", Only: true, Careful: true, MaxTokens: 24000,
	}, func(text string) error {
		var got struct {
			Lesson int    `json:"lesson"`
			Steps  []Step `json:"steps"`
		}
		if err := decode(text, &got); err != nil {
			return err
		}
		lesson, steps = -1, nil
		if got.Lesson < 0 || len(got.Steps) == 0 {
			return nil
		}
		if got.Lesson >= len(lessons) || len(got.Steps) < 2 || len(got.Steps) > 8 {
			return errors.New("the steps do not fit a lesson")
		}
		for i := range got.Steps {
			s := &got.Steps[i]
			s.Name, s.Text = oneLine(strings.TrimLeft(s.Name, "# ")), oneLine(s.Text)
			if s.Name == "" || s.Text == "" {
				return errors.New("a step has no name or text")
			}
			svg, err := cleanSVG(s.SVG)
			if err != nil {
				return fmt.Errorf("drawing of step %d: %w", i+1, err)
			}
			s.SVG = svg
		}
		lesson, steps = got.Lesson, got.Steps

		return nil
	})

	return lesson, steps, err
}

// StepsBlock writes the steps the way the reader's text holds them: a drawing is one line.
func StepsBlock(steps []Step) string {
	var out strings.Builder
	out.WriteString("```steps\n")
	for _, s := range steps {
		fmt.Fprintf(&out, "# %s\n%s\n%s\n", s.Name, s.Text, s.SVG)
	}
	out.WriteString("```")

	return out.String()
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "")), " ")
}

const maxSVG = 12_000

var (
	svgParts = []string{
		"svg", "g", "defs", "linearGradient", "radialGradient", "stop", "clipPath", "path", "rect", "circle", "ellipse", "line", "polyline",
		"polygon", "text", "tspan", "title", "animate", "animateTransform", "animateMotion",
	}
	svgSpace = regexp.MustCompile(`\s+`)
)

// cleanSVG checks a drawing and returns it on one line. Students get it as a picture, where no script can run; this also
// keeps out what would not show there.
func cleanSVG(svg string) (string, error) {
	svg = strings.TrimSpace(svgSpace.ReplaceAllString(svg, " "))
	if !strings.HasPrefix(svg, "<svg") || strings.Contains(svg, "```") {
		return "", errors.New("it is not an SVG")
	}
	if len(svg) > maxSVG {
		return "", errors.New("it is too large")
	}
	if !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) {
		svg = strings.Replace(svg, "<svg", `<svg xmlns="http://www.w3.org/2000/svg"`, 1)
	}
	sized := false
	for d := xml.NewDecoder(strings.NewReader(svg)); ; {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		part, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !slices.Contains(svgParts, part.Name.Local) {
			return "", fmt.Errorf("it may not have a %s", part.Name.Local)
		}
		for _, a := range part.Attr {
			name := strings.ToLower(a.Name.Local)
			if strings.HasPrefix(name, "on") || name == "href" && !strings.HasPrefix(a.Value, "#") {
				return "", fmt.Errorf("it may not have %s", name)
			}
			sized = sized || name == "viewbox"
		}
	}
	if !sized {
		return "", errors.New("it has no viewBox")
	}

	return keepLabelsInside(svg), nil
}

var (
	svgWidth   = regexp.MustCompile(`viewBox="0 0 ([0-9.]+) `)
	svgMoved   = regexp.MustCompile(` (?:transform|text-anchor)=`)
	svgLabel   = regexp.MustCompile(`<g(?: [^>]*)?>|</g>|<text( [^>]*)>([^<]+)</text>`)
	labelX     = regexp.MustCompile(` x="([0-9.]+)"`)
	labelSize  = regexp.MustCompile(` font-size="([0-9.]+)(?:px)?"`)
	labelAlign = regexp.MustCompile(` text-anchor="(\w+)"`)
)

// Labels keep this much space to the edge, and never get smaller than this.
const (
	labelEdge  = 8.0
	labelSmall = 16.0
)

// keepLabelsInside makes a label that would run out of the picture smaller, and moves it in when that is not enough. The
// AI cannot measure its letters, so it cuts one off now and then. A label in a group that is moved is left as it is.
func keepLabelsInside(svg string) string {
	found := svgWidth.FindStringSubmatch(svg)
	if found == nil {
		return svg
	}
	width, _ := strconv.ParseFloat(found[1], 64)
	// Whether each group around the label is moved.
	var groups []bool

	return svgLabel.ReplaceAllStringFunc(svg, func(label string) string {
		switch {
		case label == "</g>":
			groups = groups[:max(len(groups)-1, 0)]

			return label
		case strings.HasPrefix(label, "<g"):
			if !strings.HasSuffix(label, "/>") {
				groups = append(groups, svgMoved.MatchString(label))
			}

			return label
		case slices.Contains(groups, true):
			return label
		}
		parts := svgLabel.FindStringSubmatch(label)
		attrs, xs, sizes := parts[1], labelX.FindStringSubmatch(parts[1]), labelSize.FindStringSubmatch(parts[1])
		if xs == nil || sizes == nil || strings.Contains(attrs, " transform=") {
			return label
		}
		x, _ := strconv.ParseFloat(xs[1], 64)
		size, _ := strconv.ParseFloat(sizes[1], 64)
		// How much of the label is left of x.
		left := 0.0
		if align := labelAlign.FindStringSubmatch(attrs); align != nil {
			left = map[string]float64{"middle": 0.5, "end": 1}[align[1]]
		}
		ems := labelEms(html.UnescapeString(parts[2]))
		if ems == 0 || size <= 0 {
			return label
		}
		fits := func(size float64) bool {
			return x-left*ems*size >= labelEdge && x+(1-left)*ems*size <= width-labelEdge
		}
		if fits(size) {
			return label
		}
		for size > labelSmall && !fits(size) {
			size = max(size-1, labelSmall)
		}
		if !fits(size) {
			size = min(size, (width-2*labelEdge)/ems)
			x = min(max(x, labelEdge+left*ems*size), width-labelEdge-(1-left)*ems*size)
		}
		attrs = strings.Replace(attrs, xs[0], fmt.Sprintf(` x="%.0f"`, x), 1)
		attrs = strings.Replace(attrs, sizes[0], fmt.Sprintf(` font-size="%.4g"`, size), 1)

		return "<text" + attrs + ">" + parts[2] + "</text>"
	})
}

// labelEms is about how wide a bold label is, in font sizes. Bangla signs above and below a letter take no room.
func labelEms(text string) float64 {
	ems := 0.0
	for _, r := range strings.TrimSpace(text) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.Is(unicode.Mc, r), unicode.IsSpace(r), unicode.IsPunct(r):
			ems += 0.28
		case unicode.IsUpper(r):
			ems += 0.7
		default:
			ems += 0.52
		}
	}

	return ems
}

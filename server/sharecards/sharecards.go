// Package sharecards draws the square pictures students share on Facebook and WhatsApp: an achievement, their name and
// the site's name. Text is in English because the Go fonts have no Bangla letters.
package sharecards

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const size = 1080

var (
	green = color.RGBA{0x0b, 0x5d, 0x45, 0xff}
	deep  = color.RGBA{0x08, 0x46, 0x34, 0xff}
	cream = color.RGBA{0xf6, 0xf4, 0xee, 0xff}
	gold  = color.RGBA{0xf4, 0xc5, 0x42, 0xff}
	mint  = color.RGBA{0xb9, 0xd6, 0xc8, 0xff}
)

// Card is what a share picture says: a headline such as "30-day streak", a line under it, and who earned it.
type Card struct {
	Headline string
	Detail   string
	Name     string
	// Site is the website's English name, written at the foot.
	Site string
}

// Draw renders the card as a 1080×1080 PNG.
func Draw(c Card) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), &image.Uniform{green}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, size-180, size, size), &image.Uniform{deep}, image.Point{}, draw.Src)
	disc(img, size/2, 330, 150, gold)
	disc(img, size/2, 330, 118, green)

	bold, err := face(gobold.TTF, 96)
	if err != nil {
		return nil, err
	}
	body, err := face(goregular.TTF, 48)
	if err != nil {
		return nil, err
	}
	mark, err := face(gobold.TTF, 60)
	if err != nil {
		return nil, err
	}

	starShape(img, size/2, 335, 85, gold)
	y := 610
	for _, line := range wrap(bold, c.Headline, size-120) {
		center(img, bold, line, y, cream)
		y += 110
	}
	for _, line := range wrap(body, c.Detail, size-160) {
		center(img, body, line, y, mint)
		y += 62
	}
	if c.Name != "" && latin(c.Name) {
		center(img, body, c.Name, y+30, cream)
	}
	center(img, mark, c.Site, size-75, cream)

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

func face(ttf []byte, px float64) (font.Face, error) {
	f, err := opentype.Parse(ttf)
	if err != nil {
		return nil, err
	}

	return opentype.NewFace(f, &opentype.FaceOptions{Size: px, DPI: 72, Hinting: font.HintingFull})
}

func center(img *image.RGBA, f font.Face, text string, baseline int, c color.Color) {
	width := font.MeasureString(f, text).Ceil()
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: f, Dot: fixed.P((size-width)/2, baseline)}
	d.DrawString(text)
}

// wrap breaks text into lines no wider than width, at most three.
func wrap(f font.Face, text string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && font.MeasureString(f, next).Ceil() > width {
			lines = append(lines, line)
			line = word
			continue
		}
		line = next
	}
	if line != "" {
		lines = append(lines, line)
	}

	return lines[:min(len(lines), 3)]
}

func disc(img *image.RGBA, cx, cy, r int, c color.Color) {
	z := vector.NewRasterizer(size, size)
	const k = 0.5523
	x, y, rf := float32(cx), float32(cy), float32(r)
	z.MoveTo(x+rf, y)
	z.CubeTo(x+rf, y+rf*k, x+rf*k, y+rf, x, y+rf)
	z.CubeTo(x-rf*k, y+rf, x-rf, y+rf*k, x-rf, y)
	z.CubeTo(x-rf, y-rf*k, x-rf*k, y-rf, x, y-rf)
	z.CubeTo(x+rf*k, y-rf, x+rf, y-rf*k, x+rf, y)
	z.ClosePath()
	z.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
}

func starShape(img *image.RGBA, cx, cy, r int, c color.Color) {
	z := vector.NewRasterizer(size, size)
	for i := range 10 {
		radius := float64(r)
		if i%2 == 1 {
			radius *= 0.45
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		x, y := float32(float64(cx)+radius*math.Cos(angle)), float32(float64(cy)+radius*math.Sin(angle))
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
}

// latin reports whether the Go fonts can draw text; a Bangla name is left off the card rather than drawn as boxes.
func latin(text string) bool {
	for _, r := range text {
		if r > 0x24F {
			return false
		}
	}

	return true
}

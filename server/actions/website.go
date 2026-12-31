package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"

	"go.laravel.com/storage"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // logos may arrive as WebP

	"app/settings"
)

var (
	ErrNotLogo       = errors.New("send a PNG, JPEG or WebP picture")
	ErrLogoTooLarge  = errors.New("this picture is too large: use one of at most 5000 by 5000 pixels")
	ErrIconTooSmall  = errors.New("use a picture of at least 192 by 192 pixels")
	ErrIconNotSquare = errors.New("use a square picture, such as 512 by 512 pixels")
	ErrShareTooSmall = errors.New("use a wide picture of at least 600 by 315 pixels, such as 1200 by 630")
)

// SitePictureProblem says what is wrong with a picture, when err is about the picture and not the server.
func SitePictureProblem(err error) (string, bool) {
	for _, problem := range []error{ErrNotLogo, ErrLogoTooLarge, ErrIconTooSmall, ErrIconNotSquare, ErrShareTooSmall} {
		if errors.Is(err, problem) {
			return strings.ToUpper(problem.Error()[:1]) + problem.Error()[1:] + ".", true
		}
	}

	return "", false
}

// SiteName is the site's name and details, or the ones it came with when the settings cannot be read.
func SiteName(ctx context.Context) settings.Website {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return settings.DefaultWebsite()
	}

	return cfg.Website
}

const (
	mostSitePixels = 5000
	// The menus show logos at most 36 pixels high and 160 wide; three times that keeps them sharp on phones.
	LogoWidth, LogoHeight = 480, 108
	siteDir               = "site"
)

// StoreSiteLogo cuts the empty edges off a logo, shrinks it and stores it, giving its path.
func StoreSiteLogo(ctx context.Context, data []byte) (string, error) {
	src, err := sitePicture(data)
	if err != nil {
		return "", err
	}
	box := inked(src)
	scale := min(1, float64(LogoWidth)/float64(box.Dx()), float64(LogoHeight)/float64(box.Dy()))
	out, err := drawn(src, box, image.Pt(max(1, int(float64(box.Dx())*scale)), max(1, int(float64(box.Dy())*scale))), 0, nil)
	if err != nil {
		return "", err
	}

	return StoreMedia(ctx, siteDir, "png", out)
}

// StoreSiteIcon stores a square icon in every size browsers and phones ask for, giving the start of their paths.
func StoreSiteIcon(ctx context.Context, data []byte) (string, error) {
	src, err := sitePicture(data)
	if err != nil {
		return "", err
	}
	b := src.Bounds()
	if min(b.Dx(), b.Dy()) < 192 {
		return "", ErrIconTooSmall
	}
	if float64(max(b.Dx(), b.Dy())) > 1.05*float64(min(b.Dx(), b.Dy())) {
		return "", ErrIconNotSquare
	}

	// Phones fill what is transparent with black, and cut the edges of a maskable icon into their own shape.
	back := color.Color(color.White)
	if corner := src.At(b.Min.X, b.Min.Y); opaque(corner) {
		back = corner
	}
	name := make([]byte, 12)
	if _, err := rand.Read(name); err != nil {
		return "", err
	}
	path := siteDir + "/" + hex.EncodeToString(name)
	for _, icon := range []struct {
		name   string
		size   int
		margin int
		back   color.Color
	}{{"48", 48, 0, nil}, {"180", 180, 0, back}, {"192", 192, 0, nil}, {"512", 512, 0, nil}, {"maskable", 512, 51, back}} {
		out, err := drawn(src, b, image.Pt(icon.size, icon.size), icon.margin, icon.back)
		if err != nil {
			return "", err
		}
		if err := storage.Use("public").Put(ctx, fmt.Sprintf("%s-%s.png", path, icon.name), out); err != nil {
			return "", err
		}
	}

	return path, nil
}

// StoreSharePicture cuts a picture to the shape apps show with a link, and stores it, giving its path.
func StoreSharePicture(ctx context.Context, data []byte, width, height int) (string, error) {
	src, err := sitePicture(data)
	if err != nil {
		return "", err
	}
	b := src.Bounds()
	if b.Dx() < width/2 || b.Dy() < height/2 {
		return "", ErrShareTooSmall
	}
	// The largest part of that shape in the middle of the picture.
	cut := image.Pt(b.Dx(), b.Dx()*height/width)
	if cut.Y > b.Dy() {
		cut = image.Pt(b.Dy()*width/height, b.Dy())
	}
	from := b.Min.Add(b.Size().Sub(cut).Div(2))
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, image.Rectangle{Min: from, Max: from.Add(cut)}, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 88}); err != nil {
		return "", err
	}

	return StoreMedia(ctx, siteDir, "jpg", out.Bytes())
}

// sitePicture reads the size first, so a small file that unpacks into a huge picture is refused.
func sitePicture(data []byte) (image.Image, error) {
	about, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotLogo
	}
	if max(about.Width, about.Height) > mostSitePixels {
		return nil, ErrLogoTooLarge
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || src.Bounds().Empty() {
		return nil, ErrNotLogo
	}

	return src, nil
}

// drawn is a PNG of size with the part of src in box drawn inside margin, on back unless that is nil.
func drawn(src image.Image, box image.Rectangle, size image.Point, margin int, back color.Color) ([]byte, error) {
	dst := image.NewNRGBA(image.Rectangle{Max: size})
	if back != nil {
		draw.Draw(dst, dst.Bounds(), image.NewUniform(back), image.Point{}, draw.Src)
	}
	draw.CatmullRom.Scale(dst, dst.Bounds().Inset(margin), src, box, draw.Over, nil)

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

func opaque(c color.Color) bool {
	_, _, _, a := c.RGBA()

	return a > 0xf000
}

// inked is the part of a picture inside its empty edges: transparent, or all in the color of the corner.
func inked(src image.Image) image.Rectangle {
	b := src.Bounds()
	corner := color.NRGBAModel.Convert(src.At(b.Min.X, b.Min.Y)).(color.NRGBA)
	apart := func(a, b uint8) bool { return max(a, b)-min(a, b) > 12 }
	var box image.Rectangle
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			if c.A < 12 || !apart(c.A, corner.A) && !apart(c.R, corner.R) && !apart(c.G, corner.G) && !apart(c.B, corner.B) {
				continue
			}
			box = box.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	if box.Empty() {
		return b
	}

	return box
}

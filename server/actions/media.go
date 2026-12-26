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
	"image/draw"
	_ "image/gif" // pictures may arrive as GIF
	"image/jpeg"
	_ "image/png" // or PNG

	"go.laravel.com/storage"
)

// MediaSide is the longest side, in pixels, of a question picture once stored.
const MediaSide = 800

// ErrNotPicture is returned for an upload that is not a JPEG, PNG or GIF picture.
var ErrNotPicture = errors.New("send a JPEG, PNG or GIF picture")

// CompressPicture shrinks a picture to at most MediaSide pixels on its longest side and stores it as a JPEG, which
// keeps question pictures small for students on mobile data.
func CompressPicture(data []byte) ([]byte, error) { return shrinkPicture(data, MediaSide) }

func shrinkPicture(data []byte, side int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotPicture
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return nil, ErrNotPicture
	}
	scale := min(1, float64(side)/float64(max(w, h)))
	nw, nh := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))

	// White behind transparent parts, since JPEG has no transparency.
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	// Box filter: each new pixel is the average of the source pixels it covers.
	for y := range nh {
		y0, y1 := b.Min.Y+y*h/nh, b.Min.Y+max((y+1)*h/nh, y*h/nh+1)
		for x := range nw {
			x0, x1 := b.Min.X+x*w/nw, b.Min.X+max((x+1)*w/nw, x*w/nw+1)
			var r, g, bl, a, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			alpha := float64(a) / float64(n) / 0xffff
			blend := func(c uint64) uint8 {
				return uint8((float64(c)/float64(n)/0xffff + (1 - alpha)) * 255)
			}
			dst.SetRGBA(x, y, color.RGBA{blend(r), blend(g), blend(bl), 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// StoreMedia saves a question picture or sound clip on the public disk, under a name nobody can guess.
func StoreMedia(ctx context.Context, dir, ext string, data []byte) (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	path := fmt.Sprintf("%s/%s.%s", dir, hex.EncodeToString(b), ext)

	return path, storage.Use("public").Put(ctx, path, data)
}

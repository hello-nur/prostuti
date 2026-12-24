// Package books cuts pages out of an official textbook: a chapter's for the AI to read, and each one for students. The book
// comes from our own copy, or else from Google Drive, and then stays on the server only as a temporary file.
package books

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/filter"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
)

// ErrRefused is Google Drive's answer when a file was opened too often that day. It gives the file again a day later.
var ErrRefused = errors.New("Google Drive does not give out this book right now, because it was opened too often today")

// Google Drive gives large parts at first, and only small ones to someone who read a lot.
const (
	largePart = 4 << 20
	smallPart = 256 << 10
)

// keep is how long a book stays on the server: long enough to read all its chapters.
const keep = 48 * time.Hour

// Part is some pages of a book as a small PDF file.
type Part struct {
	From, To int
	PDF      []byte
}

// Open returns our own copy of the book from the default disk, or downloads it from Google Drive into dir when we keep none.
func Open(ctx context.Context, copy, dir, driveID string) (io.ReadSeekCloser, error) {
	file, err := storage.ReadStream(ctx, copy)
	if err == nil {
		return file, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	path, err := fetch(ctx, dir, driveID)
	if err != nil {
		return nil, err
	}

	return os.Open(path)
}

// Forget removes a downloaded book, so a broken one is not read again.
func Forget(dir, driveID string) {
	_ = os.Remove(filepath.Join(dir, driveID+".pdf"))
}

// Cut returns the pages from..to of the book, in parts of at most size pages.
func Cut(ctx context.Context, file io.ReadSeeker, from, to, size int) ([]Part, error) {
	book, err := read(ctx, file)
	if err != nil {
		return nil, err
	}
	if to > book.PageCount {
		return nil, fmt.Errorf("the chapter ends on page %d, but the book has %d pages", to, book.PageCount)
	}

	var parts []Part
	for first := from; first <= to; first += size {
		part, err := take(ctx, book, first, min(first+size-1, to))
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}

	return parts, nil
}

// Pages gives save every page of the book as a small PDF file of its own, and returns how many pages there are.
func Pages(ctx context.Context, file io.ReadSeeker, save func(page int, pdf []byte) error) (int, error) {
	book, err := read(ctx, file)
	if err != nil {
		return 0, err
	}
	opened := 1
	for page := 1; page <= book.PageCount; page++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		part, err := take(ctx, book, page, page)
		// One opening may unpack only so much, which a large book passes halfway: open it again and go on.
		if errors.Is(err, filter.ErrDecodeLimitExceeded) && page > opened {
			if book, err = read(ctx, file); err != nil {
				return 0, err
			}
			opened = page
			part, err = take(ctx, book, page, page)
		}
		if err != nil {
			return 0, err
		}
		if err := save(page, part.PDF); err != nil {
			return 0, err
		}
	}

	return book.PageCount, nil
}

func read(ctx context.Context, file io.ReadSeeker) (*model.Context, error) {
	api.DisableConfigDir()
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	book, err := api.ReadValidateAndOptimize(ctx, file, conf, nil)
	if err != nil {
		return nil, fmt.Errorf("open the book: %w", err)
	}

	return book, nil
}

func take(ctx context.Context, book *model.Context, first, last int) (Part, error) {
	pages := make([]int, 0, last-first+1)
	for p := first; p <= last; p++ {
		pages = append(pages, p)
	}
	cut, err := pdfcpu.ExtractPages(ctx, book, pages, false)
	if err != nil {
		return Part{}, fmt.Errorf("cut pages %d to %d: %w", first, last, err)
	}
	var out bytes.Buffer
	if err := api.WriteContext(ctx, cut, &out); err != nil {
		return Part{}, fmt.Errorf("write pages %d to %d: %w", first, last, err)
	}

	return Part{From: first, To: last, PDF: out.Bytes()}, nil
}

// fetch downloads the book unless it is still here, and returns its file. A download that stopped halfway goes on from
// there the next time.
func fetch(ctx context.Context, dir, driveID string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	clean(dir)
	path := filepath.Join(dir, driveID+".pdf")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	file, err := os.OpenFile(path+".part", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	defer file.Close()
	have, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return "", err
	}

	size, total := int64(largePart), int64(-1)
	for total < 0 || have < total {
		body, all, err := part(ctx, driveID, have, have+size-1)
		if errors.Is(err, ErrRefused) && size > smallPart {
			size = smallPart
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := file.Write(body); err != nil {
			return "", err
		}
		have, total = have+int64(len(body)), all
	}
	if err := file.Close(); err != nil {
		return "", err
	}

	return path, os.Rename(path+".part", path)
}

// part returns the bytes from..to of the file, fewer at its end, and the size of the whole file.
func part(ctx context.Context, driveID string, from, to int64) ([]byte, int64, error) {
	res, err := httpclient.Timeout(60*time.Second).
		Header("Range", fmt.Sprintf("bytes=%d-%d", from, to)).
		QueryParam("id", driveID).QueryParam("export", "download").QueryParam("confirm", "t").
		Get(ctx, "https://drive.usercontent.google.com/download")
	if err != nil {
		return nil, 0, err
	}
	// Drive answers with a web page instead of the file when it refuses.
	if res.Status != 206 || strings.HasPrefix(res.Header.Get("Content-Type"), "text/") {
		return nil, 0, ErrRefused
	}
	_, size, _ := strings.Cut(res.Header.Get("Content-Range"), "/")
	total, err := strconv.ParseInt(size, 10, 64)
	if err != nil || len(res.Body) == 0 {
		return nil, 0, errors.New("Google Drive sent an empty part of the book")
	}

	return res.Body, total, nil
}

// clean removes the books that were downloaded long enough ago.
func clean(dir string) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, f := range files {
		if info, err := f.Info(); err == nil && time.Since(info.ModTime()) > keep {
			_ = os.Remove(filepath.Join(dir, f.Name()))
		}
	}
}

// Package questiontemplates serves a sample sheet for the question import.
package questiontemplates

import (
	"encoding/csv"
	"io"

	"go.laravel.com/web"

	"app/handlers/questionimports"
)

func Show(*web.Request) *web.Response {
	return web.StreamDownload("prostuti-questions.csv", func(w io.Writer) error {
		if _, err := io.WriteString(w, string(rune(0xFEFF))); err != nil {
			return err
		}
		sheet := csv.NewWriter(w)
		_ = sheet.Write(questionimports.Columns)
		_ = sheet.Write([]string{"ssc_phy", "1", "বলের একক কোনটি?", "নিউটন", "জুল", "ওয়াট", "প্যাসকেল", "A", "বলের SI একক নিউটন।", "2", "", "", ""})
		_ = sheet.Write([]string{"ssc_phy", "2", "কোনটি ভেক্টর রাশি?", "ভর", "দূরত্ব", "বেগ", "দ্রুতি", "C", "", "3", "SSC", "Dhaka", "2023"})
		sheet.Flush()

		return sheet.Error()
	})
}

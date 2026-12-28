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
		_ = sheet.Write([]string{"ssc_phy", "1", "বলের একক কোনটি?", "নিউটন", "জুল", "ওয়াট", "প্যাসকেল", "A", "বলের SI একক নিউটন।", "2", "", "", "", "mcq"})
		_ = sheet.Write([]string{"ssc_phy", "2", "কোনটি ভেক্টর রাশি?", "ভর", "দূরত্ব", "বেগ", "দ্রুতি", "C", "", "3", "SSC", "Dhaka", "2023", ""})
		_ = sheet.Write([]string{"ssc_phy", "2", "কোনটি স্কেলার রাশি?", "বল", "বেগ", "ভর", "ওজন", "C", "", "3", "Admission", "", "2021", "", "RU", "A"})
		_ = sheet.Write([]string{"ssc_phy", "1", "আলো শব্দের চেয়ে দ্রুত চলে।", "", "", "", "", "True", "", "1", "", "", "", "truefalse"})
		_ = sheet.Write([]string{"ssc_phy", "1", "বলের SI একক ____।", "নিউটন", "newton", "N", "", "", "", "2", "", "", "", "fill"})
		_ = sheet.Write([]string{"ssc_phy", "1", "পরীক্ষার ধাপগুলো সাজাও।", "প্রশ্ন করা", "অনুমান", "পরীক্ষা", "সিদ্ধান্ত", "", "", "3", "", "", "", "order"})
		_ = sheet.Write([]string{"ssc_phy", "1", "রাশির সাথে একক মেলাও।", "বল = নিউটন", "কাজ = জুল", "ক্ষমতা = ওয়াট", "", "", "", "3", "", "", "", "match"})
		sheet.Flush()

		return sheet.Error()
	})
}

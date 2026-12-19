// Package schoolimports adds schools from a CSV or Excel file with the columns name_en, name_bn, eiin, type, district
// and upazila. Rows whose EIIN is already listed are skipped.
package schoolimports

import (
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminschools"
	"app/handlers/questionimports"
)

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Mimes("csv", "txt", "xlsx"), rule.Max(10240)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	records, err := questionimports.ReadRows(file, form.File.Extension())
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	added, skipped := 0, []string{}
	for i, rec := range records {
		for len(rec) < 6 {
			rec = append(rec, "")
		}
		for j := range rec {
			rec[j] = strings.TrimSpace(strings.TrimPrefix(rec[j], "\ufeff"))
		}
		if i == 0 && strings.EqualFold(rec[0], "name_en") || rec[0] == "" {
			continue
		}
		row := adminschools.Form{NameEn: rec[0], NameBn: rec[1], EIIN: rec[2], Type: strings.ToLower(rec[3]), District: rec[4], Upazila: rec[5]}
		if row.Type == "" {
			row.Type = "school"
		}
		problems, err := validation.Validate(r, &row)
		if err != nil {
			return web.Fail(err)
		}
		if len(problems) > 0 {
			var msgs []string
			for field, m := range problems.All() {
				msgs = append(msgs, field+": "+strings.Join(m, " "))
			}
			skipped = append(skipped, fmt.Sprintf("row %d: %s", i+1, strings.Join(msgs, "; ")))
			continue
		}
		v := row.Values()
		v["created_at"], v["updated_at"] = date.Now(r), date.Now(r)
		n, err := db.Table("schools").InsertOrIgnore(r, v)
		if err != nil {
			return web.Fail(err)
		}
		if n == 0 {
			skipped = append(skipped, fmt.Sprintf("row %d: EIIN %s is already listed", i+1, row.EIIN))
			continue
		}
		added++
	}
	if err := actions.Audit(r, "school.imported", "", 0, map[string]any{"added": added, "skipped": len(skipped)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d schools added, %d skipped.", added, len(skipped)))
	inertia.Flash(r, "skipped", skipped[:min(len(skipped), 50)])

	return web.Back()
}

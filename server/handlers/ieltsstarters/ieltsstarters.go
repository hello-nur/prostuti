// Package ieltsstarters adds the starter IELTS questions from the admin panel, so nobody needs a terminal for it.
package ieltsstarters

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/database/seeders"
)

// Store adds the IELTS subjects and starter questions that are missing. Pressing it twice adds nothing twice, and it
// never changes a question staff wrote.
func Store(r *web.Request) *web.Response {
	before, err := published(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := seeders.Catalog(r); err != nil {
		return web.Fail(err)
	}
	if err := seeders.IELTS(r); err != nil {
		return web.Fail(err)
	}
	after, err := published(r)
	if err != nil {
		return web.Fail(err)
	}
	added := after - before
	if err := actions.Audit(r, "ielts.starters_loaded", "", 0, map[string]any{"added": added}); err != nil {
		return web.Fail(err)
	}
	if added == 0 {
		inertia.Flash(r, "toast", "The starter questions are already here.")
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("%d starter questions added. Students can practise now.", added))
	}

	return web.Back()
}

func published(r *web.Request) (int, error) {
	parts, err := actions.IELTSParts(r)
	total := 0
	for _, p := range parts {
		total += p.Published
	}

	return total, err
}

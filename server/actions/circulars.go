package actions

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// Slugify turns a title into the readable part of a link: lower-case ASCII words joined by hyphens.
func Slugify(s string, limit int) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
		if b.Len() >= limit {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "circular"
	}

	return out
}

// ForTrack is true of the circulars for one group: those that name it and those for everyone. A job circular that names
// no group is for everyone who prepares for jobs, not for schoolchildren. It takes the group's slug twice.
const ForTrack = `(tracks @> to_jsonb(cast(? as text)) or (jsonb_array_length(tracks) = 0 and (kind <> 'job'
	or exists (select 1 from tracks t join levels l on l.id = t.level_id where t.slug = ? and l.slug = 'jobs'))))`

// OpenCirculars are the published circulars whose deadline has not passed, soonest first. With a track, only those
// for that group or for everyone; with a kind, only admission or only job circulars.
func OpenCirculars(ctx context.Context, track, kind string) ([]models.Circular, error) {
	q := model.Query[models.Circular]().WhereEq("published", true).WhereGt("deadline", date.Now(ctx))
	if track != "" {
		q = q.WhereRaw(ForTrack, track, track)
	}
	if kind != "" {
		q = q.WhereEq("kind", kind)
	}

	return q.OrderBy("deadline").Limit(200).Get(ctx)
}

// SendCircularReminders tells each student once, a few days before a circular's deadline, that it is closing soon,
// when the circular is for their group.
func SendCircularReminders(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	days := cfg.Notifications.CircularDays
	if days <= 0 {
		return nil
	}
	now := date.Now(ctx)
	due, err := model.Query[models.Circular]().WhereEq("published", true).WhereGt("deadline", now).
		WhereLe("deadline", now.Add(time.Duration(days)*24*time.Hour)).Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range due {
		when := c.Deadline.In(Dhaka).Format("2 Jan, 3:04 PM")
		n := Note{
			Kind: models.NoteNews, URL: c.Path(), Dedupe: fmt.Sprintf("circular:%d", c.ID),
			TitleEn: "Deadline soon: " + c.TitleEn, TitleBn: "শেষ সময় কাছে: " + c.TitleBn,
			BodyEn: fmt.Sprintf("Applications for %s close on %s. Apply in time.", c.Organisation, when),
			BodyBn: fmt.Sprintf("%s-এর আবেদন শেষ হবে %s। সময়মতো আবেদন করো।", c.Organisation, when),
		}
		where, args := "s.id is not null", []any{}
		switch {
		case len(c.Tracks.V) > 0:
			where, args = "s.track = any(?)", []any{c.Tracks.V}
		case c.Kind == models.CircularJob:
			where = "s.track in (select t.slug from tracks t join levels l on l.id = t.level_id where l.slug = 'jobs')"
		}
		if _, err := notifyWhere(ctx, n, nil, where, args...); err != nil {
			return err
		}
	}

	return nil
}

package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/settings"
)

const (
	// OnlineFor is how long after their last page or tap a student still counts as online.
	OnlineFor = 3 * time.Minute
	// peoplePage is how many students the list shows at first, and how many more each "Show more" adds.
	peoplePage = 30
	peopleMost = 300
	// friendRequests is how many requests a student may have waiting for an answer, so nobody can ask everyone.
	friendRequests = 30
)

var (
	ErrNotListed      = errors.New("this student cannot be added right now")
	ErrFriendRequests = errors.New("many of your friend requests are still waiting. Try again when some are answered")
)

// Person is another student in the list: what helps to recognise a classmate, never a phone number, email or picture.
type Person struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	TrackEn  string `json:"track_en"`
	TrackBn  string `json:"track_bn"`
	SchoolEn string `json:"school_en"`
	SchoolBn string `json:"school_bn"`
	Online   bool   `json:"online"`
	// Asked is whether the student already sent them a friend request.
	Asked bool `json:"asked"`
}

// PeopleSearch narrows the list of students.
type PeopleSearch struct {
	// Text is part of a name, or of a school's or college's name.
	Text string
	// Version keeps to the student's own group in this study version, for battles.
	Version string
	// Only checks a single student.
	Only int64
	// Shown is how many are already on the page.
	Shown int
}

// People lists other students to add as friends or to invite: from the student's own group, or anyone when they search.
// Those online come first, then those of the same school. Class 1–5 students neither see the list nor are in it, and
// it leaves out friends, students who hid themselves, and pairs with a report between them. More says there are others.
func People(ctx context.Context, user *models.User, s PeopleSearch) (people []Person, more bool, err error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, false, err
	}
	if !cfg.Battles.StudentList || user.LevelSlug() == YoungLevel || user.Student == nil {
		return []Person{}, false, nil
	}
	text := strings.TrimSpace(s.Text)
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
	ownGroup := s.Version != "" || (text == "" && s.Only == 0)
	limit := min(max(s.Shown, 0)+peoplePage, peopleMost)

	people, err = db.Select[Person](ctx, `select u.id as user_id, u.name, t.name_en as track_en, t.name_bn as track_bn,
			coalesce(c.name_en, s.institution, '') as school_en, coalesce(c.name_bn, s.institution, '') as school_bn,
			coalesce(s.last_seen_at > ?, false) as online,
			exists (select 1 from friendships f where f.user_id = ? and f.friend_id = u.id) as asked
		from students s join users u on u.id = s.user_id join tracks t on t.slug = s.track left join schools c on c.id = s.school_id
		where s.listed and s.level <> ? and u.role = ? and u.id <> ? and u.blocked_at is null
			and (? = 0 or u.id = ?) and (not ? or s.track = ?) and (? = '' or coalesce(nullif(u.study_version, ''), 'bn') = ?)
			and (? = '' or u.name ilike ? or c.name_en ilike ? or c.name_bn ilike ? or s.institution ilike ?)
			and not exists (select 1 from friendships f where (f.friend_id = ? and f.user_id = u.id)
				or (f.user_id = ? and f.friend_id = u.id and f.accepted_at is not null))
			and not exists (select 1 from user_reports r where (r.user_id = u.id and r.reported_id = ?) or (r.user_id = ? and r.reported_id = u.id))
		order by online desc, coalesce(s.school_id = ?, false) desc, s.last_seen_at desc nulls last, u.id limit ?`,
		date.Now(ctx).Add(-OnlineFor), user.ID, YoungLevel, models.StudentRole, user.ID, s.Only, s.Only, ownGroup, user.TrackSlug(), s.Version, s.Version,
		text, like, like, like, like, user.ID, user.ID, user.ID, user.ID, user.Student.SchoolID, limit+1)
	if err != nil {
		return nil, false, err
	}
	if len(people) > limit {
		return people[:limit], limit < peopleMost, nil
	}

	return people, false, nil
}

// MarkSeen notes that someone is here, at most once a minute.
func MarkSeen(ctx context.Context, user *models.User) error {
	now := date.Now(ctx)
	if user.LastSeenAt != nil && now.Sub(*user.LastSeenAt) < time.Minute {
		return nil
	}
	if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"last_seen_at": now}); err != nil || user.Student == nil {
		return err
	}
	_, err := db.Table("students").WhereEq("user_id", user.ID).Update(ctx, db.Values{"last_seen_at": now})

	return err
}

// AskToBeFriends sends a friend request to a student in the list, or accepts theirs if they already asked.
func AskToBeFriends(ctx context.Context, user *models.User, friendID int64) (accepted bool, err error) {
	waiting, err := db.Table("friendships").WhereEq("user_id", user.ID).WhereEq("friend_id", friendID).Exists(ctx)
	if err != nil || waiting {
		return false, err
	}
	asked, err := db.Table("friendships").WhereEq("user_id", friendID).WhereEq("friend_id", user.ID).WhereNull("accepted_at").Exists(ctx)
	if err != nil {
		return false, err
	}
	if !asked {
		found, _, err := People(ctx, user, PeopleSearch{Only: friendID})
		if err != nil {
			return false, err
		}
		if len(found) == 0 {
			return false, ErrNotListed
		}
		n, err := db.Table("friendships").WhereEq("user_id", user.ID).WhereNull("accepted_at").
			WhereGe("created_at", date.Now(ctx).AddDate(0, 0, -30)).Count(ctx)
		if err != nil {
			return false, err
		}
		if n >= friendRequests {
			return false, ErrFriendRequests
		}
	}

	return befriend(ctx, user.ID, friendID)
}

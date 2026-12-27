package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/settings"
)

const (
	ErrGroupNotOpen = GroupRule("Public groups are for students from Class 6 up, while our team allows them. · পাবলিক গ্রুপ ষষ্ঠ শ্রেণি ও তার উপরের শিক্ষার্থীদের জন্য, আমাদের টিম চালু রাখলে।")
	ErrGroupMixed   = GroupRule("This group has Class 1 to 5 students, so it cannot be public. · এই গ্রুপে প্রথম থেকে পঞ্চম শ্রেণির শিক্ষার্থী আছে, তাই এটি পাবলিক করা যাবে না।")
	ErrGroupAgree   = GroupRule("Read the group's rules and agree to them first. · আগে গ্রুপের নিয়ম পড়ে সম্মতি দাও।")
	ErrGroupRole    = GroupRule("Only the leader can do this to a moderator. · মডারেটরের ক্ষেত্রে শুধু লিডার এটি করতে পারে।")
	ErrPostSettled  = GroupRule("This post is not waiting any more. · পোস্টটি আর অপেক্ষায় নেই।")
)

// RunsGroup reports whether a student is the group's leader or one of its moderators.
func RunsGroup(ctx context.Context, group *models.StudyGroup, userID int64) (bool, error) {
	if group.OwnerID == userID {
		return true, nil
	}

	return db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).WhereEq("moderator", true).Exists(ctx)
}

func groupRunners(ctx context.Context, group *models.StudyGroup) ([]int64, error) {
	return db.Table("study_group_members").WhereEq("study_group_id", group.ID).
		WhereRaw("(moderator or user_id = ?)", group.OwnerID).Pluck[int64](ctx, "user_id")
}

// MayQuiet reports whether someone who runs the group may quiet or remove this member. Only the leader may do so to a
// moderator, and nobody to the leader.
func MayQuiet(ctx context.Context, group *models.StudyGroup, byID, userID int64) error {
	if userID == group.OwnerID || userID == byID {
		return ErrGroupMember
	}
	if byID == group.OwnerID {
		return nil
	}
	moderator, err := RunsGroup(ctx, group, userID)
	if err == nil && moderator {
		return ErrGroupRole
	}

	return err
}

// SetModerator makes a member a moderator, or an ordinary member again.
func SetModerator(ctx context.Context, group *models.StudyGroup, userID int64, on bool) error {
	n, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).WhereNe("user_id", group.OwnerID).
		Update(ctx, db.Values{"moderator": on})
	if err == nil && n == 0 {
		return ErrGroupMember
	}
	if err != nil || !on {
		return err
	}

	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteSocial, TitleEn: "You are a moderator now", TitleBn: "তুমি এখন মডারেটর",
		BodyEn: "You help run " + group.Name + ". You can approve posts and let students in.",
		BodyBn: "তুমি “" + group.Name + "” গ্রুপ চালাতে সাহায্য করবে। পোস্ট অনুমোদন করতে ও শিক্ষার্থীদের ঢুকতে দিতে পারবে।",
		URL:    groupURL(group.ID), Dedupe: fmt.Sprintf("group-moderator:%d", group.ID),
	})
}

// mayOpen reports whether a student may lead a public group.
func mayOpen(ctx context.Context, cfg settings.Groups, userID int64) error {
	place, err := placeOf(ctx, userID)
	if err != nil {
		return err
	}
	if !cfg.Public || place.Level == "" || ageStep(place.Level, place.Track) == ageYoung {
		return ErrGroupNotOpen
	}

	return nil
}

// MayLeadOpen is mayOpen as a yes or no, for a page that offers it.
func MayLeadOpen(ctx context.Context, cfg settings.Groups, userID int64) bool {
	return mayOpen(ctx, cfg, userID) == nil
}

// OpenGroup checks that a group can become public.
func OpenGroup(ctx context.Context, group *models.StudyGroup) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if err := mayOpen(ctx, cfg.Groups, group.OwnerID); err != nil {
		return err
	}
	mixed, err := mixedAges(ctx, group.ID)
	if err == nil && mixed {
		return ErrGroupMixed
	}

	return err
}

// isOpen reports whether students can join a group without asking.
func isOpen(ctx context.Context, group *models.StudyGroup) (bool, error) {
	cfg, err := settings.Get(ctx)

	return group.Public && cfg.Groups.Public, err
}

// fitsGroup reports whether a student is close enough in age to the leader of a public group, as in private chat.
func fitsGroup(ctx context.Context, group *models.StudyGroup, userID int64) (bool, error) {
	leader, err := placeOf(ctx, group.OwnerID)
	if err != nil {
		return false, err
	}
	student, err := placeOf(ctx, userID)

	return agesFit(leader, student), err
}

// JoinOpenGroup lets a student into a public group at once. Its page showed them the rules, so joining agrees to them.
func JoinOpenGroup(ctx context.Context, userID int64, group *models.StudyGroup) error {
	open, err := isOpen(ctx, group)
	if err != nil {
		return err
	}
	if !open {
		return ErrGroupPrivate
	}
	status, err := requestStatus(ctx, group.ID, userID)
	if err != nil {
		return err
	}
	if status == models.GroupRefused {
		return ErrGroupRefused
	}
	if err := admit(ctx, group, userID); err != nil {
		if errors.Is(err, ErrNoSuchCode) {
			return ErrGroupRefused
		}
		return err
	}

	return AgreeToRules(ctx, group.ID, userID)
}

// AgreeToRules notes that a member read the group's rules as they are now.
func AgreeToRules(ctx context.Context, groupID, userID int64) error {
	_, err := db.Table("study_group_members").WhereEq("study_group_id", groupID).WhereEq("user_id", userID).Update(ctx, db.Values{"agreed_at": date.Now(ctx)})

	return err
}

func hasAgreed(group *models.StudyGroup, member *models.StudyGroupMember) bool {
	return group.Rules == "" || member.AgreedAt != nil || member.UserID == group.OwnerID
}

// ChangeGroup saves what the leader changed. New rules ask every member to agree again.
func ChangeGroup(ctx context.Context, group *models.StudyGroup, values db.Values) error {
	if public, ok := values["public"]; ok && public == true && !group.Public {
		if err := OpenGroup(ctx, group); err != nil {
			return err
		}
	}
	rules, ok := values["rules"]

	return db.Transaction(ctx, func(ctx context.Context) error {
		if ok && rules != group.Rules {
			if _, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).Update(ctx, db.Values{"agreed_at": nil}); err != nil {
				return err
			}
		}
		return model.Update(ctx, group, values)
	})
}

// OpenGroupView is a public group as students outside it see it: no names but the leader's, and no posts.
type OpenGroupView struct {
	ID       int64   `json:"id" db:"id"`
	Name     string  `json:"name" db:"name"`
	Key      string  `json:"key" db:"key"`
	About    string  `json:"about" db:"about"`
	Rules    string  `json:"rules" db:"rules"`
	Cover    string  `json:"cover" db:"cover"`
	Emblem   string  `json:"emblem" db:"emblem"`
	ExamName *string `json:"exam_name" db:"exam_name"`
	Leader   string  `json:"leader" db:"leader"`
	Members  int     `json:"members" db:"members"`
	WeekXP   int     `json:"week_xp" db:"week_xp"`
	Full     bool    `json:"full" db:"full"`
}

// OpenGroups finds the public groups a student may join, by name or by key, the biggest first.
func OpenGroups(ctx context.Context, userID int64, text string, page pagination.Page) (*pagination.Paginator[OpenGroupView], error) {
	return openGroups(ctx, userID, text, 0, page)
}

// OpenGroupFor is one public group for a student who is not in it. It is not there for those who may not join it.
func OpenGroupFor(ctx context.Context, userID, groupID int64) (*OpenGroupView, error) {
	list, err := openGroups(ctx, userID, "", groupID, pagination.Page{Number: 1, Size: 1})
	if err != nil {
		return nil, err
	}
	if items := list.Items(); len(items) > 0 {
		return &items[0], nil
	}

	return nil, sql.ErrNoRows
}

func openGroups(ctx context.Context, userID int64, text string, only int64, page pagination.Page) (*pagination.Paginator[OpenGroupView], error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	me, err := placeOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !cfg.Groups.On || !cfg.Groups.Public || ageStep(me.Level, me.Track) == ageYoung {
		return pagination.New([]OpenGroupView{}, 0, page), nil
	}
	leaders, err := db.Select[studyPlace](ctx, `select distinct coalesce(s.level, '') as level, coalesce(s.track, '') as track
		from study_groups g join students s on s.user_id = g.owner_id where g.public and g.banned_at is null`)
	if err != nil {
		return nil, err
	}
	places := []string{}
	for _, p := range leaders {
		if agesFit(p, me) {
			places = append(places, p.Level+"/"+p.Track)
		}
	}
	text = strings.TrimSpace(text)
	const from = ` from study_groups g join users u on u.id = g.owner_id join students s on s.user_id = g.owner_id
		cross join lateral (select cast(count(*) as integer) as members from study_group_members m where m.study_group_id = g.id) n
		where g.public and g.banned_at is null and g.reports < ? and u.blocked_at is null and coalesce(s.level, '') || '/' || coalesce(s.track, '') = any(?)
			and (? = 0 or g.id = ?) and (? = '' or position(lower(?) in lower(g.name)) > 0 or g.key = upper(?))
			and not exists (select 1 from study_group_members m where m.study_group_id = g.id and m.user_id = ?)
			and not exists (select 1 from study_group_requests r where r.study_group_id = g.id and r.user_id = ? and r.status = ?)
			and not exists (select 1 from user_reports r join study_group_members m on m.study_group_id = g.id
				where (r.user_id = m.user_id and r.reported_id = ?) or (r.user_id = ? and r.reported_id = m.user_id))`
	args := []any{cfg.Groups.PauseAfter, places, only, only, text, text, text, userID, userID, models.GroupRefused, userID, userID}
	total, err := db.SelectOne[int](ctx, `select cast(count(*) as integer)`+from, args...)
	if err != nil {
		return nil, err
	}
	size := max(cfg.Community.GroupSize, cfg.Groups.PublicSize)
	groups, err := db.Select[OpenGroupView](ctx, `select g.id, g.name, g.key, g.about, g.rules, g.cover, g.emblem, g.exam_name, u.name as leader, n.members, n.members >= ? as full,
			cast((select coalesce(sum(x.points), 0) from xp_events x join study_group_members m on m.user_id = x.user_id
				where m.study_group_id = g.id and x.day >= ?) as integer) as week_xp`+from+` order by n.members desc, g.id desc limit ? offset ?`,
		slices.Concat([]any{size, LeagueWeek(date.Now(ctx))}, args, []any{page.Size, page.Offset()})...)
	if err != nil {
		return nil, err
	}

	return pagination.New(groups, total, page), nil
}

// BanGroup closes a group to its members with a reason they read, or opens it again when the reason is empty.
func BanGroup(ctx context.Context, group *models.StudyGroup, reason string) error {
	if reason == "" {
		return model.Update(ctx, group, db.Values{"banned_at": nil, "ban_reason": nil})
	}
	now := date.Now(ctx)
	if err := model.Update(ctx, group, db.Values{"banned_at": now, "ban_reason": reason}); err != nil {
		return err
	}
	ids, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}

	return Notify(ctx, ids, Note{
		Kind: models.NoteSocial, TitleEn: "A study group was closed", TitleBn: "একটি স্টাডি গ্রুপ বন্ধ হয়েছে",
		BodyEn: fmt.Sprintf("Our team closed %s: %s", group.Name, reason), BodyBn: fmt.Sprintf("আমাদের টিম “%s” বন্ধ করেছে: %s", group.Name, reason),
		URL: groupURL(group.ID), Dedupe: fmt.Sprintf("group-ban:%d:%d", group.ID, now.Unix()),
	})
}

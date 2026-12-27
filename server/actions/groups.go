package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// GroupRule is a study group rule a student ran into, in English and Bangla.
type GroupRule string

func (r GroupRule) Error() string { return string(r) }

const (
	ErrGroupFull       = GroupRule("This group is full. · এই গ্রুপে আর জায়গা নেই।")
	ErrAlreadyInGroups = GroupRule("You are in too many groups. Leave one first. · তুমি অনেকগুলো গ্রুপে আছ। আগে একটি ছেড়ে দাও।")
	ErrGroupsOff       = GroupRule("Study groups are turned off right now. · স্টাডি গ্রুপ এখন বন্ধ আছে।")
	ErrGroupPaused     = GroupRule("Nobody new can join this group right now. · এই গ্রুপে এখন নতুন কেউ যোগ দিতে পারবে না।")
	ErrGroupRefused    = GroupRule("You cannot join this group. · তুমি এই গ্রুপে যোগ দিতে পারবে না।")
	ErrGroupYoung      = GroupRule("Class 1 to 5 students join only groups of their friends. · প্রথম থেকে পঞ্চম শ্রেণির শিক্ষার্থীরা শুধু বন্ধুদের গ্রুপে যোগ দিতে পারে।")
	ErrGroupInvite     = GroupRule("This student cannot be invited right now. · এই শিক্ষার্থীকে এখন ডাকা যাবে না।")
	ErrGroupPrivate    = GroupRule("This is a private group. Ask its leader for the invite code. · এটি প্রাইভেট গ্রুপ। লিডারের কাছ থেকে কোড নাও।")
	ErrGroupBanned     = GroupRule("Our team has closed this group. · আমাদের টিম গ্রুপটি বন্ধ করে দিয়েছে।")
	ErrGroupMember     = GroupRule("This student is not in the group. · এই শিক্ষার্থী গ্রুপে নেই।")
)

// GroupView is a study group as its members see it: the shared goal, the XP all members earned this week, and names.
type GroupView struct {
	models.StudyGroup
	Members []string `json:"members"`
	// People are the members with their ids, so a student can report one.
	People  []GroupPerson `json:"people"`
	WeekXP  int           `json:"week_xp"`
	IsOwner bool          `json:"is_owner"`
	// Runs is whether the student is the leader or a moderator.
	Runs bool `json:"runs"`
	// Waiting is how many students asked to come in, for those who run the group.
	Waiting int `json:"waiting"`
}

// GroupPerson is one member of a study group.
type GroupPerson struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	// Avatar is the picture they picked.
	AvatarIcon *string `json:"avatar_icon" db:"avatar_icon"`
	Online     bool    `json:"online" db:"online"`
	Moderator  bool    `json:"moderator" db:"moderator"`
	// Silenced is whether they were stopped from posting for now. Only those who run the group are told.
	Silenced bool `json:"silenced" db:"silenced"`
}

// GroupsOf lists the study groups a student belongs to.
func GroupsOf(ctx context.Context, userID int64) ([]GroupView, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Groups.On {
		return []GroupView{}, nil
	}
	groups, err := model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", userID).Select("study_group_id")).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]GroupView, len(groups))
	for i, g := range groups {
		if out[i], err = viewGroup(ctx, userID, g); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func viewGroup(ctx context.Context, userID int64, g models.StudyGroup) (GroupView, error) {
	now := date.Now(ctx)
	v := GroupView{StudyGroup: g, IsOwner: g.OwnerID == userID}
	runs, err := RunsGroup(ctx, &g, userID)
	if err != nil {
		return v, err
	}
	v.Runs = runs
	people, err := db.Select[GroupPerson](ctx, `select u.id, u.name, u.avatar_icon, m.moderator, coalesce(s.listed and s.last_seen_at > ?, false) as online,
			coalesce(m.silenced_until > ?, false) and ? as silenced
		from study_group_members m join users u on u.id = m.user_id left join students s on s.user_id = u.id
		where m.study_group_id = ? and u.blocked_at is null order by m.id`, now.Add(-OnlineFor), now, v.Runs, g.ID)
	if err != nil {
		return v, err
	}
	v.People, v.Members = people, make([]string, len(people))
	for i, p := range people {
		v.Members[i] = p.Name
	}
	if v.WeekXP, err = groupXP(ctx, g.ID, LeagueWeek(now)); err != nil || !v.Runs {
		return v, err
	}
	v.Waiting, err = db.Table("study_group_requests").WhereEq("study_group_id", g.ID).WhereEq("status", models.GroupAsked).Count(ctx)

	return v, err
}

func groupXP(ctx context.Context, groupID int64, week time.Time) (int, error) {
	return db.SelectOne[int](ctx, `select cast(coalesce(sum(x.points), 0) as integer) from xp_events x
		join study_group_members m on m.user_id = x.user_id where m.study_group_id = ? and x.day >= ?`, groupID, week)
}

// InGroup reports whether a student is a member.
func InGroup(ctx context.Context, groupID, userID int64) (bool, error) {
	return db.Table("study_group_members").WhereEq("study_group_id", groupID).WhereEq("user_id", userID).Exists(ctx)
}

// groupMates are the other members, with who is online.
func groupMates(ctx context.Context, groupID, userID int64) ([]Friend, error) {
	return db.Select[Friend](ctx, `select 0 as friendship_id, u.id as user_id, u.name, coalesce(s.listed and s.last_seen_at > ?, false) as online
		from study_group_members m join users u on u.id = m.user_id left join students s on s.user_id = u.id
		where m.study_group_id = ? and u.id <> ? and u.blocked_at is null order by online desc, u.name`,
		date.Now(ctx).Add(-OnlineFor), groupID, userID)
}

func isYoung(ctx context.Context, userID int64) (bool, error) {
	return db.Table("students").WhereEq("user_id", userID).WhereEq("level", YoungLevel).Exists(ctx)
}

// mixedAges reports whether a group has both Class 1–5 students and older ones, as some did before the two were kept
// apart, or when a member moves up a class.
func mixedAges(ctx context.Context, groupID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select count(distinct coalesce(s.level = ?, false)) > 1
		from study_group_members m left join students s on s.user_id = m.user_id where m.study_group_id = ?`, YoungLevel, groupID)
}

// NewGroup is how a student sets a group up.
type NewGroup struct {
	Public       bool
	ApprovePosts bool
	About, Rules string
	// Cover and Emblem are empty for the usual ones.
	Cover, Emblem string
}

// CreateGroup starts a private study group with the student as its first member and leader.
func CreateGroup(ctx context.Context, userID int64, name string, goal int) (*models.StudyGroup, error) {
	return StartGroup(ctx, userID, name, goal, NewGroup{})
}

// StartGroup starts a study group set up the way its leader wants it.
func StartGroup(ctx context.Context, userID int64, name string, goal int, in NewGroup) (*models.StudyGroup, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Groups.On {
		return nil, ErrGroupsOff
	}
	if err := hasRoomForGroup(ctx, cfg, userID); err != nil {
		return nil, err
	}
	if in.Public {
		if err := mayOpen(ctx, cfg.Groups, userID); err != nil {
			return nil, err
		}
	}
	group := models.StudyGroup{
		Name: name, OwnerID: userID, InviteCode: NewCode(7), Key: NewCode(8), WeeklyGoal: goal,
		Public: in.Public, ApprovePosts: in.ApprovePosts, About: in.About, Rules: in.Rules, Cover: in.Cover, Emblem: in.Emblem,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &group); err != nil {
			return err
		}
		return model.Create(ctx, &models.StudyGroupMember{StudyGroupID: group.ID, UserID: userID})
	})

	return &group, err
}

func hasRoomForGroup(ctx context.Context, cfg settings.Settings, userID int64) error {
	n, err := model.Query[models.StudyGroupMember]().WhereEq("user_id", userID).Count(ctx)
	if err != nil || int(n) < cfg.Groups.Max {
		return err
	}
	most, offer, err := plusLimit(ctx, cfg, userID, cfg.Groups.Max, cfg.Plans.Student.Groups)
	if err != nil {
		return err
	}
	if offer {
		return ErrGroupLimitFree
	}
	if int(n) >= most {
		return ErrAlreadyInGroups
	}

	return nil
}

// mayJoin checks the rules for letting a student into a group: it is open, they are of the right age, and no member
// reported them. That last one looks like a wrong code, so it does not say who did.
func mayJoin(ctx context.Context, group *models.StudyGroup, userID int64) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if !cfg.Groups.On {
		return ErrGroupsOff
	}
	if group.BannedAt != nil {
		return ErrGroupBanned
	}
	reported, err := db.SelectOne[bool](ctx, `select exists (select 1 from user_reports r join study_group_members m on m.user_id = r.user_id
		where m.study_group_id = ? and r.reported_id = ?)`, group.ID, userID)
	if err != nil {
		return err
	}
	if reported {
		return ErrNoSuchCode
	}
	if group.Reports >= cfg.Groups.PauseAfter {
		return ErrGroupPaused
	}
	young, err := isYoung(ctx, userID)
	if err != nil {
		return err
	}
	// Every member counts, not only the leader, so a group that already mixes ages takes nobody.
	others, err := db.SelectOne[bool](ctx, `select exists (select 1 from study_group_members m left join students s on s.user_id = m.user_id
		where m.study_group_id = ? and coalesce(s.level = ?, false) <> ?)`, group.ID, YoungLevel, young)
	if err != nil {
		return err
	}
	if others && !young {
		return ErrGroupRefused
	}
	if young {
		friends, err := AreFriends(ctx, userID, group.OwnerID)
		if err != nil {
			return err
		}
		if others || !friends {
			return ErrGroupYoung
		}
	}
	if group.Public {
		fits, err := fitsGroup(ctx, group, userID)
		if err != nil {
			return err
		}
		if !fits {
			return ErrGroupRefused
		}
	}
	if err := hasRoomForGroup(ctx, cfg, userID); err != nil {
		return err
	}
	members, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).Count(ctx)
	if err != nil {
		return err
	}
	size := cfg.Community.GroupSize
	if group.Public {
		size = max(size, cfg.Groups.PublicSize)
	}
	if int(members) >= size {
		return ErrGroupFull
	}

	return nil
}

// admit makes a student a member. It holds the group, so two students cannot take the last place at once.
func admit(ctx context.Context, group *models.StudyGroup, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := model.Query[models.StudyGroup]().LockForUpdate().Find(ctx, group.ID)
		if err != nil {
			return err
		}
		if err := mayJoin(ctx, &fresh, userID); err != nil {
			return err
		}
		now := date.Now(ctx)
		if _, err := db.Table("study_group_members").InsertOrIgnore(ctx, db.Values{
			"study_group_id": group.ID, "user_id": userID, "created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
		_, err = db.Table("study_group_requests").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).Delete(ctx)

		return err
	})
}

func requestStatus(ctx context.Context, groupID, userID int64) (models.GroupRequestStatus, error) {
	s, err := db.Table("study_group_requests").WhereEq("study_group_id", groupID).WhereEq("user_id", userID).Value[string](ctx, "status")
	if db.IsNotFound(err) {
		return "", nil
	}

	return models.GroupRequestStatus(s), err
}

func setRequest(ctx context.Context, groupID, userID int64, status models.GroupRequestStatus) error {
	now := date.Now(ctx)
	_, err := db.Table("study_group_requests").Upsert(ctx, []db.Values{{
		"study_group_id": groupID, "user_id": userID, "status": status, "created_at": now, "updated_at": now,
	}}, []string{"study_group_id", "user_id"}, []string{"status", "updated_at"})

	return err
}

// JoinGroup asks the leader of the group with this code to let the student in. Someone the leader had already invited is
// in at once, and so is anyone who may join a public group, also by its key; pending is false then.
func JoinGroup(ctx context.Context, user *models.User, code string) (group *models.StudyGroup, pending bool, err error) {
	found, err := model.Query[models.StudyGroup]().WhereRaw("invite_code = ? or key = ?", code, code).OrderByRaw("invite_code = ? desc", code).First(ctx)
	if db.IsNotFound(err) {
		return nil, false, ErrNoSuchCode
	}
	if err != nil {
		return nil, false, err
	}
	group = &found
	if in, err := InGroup(ctx, group.ID, user.ID); err != nil || in {
		return group, false, err
	}
	status, err := requestStatus(ctx, group.ID, user.ID)
	if err != nil {
		return nil, false, err
	}
	switch status {
	case models.GroupRefused:
		return nil, false, ErrGroupRefused
	case models.GroupInvited:
		return group, false, admit(ctx, group, user.ID)
	}
	if open, err := isOpen(ctx, group); err != nil {
		return nil, false, err
	} else if open {
		return group, false, JoinOpenGroup(ctx, user.ID, group)
	}
	if group.InviteCode != code {
		return nil, false, ErrGroupPrivate
	}
	if err := mayJoin(ctx, group, user.ID); err != nil {
		return nil, false, err
	}
	if status == models.GroupAsked {
		return group, true, nil
	}
	if err := setRequest(ctx, group.ID, user.ID, models.GroupAsked); err != nil {
		return nil, false, err
	}

	runners, err := groupRunners(ctx, group)
	if err != nil {
		return nil, false, err
	}

	return group, true, Notify(ctx, runners, Note{
		Kind: models.NoteSocial, TitleEn: "Someone wants to join your group", TitleBn: "তোমার গ্রুপে একজন যোগ দিতে চায়",
		BodyEn: fmt.Sprintf("%s wants to join %s. Let them in only if you know them.", user.Name, group.Name),
		BodyBn: fmt.Sprintf("%s “%s” গ্রুপে যোগ দিতে চায়। চিনলে তবেই ঢুকতে দাও।", user.Name, group.Name),
		URL:    groupURL(group.ID), Dedupe: fmt.Sprintf("group-ask:%d:%d", group.ID, user.ID),
	})
}

func groupURL(id int64) string { return fmt.Sprintf("/groups/%d", id) }

// AnswerRequest is the leader's yes or no to a student who used the code.
func AnswerRequest(ctx context.Context, group *models.StudyGroup, userID int64, yes bool) error {
	status, err := requestStatus(ctx, group.ID, userID)
	if err != nil {
		return err
	}
	if status != models.GroupAsked {
		return ErrGroupInvite
	}
	if !yes {
		return setRequest(ctx, group.ID, userID, models.GroupRefused)
	}
	if err := admit(ctx, group, userID); err != nil {
		if errors.Is(err, ErrNoSuchCode) {
			return ErrGroupInvite
		}
		return err
	}

	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteSocial, TitleEn: "You are in the group", TitleBn: "তুমি গ্রুপে যোগ দিয়েছ",
		BodyEn: "The leader let you into " + group.Name + ".", BodyBn: "লিডার তোমাকে “" + group.Name + "” গ্রুপে নিয়েছে।",
		URL: groupURL(group.ID), Dedupe: fmt.Sprintf("group-in:%d", group.ID),
	})
}

// InviteToGroup asks one of the leader's friends to join. A friend who said no is not asked again.
func InviteToGroup(ctx context.Context, leader *models.User, group *models.StudyGroup, friendID int64) error {
	friends, err := AreFriends(ctx, leader.ID, friendID)
	if err != nil {
		return err
	}
	in, err := InGroup(ctx, group.ID, friendID)
	if err != nil {
		return err
	}
	status, err := requestStatus(ctx, group.ID, friendID)
	if err != nil {
		return err
	}
	if !friends || in || status == models.GroupDeclined {
		return ErrGroupInvite
	}
	if status == models.GroupInvited {
		return nil
	}
	if err := mayJoin(ctx, group, friendID); err != nil {
		if errors.Is(err, ErrGroupFull) || errors.Is(err, ErrGroupPaused) || errors.Is(err, ErrGroupsOff) {
			return err
		}
		return ErrGroupInvite
	}
	if status == models.GroupAsked {
		return AnswerRequest(ctx, group, friendID, true)
	}
	if err := setRequest(ctx, group.ID, friendID, models.GroupInvited); err != nil {
		return err
	}

	return Notify(ctx, []int64{friendID}, Note{
		Kind: models.NoteSocial, TitleEn: "Join a study group", TitleBn: "স্টাডি গ্রুপে যোগ দাও",
		BodyEn: leader.Name + " invited you to " + group.Name + ".", BodyBn: leader.Name + " তোমাকে “" + group.Name + "” গ্রুপে ডেকেছে।",
		URL: "/friends", Dedupe: fmt.Sprintf("group-invite:%d", group.ID),
	})
}

// GroupInvite is a group a friend asked the student to join, or one whose leader has not answered yet.
type GroupInvite struct {
	GroupID int64  `json:"group_id" db:"group_id"`
	Name    string `json:"name" db:"name"`
	Leader  string `json:"leader" db:"leader"`
	Members int    `json:"members" db:"members"`
	// Invited is false for a request the student sent with the code.
	Invited bool `json:"invited" db:"invited"`
}

// GroupInvitesOf lists the groups waiting for the student's answer, and those they asked to join.
func GroupInvitesOf(ctx context.Context, userID int64) ([]GroupInvite, error) {
	return db.Select[GroupInvite](ctx, `select g.id as group_id, g.name, u.name as leader, r.status = ? as invited,
			cast((select count(*) from study_group_members m where m.study_group_id = g.id) as integer) as members
		from study_group_requests r join study_groups g on g.id = r.study_group_id join users u on u.id = g.owner_id
		where g.banned_at is null and r.user_id = ? and r.status in (?, ?) and u.blocked_at is null order by invited desc, r.id`,
		models.GroupInvited, userID, models.GroupInvited, models.GroupAsked)
}

// AnswerInvite is a friend's yes or no to a leader's invitation. No also takes back a request the student sent.
func AnswerInvite(ctx context.Context, userID, groupID int64, yes bool) (*models.StudyGroup, error) {
	group, err := model.Find[models.StudyGroup](ctx, groupID)
	if err != nil {
		return nil, err
	}
	status, err := requestStatus(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	switch {
	case status == models.GroupInvited && yes:
		err = admit(ctx, &group, userID)
		if errors.Is(err, ErrNoSuchCode) {
			err = ErrGroupRefused
		}
	case status == models.GroupInvited:
		err = setRequest(ctx, groupID, userID, models.GroupDeclined)
	case status == models.GroupAsked && !yes:
		_, err = db.Table("study_group_requests").WhereEq("study_group_id", groupID).WhereEq("user_id", userID).Delete(ctx)
	default:
		err = ErrGroupRefused
	}

	return &group, err
}

// LeaveGroup takes the student out of a group; the last one out closes it.
func LeaveGroup(ctx context.Context, userID int64, group *models.StudyGroup) error {
	if _, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).Delete(ctx); err != nil {
		return err
	}
	left, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).OrderByRaw("moderator desc, id").First(ctx)
	if db.IsNotFound(err) {
		return model.Delete(ctx, group)
	}
	if err != nil || group.OwnerID != userID {
		return err
	}

	return model.Update(ctx, group, db.Values{"owner_id": left.UserID})
}

// RemoveMember takes a member out for good: they cannot come back by themselves, though the leader can invite them again.
func RemoveMember(ctx context.Context, group *models.StudyGroup, userID int64) error {
	in, err := InGroup(ctx, group.ID, userID)
	if err != nil {
		return err
	}
	if !in {
		return ErrGroupMember
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := LeaveGroup(ctx, userID, group); err != nil {
			return err
		}
		if n, err := model.Query[models.StudyGroup]().WhereEq("id", group.ID).Count(ctx); err != nil || n == 0 {
			return err
		}
		return setRequest(ctx, group.ID, userID, models.GroupRefused)
	})
}

// silenceDays is how long a member the leader stopped from posting stays quiet.
const silenceDays = 7

// SilenceMember stops a member from posting for a week, or lets them write again.
func SilenceMember(ctx context.Context, group *models.StudyGroup, userID int64, silent bool) error {
	var until *time.Time
	if silent {
		until = new(date.Now(ctx).AddDate(0, 0, silenceDays))
	}
	n, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).WhereNe("user_id", group.OwnerID).
		Update(ctx, db.Values{"silenced_until": until})
	if err == nil && n == 0 {
		return ErrGroupMember
	}

	return err
}

// HandOver makes another member the leader.
func HandOver(ctx context.Context, group *models.StudyGroup, userID int64) error {
	in, err := InGroup(ctx, group.ID, userID)
	if err != nil {
		return err
	}
	if !in {
		return ErrGroupMember
	}
	if err := model.Update(ctx, group, db.Values{"owner_id": userID}); err != nil {
		return err
	}

	if _, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).
		Update(ctx, db.Values{"moderator": false}); err != nil {
		return err
	}

	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteSocial, TitleEn: "You lead a study group now", TitleBn: "তুমি এখন গ্রুপের লিডার",
		BodyEn: "You are the leader of " + group.Name + ".", BodyBn: "তুমি এখন “" + group.Name + "” গ্রুপের লিডার।", URL: groupURL(group.ID),
	})
}

// ReportGroup notes a member's report on a group, once per member, for staff to review.
func ReportGroup(ctx context.Context, userID int64, group *models.StudyGroup, reason string) error {
	n, err := db.Table("study_group_reports").InsertOrIgnore(ctx, db.Values{
		"study_group_id": group.ID, "user_id": userID, "reason": reason, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
	})
	if err != nil || n == 0 {
		return err
	}
	_, err = db.Table("study_groups").WhereEq("id", group.ID).Update(ctx, db.Values{"reports": db.Raw("reports + 1")})

	return err
}

// ClearGroupReports opens a group staff looked at to new members again.
func ClearGroupReports(ctx context.Context, group *models.StudyGroup) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("study_group_reports").WhereEq("study_group_id", group.ID).Delete(ctx); err != nil {
			return err
		}
		return model.Update(ctx, group, db.Values{"reports": 0})
	})
}

// notifyGroup tells the members who have not muted the group, except whoever caused it.
func notifyGroup(ctx context.Context, group *models.StudyGroup, except int64, n Note) error {
	ids, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("muted", false).WhereNe("user_id", except).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}
	n.Kind, n.URL = models.NoteSocial, groupURL(group.ID)

	return Notify(ctx, ids, n)
}

// GroupPage is everything on a group's own page.
type GroupPage struct {
	GroupView
	// ExamDays is the days left to the group's exam, or nil without one still to come.
	ExamDays *int `json:"exam_days"`
	Muted    bool `json:"muted"`
	// Asking are the students waiting for the leader's answer, and Friends those the leader can still invite.
	Asking    []GroupPerson       `json:"asking"`
	Friends   []Friend            `json:"friends"`
	Practices []GroupPracticeView `json:"practices"`
	Tasks     []GroupTaskView     `json:"tasks"`
	Weak      []WeakChapter       `json:"weak"`
	Feed      GroupFeed           `json:"feed"`
	// Queue are the posts waiting for the leader or a moderator, and Files the photos and files on the posts.
	Queue []GroupPostView `json:"queue"`
	Files []GroupFileView `json:"files"`
	// Agreed is false while the member still has to agree to the group's rules, which they do before they post.
	Agreed bool `json:"agreed"`
	// CanOpen is whether the leader may make the group public.
	CanOpen bool `json:"can_open"`
}

// ViewGroup builds the page of a group for one of its members. Shown is how many posts are on their page already.
func ViewGroup(ctx context.Context, user *models.User, group *models.StudyGroup, shown int) (*GroupPage, error) {
	view, err := viewGroup(ctx, user.ID, *group)
	if err != nil {
		return nil, err
	}
	p := &GroupPage{GroupView: view, Asking: []GroupPerson{}, Friends: []Friend{}, Queue: []GroupPostView{}, Files: []GroupFileView{}}
	member, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	p.Muted, p.Agreed = member.Muted, hasAgreed(group, &member)
	if view.IsOwner {
		cfg, err := settings.Get(ctx)
		if err != nil {
			return nil, err
		}
		p.CanOpen = MayLeadOpen(ctx, cfg.Groups, user.ID)
	}
	if group.ExamOn != nil {
		if days := int(DayOf(*group.ExamOn).Sub(DayOf(Today(ctx))).Hours() / 24); days >= 0 {
			p.ExamDays = &days
		}
	}
	if view.Runs {
		if err := leaderPeople(ctx, user.ID, group.ID, p); err != nil {
			return nil, err
		}
	}
	if p.Practices, err = groupPractices(ctx, user.ID, group.ID); err != nil {
		return nil, err
	}
	if p.Tasks, err = groupTasks(ctx, user.ID, group.ID); err != nil {
		return nil, err
	}
	if p.Weak, err = weakChapters(ctx, group.ID); err != nil {
		return nil, err
	}
	if p.Feed, err = groupFeed(ctx, user, group, &member, shown); err != nil || !p.Feed.Typed {
		return p, err
	}
	if view.Runs {
		if p.Queue, err = groupQueue(ctx, user.ID, group.ID); err != nil {
			return nil, err
		}
	}
	p.Files, err = groupLibrary(ctx, user.ID, group.ID)

	return p, err
}

func leaderPeople(ctx context.Context, leaderID, groupID int64, p *GroupPage) error {
	asking, err := db.Select[GroupPerson](ctx, `select u.id, u.name, u.avatar_icon, false as online, false as moderator, false as silenced from study_group_requests r
		join users u on u.id = r.user_id where r.study_group_id = ? and r.status = ? and u.blocked_at is null order by r.id`, groupID, models.GroupAsked)
	if err != nil {
		return err
	}
	p.Asking = asking
	friends, _, err := FriendsOf(ctx, leaderID)
	if err != nil {
		return err
	}
	settled, err := db.Select[int64](ctx, `select user_id from study_group_members where study_group_id = ?
		union select user_id from study_group_requests where study_group_id = ? and status <> ?`, groupID, groupID, models.GroupRefused)
	if err != nil {
		return err
	}
	p.Friends = slices.DeleteFunc(friends, func(f Friend) bool { return slices.Contains(settled, f.UserID) })

	return nil
}

package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

var (
	ErrNoSuchCode      = errors.New("no student has this code")
	ErrSelf            = errors.New("this is your own code")
	ErrNotFriends      = errors.New("you can only challenge friends")
	ErrChallengeLimit  = errors.New("you have started all of today's challenges; try again tomorrow")
	ErrGroupFull       = errors.New("this group is full")
	ErrNotYourTurn     = errors.New("this challenge is not for you")
	ErrAlreadyInGroups = errors.New("you are in too many groups; leave one first")
)

// codeLetters leave out 0, O, 1, I and L, which are easy to mix up when read aloud.
const codeLetters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewCode is a random code of n letters for friends and invites.
func NewCode(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = codeLetters[int(b[i])%len(codeLetters)]
	}

	return string(b)
}

// FriendCode is the student's code that friends type to add them, made the first time it is asked for.
func FriendCode(ctx context.Context, userID int64) (string, error) {
	student, err := model.Query[models.Student]().WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return "", err
	}
	if student.FriendCode != nil {
		return *student.FriendCode, nil
	}
	for range 5 {
		code := NewCode(6)
		n, err := db.Table("students").WhereEq("id", student.ID).WhereNull("friend_code").
			WhereNotExists(db.Table("students").WhereEq("friend_code", code)).Update(ctx, db.Values{"friend_code": code})
		if err != nil {
			return "", err
		}
		if n == 1 {
			return code, nil
		}
	}

	return "", errors.New("could not make a friend code")
}

// Friend is what students see of each other: a name, never a phone number or email.
type Friend struct {
	FriendshipID int64  `json:"friendship_id"`
	UserID       int64  `json:"user_id"`
	Name         string `json:"name"`
	// Online is false too for a friend who hid themselves from the list of students.
	Online bool `json:"online"`
}

// AddFriend sends a friend request to the student whose code it is, or accepts theirs if they already asked.
func AddFriend(ctx context.Context, userID int64, code string) (accepted bool, err error) {
	friend, err := model.Query[models.Student]().WhereEq("friend_code", code).First(ctx)
	if db.IsNotFound(err) {
		return false, ErrNoSuchCode
	}
	if err != nil {
		return false, err
	}
	if friend.UserID == userID {
		return false, ErrSelf
	}
	// A student who reported this one stays out of reach, without saying why.
	reported, err := db.Table("user_reports").WhereEq("user_id", friend.UserID).WhereEq("reported_id", userID).Exists(ctx)
	if err != nil {
		return false, err
	}
	if reported {
		return false, ErrNoSuchCode
	}

	return befriend(ctx, userID, friend.UserID)
}

// befriend sends the request, or accepts the one the other student sent.
func befriend(ctx context.Context, userID, friendID int64) (accepted bool, err error) {
	now := date.Now(ctx)
	n, err := db.Table("friendships").WhereEq("user_id", friendID).WhereEq("friend_id", userID).WhereNull("accepted_at").
		Update(ctx, db.Values{"accepted_at": now, "updated_at": now})
	if err != nil || n == 1 {
		return n == 1, err
	}
	added, err := db.Table("friendships").InsertOrIgnore(ctx, db.Values{"user_id": userID, "friend_id": friendID, "created_at": now, "updated_at": now})
	if err != nil || added == 0 {
		return false, err
	}
	me, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return false, err
	}

	return false, Notify(ctx, []int64{friendID}, Note{
		Kind: models.NoteSocial, TitleEn: "New friend request", TitleBn: "নতুন বন্ধুত্বের অনুরোধ",
		BodyEn: me.Name + " wants to be your study friend.", BodyBn: me.Name + " তোমার পড়ার বন্ধু হতে চায়।", URL: "/friends",
		Dedupe: fmt.Sprintf("friend:%d", userID),
	})
}

// CancelRequest takes back a friend request that is still waiting for an answer. It reports false when there is none, such
// as when the other student has just accepted, so that friendship stays.
func CancelRequest(ctx context.Context, userID, friendID int64) (bool, error) {
	n, err := db.Table("friendships").WhereEq("user_id", userID).WhereEq("friend_id", friendID).WhereNull("accepted_at").Delete(ctx)

	return n > 0, err
}

// SentRequests lists the friend requests the student sent that are still waiting for an answer, the newest first.
func SentRequests(ctx context.Context, userID int64) ([]Friend, error) {
	return db.Select[Friend](ctx, `select f.id as friendship_id, u.id as user_id, u.name, false as online from friendships f
		join users u on u.id = f.friend_id where f.user_id = ? and f.accepted_at is null and u.blocked_at is null order by f.created_at desc, f.id desc`, userID)
}

// FriendsOf lists the student's friends, and the requests waiting for them to accept.
func FriendsOf(ctx context.Context, userID int64) (friends, requests []Friend, err error) {
	friends, err = db.Select[Friend](ctx, `select f.id as friendship_id, u.id as user_id, u.name, coalesce(s.listed and s.last_seen_at > ?, false) as online
		from friendships f join users u on u.id = case when f.user_id = ? then f.friend_id else f.user_id end left join students s on s.user_id = u.id
		where (f.user_id = ? or f.friend_id = ?) and f.accepted_at is not null and u.blocked_at is null order by online desc, u.name`,
		date.Now(ctx).Add(-OnlineFor), userID, userID, userID)
	if err != nil {
		return nil, nil, err
	}
	requests, err = db.Select[Friend](ctx, `select f.id as friendship_id, u.id as user_id, u.name, false as online from friendships f
		join users u on u.id = f.user_id where f.friend_id = ? and f.accepted_at is null and u.blocked_at is null order by f.created_at`, userID)

	return friends, requests, err
}

// AreFriends reports whether two students accepted each other.
func AreFriends(ctx context.Context, a, b int64) (bool, error) {
	return db.Table("friendships").WhereNotNull("accepted_at").WhereRaw("(user_id = ? and friend_id = ?) or (user_id = ? and friend_id = ?)", a, b, b, a).Exists(ctx)
}

var notDigits = regexp.MustCompile(`\D`)

// MatchContacts finds students among the phone numbers in a student's contacts. Only students who agreed to be found are
// matched, numbers are compared by their last ten digits, and only names come back.
func MatchContacts(ctx context.Context, userID int64, phones []string) ([]Friend, error) {
	tails := []string{}
	for _, p := range phones {
		d := notDigits.ReplaceAllString(p, "")
		if len(d) >= 10 {
			tails = append(tails, d[len(d)-10:])
		}
	}
	if len(tails) == 0 {
		return []Friend{}, nil
	}
	slices.Sort(tails)

	return db.Select[Friend](ctx, `select 0 as friendship_id, u.id as user_id, u.name, false as online from users u join students s on s.user_id = u.id
		where s.findable and u.id <> ? and u.blocked_at is null and u.phone is not null
		and right(regexp_replace(u.phone, '\D', '', 'g'), 10) = any(cast(? as text[])) order by u.name limit 100`, userID, slices.Compact(tails))
}

// StartChallenge picks ten published questions of a subject and starts the challenger's side. Both friends get the
// same questions in the same order.
func StartChallenge(ctx context.Context, user *models.User, friendID, subjectID int64) (*models.Challenge, *models.Attempt, error) {
	friends, err := AreFriends(ctx, user.ID, friendID)
	if err != nil {
		return nil, nil, err
	}
	if !friends {
		return nil, nil, ErrNotFriends
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	today := Today(ctx)
	started, err := model.Query[models.Challenge]().WhereEq("from_id", user.ID).
		WhereGe("created_at", time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, Dhaka)).Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	if int(started) >= cfg.Community.ChallengesPerDay {
		return nil, nil, ErrChallengeLimit
	}

	ids, err := pickFresh(ctx, user, user.Version(), PublishedMCQs().WhereEq("subject_id", subjectID), 10)
	if err != nil {
		return nil, nil, err
	}
	if len(ids) == 0 {
		return nil, nil, ErrNoQuestions
	}
	friend, err := model.Find[models.User](ctx, friendID)
	if err != nil {
		return nil, nil, err
	}

	challenge := models.Challenge{FromID: user.ID, ToID: friendID, SubjectID: subjectID, QuestionIDs: db.JSON[[]int64]{V: ids}}
	var attempt *models.Attempt
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &challenge); err != nil {
			return err
		}
		attempt, err = challengeAttempt(ctx, user.ID, "Challenge with "+friend.Name, ids)
		if err != nil {
			return err
		}
		return model.Update(ctx, &challenge, db.Values{"from_attempt_id": attempt.ID})
	})
	if err != nil {
		return nil, nil, fmt.Errorf("start challenge: %w", err)
	}
	err = Notify(ctx, []int64{friendID}, Note{
		Kind: models.NoteSocial, TitleEn: "You have a challenge", TitleBn: "তোমার জন্য একটি চ্যালেঞ্জ",
		BodyEn: user.Name + " challenged you to 10 questions. Same questions, see who scores more!",
		BodyBn: user.Name + " তোমাকে ১০টি প্রশ্নের চ্যালেঞ্জ দিয়েছে। একই প্রশ্ন, দেখো কে বেশি পায়!",
		URL:    "/friends", Dedupe: fmt.Sprintf("challenge:%d", challenge.ID),
	})

	return &challenge, attempt, err
}

// AcceptChallenge starts, or returns, the friend's side of a challenge.
func AcceptChallenge(ctx context.Context, user *models.User, challenge *models.Challenge) (*models.Attempt, error) {
	if challenge.ToID != user.ID {
		return nil, ErrNotYourTurn
	}
	if challenge.ToAttemptID != nil {
		attempt, err := model.Find[models.Attempt](ctx, *challenge.ToAttemptID)
		return &attempt, err
	}
	from, err := model.Find[models.User](ctx, challenge.FromID)
	if err != nil {
		return nil, err
	}

	var attempt *models.Attempt
	err = db.Transaction(ctx, func(ctx context.Context) error {
		attempt, err = challengeAttempt(ctx, user.ID, "Challenge from "+from.Name, challenge.QuestionIDs.V)
		if err != nil {
			return err
		}
		return model.Update(ctx, challenge, db.Values{"to_attempt_id": attempt.ID})
	})

	return attempt, err
}

func challengeAttempt(ctx context.Context, userID int64, title string, ids []int64) (*models.Attempt, error) {
	attempt := models.Attempt{
		UserID: userID, Mode: models.ChallengeMode, Title: title, StartedAt: date.Now(ctx), Total: len(ids),
		Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{Count: len(ids)}},
	}

	return &attempt, createAttempt(ctx, &attempt, ids)
}

// Side is one friend's result in a challenge, shown only once both have finished.
type Side struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	Started  bool   `json:"started"`
	Finished bool   `json:"finished"`
	Correct  *int   `json:"correct"`
	Seconds  *int   `json:"seconds"`
}

// ChallengeView is a challenge as either friend sees it.
type ChallengeView struct {
	ID        int64  `json:"id"`
	Subject   string `json:"subject"`
	SubjectBn string `json:"subject_bn"`
	Mine      Side   `json:"mine"`
	Theirs    Side   `json:"theirs"`
	Done      bool   `json:"done"`
	ForMe     bool   `json:"for_me"`
	AttemptID *int64 `json:"attempt_id"`
}

// ChallengesOf lists the student's challenges, newest first, with scores only for those both friends finished.
func ChallengesOf(ctx context.Context, userID int64, only int64) ([]ChallengeView, error) {
	query := model.Query[models.Challenge]().With("subject").WhereRaw("from_id = ? or to_id = ?", userID, userID).
		OrderByDesc("id").Limit(30)
	if only > 0 {
		query = query.WhereEq("id", only)
	}
	list, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	side := func(uid int64, attemptID *int64) (Side, error) {
		s := Side{UserID: uid}
		u, err := model.Find[models.User](ctx, uid)
		if err != nil {
			return s, err
		}
		s.Name = u.Name
		if attemptID == nil {
			return s, nil
		}
		a, err := model.Find[models.Attempt](ctx, *attemptID)
		if err != nil {
			return s, err
		}
		s.Started, s.Finished, s.Correct = true, a.IsFinished(), &a.Correct
		if a.SubmittedAt != nil {
			secs := int(a.SubmittedAt.Sub(a.StartedAt).Seconds())
			s.Seconds = &secs
		}
		return s, nil
	}

	out := make([]ChallengeView, 0, len(list))
	for _, c := range list {
		v := ChallengeView{ID: c.ID, ForMe: c.ToID == userID}
		if c.Subject != nil {
			v.Subject, v.SubjectBn = c.Subject.NameEn, c.Subject.NameBn
		}
		from, err := side(c.FromID, c.FromAttemptID)
		if err != nil {
			return nil, err
		}
		to, err := side(c.ToID, c.ToAttemptID)
		if err != nil {
			return nil, err
		}
		v.Mine, v.Theirs, v.AttemptID = from, to, c.FromAttemptID
		if v.ForMe {
			v.Mine, v.Theirs, v.AttemptID = to, from, c.ToAttemptID
		}
		v.Done = from.Finished && to.Finished
		if !v.Done {
			v.Mine.Correct, v.Mine.Seconds, v.Theirs.Correct, v.Theirs.Seconds = nil, nil, nil, nil
		}
		out = append(out, v)
	}

	return out, nil
}

// GroupView is a study group as its members see it: the shared goal, the XP all members earned this week, and names.
type GroupView struct {
	models.StudyGroup
	Members []string `json:"members"`
	// People are the members with their ids, so a student can report one.
	People  []GroupPerson `json:"people"`
	WeekXP  int           `json:"week_xp"`
	IsOwner bool          `json:"is_owner"`
}

// GroupPerson is one member of a study group.
type GroupPerson struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

// GroupsOf lists the study groups a student belongs to.
func GroupsOf(ctx context.Context, userID int64) ([]GroupView, error) {
	groups, err := model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", userID).Select("study_group_id")).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	week := LeagueWeek(date.Now(ctx))
	out := make([]GroupView, len(groups))
	for i, g := range groups {
		people, err := db.Select[GroupPerson](ctx, `select u.id, u.name from study_group_members m join users u on u.id = m.user_id
			where m.study_group_id = ? order by m.id`, g.ID)
		if err != nil {
			return nil, err
		}
		names := make([]string, len(people))
		for j, p := range people {
			names[j] = p.Name
		}
		xp, err := db.Select[int](ctx, `select cast(coalesce(sum(x.points), 0) as integer) from xp_events x
			join study_group_members m on m.user_id = x.user_id where m.study_group_id = ? and x.day >= ?`, g.ID, week)
		if err != nil {
			return nil, err
		}
		out[i] = GroupView{StudyGroup: g, Members: names, People: people, WeekXP: xp[0], IsOwner: g.OwnerID == userID}
	}

	return out, nil
}

// CreateGroup starts a study group with the student as its first member.
func CreateGroup(ctx context.Context, userID int64, name string, goal int) (*models.StudyGroup, error) {
	if n, err := model.Query[models.StudyGroupMember]().WhereEq("user_id", userID).Count(ctx); err != nil || n >= 5 {
		return nil, cmpErr(err, ErrAlreadyInGroups)
	}
	group := models.StudyGroup{Name: name, OwnerID: userID, InviteCode: NewCode(7), WeeklyGoal: goal}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &group); err != nil {
			return err
		}
		return model.Create(ctx, &models.StudyGroupMember{StudyGroupID: group.ID, UserID: userID})
	})

	return &group, err
}

// JoinGroup adds the student to the group with this invite code, while it has room.
func JoinGroup(ctx context.Context, userID int64, code string) (*models.StudyGroup, error) {
	group, err := model.Query[models.StudyGroup]().WhereEq("invite_code", code).First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrNoSuchCode
	}
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if n, err := model.Query[models.StudyGroupMember]().WhereEq("user_id", userID).Count(ctx); err != nil || n >= 5 {
		return nil, cmpErr(err, ErrAlreadyInGroups)
	}
	members, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).Count(ctx)
	if err != nil {
		return nil, err
	}
	if int(members) >= cfg.Community.GroupSize {
		return nil, ErrGroupFull
	}
	_, err = db.Table("study_group_members").InsertOrIgnore(ctx, db.Values{
		"study_group_id": group.ID, "user_id": userID, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
	})

	return &group, err
}

// LeaveGroup takes the student out of a group; the last one out closes it.
func LeaveGroup(ctx context.Context, userID int64, group *models.StudyGroup) error {
	if _, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", userID).Delete(ctx); err != nil {
		return err
	}
	left, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return model.Delete(ctx, group)
	}
	if err != nil || group.OwnerID != userID {
		return err
	}

	return model.Update(ctx, group, db.Values{"owner_id": left.UserID})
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

func cmpErr(err, fallback error) error {
	if err != nil {
		return err
	}

	return fallback
}

package actions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

const (
	// BattleCountdown is the time between the host's start and the first question, so every player's page catches up.
	BattleCountdown = 10 * time.Second
	// battleInvites is the most students one battle may ask, so nobody can invite everyone.
	battleInvites = 15
	// battleRanks is how many places a result shows. The rest see only their own.
	battleRanks = 3
)

var (
	ErrBattlesOff     = errors.New("battles are turned off right now")
	ErrBattleLimit    = errors.New("you have started all of today's battles. Try again tomorrow")
	ErrBattleClosed   = errors.New("this battle has already started or is closed")
	ErrBattleFull     = errors.New("this battle is full")
	ErrBattleFriends  = errors.New("class 1 to 5 students battle only with their friends")
	ErrBattleInvite   = errors.New("this student cannot be invited right now")
	ErrBattleInvites  = errors.New("you have invited enough students to this battle")
	ErrBattlePlayers  = errors.New("a battle needs at least 2 players")
	ErrBattleNotBegun = errors.New("this battle is not running")
)

// CreateBattle opens a battle that waits for players. The host's older battle that never started closes.
func CreateBattle(ctx context.Context, host *models.User, subjectID int64) (*models.Battle, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Battles.On {
		return nil, ErrBattlesOff
	}
	today := Today(ctx)
	opened, err := model.Query[models.Battle]().WhereEq("host_id", host.ID).
		WhereGe("created_at", time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, Dhaka)).Count(ctx)
	if err != nil {
		return nil, err
	}
	if int(opened) >= cfg.Battles.PerDay {
		most, offer, err := plusLimit(ctx, cfg, host.ID, cfg.Battles.PerDay, cfg.Plans.Student.BattlesPerDay)
		if err != nil {
			return nil, err
		}
		if offer {
			return nil, ErrBattleLimitFree
		}
		if int(opened) >= most {
			return nil, ErrBattleLimit
		}
	}
	ids, err := pickFresh(ctx, host, host.Version(), PublishedMCQs().WhereEq("subject_id", subjectID), cfg.Battles.Questions)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrNoQuestions
	}

	battle := models.Battle{
		HostID: host.ID, SubjectID: subjectID, QuestionIDs: db.JSON[[]int64]{V: ids}, Version: host.Version(),
		Seconds: len(ids) * cfg.Battles.SecondsPerQuestion, MaxPlayers: cfg.Battles.MaxPlayers, FriendsOnly: host.LevelSlug() == YoungLevel,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		if _, err := db.Table("battles").WhereEq("host_id", host.ID).WhereNull("starts_at").WhereNull("cancelled_at").
			Update(ctx, db.Values{"cancelled_at": now, "updated_at": now}); err != nil {
			return err
		}
		if err := model.Create(ctx, &battle); err != nil {
			return err
		}
		return model.Create(ctx, &models.BattlePlayer{BattleID: battle.ID, UserID: host.ID, Status: models.BattleJoined})
	})
	if err != nil {
		return nil, fmt.Errorf("create battle: %w", err)
	}

	return &battle, nil
}

// lockWaiting reads the battle again and holds it, so two students cannot take the last seat at once.
func lockWaiting(ctx context.Context, battle *models.Battle) error {
	fresh, err := model.Query[models.Battle]().LockForUpdate().Find(ctx, battle.ID)
	if err != nil {
		return err
	}
	*battle = fresh
	if battle.Stage(date.Now(ctx)) != models.BattleWaiting {
		return ErrBattleClosed
	}

	return nil
}

// InviteToBattle asks a friend, or a student from the list, to join. Someone who said no is not asked again.
func InviteToBattle(ctx context.Context, host *models.User, battle *models.Battle, userID int64) error {
	allowed, err := AreFriends(ctx, host.ID, userID)
	if err != nil {
		return err
	}
	if !allowed {
		found, _, err := People(ctx, host, PeopleSearch{Only: userID, Version: battle.Version})
		if err != nil {
			return err
		}
		allowed = len(found) == 1
	}
	if !allowed && battle.StudyGroupID != nil && !battle.FriendsOnly {
		allowed, err = InGroup(ctx, *battle.StudyGroupID, userID)
		if err != nil {
			return err
		}
	}
	if allowed {
		allowed, err = fitsBattle(ctx, battle, userID)
	}
	if err != nil {
		return err
	}
	if !allowed {
		return ErrBattleInvite
	}

	var added int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockWaiting(ctx, battle); err != nil {
			return err
		}
		n, err := model.Query[models.BattlePlayer]().WhereEq("battle_id", battle.ID).WhereNe("user_id", host.ID).Count(ctx)
		if err != nil {
			return err
		}
		if n >= battleInvites {
			return ErrBattleInvites
		}
		now := date.Now(ctx)
		added, err = db.Table("battle_players").InsertOrIgnore(ctx, db.Values{
			"battle_id": battle.ID, "user_id": userID, "status": models.BattleInvited, "created_at": now, "updated_at": now,
		})
		return err
	})
	if err != nil || added == 0 {
		return err
	}
	subject, err := model.Find[models.Subject](ctx, battle.SubjectID)
	if err != nil {
		return err
	}

	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteSocial, TitleEn: "Join a quiz battle", TitleBn: "কুইজ ব্যাটলে যোগ দাও",
		BodyEn: host.Name + " invited you to a live battle in " + subject.NameEn + ".",
		BodyBn: host.Name + " তোমাকে " + subject.NameBn + " বিষয়ের লাইভ ব্যাটলে ডেকেছে।",
		URL:    fmt.Sprintf("/battles/%d", battle.ID), Dedupe: fmt.Sprintf("battle:%d", battle.ID),
	})
}

// fitsBattle keeps Class 1–5 students and older ones in separate battles.
func fitsBattle(ctx context.Context, battle *models.Battle, userID int64) (bool, error) {
	young, err := db.Table("students").WhereEq("user_id", userID).WhereEq("level", YoungLevel).Exists(ctx)

	return young == battle.FriendsOnly, err
}

// JoinBattle seats an invited student, while the battle waits and has one free.
func JoinBattle(ctx context.Context, user *models.User, battle *models.Battle) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if !cfg.Battles.On {
		return ErrBattlesOff
	}
	if user.ID == battle.HostID {
		return nil
	}
	fits, err := fitsBattle(ctx, battle, user.ID)
	if err != nil {
		return err
	}
	if fits && battle.FriendsOnly {
		fits, err = AreFriends(ctx, user.ID, battle.HostID)
	}
	if err != nil {
		return err
	}
	if !fits {
		return ErrBattleFriends
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockWaiting(ctx, battle); err != nil {
			return err
		}
		seated, err := model.Query[models.BattlePlayer]().WhereEq("battle_id", battle.ID).WhereEq("status", models.BattleJoined).
			WhereNe("user_id", user.ID).Count(ctx)
		if err != nil {
			return err
		}
		if int(seated) >= battle.MaxPlayers {
			return ErrBattleFull
		}
		now := date.Now(ctx)

		_, err = db.Table("battle_players").Upsert(ctx, []db.Values{{
			"battle_id": battle.ID, "user_id": user.ID, "status": models.BattleJoined, "created_at": now, "updated_at": now,
		}}, []string{"battle_id", "user_id"}, []string{"status", "updated_at"})

		return err
	})
}

// LeaveBattle turns down an invite or gives up a seat. When the host leaves, the battle closes.
func LeaveBattle(ctx context.Context, user *models.User, battle *models.Battle) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockWaiting(ctx, battle); err != nil {
			return err
		}
		now := date.Now(ctx)
		if battle.HostID == user.ID {
			return model.Update(ctx, battle, db.Values{"cancelled_at": now})
		}
		_, err := db.Table("battle_players").WhereEq("battle_id", battle.ID).WhereEq("user_id", user.ID).
			Update(ctx, db.Values{"status": models.BattleDeclined, "updated_at": now})

		return err
	})
}

// StartBattle begins the countdown for everyone who joined.
func StartBattle(ctx context.Context, battle *models.Battle) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockWaiting(ctx, battle); err != nil {
			return err
		}
		n, err := model.Query[models.BattlePlayer]().WhereEq("battle_id", battle.ID).WhereEq("status", models.BattleJoined).Count(ctx)
		if err != nil {
			return err
		}
		if n < 2 {
			return ErrBattlePlayers
		}
		starts := date.Now(ctx).Add(BattleCountdown)

		return model.Update(ctx, battle, db.Values{"starts_at": starts, "ends_at": starts.Add(time.Duration(battle.Seconds) * time.Second)})
	})
}

// PlayBattle gives the player their question sheet, once the countdown is over. Everyone's clock is the battle's own.
func PlayBattle(ctx context.Context, user *models.User, battle *models.Battle, bangla bool) (*models.Attempt, error) {
	var attempt models.Attempt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		player, err := model.Query[models.BattlePlayer]().WhereEq("battle_id", battle.ID).WhereEq("user_id", user.ID).
			WhereEq("status", models.BattleJoined).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if player.AttemptID != nil {
			attempt, err = model.Find[models.Attempt](ctx, *player.AttemptID)
			return err
		}
		if battle.Stage(date.Now(ctx)) != models.BattlePlaying {
			return ErrBattleNotBegun
		}
		subject, err := model.Find[models.Subject](ctx, battle.SubjectID)
		if err != nil {
			return err
		}
		name := subject.NameEn
		if bangla {
			name = subject.NameBn
		}
		ids := battle.QuestionIDs.V
		attempt = models.Attempt{
			UserID: user.ID, Mode: models.BattleMode, Title: "Battle: " + name, StartedAt: *battle.StartsAt,
			DurationSeconds: &battle.Seconds, DeadlineAt: battle.EndsAt, Total: len(ids),
			Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{
				SubjectIDs: []int64{battle.SubjectID}, Count: len(ids), Version: battle.Version,
			}},
		}
		if err := createAttempt(ctx, &attempt, ids); err != nil {
			return err
		}

		return model.Update(ctx, &player, db.Values{"attempt_id": attempt.ID})
	})

	return &attempt, err
}

// BattleSeat is one player as the others see them. Rank and score come with the result, and only for the first places
// and the student's own.
type BattleSeat struct {
	UserID  int64                     `json:"user_id"`
	Name    string                    `json:"name"`
	Status  models.BattlePlayerStatus `json:"status"`
	Host    bool                      `json:"host"`
	Me      bool                      `json:"me"`
	Ready   bool                      `json:"ready"`
	Rank    *int                      `json:"rank"`
	Correct *int                      `json:"correct"`
	Seconds *int                      `json:"seconds"`

	attempt *models.Attempt
}

// BattleView is a battle as one of its students sees it.
type BattleView struct {
	ID         int64                     `json:"id"`
	Subject    string                    `json:"subject"`
	SubjectBn  string                    `json:"subject_bn"`
	Questions  int                       `json:"questions"`
	Seconds    int                       `json:"seconds"`
	MaxPlayers int                       `json:"max_players"`
	Stage      models.BattleStage        `json:"stage"`
	StartsAt   *time.Time                `json:"starts_at"`
	EndsAt     *time.Time                `json:"ends_at"`
	Now        time.Time                 `json:"now"`
	Host       string                    `json:"host"`
	IsHost     bool                      `json:"is_host"`
	Status     models.BattlePlayerStatus `json:"status"`
	AttemptID  *int64                    `json:"attempt_id"`
	Finished   bool                      `json:"finished"`
	Players    []BattleSeat              `json:"players"`
	// Together is how many right answers the players gave between them.
	Together int `json:"together"`
	// Group is the members of the study group the battle was opened from, still to be invited.
	Group []Friend `json:"group"`
	// Friends and Others are whom the host can still invite, and Search is what they looked for.
	Friends []Friend `json:"friends"`
	Others  []Person `json:"others"`
	More    bool     `json:"more"`
	Search  string   `json:"search"`
}

// ViewBattle shows the battle to one of its students, closing it first when its time is over or everyone is done.
func ViewBattle(ctx context.Context, user *models.User, battle *models.Battle, search PeopleSearch) (*BattleView, error) {
	players, err := battlePlayers(ctx, battle.ID)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	if closed, err := settleBattle(ctx, battle, players, now); err != nil {
		return nil, err
	} else if closed {
		if players, err = battlePlayers(ctx, battle.ID); err != nil {
			return nil, err
		}
	}
	subject, err := model.Find[models.Subject](ctx, battle.SubjectID)
	if err != nil {
		return nil, err
	}

	v := &BattleView{
		ID: battle.ID, Subject: subject.NameEn, SubjectBn: subject.NameBn, Questions: len(battle.QuestionIDs.V),
		Seconds: battle.Seconds, MaxPlayers: battle.MaxPlayers, Stage: battle.Stage(now), StartsAt: battle.StartsAt, EndsAt: battle.EndsAt,
		Now: now, IsHost: battle.HostID == user.ID, Players: []BattleSeat{}, Group: []Friend{}, Friends: []Friend{}, Others: []Person{}, Search: search.Text,
	}
	for _, p := range players {
		seat := BattleSeat{
			UserID: p.UserID, Name: p.User.Name, Status: p.Status, Host: p.UserID == battle.HostID, Me: p.UserID == user.ID,
			Ready: p.Attempt != nil && p.Attempt.IsFinished(), attempt: p.Attempt,
		}
		if seat.Host {
			v.Host = seat.Name
		}
		if seat.Me {
			v.Status, v.AttemptID, v.Finished = p.Status, p.AttemptID, seat.Ready
		}
		// Who said no stays between them and the host.
		if p.Status == models.BattleDeclined || (p.Status == models.BattleInvited && !v.IsHost && !seat.Me) {
			continue
		}
		if p.Status == models.BattleInvited && v.Stage != models.BattleWaiting {
			continue
		}
		v.Players = append(v.Players, seat)
	}

	switch v.Stage {
	case models.BattleDone:
		rankSeats(v, *battle.StartsAt)
	case models.BattleWaiting:
		if v.IsHost {
			return v, invitable(ctx, user, battle, players, search, v)
		}
	}

	return v, nil
}

func battlePlayers(ctx context.Context, battleID int64) ([]models.BattlePlayer, error) {
	return model.Query[models.BattlePlayer]().With("user", "attempt").WhereEq("battle_id", battleID).OrderBy("id").Get(ctx)
}

// settleBattle ends a running battle once every player has submitted or its time is over, and hands in the sheets of
// those who were cut off.
func settleBattle(ctx context.Context, battle *models.Battle, players []models.BattlePlayer, now time.Time) (bool, error) {
	if battle.StartsAt == nil || battle.FinishedAt != nil {
		return false, nil
	}
	timeUp := battle.Stage(now) == models.BattleDone
	if !timeUp && slices.ContainsFunc(players, func(p models.BattlePlayer) bool {
		return p.Status == models.BattleJoined && (p.Attempt == nil || !p.Attempt.IsFinished())
	}) {
		return false, nil
	}

	return true, db.Transaction(ctx, func(ctx context.Context) error {
		// Every player's page asks at the same moment, and only the first may hand in the sheets.
		fresh, err := model.Query[models.Battle]().LockForUpdate().Find(ctx, battle.ID)
		if err != nil {
			return err
		}
		*battle = fresh
		if battle.FinishedAt != nil {
			return nil
		}
		players, err := battlePlayers(ctx, battle.ID)
		if err != nil {
			return err
		}
		for _, p := range players {
			if p.Attempt == nil {
				continue
			}
			if err := Submit(ctx, p.Attempt); err != nil {
				return err
			}
		}

		return model.Update(ctx, battle, db.Values{"finished_at": now})
	})
}

// rankSeats orders the players by right answers, then by speed, and hides the scores below the first places from others.
func rankSeats(v *BattleView, starts time.Time) {
	for i := range v.Players {
		a := v.Players[i].attempt
		if a == nil || a.SubmittedAt == nil {
			continue
		}
		v.Players[i].Correct = &a.Correct
		v.Players[i].Seconds = new(min(int(a.SubmittedAt.Sub(starts).Seconds()), v.Seconds))
		v.Together += a.Correct
	}
	slices.SortStableFunc(v.Players, func(a, b BattleSeat) int {
		if a.Correct == nil || b.Correct == nil {
			return cmp.Compare(played(b), played(a))
		}

		return cmp.Or(cmp.Compare(*b.Correct, *a.Correct), cmp.Compare(*a.Seconds, *b.Seconds))
	})
	for i := range v.Players {
		p := &v.Players[i]
		if p.Correct != nil && (i < battleRanks || p.Me) {
			p.Rank = new(i + 1)
		} else {
			p.Correct, p.Seconds = nil, nil
		}
	}
}

func played(s BattleSeat) int {
	if s.Correct == nil {
		return 0
	}

	return 1
}

// invitable fills in the friends and other students the host has not asked yet. A search narrows both.
func invitable(ctx context.Context, host *models.User, battle *models.Battle, players []models.BattlePlayer, search PeopleSearch, v *BattleView) error {
	asked := func(id int64) bool {
		return slices.ContainsFunc(players, func(p models.BattlePlayer) bool { return p.UserID == id })
	}
	friends, _, err := FriendsOf(ctx, host.ID)
	if err != nil {
		return err
	}
	text := strings.ToLower(strings.TrimSpace(search.Text))
	if battle.StudyGroupID != nil {
		mates, err := groupMates(ctx, *battle.StudyGroupID, host.ID)
		if err != nil {
			return err
		}
		for _, m := range mates {
			friend := slices.ContainsFunc(friends, func(f Friend) bool { return f.UserID == m.UserID })
			if !asked(m.UserID) && (friend || !battle.FriendsOnly) && strings.Contains(strings.ToLower(m.Name), text) {
				v.Group = append(v.Group, m)
			}
		}
	}
	inGroup := func(id int64) bool {
		return slices.ContainsFunc(v.Group, func(f Friend) bool { return f.UserID == id })
	}
	for _, f := range friends {
		if !asked(f.UserID) && !inGroup(f.UserID) && strings.Contains(strings.ToLower(f.Name), text) {
			v.Friends = append(v.Friends, f)
		}
	}
	if battle.FriendsOnly {
		return nil
	}
	search.Version = battle.Version
	others, more, err := People(ctx, host, search)
	if err != nil {
		return err
	}
	v.More = more
	for _, o := range others {
		if !asked(o.UserID) && !inGroup(o.UserID) {
			v.Others = append(v.Others, o)
		}
	}

	return nil
}

// BattleRow is a battle in the student's list.
type BattleRow struct {
	ID        int64              `json:"id"`
	Subject   string             `json:"subject"`
	SubjectBn string             `json:"subject_bn"`
	Host      string             `json:"host"`
	IsHost    bool               `json:"is_host"`
	Questions int                `json:"questions"`
	Players   int                `json:"players"`
	Stage     models.BattleStage `json:"stage"`
}

// BattlesOf lists the battles waiting for the student's answer, those open now, and the last ones they finished.
func BattlesOf(ctx context.Context, userID int64) (invites, open, past []BattleRow, err error) {
	invites, open, past = []BattleRow{}, []BattleRow{}, []BattleRow{}
	mine, err := model.Query[models.BattlePlayer]().WhereEq("user_id", userID).WhereNe("status", models.BattleDeclined).
		OrderByDesc("id").Limit(40).Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	now := date.Now(ctx)
	for _, p := range mine {
		b, err := model.Query[models.Battle]().With("subject").Find(ctx, p.BattleID)
		if err != nil {
			return nil, nil, nil, err
		}
		stage := b.Stage(now)
		if stage == models.BattleClosed || (p.Status == models.BattleInvited && stage != models.BattleWaiting) || (stage == models.BattleDone && len(past) == 10) {
			continue
		}
		host, err := model.Find[models.User](ctx, b.HostID)
		if err != nil {
			return nil, nil, nil, err
		}
		n, err := model.Query[models.BattlePlayer]().WhereEq("battle_id", b.ID).WhereEq("status", models.BattleJoined).Count(ctx)
		if err != nil {
			return nil, nil, nil, err
		}
		row := BattleRow{
			ID: b.ID, Subject: b.Subject.NameEn, SubjectBn: b.Subject.NameBn, Host: host.Name, IsHost: b.HostID == userID,
			Questions: len(b.QuestionIDs.V), Players: int(n), Stage: stage,
		}
		switch {
		case p.Status == models.BattleInvited:
			invites = append(invites, row)
		case stage == models.BattleDone:
			past = append(past, row)
		default:
			open = append(open, row)
		}
	}

	return invites, open, past, nil
}

// BattleOfAttempt is the battle a sheet was played in, so its page can lead back to the result.
func BattleOfAttempt(ctx context.Context, attempt *models.Attempt) (*int64, error) {
	if attempt.Mode != models.BattleMode {
		return nil, nil
	}
	id, err := db.Table("battle_players").WhereEq("attempt_id", attempt.ID).Value[int64](ctx, "battle_id")
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &id, err
}

// Package friends shows a student's friend code, friends, requests, challenges and study groups, and adds friends by code.
package friends

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/lang"
	"app/models"
	"app/settings"
)

// Subject is one a student can pick for a challenge or a battle.
type Subject struct {
	ID     int64  `json:"id"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
}

// Subjects are those of the student's group.
func Subjects(r *web.Request, user *models.User) ([]Subject, error) {
	_, subjects, err := catalog.TrackSubjects(r, user.TrackSlug())
	if err != nil {
		return nil, err
	}
	list := make([]Subject, len(subjects))
	for i, s := range subjects {
		list[i] = Subject{s.ID, s.NameEn, s.NameBn}
	}

	return list, nil
}

// Search is what the student typed to find others, and how many are on the page already.
func Search(r *web.Request) actions.PeopleSearch {
	form, err := r.Query[struct {
		Text  string `json:"q"`
		Shown int    `json:"shown"`
	}]()
	if err != nil {
		return actions.PeopleSearch{}
	}
	text := []rune(form.Text)

	return actions.PeopleSearch{Text: string(text[:min(len(text), 100)]), Shown: form.Shown}
}

// Data is the friends page, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	code, err := actions.FriendCode(r, user.ID)
	if err != nil {
		return nil, err
	}
	friends, requests, err := actions.FriendsOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	sent, err := actions.SentRequests(r, user.ID)
	if err != nil {
		return nil, err
	}
	challenges, err := actions.ChallengesOf(r, user.ID, 0)
	if err != nil {
		return nil, err
	}
	groups, err := actions.GroupsOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	invites, err := actions.GroupInvitesOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	subjects, err := Subjects(r, user)
	if err != nil {
		return nil, err
	}

	search := Search(r)
	people, more, err := actions.People(r, user, search)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"people": people, "more_people": more, "search": search.Text, "listed": user.Student.Listed,
		"student_list": cfg.Battles.StudentList && user.LevelSlug() != actions.YoungLevel,
		"code":         code, "findable": user.Student.Findable, "friends": friends, "requests": requests, "sent": sent,
		"challenges": challenges, "groups": groups, "subjects": subjects,
		"chat_on": cfg.Chats.Friends, "groups_on": cfg.Groups.On, "group_invites": invites,
	}, nil
}

func Index(r *web.Request) *web.Response {
	data, err := Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Friends", inertia.Props(data))
}

// Form asks a student by their code, or by the id of one in the list.
type Form struct {
	Code   string `json:"code"`
	UserID int64  `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.When(f.UserID == 0, rule.Required), rule.Max(12)))
}

// Add sends a friend request, for the website and the app.
func Add(r *web.Request, user *models.User) (bool, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return false, web.Fail(err)
	}
	if form.UserID != 0 {
		accepted, err := actions.AskToBeFriends(r, user, form.UserID)
		if errors.Is(err, actions.ErrNotListed) || errors.Is(err, actions.ErrFriendRequests) {
			return false, web.Invalid("user_id", err.Error())
		}
		if err != nil {
			return false, web.Fail(err)
		}

		return accepted, nil
	}
	accepted, err := actions.AddFriend(r, user.ID, strings.ToUpper(strings.TrimSpace(form.Code)))
	if errors.Is(err, actions.ErrNoSuchCode) || errors.Is(err, actions.ErrSelf) {
		return false, web.Invalid("code", err.Error())
	}
	if err != nil {
		return false, web.Fail(err)
	}

	return accepted, nil
}

func Store(r *web.Request) *web.Response {
	accepted, resp := Add(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}
	if accepted {
		lang.Flash(r, "toast", "You are now friends.")
	} else {
		lang.Flash(r, "toast", "Friend request sent.")
	}

	return web.Back()
}

// Own finds a friendship the student is part of.
func Own(r *web.Request, user *models.User) (models.Friendship, error) {
	f, err := model.Query[models.Friendship]().WhereRaw("user_id = ? or friend_id = ?", user.ID, user.ID).FromRoute(r, "friend")
	if err != nil {
		return f, err
	}

	return f, nil
}

// Accept accepts a request sent to the student.
func Accept(r *web.Request, user *models.User) *web.Response {
	f, err := Own(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if f.FriendID != user.ID {
		return web.Abort(http.StatusForbidden)
	}
	if _, err := db.Table("friendships").WhereEq("id", f.ID).WhereNull("accepted_at").Update(r, db.Values{"accepted_at": db.Raw("now()")}); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	if resp := Accept(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	lang.Flash(r, "toast", "You are now friends.")

	return web.Back()
}

// Remove ends a friendship or turns down a request.
func Remove(r *web.Request, user *models.User) *web.Response {
	f, err := Own(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &f); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if resp := Remove(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.Back()
}

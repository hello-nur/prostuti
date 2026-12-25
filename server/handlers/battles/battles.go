// Package battles opens live quiz battles and shows their lobby, countdown and result.
package battles

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/friends"
	"app/models"
	"app/settings"
)

// Data is the battles page, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	invites, open, past, err := actions.BattlesOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	subjects, err := friends.Subjects(r, user)
	if err != nil {
		return nil, err
	}
	until := user.Student.BattleReadyUntil
	if until != nil && !until.After(date.Now(r)) {
		until = nil
	}

	return map[string]any{
		"on": cfg.Battles.On, "open_invites": cfg.Battles.OpenInvites && user.LevelSlug() != actions.YoungLevel,
		"ready_until": until, "questions": cfg.Battles.Questions, "seconds_per_question": cfg.Battles.SecondsPerQuestion,
		"invites": invites, "open": open, "past": past, "subjects": subjects,
	}, nil
}

func Index(r *web.Request) *web.Response {
	data, err := Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Battles/Index", inertia.Props(data))
}

type Form struct {
	SubjectID int64 `json:"subject_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
	)
}

// Open opens a battle, for the website and the app.
func Open(r *web.Request, user *models.User) (*models.Battle, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	battle, err := actions.CreateBattle(r, user, form.SubjectID)
	if errors.Is(err, actions.ErrNoQuestions) {
		return nil, web.Invalid("subject_id", "There are no questions for this subject yet.")
	}
	if err != nil {
		return nil, Refuse(err)
	}

	return battle, nil
}

func Store(r *web.Request) *web.Response {
	battle, resp := Open(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.RedirectRoute("battles.show", "battle", battle.ID)
}

// Refuse turns a battle rule the student ran into into a message, and any other error into a failure.
func Refuse(err error) *web.Response {
	for _, rule := range []error{
		actions.ErrBattlesOff, actions.ErrBattleLimit, actions.ErrBattleCode, actions.ErrBattleClosed, actions.ErrBattleFull, actions.ErrBattleFriends,
		actions.ErrBattleInvite, actions.ErrBattleInvites, actions.ErrBattlePlayers, actions.ErrBattleNotBegun,
	} {
		if errors.Is(err, rule) {
			return web.Invalid("battle", rule.Error())
		}
	}

	return web.Fail(err)
}

// Own finds a battle the student hosts, plays in or was invited to.
func Own(r *web.Request, user *models.User) (models.Battle, error) {
	return model.Query[models.Battle]().WhereIn("id", db.Table("battle_players").WhereEq("user_id", user.ID).Select("battle_id")).FromRoute(r, "battle")
}

// Hosted finds a battle the student opened.
func Hosted(r *web.Request, user *models.User) (models.Battle, error) {
	return model.Query[models.Battle]().WhereEq("host_id", user.ID).FromRoute(r, "battle")
}

// View is one battle as the student sees it, for the website and the app.
func View(r *web.Request, user *models.User) (*actions.BattleView, *web.Response) {
	battle, err := Own(r, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	view, err := actions.ViewBattle(r, user, &battle)
	if err != nil {
		return nil, web.Fail(err)
	}

	return view, nil
}

func Show(r *web.Request) *web.Response {
	view, resp := View(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return inertia.Render("Battles/Show", inertia.Props{"battle": view})
}

// Leave turns down an invite, gives up a seat, or closes the student's own battle.
func Leave(r *web.Request, user *models.User) *web.Response {
	battle, err := Own(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.LeaveBattle(r, user, &battle); err != nil {
		return Refuse(err)
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if resp := Leave(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.RedirectRoute("battles.index")
}

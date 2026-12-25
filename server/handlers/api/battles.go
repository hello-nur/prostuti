package api

import (
	"go.laravel.com/web"

	"app/handlers/battleattempts"
	"app/handlers/battleinvites"
	"app/handlers/battleplayers"
	"app/handlers/battlereadiness"
	"app/handlers/battles"
	"app/handlers/battlestarts"
	"app/models"
)

// Battles is the battles screen: invites, open and past battles, and what the student can start.
func Battles(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	data, err := battles.Data(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func CreateBattle(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	battle, resp := battles.Open(r, user)
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]int64{"id": battle.ID}).WithStatus(201)
}

func JoinBattle(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	battle, resp := battleplayers.Join(r, user)
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]int64{"id": battle.ID})
}

// Battle is the lobby, countdown or result. The app asks for it every few seconds while it is open.
func Battle(r *web.Request) *web.Response {
	view, resp := battles.View(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"battle": view})
}

func LeaveBattle(r *web.Request) *web.Response {
	if resp := battles.Leave(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

func StartBattle(r *web.Request) *web.Response {
	if resp := battlestarts.Start(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

func InviteToBattle(r *web.Request) *web.Response {
	if resp := battleinvites.Invite(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

func PlayBattle(r *web.Request) *web.Response {
	attempt, resp := battleattempts.Play(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return sheet(r, attempt, 200)
}

func BattleReady(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	if resp := battlereadiness.Save(r, user); resp != nil {
		return resp
	}

	return web.NoContent()
}

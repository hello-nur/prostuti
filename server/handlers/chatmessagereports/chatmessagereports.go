// Package chatmessagereports lets someone report a message in a private chat to the Prostuti team.
package chatmessagereports

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chats"
	"app/lang"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(300)))
}

func Store(r *web.Request) *web.Response {
	chat, resp := chats.Mine(r)
	if resp != nil {
		return resp
	}
	if chat.Kind == models.ChatStaff {
		return web.Abort(404)
	}
	user := models.CurrentUser(r)
	message, err := model.Query[models.ChatMessage]().WhereEq("chat_id", chat.ID).WhereEq("user_id", chat.Other(user.ID)).
		WhereNull("hidden_at").FromRoute(r, "message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReportChat(r, user, &chat, &message, form.Reason); err != nil {
		return web.Fail(err)
	}
	if !chats.IsApp(r) {
		lang.Flash(r, "toast", "Thank you. Our team will look at it. Messages in this chat are stopped. · ধন্যবাদ। আমাদের টিম দেখবে। এই চ্যাটে বার্তা বন্ধ করা হয়েছে।")
	}

	return chats.Done(r)
}

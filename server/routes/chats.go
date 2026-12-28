package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/gate"
	"app/handlers/chatfiles"
	"app/handlers/chatmessagereports"
	"app/handlers/chatmessages"
	"app/handlers/chatprivacy"
	"app/handlers/chats"
	"app/handlers/chattyping"
	"app/handlers/unreadchats"
)

// Chats registers private chats, the same on the student site and in the teacher and admin panels.
func Chats(route *routing.Router) {
	route = route.Middleware(gate.OwnerOnly{})
	route.Get("/unread-chats", unreadchats.Index).Name("unread-chats.index").Middleware(middleware.ThrottlePerMinute(60).WithBucket("unread-chats"))
	route.Put("/chat-privacy", chatprivacy.Update).Name("chat-privacy.update")
	route.Get("/chats", chats.Index).Name("chats.index").Middleware(middleware.ThrottlePerMinute(120).WithBucket("chat-views"))
	route.Post("/chats", chats.Store).Name("chats.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("chat-starts"))
	route.Get("/chats/{chat}", chats.Show).Name("chats.show").Middleware(middleware.ThrottlePerMinute(120).WithBucket("chat-views"))
	route.Put("/chats/{chat}", chats.Update).Name("chats.update")
	route.Post("/chats/{chat}/messages", chatmessages.Store).Name("chats.messages.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("chat-messages")).
		Limits(chatmessages.Limits)
	route.Post("/chats/{chat}/typing", chattyping.Store).Name("chats.typing.store").Middleware(middleware.ThrottlePerMinute(40).WithBucket("chat-typing"))
	route.Get("/chats/{chat}/messages/{message}/file", chatfiles.Show).Name("chats.messages.file").Middleware(middleware.ThrottlePerMinute(120).WithBucket("chat-files"))
	route.Put("/chats/{chat}/messages/{message}", chatmessages.Update).Name("chats.messages.update").Middleware(middleware.ThrottlePerMinute(30).WithBucket("chat-messages"))
	route.Delete("/chats/{chat}/messages/{message}", chatmessages.Destroy).Name("chats.messages.destroy")
	route.Post("/chats/{chat}/messages/{message}/reports", chatmessagereports.Store).Name("chats.messages.reports.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("chat-reports"))
}

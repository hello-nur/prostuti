// Package adminchatfiles lets staff who check chats open a file that was reported, came with worrying words, or is in a
// teacher's chat with a student. Every look is in the audit log.
package adminchatfiles

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chatfiles"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.ChatMessage](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	file, data, err := actions.StaffChatFile(r, message.ID)
	if err == nil {
		if err := actions.Audit(r, "chat_file.read", "chat_message", message.ID, map[string]any{"user_id": message.UserID, "chat_id": message.ChatID}); err != nil {
			return web.Fail(err)
		}
	}

	return chatfiles.Answer(file, data, err).WithHeader("Cache-Control", "no-store")
}

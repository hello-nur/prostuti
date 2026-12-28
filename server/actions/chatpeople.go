package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
)

const ErrChatYoung = ChatRule("Class 1–5 students, and students who have not chosen a class, cannot send files.")

// ChatPerson is someone an admin can decide about in Chat settings. Files is nil when they follow the rule for everyone.
type ChatPerson struct {
	UserID int64  `json:"user_id" db:"user_id"`
	Name   string `json:"name" db:"name"`
	// About tells people of one name apart: a class and school, or a role.
	About       string `json:"about" db:"about"`
	Files       *bool  `json:"files" db:"files"`
	FilesPerDay *int   `json:"files_per_day" db:"files_per_day"`
	FileMB      *int   `json:"file_mb" db:"file_mb"`
	FileHours   *int   `json:"file_hours" db:"file_hours"`
}

const chatPeople = `select u.id as user_id, u.name, a.files, a.files_per_day, a.file_mb, a.file_hours,
		case when u.role = ? then concat_ws(', ', 'Student', l.name_en, t.name_en, coalesce(c.name_en, nullif(s.institution, '')))
			else coalesce((select string_agg(r.name_en, ', ' order by r.id) from user_roles ur join roles r on r.id = ur.role_id where ur.user_id = u.id), 'Staff') end as about
	from users u left join chat_allowances a on a.user_id = u.id left join students s on s.user_id = u.id left join levels l on l.slug = s.level
	left join tracks t on t.slug = s.track left join schools c on c.id = s.school_id`

// ChosenChatPeople lists everyone an admin decided about, the latest first.
func ChosenChatPeople(ctx context.Context, page pagination.Page) (*pagination.Paginator[ChatPerson], error) {
	total, err := db.Table("chat_allowances").Count(ctx)
	if err != nil {
		return nil, err
	}
	people, err := db.Select[ChatPerson](ctx, chatPeople+` where a.id is not null order by a.updated_at desc, a.id desc limit ? offset ?`,
		models.StudentRole, page.Size, page.Offset())
	if err != nil {
		return nil, err
	}

	return pagination.New(people, int(total), page), nil
}

// FindChatPeople finds anyone by part of their name, to decide about them.
func FindChatPeople(ctx context.Context, text string) ([]ChatPerson, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return []ChatPerson{}, nil
	}

	return db.Select[ChatPerson](ctx, chatPeople+` where u.blocked_at is null and strpos(lower(u.name), lower(?)) > 0 order by u.name, u.id limit ?`,
		models.StudentRole, text, contactsMost)
}

// AllowChatFiles lets one person send photos and files in chats, or never. A Class 1–5 student cannot be let.
func AllowChatFiles(ctx context.Context, user *models.User, a models.ChatAllowance) error {
	if a.Files && !user.IsStaff() {
		if ok, err := mayType(ctx, true, user.ID); err != nil {
			return err
		} else if !ok {
			return ErrChatYoung
		}
	}
	_, err := db.Exec(ctx, `insert into chat_allowances (user_id, files, files_per_day, file_mb, file_hours, set_by, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, now(), now()) on conflict (user_id) do update set files = excluded.files, files_per_day = excluded.files_per_day,
			file_mb = excluded.file_mb, file_hours = excluded.file_hours, set_by = excluded.set_by, updated_at = excluded.updated_at`,
		user.ID, a.Files, a.FilesPerDay, a.FileMB, a.FileHours, a.SetBy)

	return err
}

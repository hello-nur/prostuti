package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/settings"
)

const (
	// chatDisk is the private disk: chat files are served only to those who may see them, and are not in the backups.
	chatDisk = CQDisk
	chatDir  = "chat"
	// chatPictureSide is the longest side of a chat picture, enough to read a photographed page.
	chatPictureSide = 1600
	// chatPicturePixels refuses pictures that would take too much memory to open.
	chatPicturePixels = 50_000_000
)

const (
	ErrChatFiles    = ChatRule("Photos and files cannot be sent in this chat. · এই চ্যাটে ছবি ও ফাইল পাঠানো যায় না।")
	ErrChatFileType = ChatRule("This kind of file cannot be sent. · এই ধরনের ফাইল পাঠানো যায় না।")
	ErrChatFileDay  = ChatRule("You have sent enough files for today. Come back tomorrow. · আজকের মতো যথেষ্ট ফাইল পাঠানো হয়েছে। কাল আবার এসো।")
)

func errChatFileSize(mb int) error {
	return ChatRule(fmt.Sprintf("The file can be up to %d MB. · ফাইল সর্বোচ্চ %s MB হতে পারে।", mb, toBanglaDigits.Replace(fmt.Sprint(mb))))
}

var toBanglaDigits = strings.NewReplacer("0", "০", "1", "১", "2", "২", "3", "৩", "4", "৪", "5", "৫", "6", "৬", "7", "৭", "8", "৮", "9", "৯")

// ChatUpload is a file someone sends.
type ChatUpload struct {
	Name string
	Data []byte
}

// ChatFileRules tells the page what may be sent. It is missing where files are off.
type ChatFileRules struct {
	Types []string `json:"types"`
	MB    int      `json:"mb"`
	Hours int      `json:"hours"`
}

// ChatFileView is a file on a message. A gone one was deleted when its time was over.
type ChatFileView struct {
	MessageID int64     `json:"-" db:"chat_message_id"`
	Name      string    `json:"name" db:"name"`
	Size      int       `json:"size" db:"size"`
	Width     int       `json:"width" db:"width"`
	Height    int       `json:"height" db:"height"`
	Image     bool      `json:"image" db:"image"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Gone      bool      `json:"gone" db:"gone"`
	// URL is a link of its own for the Android app, whose pictures carry no sign-in.
	URL string `json:"url,omitempty" db:"-"`
}

var chatPictures = []string{"jpg", "jpeg", "png"}

var chatMIME = map[string]string{
	"pdf":  "application/pdf",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"txt":  "text/plain; charset=utf-8",
}

// chatFileTypes are what is sent in groups: pictures and PDFs, and for teachers and staff Office files and plain text too.
func chatFileTypes(user *models.User) []string {
	types := append(slices.Clone(chatPictures), "pdf")
	if user.IsStaff() {
		types = append(types, "docx", "xlsx", "pptx", "txt")
	}

	return types
}

// chatTypes are the file endings this person may send in a private chat.
func chatTypes(cfg settings.Chats, user *models.User) []string {
	kinds, types := cfg.TypesStudents, []string{}
	if user.IsStaff() {
		kinds = cfg.TypesStaff
	}
	for _, kind := range kinds {
		switch kind {
		case settings.ChatPhotos:
			types = append(types, chatPictures...)
		case settings.ChatPDF:
			types = append(types, "pdf")
		case settings.ChatOffice:
			types = append(types, "docx", "xlsx", "pptx")
		case settings.ChatPlain:
			types = append(types, "txt")
		}
	}

	return types
}

// filesOn reports whether this person may send files here: only where they may also type, so never a Class 1–5 student.
// What an admin decided for this one person comes before the rules for everyone, and admins follow their own switch.
func (s chatSides) filesOn(cfg settings.Chats) bool {
	switch {
	case !s.typed || len(chatTypes(cfg, s.user)) == 0:
		return false
	case s.allowed != nil:
		return s.allowed.Files
	case s.admin:
		return s.plan.Files
	}
	on := s.staff
	switch s.chat.Kind {
	case models.ChatFriends:
		on = cfg.FilesFriends
	case models.ChatClass:
		on = cfg.FilesTeachers
	}

	return on && s.plan.Files
}

// readChatFile checks a file by its contents, not only by its name. A picture is drawn again, which takes out the place
// where it was taken.
func readChatFile(types []string, up *ChatUpload, mb int) (models.ChatFile, []byte, error) {
	name := cleanFileName(up.Name)
	file := models.ChatFile{Name: name, Size: len(up.Data)}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	switch {
	case !slices.Contains(types, ext):
		return file, nil, ErrChatFileType
	case len(up.Data) > mb<<20:
		return file, nil, errChatFileSize(mb)
	}

	fits := false
	switch ext {
	case "pdf":
		fits = bytes.HasPrefix(up.Data, []byte("%PDF-"))
	case "txt":
		fits = utf8.Valid(up.Data) && !bytes.ContainsRune(up.Data, 0)
	case "docx", "xlsx", "pptx":
		fits = bytes.HasPrefix(up.Data, []byte("PK\x03\x04"))
	default:
		size, _, err := image.DecodeConfig(bytes.NewReader(up.Data))
		if err != nil || size.Width*size.Height > chatPicturePixels {
			return file, nil, ErrChatFileType
		}
		data, err := shrinkPicture(up.Data, chatPictureSide)
		if err != nil {
			return file, nil, ErrChatFileType
		}
		if size, _, err = image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return file, nil, err
		}
		file.Name = strings.TrimSuffix(name, path.Ext(name)) + ".jpg"
		file.MIME, file.Size, file.Width, file.Height = "image/jpeg", len(data), size.Width, size.Height
		return file, data, nil
	}
	if !fits {
		return file, nil, ErrChatFileType
	}
	file.MIME = chatMIME[ext]

	return file, up.Data, nil
}

// cleanFileName keeps the end of a long name, where its type is, and drops what could break a header or a path.
func cleanFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || strings.ContainsRune(`/\"<>`, r) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(name, ""))
	letters := []rune(strings.TrimSpace(name))

	return string(letters[max(0, len(letters)-120):])
}

// keepChatFile writes the bytes under a name nobody can guess.
func keepChatFile(ctx context.Context, dir string, data []byte) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	at := dir + "/" + hex.EncodeToString(b)

	return at, storage.Use(chatDisk).Put(ctx, at, data)
}

func dropChatFile(ctx context.Context, at string) error {
	if err := storage.Use(chatDisk).Delete(ctx, at); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}

// chatFilesOf finds the files of these messages. To staff a file is gone only once its bytes are.
func chatFilesOf(ctx context.Context, ids []int64, staff bool) (map[int64]*ChatFileView, error) {
	out := map[int64]*ChatFileView{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.Select[ChatFileView](ctx, `select chat_message_id, name, size, width, height, width > 0 as image, expires_at,
		purged_at is not null or (not ? and expires_at <= ?) as gone from chat_files where chat_message_id = any(?)`, staff, date.Now(ctx), ids)
	for i := range rows {
		out[rows[i].MessageID] = &rows[i]
	}

	return out, err
}

// ReadChatFile gives a member of the chat the file on a message they can see, until its time is over.
func ReadChatFile(ctx context.Context, userID, messageID int64) (models.ChatFile, []byte, error) {
	now := date.Now(ctx)
	file, err := model.Query[models.ChatFile]().WhereEq("chat_message_id", messageID).WhereNull("purged_at").WhereGt("expires_at", now).
		WhereRaw(`exists (select 1 from chat_messages m join chats c on c.id = m.chat_id where m.id = chat_message_id
			and (c.low_id = ? or c.high_id = ?) and `+seenMessage+`)`, userID, userID, userID, userID).First(ctx)
	if err != nil {
		return file, nil, err
	}
	data, err := storage.Use(chatDisk).GetWithLimit(ctx, file.Path, settings.ChatMaxMB<<20)

	return file, data, err
}

// StaffChatFile gives staff who check chats a file from a teacher's chat with a student, or one that was reported or
// came with worrying words. The other files between friends stay private.
func StaffChatFile(ctx context.Context, messageID int64) (models.ChatFile, []byte, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return models.ChatFile{}, nil, err
	}
	file, err := model.Query[models.ChatFile]().WhereEq("chat_message_id", messageID).WhereNull("purged_at").
		WhereRaw(`exists (select 1 from chat_messages m join chats c on c.id = m.chat_id where m.id = chat_message_id and `+staffMayOpen+`)`, models.ChatClass, cfg.Chats.ReadAll).First(ctx)
	if err != nil {
		return file, nil, err
	}
	data, err := storage.Use(chatDisk).GetWithLimit(ctx, file.Path, settings.ChatMaxMB<<20)

	return file, data, err
}

// staffMayOpen is true for a message m that staff who check chats may read. It takes the kind of class chats and whether
// admins read every chat.
const staffMayOpen = `(c.kind = ? or (? and m.staff_open) or m.worry or exists (select 1 from chat_message_reports r where r.chat_message_id = m.id))`

// SweepChats deletes files and messages whose time is over. What waits for staff stays longer, for the days an admin
// chose, unless they switched that off.
func SweepChats(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	kept := `(? and ` + waitingChats + ` and %s > ?)`
	until := now.AddDate(0, 0, -min(cfg.Chats.KeepDays, settings.ChatKeepDays))

	files, err := db.Select[struct {
		ID   int64  `db:"id"`
		Path string `db:"path"`
	}](ctx, `select f.id, f.path from chat_files f join chat_messages m on m.id = f.chat_message_id where f.purged_at is null and (
			(f.expires_at <= ? and not `+fmt.Sprintf(kept, "f.expires_at")+`) or (m.expires_at <= ? and not `+fmt.Sprintf(kept, "m.expires_at")+`))`,
		now, cfg.Chats.KeepReported, until, now, cfg.Chats.KeepReported, until)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := dropChatFile(ctx, f.Path); err != nil {
			return err
		}
		if _, err := db.Table("chat_files").WhereEq("id", f.ID).Update(ctx, db.Values{"purged_at": now}); err != nil {
			return err
		}
	}
	if _, err := db.Exec(ctx, `delete from chat_messages m where m.expires_at <= ? and not `+fmt.Sprintf(kept, "m.expires_at"),
		now, cfg.Chats.KeepReported, until); err != nil {
		return err
	}

	return sweepLostFiles(ctx, chatDir, "chat_files", now)
}

// sweepLostFiles deletes bytes no row of the table points to any more, as after an account is deleted. One that was just
// written may still be waiting for its row.
func sweepLostFiles(ctx context.Context, dir, table string, now time.Time) error {
	disk := storage.Use(chatDisk)
	if there, err := disk.DirectoryExists(ctx, dir); err != nil || !there {
		return err
	}
	for at, err := range disk.Files(ctx, dir) {
		if err != nil {
			return err
		}
		known, err := db.Table(table).WhereEq("path", at).WhereNull("purged_at").Exists(ctx)
		if err != nil {
			return err
		}
		if known {
			continue
		}
		written, err := disk.LastModified(ctx, at)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if now.Sub(written) > 10*time.Minute {
			if err := dropChatFile(ctx, at); err != nil {
				return err
			}
		}
	}

	return nil
}

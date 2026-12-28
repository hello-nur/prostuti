package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/settings"
)

// groupDir is where the photos and files of study groups are, on the same private disk as those of chats.
const groupDir = "groups"

const (
	ErrGroupFiles   = GroupRule("Photos and files cannot be posted in this group. · এই গ্রুপে ছবি ও ফাইল দেওয়া যায় না।")
	ErrGroupFileDay = GroupRule("You have posted enough files for today. Come back tomorrow. · আজকের মতো যথেষ্ট ফাইল দেওয়া হয়েছে। কাল আবার এসো।")
)

func errGroupFileCount(most int) error {
	return GroupRule(fmt.Sprintf("A post can have up to %d files. · একটি পোস্টে সর্বোচ্চ %sটি ফাইল দেওয়া যায়।", most, toBanglaDigits.Replace(fmt.Sprint(most))))
}

// GroupFileRules tells the page what may be attached. It is missing where files are off.
type GroupFileRules struct {
	Types []string `json:"types"`
	MB    int      `json:"mb"`
	Most  int      `json:"most"`
	// Days is how long a file stays; 0 keeps it.
	Days int `json:"days"`
}

// GroupFileView is a file on a post. A gone one was deleted when its time was over.
type GroupFileView struct {
	ID        int64      `json:"id" db:"id"`
	PostID    int64      `json:"post_id" db:"post_id"`
	Name      string     `json:"name" db:"name"`
	Size      int        `json:"size" db:"size"`
	Width     int        `json:"width" db:"width"`
	Height    int        `json:"height" db:"height"`
	Image     bool       `json:"image" db:"image"`
	By        string     `json:"by" db:"by_name"`
	ExpiresAt *time.Time `json:"expires_at" db:"expires_at"`
	Gone      bool       `json:"gone" db:"gone"`
	// URL is a link of its own for the Android app, whose pictures carry no sign-in.
	URL string `json:"url,omitempty" db:"-"`
}

// filesAllowed is what staff decided for this group, or for all groups when they decided nothing about this one.
func filesAllowed(cfg settings.Groups, group *models.StudyGroup) bool {
	if group.Files != nil {
		return *group.Files
	}

	return cfg.Files
}

func groupFileRules(ctx context.Context, cfg settings.Groups, user *models.User) GroupFileRules {
	mb := cfg.FileMBFree
	if user.IsPremium(date.Now(ctx)) {
		mb = cfg.FileMBPremium
	}

	return GroupFileRules{Types: chatFileTypes(user), MB: mb, Most: cfg.FilesPerPost, Days: cfg.FileDays}
}

// keepGroupFiles checks the files of a new post and writes them, before the post itself is saved.
func keepGroupFiles(ctx context.Context, cfg settings.Groups, user *models.User, uploads []ChatUpload) ([]models.StudyGroupFile, error) {
	rules := groupFileRules(ctx, cfg, user)
	if len(uploads) > rules.Most {
		return nil, errGroupFileCount(rules.Most)
	}
	var expires *time.Time
	if rules.Days > 0 {
		expires = new(date.Now(ctx).AddDate(0, 0, rules.Days))
	}
	files := []models.StudyGroupFile{}
	for i := range uploads {
		file, data, err := readChatFile(rules.Types, &uploads[i], rules.MB)
		if err != nil {
			var rule ChatRule
			if errors.As(err, &rule) {
				err = GroupRule(rule)
			}
			return nil, errors.Join(err, dropGroupFiles(ctx, files))
		}
		at, err := keepChatFile(ctx, groupDir, data)
		if err != nil {
			return nil, errors.Join(err, dropGroupFiles(ctx, files))
		}
		files = append(files, models.StudyGroupFile{
			Name: file.Name, MIME: file.MIME, Size: file.Size, Width: file.Width, Height: file.Height, Path: at, ExpiresAt: expires,
		})
	}

	return files, nil
}

func dropGroupFiles(ctx context.Context, files []models.StudyGroupFile) error {
	var err error
	for _, f := range files {
		err = errors.Join(err, dropChatFile(ctx, f.Path))
	}

	return err
}

// saveGroupFiles puts the files on the post, inside the transaction that holds the student's row.
func saveGroupFiles(ctx context.Context, cfg settings.Groups, user *models.User, postID int64, files []models.StudyGroupFile) error {
	if len(files) == 0 {
		return nil
	}
	now, most := date.Now(ctx), cfg.FilesFree
	if user.IsPremium(now) {
		most = cfg.FilesPremium
	}
	sent, err := db.SelectOne[int](ctx, `select cast(count(*) as integer) from study_group_files f join study_group_posts p on p.id = f.study_group_post_id
		where p.user_id = ? and f.created_at >= ?`, user.ID, now.Add(-24*time.Hour))
	if err != nil {
		return err
	}
	if sent+len(files) > most {
		return ErrGroupFileDay
	}
	for i := range files {
		files[i].StudyGroupPostID = postID
		if err := model.Create(ctx, &files[i]); err != nil {
			return err
		}
	}

	return nil
}

const groupFileColumns = `f.id, f.study_group_post_id as post_id, f.name, f.size, f.width, f.height, f.width > 0 as image, u.name as by_name, f.expires_at,
	f.purged_at is not null or coalesce(f.expires_at <= ?, false) as gone
	from study_group_files f join study_group_posts p on p.id = f.study_group_post_id join users u on u.id = p.user_id`

func groupFilesOf(ctx context.Context, postIDs []int64) (map[int64][]GroupFileView, error) {
	out := map[int64][]GroupFileView{}
	if len(postIDs) == 0 {
		return out, nil
	}
	files, err := db.Select[GroupFileView](ctx, `select `+groupFileColumns+` where p.id = any(?) order by f.id`, date.Now(ctx), postIDs)
	for _, f := range files {
		out[f.PostID] = append(out[f.PostID], f)
	}

	return out, err
}

// groupLibrary lists the newest files on the posts a member can see.
func groupLibrary(ctx context.Context, userID, groupID int64) ([]GroupFileView, error) {
	now := date.Now(ctx)

	return db.Select[GroupFileView](ctx, `select `+groupFileColumns+` where p.study_group_id = ? and p.hidden_at is null and not p.waiting
			and f.purged_at is null and coalesce(f.expires_at > ?, true) and u.blocked_at is null
			and not exists (select 1 from user_reports r where r.user_id = ? and r.reported_id = p.user_id)
		order by f.id desc limit 60`, now, groupID, now, userID)
}

// ReadGroupFile gives a member a file on a post they can see. Those who run the group also see files of waiting posts.
func ReadGroupFile(ctx context.Context, userID, fileID int64) (models.StudyGroupFile, []byte, error) {
	file, err := model.Query[models.StudyGroupFile]().WhereEq("id", fileID).WhereNull("purged_at").
		WhereRaw("coalesce(expires_at > ?, true)", date.Now(ctx)).
		WhereRaw(`exists (select 1 from study_group_posts p join study_groups g on g.id = p.study_group_id
			join study_group_members m on m.study_group_id = g.id and m.user_id = ? join users u on u.id = p.user_id
			where p.id = study_group_post_id and g.banned_at is null and u.blocked_at is null
				and (p.user_id = m.user_id or (p.hidden_at is null and (not p.waiting or m.moderator or g.owner_id = m.user_id)))
				and not exists (select 1 from user_reports r where r.user_id = m.user_id and r.reported_id = p.user_id))`, userID).First(ctx)
	if err != nil {
		return file, nil, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return file, nil, err
	}
	groupID, err := db.Table("study_group_posts").WhereEq("id", file.StudyGroupPostID).Value[int64](ctx, "study_group_id")
	if err != nil {
		return file, nil, err
	}
	typed, _, err := typedFor(ctx, cfg, userID, groupID)
	if err != nil {
		return file, nil, err
	}
	if !typed || !cfg.Groups.On {
		return file, nil, sql.ErrNoRows
	}

	return withBytes(ctx, file)
}

func withBytes(ctx context.Context, file models.StudyGroupFile) (models.StudyGroupFile, []byte, error) {
	data, err := storage.Use(chatDisk).GetWithLimit(ctx, file.Path, settings.ChatMaxMB<<20)

	return file, data, err
}

// StaffGroupFile gives staff a file on a post that was reported or hidden. The others stay in the group.
func StaffGroupFile(ctx context.Context, fileID int64) (models.StudyGroupFile, []byte, error) {
	file, err := model.Query[models.StudyGroupFile]().WhereEq("id", fileID).WhereNull("purged_at").
		WhereRaw(`exists (select 1 from study_group_posts p where p.id = study_group_post_id and ` + waitingPosts + `)`).First(ctx)
	if err != nil {
		return file, nil, err
	}

	return withBytes(ctx, file)
}

// SweepGroupFiles deletes files whose time is over. One on a post that staff still have to check stays up to
// settings.ChatKeepDays longer.
func SweepGroupFiles(ctx context.Context) error {
	now := date.Now(ctx)
	files, err := db.Select[struct {
		ID   int64  `db:"id"`
		Path string `db:"path"`
	}](ctx, `select f.id, f.path from study_group_files f join study_group_posts p on p.id = f.study_group_post_id
		where f.purged_at is null and f.expires_at <= ? and not (f.expires_at > ? and `+waitingPosts+`)`, now, now.AddDate(0, 0, -settings.ChatKeepDays))
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := dropChatFile(ctx, f.Path); err != nil {
			return err
		}
		if _, err := db.Table("study_group_files").WhereEq("id", f.ID).Update(ctx, db.Values{"purged_at": now}); err != nil {
			return err
		}
	}

	return sweepLostFiles(ctx, groupDir, "study_group_files", now)
}

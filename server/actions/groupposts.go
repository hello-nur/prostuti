package actions

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/permissions"
	"app/settings"
)

const (
	ErrPostTyped    = GroupRule("Only ready-made messages can be sent in this group. · এই গ্রুপে শুধু তৈরি বার্তা পাঠানো যায়।")
	ErrPostEmpty    = GroupRule("Write something first. · আগে কিছু লেখো।")
	ErrPostWords    = GroupRule("Please write without rude words. · অশোভন শব্দ ছাড়া লেখো।")
	ErrPostContact  = GroupRule("Phone numbers, emails and links are not allowed. This keeps everyone safe. · ফোন নম্বর, ইমেইল ও লিংক দেওয়া যাবে না। এতে সবাই নিরাপদ থাকে।")
	ErrPostLimit    = GroupRule("You have written enough for today. Come back tomorrow. · আজকের মতো যথেষ্ট লিখেছ। কাল আবার এসো।")
	ErrPostSilenced = GroupRule("The leader has stopped you from posting for now. · লিডার আপাতত তোমার পোস্ট করা বন্ধ রেখেছে।")
	ErrPostGone     = GroupRule("This post is no longer here. · পোস্টটি আর নেই।")
	ErrPostHidden   = GroupRule("Our team is checking this post. · আমাদের টিম পোস্টটি দেখছে।")
	ErrPostAsked    = GroupRule("This question is already on the Ask a teacher board. · প্রশ্নটি আগেই শিক্ষকের বোর্ডে পাঠানো হয়েছে।")
	ErrPostShort    = GroupRule("Write at least 15 letters so a teacher can understand the question. · শিক্ষক যেন বুঝতে পারেন, তাই অন্তত ১৫ অক্ষরে প্রশ্নটি লেখো।")
)

const (
	postsShown = 20
	postsMost  = 200
)

// GroupPostInput is what a member wants to post. Ready is the number of a ready-made message, counted from 0.
type GroupPostInput struct {
	Body       string
	Ready      *int
	ParentID   *int64
	ChapterID  *int64
	QuestionID *int64
	Files      []ChatUpload
	// Language is bn or en, for a ready-made message. It stays in it for everyone.
	Language string
}

// GroupFeed is a group's posts as one member sees them.
type GroupFeed struct {
	// Typed is whether this member may write, and see what others wrote. Class 1–5 students, and groups that mix them
	// with older ones, have ready-made messages only.
	Typed bool `json:"typed"`
	// Share is whether they may share a chapter or a question.
	Share bool `json:"share"`
	// Attach is what they may attach; it is missing where photos and files are off.
	Attach   *GroupFileRules         `json:"attach,omitempty"`
	Silenced bool                    `json:"silenced"`
	Ready    []settings.ReadyMessage `json:"ready"`
	HelpEn   string                  `json:"help_en,omitempty"`
	HelpBn   string                  `json:"help_bn,omitempty"`
	Posts    []GroupPostView         `json:"posts"`
	More     bool                    `json:"more"`
}

type GroupPostView struct {
	ID         int64                `json:"id" db:"id"`
	ParentID   *int64               `json:"parent_id" db:"parent_id"`
	UserID     int64                `json:"user_id" db:"user_id"`
	Name       string               `json:"name" db:"name"`
	AvatarIcon *string              `json:"avatar_icon" db:"avatar_icon"`
	Mine       bool                 `json:"mine" db:"mine"`
	Kind       models.GroupPostKind `json:"kind" db:"kind"`
	Body       string               `json:"body" db:"body"`
	BodyBn     *string              `json:"body_bn" db:"body_bn"`
	ChapterID  *int64               `json:"chapter_id" db:"chapter_id"`
	Chapter    *string              `json:"chapter" db:"chapter"`
	SubjectEn  *string              `json:"subject_en" db:"subject_en"`
	SubjectBn  *string              `json:"subject_bn" db:"subject_bn"`
	BestID     *int64               `json:"best_id" db:"best_id"`
	Asked      bool                 `json:"asked" db:"asked"`
	Pinned     bool                 `json:"pinned" db:"pinned"`
	Edited     bool                 `json:"edited" db:"edited"`
	// Hidden is true only for its writer: the others do not see the post at all.
	Hidden bool `json:"hidden" db:"hidden"`
	// Waiting is a post the leader or a moderator has not approved yet.
	Waiting   bool      `json:"waiting" db:"waiting"`
	Worry     bool      `json:"worry" db:"worry"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Helpful   int       `json:"helpful" db:"helpful"`
	WellDone  int       `json:"well_done" db:"well_done"`
	Reaction  *string   `json:"reaction" db:"reaction"`

	QuestionID *int64          `json:"question_id" db:"question_id"`
	Question   *SharedQuestion `json:"question" db:"-"`
	Files      []GroupFileView `json:"files" db:"-"`
	Comments   []GroupPostView `json:"comments" db:"-"`
}

// SharedQuestion is a question from the bank inside a post. Its answer stays folded until the reader opens it.
type SharedQuestion struct {
	ID          int64          `json:"id"`
	Stem        string         `json:"stem"`
	Options     []SharedOption `json:"options"`
	Explanation *string        `json:"explanation"`
	// Sources are the real exams the question came in.
	Sources []models.PastExam `json:"sources,omitempty"`
}

type SharedOption struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

// typedFor reports whether a student reads and writes typed posts in a group.
func typedFor(ctx context.Context, cfg settings.Settings, userID, groupID int64) (typed, young bool, err error) {
	if young, err = isYoung(ctx, userID); err != nil || young || !cfg.Groups.Typed {
		return false, young, err
	}
	mixed, err := mixedAges(ctx, groupID)

	return !mixed, false, err
}

// postsSQL lists what a member may see. Hidden posts show only to their writer; those of blocked students, and of
// students this member reported, do not show. Nor do those waiting to be approved, unless they are all it is asked for.
func postsSQL(ctx context.Context, waiting bool) string {
	which := "(not p.waiting or p.user_id = m.id)"
	if waiting {
		which = "p.waiting"
	}

	return `select p.id, p.parent_id, p.user_id, u.name, u.avatar_icon, p.user_id = m.id as mine, p.kind, p.body, p.body_bn, p.chapter_id, p.best_id, p.question_id,
			` + models.ChapterNameSQL(models.StudyVersion(ctx), "c") + ` as chapter, s.name_en as subject_en, s.name_bn as subject_bn,
			p.board_question_id is not null as asked, p.pinned_at is not null as pinned, p.edited_at is not null as edited,
			p.hidden_at is not null as hidden, p.waiting, p.worry, p.created_at,
			cast((select count(*) from study_group_reactions x where x.study_group_post_id = p.id and x.kind = 'helpful') as integer) as helpful,
			cast((select count(*) from study_group_reactions x where x.study_group_post_id = p.id and x.kind = 'well_done') as integer) as well_done,
			(select x.kind from study_group_reactions x where x.study_group_post_id = p.id and x.user_id = m.id) as reaction
		from study_group_posts p cross join (select cast(? as bigint) as id) m join users u on u.id = p.user_id left join chapters c on c.id = p.chapter_id left join subjects s on s.id = c.subject_id
		where p.study_group_id = ? and ` + which + ` and (? or p.kind <> 'text') and (p.hidden_at is null or p.user_id = m.id) and u.blocked_at is null
			and not exists (select 1 from user_reports r where r.user_id = m.id and r.reported_id = p.user_id)`
}

func groupFeed(ctx context.Context, user *models.User, group *models.StudyGroup, member *models.StudyGroupMember, shown int) (GroupFeed, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return GroupFeed{}, err
	}
	typed, young, err := typedFor(ctx, cfg, user.ID, group.ID)
	if err != nil {
		return GroupFeed{}, err
	}
	f := GroupFeed{
		Typed: typed, Share: !young, Silenced: silenced(ctx, member), Ready: cfg.Groups.Ready, Posts: []GroupPostView{},
	}
	if typed && filesAllowed(cfg.Groups, group) {
		f.Attach = new(groupFileRules(ctx, cfg.Groups, user))
	}
	args := []any{user.ID, group.ID, typed}
	limit := min(max(shown, 0)+postsShown, postsMost)
	posts, err := db.Select[GroupPostView](ctx, postsSQL(ctx, false)+` and p.parent_id is null order by p.pinned_at desc nulls last, p.id desc limit ?`,
		append(slices.Clone(args), limit+1)...)
	if err != nil {
		return f, err
	}
	if len(posts) > limit {
		posts, f.More = posts[:limit], limit < postsMost
	}
	if len(posts) == 0 {
		return f, nil
	}
	ids, at := make([]int64, len(posts)), map[int64]int{}
	for i, p := range posts {
		ids[i], at[p.ID] = p.ID, i
		posts[i].Comments = []GroupPostView{}
		if p.Worry {
			f.HelpEn, f.HelpBn = cfg.Groups.HelpEn, cfg.Groups.HelpBn
		}
	}
	comments, err := db.Select[GroupPostView](ctx, postsSQL(ctx, false)+` and p.parent_id = any(?) order by p.id`, append(args, ids)...)
	if err != nil {
		return f, err
	}
	for _, c := range comments {
		if c.Worry {
			f.HelpEn, f.HelpBn = cfg.Groups.HelpEn, cfg.Groups.HelpBn
		}
		parent := &posts[at[*c.ParentID]]
		parent.Comments = append(parent.Comments, c)
	}
	f.Posts = posts

	return f, withAttachments(ctx, posts)
}

// groupQueue lists the posts waiting for the leader or a moderator, oldest first.
func groupQueue(ctx context.Context, userID, groupID int64) ([]GroupPostView, error) {
	posts, err := db.Select[GroupPostView](ctx, postsSQL(ctx, true)+` and p.hidden_at is null order by p.id limit 50`, userID, groupID, true)
	if err != nil {
		return nil, err
	}
	for i := range posts {
		posts[i].Comments = []GroupPostView{}
	}

	return posts, withAttachments(ctx, posts)
}

// withAttachments puts the shared questions and the files on the posts.
func withAttachments(ctx context.Context, posts []GroupPostView) error {
	ids, questions := []int64{}, []int64{}
	for _, p := range posts {
		ids = append(ids, p.ID)
		if p.QuestionID != nil {
			questions = append(questions, *p.QuestionID)
		}
	}
	shared, err := sharedQuestions(ctx, questions)
	if err != nil {
		return err
	}
	files, err := groupFilesOf(ctx, ids)
	if err != nil {
		return err
	}
	for i, p := range posts {
		if p.QuestionID != nil {
			posts[i].Question = shared[*p.QuestionID]
		}
		posts[i].Files = files[p.ID]
	}

	return nil
}

func silenced(ctx context.Context, member *models.StudyGroupMember) bool {
	return member.SilencedUntil != nil && member.SilencedUntil.After(date.Now(ctx))
}

func sharedQuestions(ctx context.Context, ids []int64) (map[int64]*SharedQuestion, error) {
	out := map[int64]*SharedQuestion{}
	if len(ids) == 0 {
		return out, nil
	}
	questions, err := PublishedMCQs().With("options", "translation").WithQuery("sources", models.ShownSources).WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, q := range questions {
		q = q.In(models.StudyVersion(ctx))
		s := &SharedQuestion{ID: q.ID, Stem: q.Stem, Explanation: q.Explanation, Options: []SharedOption{}, Sources: q.PastExams()}
		slices.SortFunc(q.Options, func(a, b models.QuestionOption) int { return a.Position - b.Position })
		for _, o := range q.Options {
			s.Options = append(s.Options, SharedOption{o.Text, o.IsCorrect})
		}
		out[q.ID] = s
	}

	return out, nil
}

var (
	mobileNumber = regexp.MustCompile(`01[3-9]\d{8}`)
	// abroad is a number written with a country code.
	abroad     = regexp.MustCompile(`\+\d[\d\s().-]{8,}\d`)
	emailOrWeb = regexp.MustCompile(`(?i)[\w.+-]+@[\w-]+\.\w|https?://|www\.|\b(?:t|wa|m|fb)\.me\b|\b[\w-]+\.(?:com|net|org|info|link|ly|xyz|app|gg|io|bd|tv|site|online|shop|page|club|live|chat)\b`)
	digitGaps  = regexp.MustCompile(`(\d)[\s().,_-]+(\d)`)
)

// HasContact reports whether a text holds a phone number, an email address or a link, also with Bangla digits or gaps
// between the digits.
func HasContact(text string) bool {
	text = bnDigits.Replace(text)
	if emailOrWeb.MatchString(text) || abroad.MatchString(text) {
		return true
	}
	// Twice, because a digit that ends one match cannot start the next.
	joined := digitGaps.ReplaceAllString(digitGaps.ReplaceAllString(text, "$1$2"), "$1$2")

	return mobileNumber.MatchString(joined)
}

// checkText refuses rude words and contact details. Words about self-harm come first: that writer needs help, not a refusal.
func checkText(cfg settings.Settings, text string) (worry bool, err error) {
	if HasBlockedWord(text, cfg.Groups.WorryWords) {
		return true, nil
	}

	return false, checkWords(cfg, text)
}

func checkWords(cfg settings.Settings, text string) error {
	switch {
	case HasBlockedWord(text, cfg.Community.BlockedWords):
		return ErrPostWords
	case HasContact(text):
		return ErrPostContact
	}

	return nil
}

// CreateGroupPost posts in a group, or comments under a post. A post with words about self-harm is saved but hidden, and
// staff are called.
func CreateGroupPost(ctx context.Context, user *models.User, group *models.StudyGroup, in GroupPostInput) (*models.StudyGroupPost, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	member, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	if silenced(ctx, &member) {
		return nil, ErrPostSilenced
	}
	if !hasAgreed(group, &member) {
		return nil, ErrGroupAgree
	}
	post := models.StudyGroupPost{StudyGroupID: group.ID, UserID: user.ID, ParentID: in.ParentID}
	if err := fillPost(ctx, cfg, group, &post, in); err != nil {
		return nil, err
	}
	runs := member.Moderator || group.OwnerID == user.ID
	post.Waiting = waits(group, &post, runs, len(in.Files) > 0)
	var parent models.StudyGroupPost
	if in.ParentID != nil {
		if parent, err = visiblePost(ctx, group.ID, *in.ParentID); err != nil {
			return nil, err
		}
		if parent.ParentID != nil {
			return nil, ErrPostGone
		}
	}
	files, err := keepGroupFiles(ctx, cfg.Groups, user, in.Files)
	if err != nil {
		return nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Holding the student's own row keeps a burst of requests inside the daily limit.
		if _, err := db.Exec(ctx, `select 1 from students where user_id = ? for update`, user.ID); err != nil {
			return err
		}
		limit, today := cfg.Groups.PostsPerDay, db.Table("study_group_posts").WhereEq("user_id", user.ID).
			WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour))
		if in.ParentID != nil {
			limit, today = cfg.Groups.CommentsPerDay, today.WhereNotNull("parent_id")
		} else {
			today = today.WhereNull("parent_id")
		}
		n, err := today.Count(ctx)
		if err != nil {
			return err
		}
		if int(n) >= limit {
			return ErrPostLimit
		}
		if err := model.Create(ctx, &post); err != nil {
			return err
		}
		return saveGroupFiles(ctx, cfg.Groups, user, post.ID, files)
	})
	if err != nil {
		return nil, errors.Join(err, dropGroupFiles(ctx, files))
	}
	if post.Worry {
		return &post, callStaff(ctx, user, group, post.ID)
	}
	if post.Waiting {
		return &post, tellRunners(ctx, user, group)
	}

	return &post, tellAboutPost(ctx, user, group, &post, &parent)
}

// fillPost works out what kind of post it is and checks its words.
func fillPost(ctx context.Context, cfg settings.Settings, group *models.StudyGroup, post *models.StudyGroupPost, in GroupPostInput) error {
	if in.Ready != nil {
		if len(in.Files) > 0 {
			return ErrGroupFiles
		}
		if *in.Ready < 0 || *in.Ready >= len(cfg.Groups.Ready) {
			return ErrPostEmpty
		}
		m := cfg.Groups.Ready[*in.Ready]
		post.Kind, post.Body = models.GroupReady, m.En
		if in.Language == "bn" {
			post.Body = m.Bn
		}

		return nil
	}
	typed, young, err := typedFor(ctx, cfg, post.UserID, post.StudyGroupID)
	if err != nil {
		return err
	}
	post.Body = strings.TrimSpace(in.Body)
	attached := in.ParentID == nil && (in.ChapterID != nil || in.QuestionID != nil || len(in.Files) > 0)
	switch {
	case len(in.Files) > 0 && (!typed || in.ParentID != nil || !filesAllowed(cfg.Groups, group)):
		return ErrGroupFiles
	case post.Body == "" && !attached:
		return ErrPostEmpty
	case young, post.Body != "" && !typed:
		return ErrPostTyped
	case post.Body == "" && len(in.Files) == 0:
		post.Kind = models.GroupShare
	default:
		post.Kind = models.GroupText
		if post.Worry, err = checkText(cfg, post.Body); err != nil {
			return err
		}
		if post.Worry {
			post.HiddenAt = new(date.Now(ctx))
		}
	}
	if attached {
		post.ChapterID, post.QuestionID = in.ChapterID, in.QuestionID
	}

	return nil
}

// waits reports whether a post has to be approved first. Ready-made messages, comments and shared chapters never do; a
// photo or file in a public group always does.
func waits(group *models.StudyGroup, post *models.StudyGroupPost, runs, files bool) bool {
	return !runs && !post.Worry && post.ParentID == nil && (files && group.Public || group.ApprovePosts && (files || post.Kind == models.GroupText))
}

// tellRunners tells the leader and the moderators, once a day, that posts are waiting for them.
func tellRunners(ctx context.Context, user *models.User, group *models.StudyGroup) error {
	runners, err := groupRunners(ctx, group)
	if err != nil {
		return err
	}
	runners = slices.DeleteFunc(runners, func(id int64) bool { return id == user.ID })

	return Notify(ctx, runners, Note{
		Kind: models.NoteSocial, TitleEn: "A post is waiting for you", TitleBn: "একটি পোস্ট তোমার অনুমোদনের অপেক্ষায়",
		BodyEn: user.Name + " wrote a post in " + group.Name + ". Read it before the group sees it.",
		BodyBn: user.Name + " “" + group.Name + "” গ্রুপে পোস্ট লিখেছে। সবাই দেখার আগে তুমি পড়ে নাও।",
		URL:    groupURL(group.ID), Dedupe: fmt.Sprintf("group-queue:%d:%s", group.ID, Today(ctx).Format(time.DateOnly)),
	})
}

// AnswerPost shows a waiting post to the group, or deletes it. Its writer hears either way.
func AnswerPost(ctx context.Context, group *models.StudyGroup, post *models.StudyGroupPost, yes bool) error {
	if !post.Waiting || post.HiddenAt != nil {
		return ErrPostSettled
	}
	writer, err := model.Find[models.User](ctx, post.UserID)
	if err != nil {
		return err
	}
	n := Note{
		Kind: models.NoteSocial, URL: groupURL(group.ID), Dedupe: fmt.Sprintf("group-answer:%d", post.ID),
		TitleEn: "Your post is in the group", TitleBn: "তোমার পোস্ট গ্রুপে দেখানো হচ্ছে",
		BodyEn: "Your post was approved in " + group.Name + ".", BodyBn: "“" + group.Name + "” গ্রুপে তোমার পোস্ট অনুমোদন হয়েছে।",
	}
	if !yes {
		if err := model.Delete(ctx, post); err != nil {
			return err
		}
		n.TitleEn, n.TitleBn = "Your post was not approved", "তোমার পোস্ট অনুমোদন হয়নি"
		n.BodyEn, n.BodyBn = "Read the rules of "+group.Name+" and try again.", "“"+group.Name+"” গ্রুপের নিয়ম পড়ে আবার চেষ্টা করো।"

		return Notify(ctx, []int64{writer.ID}, n)
	}
	if err := model.Update(ctx, post, db.Values{"waiting": false}); err != nil {
		return err
	}
	if err := Notify(ctx, []int64{writer.ID}, n); err != nil {
		return err
	}

	return tellAboutPost(ctx, &writer, group, post, nil)
}

// visiblePost finds a post of the group that is not hidden.
func visiblePost(ctx context.Context, groupID, postID int64) (models.StudyGroupPost, error) {
	post, err := model.Query[models.StudyGroupPost]().WhereEq("study_group_id", groupID).WhereEq("id", postID).WhereNull("hidden_at").WhereEq("waiting", false).First(ctx)
	if db.IsNotFound(err) {
		return post, ErrPostGone
	}

	return post, err
}

// callStaff asks everyone who looks after students to check on one of them, at any hour.
func callStaff(ctx context.Context, user *models.User, group *models.StudyGroup, postID int64) error {
	return NotifyStaff(ctx, permissions.StudentsEdit, user.ID, Note{
		Kind: models.NoteStaff, Urgent: true, TitleEn: "A student may need help now", TitleBn: "একজন শিক্ষার্থীর এখনই সাহায্য লাগতে পারে",
		BodyEn: fmt.Sprintf("%s wrote something worrying in the study group %s. Nobody else can see the post. Please read it and contact them.", user.Name, group.Name),
		BodyBn: fmt.Sprintf("%s “%s” স্টাডি গ্রুপে উদ্বেগজনক কিছু লিখেছে। পোস্টটি আর কেউ দেখছে না। পড়ে তার সাথে যোগাযোগ করুন।", user.Name, group.Name),
		URL:    "/admin/study-groups", Dedupe: fmt.Sprintf("group-worry:%d", postID),
	})
}

// tellAboutPost tells the post's writer about a comment, and the members about new posts, once a day for each group.
func tellAboutPost(ctx context.Context, user *models.User, group *models.StudyGroup, post, parent *models.StudyGroupPost) error {
	if post.ParentID == nil {
		return notifyGroup(ctx, group, user.ID, Note{
			TitleEn: "New in " + group.Name, TitleBn: group.Name + ": নতুন পোস্ট",
			BodyEn: user.Name + " posted in your study group.", BodyBn: user.Name + " তোমার স্টাডি গ্রুপে পোস্ট করেছে।",
			Dedupe: fmt.Sprintf("group-post:%d:%s", group.ID, Today(ctx).Format(time.DateOnly)),
		})
	}
	if parent.UserID == user.ID {
		return nil
	}
	listening, err := db.Table("study_group_members").WhereEq("study_group_id", group.ID).WhereEq("user_id", parent.UserID).WhereEq("muted", false).Exists(ctx)
	if err != nil || !listening {
		return err
	}

	return Notify(ctx, []int64{parent.UserID}, Note{
		Kind: models.NoteSocial, TitleEn: "New comment on your post", TitleBn: "তোমার পোস্টে নতুন মন্তব্য",
		BodyEn: user.Name + " commented in " + group.Name + ".", BodyBn: user.Name + " “" + group.Name + "” গ্রুপে মন্তব্য করেছে।",
		URL: groupURL(group.ID), Dedupe: fmt.Sprintf("group-comment:%d", post.ID),
	})
}

// EditGroupPost changes the words of the student's own typed post, with the same checks as a new one.
func EditGroupPost(ctx context.Context, user *models.User, group *models.StudyGroup, post *models.StudyGroupPost, body string) error {
	if post.HiddenAt != nil {
		return ErrPostHidden
	}
	if post.Kind != models.GroupText {
		return ErrPostTyped
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	typed, _, err := typedFor(ctx, cfg, user.ID, group.ID)
	if err != nil {
		return err
	}
	member, err := model.Query[models.StudyGroupMember]().WhereEq("study_group_id", group.ID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return err
	}
	switch body = strings.TrimSpace(body); {
	case !typed:
		return ErrPostTyped
	case silenced(ctx, &member):
		return ErrPostSilenced
	case body == "":
		return ErrPostEmpty
	}
	worry, err := checkText(cfg, body)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	values := db.Values{"body": body, "edited_at": now, "checked_at": nil, "worry": worry}
	if worry {
		values["hidden_at"] = now
	}
	files, err := db.Table("study_group_files").WhereEq("study_group_post_id", post.ID).Exists(ctx)
	if err != nil {
		return err
	}
	// Otherwise a member could change an approved post into anything.
	queued := !worry && waits(group, post, member.Moderator || group.OwnerID == user.ID, files)
	if queued {
		values["waiting"], values["pinned_at"] = true, nil
	}
	if err := model.Update(ctx, post, values); err != nil {
		return err
	}
	if queued {
		return tellRunners(ctx, user, group)
	}
	if !worry {
		return nil
	}

	return callStaff(ctx, user, group, post.ID)
}

// ReactToPost sets the student's one reaction to a post, or takes it back when kind is empty.
func ReactToPost(ctx context.Context, userID, postID int64, kind string) error {
	if kind == "" {
		_, err := db.Table("study_group_reactions").WhereEq("study_group_post_id", postID).WhereEq("user_id", userID).Delete(ctx)
		return err
	}
	now := date.Now(ctx)
	_, err := db.Table("study_group_reactions").Upsert(ctx, []db.Values{{
		"study_group_post_id": postID, "user_id": userID, "kind": kind, "created_at": now, "updated_at": now,
	}}, []string{"study_group_post_id", "user_id"}, []string{"kind", "updated_at"})

	return err
}

// PinPost keeps one post at the top of the group, in place of the one before.
func PinPost(ctx context.Context, group *models.StudyGroup, post *models.StudyGroupPost, pinned bool) error {
	if post.ParentID != nil {
		return ErrPostGone
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("study_group_posts").WhereEq("study_group_id", group.ID).WhereNotNull("pinned_at").
			Update(ctx, db.Values{"pinned_at": nil}); err != nil || !pinned {
			return err
		}
		return model.Update(ctx, post, db.Values{"pinned_at": date.Now(ctx)})
	})
}

// MarkBest picks the comment that answered the student's own post, or none. Its writer earns XP.
func MarkBest(ctx context.Context, post *models.StudyGroupPost, commentID *int64) error {
	if commentID == nil {
		return model.Update(ctx, post, db.Values{"best_id": nil})
	}
	comment, err := visiblePost(ctx, post.StudyGroupID, *commentID)
	if err != nil {
		return err
	}
	if comment.ParentID == nil || *comment.ParentID != post.ID {
		return ErrPostGone
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// The post is held, so picking two comments at once pays only one of them.
		if _, err := model.Query[models.StudyGroupPost]().LockForUpdate().Find(ctx, post.ID); err != nil {
			return err
		}
		if err := model.Update(ctx, post, db.Values{"best_id": commentID}); err != nil {
			return err
		}

		return awardHelp(ctx, post, &comment)
	})
}

// ReportPost notes a member's report on a post. Enough of them hide it until staff look, unless staff already did.
func ReportPost(ctx context.Context, userID int64, post *models.StudyGroupPost, reason string) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	n, err := db.Table("study_group_post_reports").InsertOrIgnore(ctx, db.Values{
		"study_group_post_id": post.ID, "user_id": userID, "reason": reason, "created_at": now, "updated_at": now,
	})
	if err != nil || n == 0 || post.CheckedAt != nil {
		return err
	}
	reports, err := db.Table("study_group_post_reports").WhereEq("study_group_post_id", post.ID).Count(ctx)
	if err != nil || int(reports) < cfg.Groups.HideAfter {
		return err
	}

	return model.Update(ctx, post, db.Values{"hidden_at": now, "pinned_at": nil})
}

// waitingPosts is true for posts that staff still have to look at: hidden ones, and those reported since the last look.
const waitingPosts = `(p.hidden_at is not null or exists (select 1 from study_group_post_reports r where r.study_group_post_id = p.id
	and r.created_at > coalesce(p.checked_at, '-infinity')))`

// GroupsWithin is the SQL condition, starting with "and", that keeps the group ids in column to the groups with a student
// the signed-in staff member looks after. It is empty for someone who looks after every student.
func GroupsWithin(ctx context.Context, column string) (string, []any, error) {
	where, args, err := StudentsWithin(ctx, permissions.StudentsEdit, "sm.user_id")
	if err != nil || where == "" {
		return "", nil, err
	}

	return " and exists (select 1 from study_group_members sm where sm.study_group_id = " + column + " and " + where + ")", args, nil
}

// GroupPostsWaiting counts the posts waiting for the signed-in staff member.
func GroupPostsWaiting(ctx context.Context) (int, error) {
	within, args, err := GroupsWithin(ctx, "p.study_group_id")
	if err != nil {
		return 0, err
	}

	return db.SelectOne[int](ctx, `select cast(count(*) as integer) from study_group_posts p where `+waitingPosts+within, args...)
}

// ReportedPost is a post on the staff's list.
type ReportedPost struct {
	ID      int64   `json:"id" db:"id"`
	UserID  int64   `json:"user_id" db:"user_id"`
	Name    string  `json:"name" db:"name"`
	Group   string  `json:"group" db:"group_name"`
	Body    string  `json:"body" db:"body"`
	Comment bool    `json:"comment" db:"comment"`
	Hidden  bool    `json:"hidden" db:"hidden"`
	Worry   bool    `json:"worry" db:"worry"`
	Reports int     `json:"reports" db:"reports"`
	Reasons *string `json:"reasons" db:"reasons"`
	// Files are the photos and files on the post, which staff may open.
	Files     []GroupFileView `json:"files" db:"-"`
	Phone     *string         `json:"phone" db:"phone"`
	Guardian  *string         `json:"guardian_phone" db:"guardian_phone"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}

// ReportedPosts lists the posts waiting for staff, worrying ones first. Only those carry phone numbers, to call the student.
func ReportedPosts(ctx context.Context, page pagination.Page) (*pagination.Paginator[ReportedPost], error) {
	total, err := GroupPostsWaiting(ctx)
	if err != nil {
		return nil, err
	}
	within, args, err := GroupsWithin(ctx, "p.study_group_id")
	if err != nil {
		return nil, err
	}
	posts, err := db.Select[ReportedPost](ctx, `select p.id, p.user_id, u.name, g.name as group_name, p.body, p.parent_id is not null as comment,
			p.hidden_at is not null as hidden, p.worry, p.created_at,
			case when p.worry then u.phone end as phone, case when p.worry then s.guardian_phone end as guardian_phone,
			cast((select count(*) from study_group_post_reports r where r.study_group_post_id = p.id) as integer) as reports,
			(select string_agg(nullif(r.reason, ''), ' · ') from study_group_post_reports r where r.study_group_post_id = p.id) as reasons
		from study_group_posts p join users u on u.id = p.user_id join study_groups g on g.id = p.study_group_id left join students s on s.user_id = u.id
		where `+waitingPosts+within+` order by p.worry desc, p.id limit ? offset ?`, append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(posts))
	for i, p := range posts {
		ids[i] = p.ID
	}
	files, err := groupFilesOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, p := range posts {
		posts[i].Files = files[p.ID]
	}

	return pagination.New(posts, total, page), nil
}

// RestorePost puts a post back. Reports cannot hide it again, but staff still see new ones.
func RestorePost(ctx context.Context, post *models.StudyGroupPost) error {
	return model.Update(ctx, post, db.Values{"hidden_at": nil, "worry": false, "checked_at": date.Now(ctx)})
}

// GroupName is a group a student can pick.
type GroupName struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

// GroupsToShareIn lists the groups where the student can share a question: none for Class 1–5, or while groups are off.
func GroupsToShareIn(ctx context.Context, userID int64) ([]GroupName, error) {
	cfg, err := settings.Get(ctx)
	if err != nil || !cfg.Groups.On {
		return []GroupName{}, err
	}

	return db.Select[GroupName](ctx, `select g.id, g.name from study_groups g join study_group_members m on m.study_group_id = g.id
		join students s on s.user_id = m.user_id where m.user_id = ? and s.level <> ? and g.banned_at is null order by g.name`, userID, YoungLevel)
}

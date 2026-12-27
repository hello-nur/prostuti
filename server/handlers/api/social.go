package api

import (
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/assignmentattempts"
	"app/handlers/challengeattempts"
	"app/handlers/challenges"
	"app/handlers/classes"
	"app/handlers/classmembers"
	"app/handlers/friendrequests"
	"app/handlers/friends"
	"app/handlers/friendsettings"
	"app/handlers/groupmembers"
	"app/handlers/groupreports"
	"app/handlers/groupsittings"
	"app/handlers/profileschools"
	"app/handlers/schoolbattles"
	"app/handlers/schoolsearch"
	"app/handlers/studygroups"
	"app/handlers/userreports"
	"app/models"
	"app/settings"
)

// Friends is the friends screen: the friend code, friends, requests, challenges, study groups and subjects to challenge in.
func Friends(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if resp := needsProfile(user); resp != nil {
		return resp
	}
	data, err := friends.Data(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func AddFriend(r *web.Request) *web.Response {
	accepted, resp := friends.Add(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]bool{"accepted": accepted}).WithStatus(201)
}

func AcceptFriend(r *web.Request) *web.Response {
	if resp := friends.Accept(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.JSON(map[string]bool{"accepted": true})
}

func RemoveFriend(r *web.Request) *web.Response {
	if resp := friends.Remove(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

func CancelFriendRequest(r *web.Request) *web.Response {
	cancelled, err := friendrequests.Cancel(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"cancelled": cancelled})
}

func Findable(r *web.Request) *web.Response {
	if resp := friendsettings.Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

type contacts struct {
	Phones []string `json:"phones"`
}

func (f *contacts) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phones, rule.Required, rule.Max(500), rule.Each(rule.Max(30))))
}

// MatchContacts finds friends among the phone numbers the student chose to send from their contacts. Only names come back.
func MatchContacts(r *web.Request) *web.Response {
	form, err := r.Validate[contacts]()
	if err != nil {
		return web.Fail(err)
	}
	found, err := actions.MatchContacts(r, models.CurrentUser(r).ID, form.Phones)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"students": found})
}

func StartChallenge(r *web.Request) *web.Response {
	attempt, resp := challenges.Start(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return sheet(r, attempt, 201)
}

func AcceptChallenge(r *web.Request) *web.Response {
	attempt, resp := challengeattempts.Accept(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return sheet(r, attempt, 200)
}

// Challenge is one challenge; scores show once both friends have finished.
func Challenge(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("challenge"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	list, err := actions.ChallengesOf(r, models.CurrentUser(r).ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if len(list) == 0 {
		return web.Abort(404)
	}

	return web.JSON(map[string]any{"challenge": list[0]})
}

func CreateGroup(r *web.Request) *web.Response {
	group, resp := studygroups.Create(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"group": group}).WithStatus(201)
}

// OpenGroups finds public groups the student may join.
func OpenGroups(r *web.Request) *web.Response {
	_, open, err := studygroups.Search(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"groups": open.Items(), "page": open.CurrentPage(), "pages": open.LastPage(),
		"can_open": actions.MayLeadOpen(r, cfg.Groups, models.CurrentUser(r).ID),
	})
}

func JoinGroup(r *web.Request) *web.Response {
	group, pending, resp := groupmembers.Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"group": group, "pending": pending})
}

func LeaveGroup(r *web.Request) *web.Response {
	if resp := studygroups.Leave(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

// SitGroupPractice starts or goes on with the student's sheet of a group practice.
func SitGroupPractice(r *web.Request) *web.Response {
	attempt, resp := groupsittings.Start(r)
	if resp != nil {
		return resp
	}

	return sheet(r, attempt, 200)
}

func ReportGroup(r *web.Request) *web.Response {
	if resp := groupreports.Report(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

// ReportUser reports another student the app user met in a group, challenge, class or as a friend.
func ReportUser(r *web.Request) *web.Response {
	if resp := userreports.Report(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

// Schools searches the schools list for the school picker.
func Schools(r *web.Request) *web.Response {
	return schoolsearch.Index(r)
}

func SetSchool(r *web.Request) *web.Response {
	if resp := profileschools.Save(r, models.CurrentUser(r)); resp != nil {
		return resp
	}

	return web.NoContent()
}

// SchoolBattle is this week's school ranking and the battle between the groups of the student's school.
func SchoolBattle(r *web.Request) *web.Response {
	data, err := schoolbattles.Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

// Classes lists the classes the student joined and their teachers' assignments.
func Classes(r *web.Request) *web.Response {
	data, err := classes.Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(data)
}

func JoinClass(r *web.Request) *web.Response {
	class, resp := classmembers.Join(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"class": map[string]any{"id": class.ID, "name": class.Name}})
}

// StartAssignment starts or resumes the student's attempt at an assignment and returns its sheet.
func StartAssignment(r *web.Request) *web.Response {
	attempt, resp := assignmentattempts.Start(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return sheet(r, attempt, 200)
}

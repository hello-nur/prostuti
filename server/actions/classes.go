package actions

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrNotTeacher = errors.New("only approved teachers can open classes")

// ApplyToTeach records a teacher's sign-up for an admin to approve. Applying again replaces a rejected application.
func ApplyToTeach(ctx context.Context, userID, schoolID int64, subjectID *int64, note string) error {
	var n *string
	if note != "" {
		n = &note
	}
	now := date.Now(ctx)
	_, err := db.Table("teacher_applications").Upsert(ctx, []db.Values{{
		"user_id": userID, "school_id": schoolID, "subject_id": subjectID, "note": n, "status": models.Pending,
		"decided_by": nil, "decided_at": nil, "created_at": now, "updated_at": now,
	}}, []string{"user_id"}, []string{"school_id", "subject_id", "note", "status", "decided_by", "decided_at", "updated_at"})

	return err
}

// DecideTeacher approves or rejects an application. Approval gives the Teacher role, scoped to the teacher's school.
func DecideTeacher(ctx context.Context, application *models.TeacherApplication, by int64, approve bool) error {
	status := models.Declined
	if approve {
		status = models.Approved
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, application, db.Values{"status": status, "decided_by": by, "decided_at": date.Now(ctx)}); err != nil {
			return err
		}
		if !approve {
			return nil
		}
		user, err := model.Find[models.User](ctx, application.UserID)
		if err != nil {
			return err
		}
		return AssignRole(ctx, &user, models.TeacherRole, models.Scope{Schools: []string{strconv.FormatInt(application.SchoolID, 10)}})
	})
}

// CreateClassroom opens a class for an approved teacher, at their school.
func CreateClassroom(ctx context.Context, teacherID int64, name string) (*models.Classroom, error) {
	application, err := model.Query[models.TeacherApplication]().WhereEq("user_id", teacherID).WhereEq("status", models.Approved).First(ctx)
	var school *int64
	if err == nil {
		school = &application.SchoolID
	} else if !db.IsNotFound(err) {
		return nil, err
	}
	class := models.Classroom{TeacherID: teacherID, SchoolID: school, Name: name, InviteCode: NewCode(6)}

	return &class, model.Create(ctx, &class)
}

// JoinClassroom adds a student to the class with this invite code.
func JoinClassroom(ctx context.Context, userID int64, code string) (*models.Classroom, error) {
	class, err := model.Query[models.Classroom]().WhereEq("invite_code", code).First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrNoSuchCode
	}
	if err != nil {
		return nil, err
	}
	_, err = db.Table("classroom_members").InsertOrIgnore(ctx, db.Values{
		"classroom_id": class.ID, "user_id": userID, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
	})

	return &class, err
}

// StartAssignment starts the student's attempt at an assignment, or returns the one they began.
func StartAssignment(ctx context.Context, user *models.User, a *models.Assignment) (*models.Attempt, error) {
	link, err := model.Query[models.AssignmentAttempt]().WhereEq("assignment_id", a.ID).WhereEq("user_id", user.ID).First(ctx)
	if err == nil && link.AttemptID != nil {
		attempt, err := model.Find[models.Attempt](ctx, *link.AttemptID)
		if err == nil && !attempt.IsFinished() {
			return &attempt, nil
		}
	} else if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	in := NewAttempt{Mode: models.Practice, Title: a.Title, Count: a.Count}
	if a.Kind == models.AssignMock {
		in.Mode = models.Mock
		if a.Minutes != nil {
			in.Minutes = *a.Minutes
		}
	}
	if a.ChapterID != nil {
		in.ChapterIDs = []int64{*a.ChapterID}
	}
	if a.SubjectID != nil {
		in.SubjectIDs = []int64{*a.SubjectID}
	}
	attempt, err := StartAttempt(ctx, user, in)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	_, err = db.Table("assignment_attempts").Upsert(ctx, []db.Values{{
		"assignment_id": a.ID, "user_id": user.ID, "attempt_id": attempt.ID, "created_at": now, "updated_at": now,
	}}, []string{"assignment_id", "user_id"}, []string{"attempt_id", "updated_at"})

	return attempt, err
}

// assignmentDone reports whether a student finished an assignment: a submitted (or fully answered) attempt for a set or
// a mock, or the chapter reaching Practised for a chapter assignment.
func assignmentDone(ctx context.Context, a models.Assignment, userID int64) (bool, error) {
	if a.Kind == models.AssignChapter && a.ChapterID != nil {
		return model.Query[models.Mastery]().WhereEq("user_id", userID).WhereEq("chapter_id", *a.ChapterID).
			WhereNull("topic_id").WhereGe("level", models.Practised).Exists(ctx)
	}
	link, err := model.Query[models.AssignmentAttempt]().WhereEq("assignment_id", a.ID).WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) || (err == nil && link.AttemptID == nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	attempt, err := model.Find[models.Attempt](ctx, *link.AttemptID)
	if err != nil {
		return false, err
	}
	if attempt.IsFinished() {
		return true, nil
	}
	if attempt.Mode == models.Mock {
		return false, nil
	}
	left, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereNull("option_id").Count(ctx)

	return left == 0, err
}

// AssignmentState is an assignment with whether one student finished it, and when.
type AssignmentState struct {
	models.Assignment
	ClassName   string     `json:"class_name"`
	CompletedAt *time.Time `json:"completed_at"`
	Late        bool       `json:"late"`
}

// completion notes when a student first finished an assignment, so lateness is judged against the due date.
func completion(ctx context.Context, a models.Assignment, userID int64) (*time.Time, error) {
	link, err := model.Query[models.AssignmentAttempt]().WhereEq("assignment_id", a.ID).WhereEq("user_id", userID).First(ctx)
	if err == nil && link.CompletedAt != nil {
		return link.CompletedAt, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	done, err := assignmentDone(ctx, a, userID)
	if err != nil || !done {
		return nil, err
	}
	now := date.Now(ctx)
	_, err = db.Table("assignment_attempts").Upsert(ctx, []db.Values{{
		"assignment_id": a.ID, "user_id": userID, "completed_at": now, "created_at": now, "updated_at": now,
	}}, []string{"assignment_id", "user_id"}, []string{"completed_at", "updated_at"})

	return &now, err
}

// StudentAssignments lists the assignments of every class a student joined, the soonest due first.
func StudentAssignments(ctx context.Context, userID int64) ([]AssignmentState, error) {
	classes, err := model.Query[models.Classroom]().
		WhereIn("id", db.Table("classroom_members").WhereEq("user_id", userID).Select("classroom_id")).Get(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	ids := []int64{}
	for _, c := range classes {
		names[c.ID] = c.Name
		ids = append(ids, c.ID)
	}
	if len(ids) == 0 {
		return []AssignmentState{}, nil
	}
	list, err := model.Query[models.Assignment]().With("chapter", "subject").WhereIn("classroom_id", ids).
		WhereGt("due_at", date.Now(ctx).AddDate(0, 0, -30)).OrderBy("due_at").Limit(100).Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]AssignmentState, len(list))
	for i, a := range list {
		if a.Chapter != nil {
			chapter := a.Chapter.In(models.StudyVersion(ctx))
			a.Chapter = &chapter
		}
		done, err := completion(ctx, a, userID)
		if err != nil {
			return nil, err
		}
		out[i] = AssignmentState{Assignment: a, ClassName: names[a.ClassroomID], CompletedAt: done,
			Late: (done != nil && done.After(a.DueAt)) || (done == nil && date.Now(ctx).After(a.DueAt))}
	}

	return out, nil
}

// StudentProgress is one student's line on a teacher's class page.
type StudentProgress struct {
	UserID    int64          `json:"user_id"`
	Name      string         `json:"name"`
	WeekXP    int            `json:"week_xp"`
	Practised int            `json:"practised"`
	Mastered  int            `json:"mastered"`
	Done      map[int64]bool `json:"done" db:"-"`
}

// ClassProgress shows a teacher each student's assignments, XP this week and chapters practised and mastered.
func ClassProgress(ctx context.Context, class *models.Classroom, assignments []models.Assignment) ([]StudentProgress, error) {
	rows, err := db.Select[StudentProgress](ctx, `select u.id as user_id, u.name,
			cast(coalesce((select sum(points) from xp_events x where x.user_id = u.id and x.day >= ?), 0) as integer) as week_xp,
			cast((select count(*) from mastery m where m.user_id = u.id and m.topic_id is null and m.level >= ?) as integer) as practised,
			cast((select count(*) from mastery m where m.user_id = u.id and m.topic_id is null and m.level >= ?) as integer) as mastered
		from classroom_members cm join users u on u.id = cm.user_id where cm.classroom_id = ? order by u.name`,
		LeagueWeek(date.Now(ctx)), models.Practised, models.Mastered, class.ID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Done = map[int64]bool{}
		for _, a := range assignments {
			done, err := completion(ctx, a, rows[i].UserID)
			if err != nil {
				return nil, err
			}
			rows[i].Done[a.ID] = done != nil
		}
	}

	return rows, nil
}

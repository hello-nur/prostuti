package actions

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// subjectScopeSQL limits rows whose subject id is in column to the subjects, tracks and levels of the scopes.
func subjectScopeSQL(column string, scopes []models.Scope) (string, []any) {
	var ors []string
	var args []any
	for _, s := range scopes {
		var ands []string
		if len(s.Subjects) > 0 {
			ands = append(ands, column+" in (select id from subjects where slug = any(?))")
			args = append(args, s.Subjects)
		}
		if len(s.Tracks) > 0 {
			ands = append(ands, column+" in (select st.subject_id from subject_track st join tracks t on t.id = st.track_id where t.slug = any(?))")
			args = append(args, s.Tracks)
		}
		if len(s.Levels) > 0 {
			ands = append(ands, column+` in (select st.subject_id from subject_track st join tracks t on t.id = st.track_id
				join levels l on l.id = t.level_id where l.slug = any(?))`)
			args = append(args, s.Levels)
		}
		if len(ands) == 0 {
			// A scope of only districts or schools says nothing about subjects.
			return "", nil
		}
		ors = append(ors, "("+strings.Join(ands, " and ")+")")
	}
	if len(ors) == 0 {
		return "1 = 0", nil
	}

	return "(" + strings.Join(ors, " or ") + ")", args
}

// studentScopeSQL limits rows whose user id is in column to students in the levels, tracks, districts and schools of the scopes.
func studentScopeSQL(column string, scopes []models.Scope) (string, []any) {
	var ors []string
	var args []any
	for _, s := range scopes {
		var ands []string
		for _, f := range []struct {
			col    string
			values []string
		}{{"level", s.Levels}, {"track", s.Tracks}, {"district", s.Districts}, {"institution", s.Schools}} {
			if len(f.values) > 0 {
				ands = append(ands, "lower(s."+f.col+") = any(?)")
				args = append(args, lower(f.values))
			}
		}
		if len(ands) == 0 {
			return "", nil
		}
		ors = append(ors, "("+strings.Join(ands, " and ")+")")
	}
	if len(ors) == 0 {
		return "1 = 0", nil
	}

	return column + " in (select s.user_id from students s where " + strings.Join(ors, " or ") + ")", args
}

func lower(values []string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.ToLower(v)
	}

	return out
}

// InSubjectScope limits a query to the subjects where the user holds the permission. Rows in other subjects are left out.
func InSubjectScope[T any](q *model.Builder[T], column string, scopes []models.Scope, everywhere bool) *model.Builder[T] {
	if everywhere {
		return q
	}
	if sql, args := subjectScopeSQL(column, scopes); sql != "" {
		return q.WhereRaw(sql, args...)
	}

	return q
}

// InStudentScope limits a query of users to the students the scopes cover.
func InStudentScope[T any](q *model.Builder[T], column string, scopes []models.Scope, everywhere bool) *model.Builder[T] {
	if everywhere {
		return q
	}
	if sql, args := studentScopeSQL(column, scopes); sql != "" {
		return q.WhereRaw(sql, args...)
	}

	return q
}

// OwnOrInSubjectScope keeps the user's own rows (by createdBy) and the rows in the scopes.
func OwnOrInSubjectScope[T any](q *model.Builder[T], userID int64, createdBy, column string, scopes []models.Scope, everywhere bool) *model.Builder[T] {
	if everywhere {
		return q
	}
	sql, args := subjectScopeSQL(column, scopes)
	if sql == "" {
		return q
	}

	return q.WhereRaw("("+createdBy+" = ? or "+sql+")", append([]any{userID}, args...)...)
}

// InQuestionScope limits rows that point at a question (such as reports) to questions in the scopes' subjects.
func InQuestionScope[T any](q *model.Builder[T], column string, scopes []models.Scope, everywhere bool) *model.Builder[T] {
	if everywhere {
		return q
	}
	if sql, args := subjectScopeSQL("sq.subject_id", scopes); sql != "" {
		return q.WhereRaw(column+" in (select sq.id from questions sq where "+sql+")", args...)
	}

	return q
}

// StudentsWithin is the SQL condition that keeps the user ids in column to the students the signed-in staff member holds
// the permission for. It is empty when they hold it for every student.
func StudentsWithin(ctx context.Context, permission, column string) (string, []any, error) {
	access, err := models.CurrentUser(ctx).Access(ctx)
	if err != nil {
		return "", nil, err
	}
	scopes, everywhere := access.Scopes(permission)
	if everywhere {
		return "", nil, nil
	}
	sql, args := studentScopeSQL(column, scopes)

	return sql, args, nil
}

// InTrackScope limits a query to rows whose track is in the scopes. Rows for every track are left out.
func InTrackScope[T any](q *model.Builder[T], column string, scopes []models.Scope, everywhere bool) *model.Builder[T] {
	if everywhere {
		return q
	}
	var ors []string
	var args []any
	for _, s := range scopes {
		ands := []string{"true"}
		for _, f := range []struct {
			sql    string
			values []string
		}{
			{"t.slug = any(?)", s.Tracks},
			{"l.slug = any(?)", s.Levels},
			{"exists (select 1 from subject_track st join subjects sb on sb.id = st.subject_id where st.track_id = t.id and sb.slug = any(?))", s.Subjects},
		} {
			if len(f.values) > 0 {
				ands = append(ands, f.sql)
				args = append(args, f.values)
			}
		}
		if len(ands) == 1 {
			// A scope of only districts or schools says nothing about tracks.
			return q
		}
		ors = append(ors, "("+strings.Join(ands, " and ")+")")
	}
	if len(ors) == 0 {
		return q.WhereRaw("1 = 0")
	}

	return q.WhereRaw(column+" in (select t.id from tracks t join levels l on l.id = t.level_id where "+strings.Join(ors, " or ")+")", args...)
}

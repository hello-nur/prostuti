package actions

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

// LabScene is an experiment as the lab's engine reads it, on the website and in the app.
type LabScene struct {
	Key     string         `json:"key"`
	Subject string         `json:"subject"`
	Name    models.LabText `json:"name"`
	Stages  []string       `json:"stages"`
	Items   []LabThing     `json:"items"`
	// Viva and Guide stand apart from Items, because older apps draw every item they get.
	Viva  []LabThing                `json:"viva"`
	Guide map[string]models.LabText `json:"guide"`
}

type LabThing struct {
	Key      string                    `json:"key"`
	Kind     string                    `json:"kind"`
	Formula  string                    `json:"formula"`
	Texts    map[string]models.LabText `json:"texts"`
	Look     any                       `json:"look"`
	SSC      bool                      `json:"ssc"`
	Featured bool                      `json:"featured"`
}

// LabScenes lists the experiments that are on, without the items that are off.
func LabScenes(ctx context.Context) ([]LabScene, error) {
	experiments, err := model.Query[models.LabExperiment]().WhereEq("on", true).OrderBy("sort").Get(ctx)
	if err != nil {
		return nil, err
	}
	items, err := model.Query[models.LabItem]().WhereEq("on", true).OrderBy("sort").Get(ctx)
	if err != nil {
		return nil, err
	}
	of, viva, guide := map[int64][]LabThing{}, map[int64][]LabThing{}, map[int64]map[string]models.LabText{}
	for _, i := range items {
		thing := LabThing{Key: i.Key, Kind: i.Kind, Texts: i.Texts.V, Look: i.Look.V, SSC: i.SSC, Featured: i.Featured}
		if i.Formula != nil {
			thing.Formula = *i.Formula
		}
		switch i.Kind {
		case models.LabViva:
			viva[i.LabExperimentID] = append(viva[i.LabExperimentID], thing)
		case models.LabGuide:
			guide[i.LabExperimentID] = i.Texts.V
		default:
			of[i.LabExperimentID] = append(of[i.LabExperimentID], thing)
		}
	}
	scenes := make([]LabScene, len(experiments))
	for i, e := range experiments {
		scenes[i] = LabScene{Key: e.Key, Subject: e.Subject, Name: e.Name.V, Stages: e.Stages.V, Items: of[e.ID], Viva: viva[e.ID], Guide: guide[e.ID]}
	}

	return scenes, nil
}

// LabStage is which of models.LabStages a group's students work at.
func LabStage(level, track string) string {
	if level == "admission" {
		return "adm"
	}
	for _, younger := range []string{"class-", "ssc-", "dakhil", "o-level-"} {
		if strings.HasPrefix(track, younger) {
			return "ssc"
		}
	}

	return "hsc"
}

// LabHasPlus reports whether someone gets the lab's Plus numbers. Staff do, as Plus is not sold to them.
func LabHasPlus(ctx context.Context, user *models.User) bool {
	return user.IsStaff() || user.IsPremium(date.Now(ctx))
}

// LabOffersMore reports whether Plus is on sale and gives something in the lab that a free account lacks.
func LabOffersMore(cfg settings.Settings) bool {
	return cfg.Plans.CanPay(settings.StudentPlan) && slices.ContainsFunc(PlanFeatures(cfg, settings.StudentPlan), func(f PlanFeature) bool {
		return strings.HasPrefix(f.Key, "lab_")
	})
}

// LabLeft is how many practices a student has left today in each subject, or nil in a subject without a limit.
func LabLeft(ctx context.Context, cfg settings.Lab, user *models.User) (map[string]*int, error) {
	type count struct {
		Subject string `db:"subject"`
		N       int    `db:"n"`
	}
	counts, err := db.Select[count](ctx, `select subject, cast(count(*) as integer) as n from lab_tries
		where user_id = ? and day = ? group by subject`, user.ID, Today(ctx))
	if err != nil {
		return nil, err
	}
	used, total := map[string]int{}, 0
	for _, c := range counts {
		used[c.Subject] = c.N
		total += c.N
	}

	plus, left := LabHasPlus(ctx, user), map[string]*int{}
	for _, s := range cfg.For(user.TrackSlug()) {
		left[s.Key] = labLeast(labRest(cfg.FreePerDay, cfg.PlusPerDay, plus, total), labRest(s.FreePerDay, s.PlusPerDay, plus, used[s.Key]))
	}

	return left, nil
}

func labRest(free, plus int, hasPlus bool, used int) *int {
	limit := free
	if hasPlus {
		limit = plus
	}
	if limit == 0 {
		return nil
	}
	rest := max(0, limit-used)

	return &rest
}

func labLeast(a, b *int) *int {
	if a == nil || b != nil && *b < *a {
		return b
	}

	return a
}

// labVisitorKey is where a visitor's session holds the day and how many practices they finished on it.
const labVisitorKey = "lab_tries"

// VisitorLabTries is how many practices a visitor finished today.
func VisitorLabTries(r *web.Request) int {
	saved, _ := r.Session().Value[string](labVisitorKey)
	day, count, _ := strings.Cut(saved, " ")
	if day != Today(r).Format(time.DateOnly) {
		return 0
	}
	n, _ := strconv.Atoi(count)

	return n
}

// CountVisitorLabTry adds a practice and gives today's number.
func CountVisitorLabTry(r *web.Request) int {
	n := VisitorLabTries(r) + 1
	r.Session().Put(labVisitorKey, fmt.Sprintf("%s %d", Today(r).Format(time.DateOnly), n))

	return n
}

// LabTry is one finished practice: a mix, a timed pendulum or an answered question.
type LabTry struct {
	Ref        string `json:"ref"`
	Subject    string `json:"subject"`
	Experiment string `json:"experiment"`
	// Day is when the app did it without internet; empty is today.
	Day string `json:"day"`
}

// labTriesKept is how many days back the app may still send a practice.
const labTriesKept = 7

// RecordLabTry counts a practice once, however often it is sent. One that is not from the lab is left out.
func RecordLabTry(ctx context.Context, cfg settings.Lab, user *models.User, try LabTry) error {
	today := Today(ctx)
	day, err := ParseDay(try.Day)
	if err != nil || day.After(today) {
		day = today
	}
	open := false
	for _, s := range cfg.For(user.TrackSlug()) {
		open = open || s.Key == try.Subject
	}
	if !open || try.Ref == "" || len(try.Ref) > 40 || len(try.Experiment) > 40 || day.Before(today.Add(-labTriesKept*24*time.Hour)) {
		return nil
	}
	_, err = db.Table("lab_tries").InsertOrIgnore(ctx, db.Values{
		"user_id": user.ID, "ref": try.Ref, "subject": try.Subject, "experiment": try.Experiment, "day": day,
	})

	return err
}

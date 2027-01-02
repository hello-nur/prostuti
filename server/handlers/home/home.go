package home

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/trials"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/settings"
)

// first is the class a new visitor sees until they choose their own.
const first = "ssc"

const medicalGuide = "medical"

type Stats struct {
	Subjects  int `json:"subjects"`
	Chapters  int `json:"chapters"`
	Questions int `json:"questions"`
}

// Open tells which pages a visitor can read without an account. The exam guides always are.
type Open struct {
	Papers  bool `json:"papers"`
	Medical bool `json:"medical"`
	Jobs    bool `json:"jobs"`
}

// NextExam is the nearest exam of a class, for the countdown.
type NextExam struct {
	Name trials.Name `json:"name"`
	On   string      `json:"on"`
	Days int         `json:"days"`
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := trials.Classes(r)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := StatsOf(r)
	if err != nil {
		return web.Fail(err)
	}
	exams, err := nextExams(r, classes)
	if err != nil {
		return web.Fail(err)
	}

	medical, err := model.Query[models.Guide]().WhereEq("slug", medicalGuide).WhereEq("published", true).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	open := Open{Papers: cfg.Public.Papers.On, Medical: medical, Jobs: cfg.Public.Circulars.On}

	chosen := ""
	if len(classes) > 0 {
		chosen = classes[0].Slug
	}
	questions := []trials.Question{}
	state := trials.StateOf(actions.TrialOf(r), cfg.Trial)
	for _, c := range classes {
		if c.Slug != first {
			continue
		}
		chosen = c.Slug
		if cfg.Trial.On && state.Left > 0 {
			if questions, err = trials.Pick(r, c.TrackIDs, actions.TrialQuick, cfg.Trial); err != nil {
				return web.Fail(err)
			}
		}
	}

	about := seo.About{Path: "/", Values: seo.Blanks{
		"questions": seo.Count(stats.Questions), "chapters": seo.Count(stats.Chapters), "subjects": seo.Count(stats.Subjects),
	}}
	own := publicpage.Describe(r, "home", about, func(p publicpage.Page, own seo.Words) publicpage.Words {
		return words(p, own, cfg, stats, classes, chosen, open)
	})

	return inertia.Render("Home", inertia.Props{
		"about":     own.Intro.Paragraphs(),
		"stats":     stats,
		"classes":   classes,
		"chosen":    chosen,
		"questions": questions,
		"exams":     exams,
		"trial":     map[string]any{"rules": cfg.Trial, "state": state},
		"learn":     cfg.Public.Learn.On,
		"battles":   cfg.Battles.On,
		"open":      open,
	})
}

// words are what the page says before the browser draws it, in the order of resources/js/pages/Home.tsx.
func words(p publicpage.Page, own seo.Words, cfg settings.Settings, stats Stats, classes []trials.Class, chosen string, open Open) publicpage.Words {
	w := publicpage.Words{
		Heading: p.T("Read, practise,"), Lines: []string{p.T("move ahead.")}, Lead: p.T("Choose your class and see what is inside."),
	}
	if cfg.Trial.On {
		w.Heading, w.Lines = p.T("{0} questions.", cfg.Trial.Questions), []string{p.T("Can you do it?")}
		w.Lead = p.T("{0} questions from Class 1 to BCS, free and with no account.", seo.Count(stats.Questions))
	}
	add := func(blocks ...publicpage.Block) { w.Blocks = append(w.Blocks, blocks...) }
	add(publicpage.Block{Heading: p.T("What is Prostuti?"), Text: own.Intro.Paragraphs()})
	list, subjects := publicpage.Block{Heading: p.T("Your class")}, publicpage.Block{}
	for _, c := range classes {
		item := publicpage.Item{Title: p.Say(c.Name.En, c.Name.Bn), Text: p.T("{0} questions", seo.Count(c.Questions))}
		if cfg.Public.Learn.On {
			item.Href = "/learn/" + c.Level
		}
		list.Items = append(list.Items, item)
		if c.Slug != chosen {
			continue
		}
		subjects.Heading = p.T("Ready for {0}", item.Title)
		for _, s := range c.Subjects {
			line := publicpage.Item{Title: p.Say(s.Name.En, s.Name.Bn), Text: p.T("{0} questions", seo.Count(s.Questions))}
			if cfg.Public.Learn.On {
				line.Href = s.Href
			}
			subjects.Items = append(subjects.Items, line)
		}
	}
	add(list, subjects, openPages(p, open))
	if cfg.Lab.OpenToVisitors() {
		add(publicpage.Block{
			Heading: p.T("Do the experiment yourself."),
			Text:    []string{p.T("Chemistry, physics, biology and higher math in a 3D lab, for SSC, HSC and admission. No account needed.")},
			Items:   []publicpage.Item{{Title: p.T("Open the 3D lab"), Href: "/try-lab"}},
		})
	}
	add(
		publicpage.Block{
			Heading: p.T("With a free account, the fun part starts."),
			Text:    []string{p.T("Play your friends, keep your streak, and see your rank.")},
		},
		publicpage.Block{Heading: p.T("You can see where a question comes from."), Text: []string{p.T("AI writes many of our questions, and a label tells you which. Teachers have not checked most of them yet, so if an answer looks wrong, compare it with your textbook and report it in one tap.")}},
		publicpage.Block{
			Heading: p.T("Studying here is free."), Text: []string{p.T("All you need is a mobile number and a password.")},
			Items: []publicpage.Item{{Title: p.T("Open my free account"), Href: "/register"}},
		},
	)

	return w
}

// openPages are the links to what a visitor can read without an account.
func openPages(p publicpage.Page, open Open) publicpage.Block {
	block := publicpage.Block{Heading: p.T("More to read without an account")}
	if open.Papers {
		block.Items = append(block.Items, publicpage.Item{Title: p.T("Past papers"), Text: p.T("Real exam questions, with answers"), Href: "/past-papers"})
	}
	if open.Medical {
		block.Items = append(block.Items, publicpage.Item{Title: p.T("Medical admission"), Text: p.T("Marks, seats and how to prepare"), Href: "/guides/" + medicalGuide})
	}
	if open.Jobs {
		block.Items = append(block.Items, publicpage.Item{Title: p.T("Job circulars"), Text: p.T("Posts and last dates to apply"), Href: "/jobs"})
	}
	block.Items = append(block.Items, publicpage.Item{Title: p.T("Exam guides"), Text: p.T("SSC, HSC, BCS, bank and more"), Href: "/guides"})

	return block
}

// StatsOf counts what the site has. A count older than ten minutes is shown once more while a new one is made, so that
// nobody waits for it.
func StatsOf(ctx context.Context) (Stats, error) {
	return cache.Flexible(ctx, "home:stats", 10*time.Minute, 24*time.Hour, count)
}

func count(ctx context.Context) (Stats, error) {
	var out Stats
	var err error
	if out.Subjects, err = db.Table("subjects").Count(ctx); err != nil {
		return out, err
	}
	if out.Chapters, err = db.Table("chapters").Count(ctx); err != nil {
		return out, err
	}
	out.Questions, err = db.Table("questions").WhereEq("status", models.Published).Count(ctx)

	return out, err
}

// nextExams finds each class's nearest exam, by the class's slug: the first paper of its routine, or an admission or job
// exam with a date.
func nextExams(ctx context.Context, classes []trials.Class) (map[string]NextExam, error) {
	rows, err := db.Select[struct {
		TrackID int64     `db:"track_id"`
		NameEn  string    `db:"name_en"`
		NameBn  string    `db:"name_bn"`
		On      time.Time `db:"day"`
	}](ctx, `select track_id, paper_name_en as name_en, paper_name_bn as name_bn,
			cast(starts_at + interval '6 hours' as date) as day
		from exam_routines where starts_at > ?
		union all
		select t.id, c.title_en, c.title_bn, c.exam_on from circulars c
			join tracks t on c.tracks @> to_jsonb(cast(t.slug as text))
		where c.published and c.exam_on >= ?
		order by day, name_en`, date.Now(ctx), actions.Today(ctx))
	if err != nil {
		return nil, err
	}
	today := actions.Today(ctx)
	exams := map[string]NextExam{}
	for _, class := range classes {
		tracks := map[int64]bool{}
		for _, id := range class.TrackIDs {
			tracks[id] = true
		}
		for _, row := range rows {
			if tracks[row.TrackID] {
				exams[class.Slug] = NextExam{
					Name: trials.Name{En: row.NameEn, Bn: row.NameBn}, On: row.On.Format(time.DateOnly),
					Days: int(row.On.Sub(today).Hours() / 24),
				}
				break
			}
		}
	}

	return exams, nil
}

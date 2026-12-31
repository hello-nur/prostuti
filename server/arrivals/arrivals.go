// Package arrivals counts how many visitors come from each search engine and AI assistant, and notes when their robots
// last read the site. It keeps numbers for a day and never who a visitor is.
package arrivals

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/seo"
)

// Source is a place visitors come from.
type Source struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// AI tells an assistant from a search engine or another site.
	AI bool `json:"ai"`
	// hosts are the sites it is, without www. A name that ends in a dot has any ending: google. is google.com and google.com.bd.
	hosts []string
}

// Other is every site that is not one of the Sources.
const Other = "other"

var Sources = []Source{
	{Key: "google", Name: "Google", hosts: []string{"google.", "com.google.android.googlequicksearchbox"}},
	{Key: "bing", Name: "Bing", hosts: []string{"bing.com"}},
	{Key: "chatgpt", Name: "ChatGPT", AI: true, hosts: []string{"chatgpt.com", "chat.openai.com"}},
	{Key: "gemini", Name: "Gemini", AI: true, hosts: []string{"gemini.google.com"}},
	{Key: "claude", Name: "Claude", AI: true, hosts: []string{"claude.ai"}},
	{Key: "perplexity", Name: "Perplexity", AI: true, hosts: []string{"perplexity.ai"}},
	{Key: "copilot", Name: "Microsoft Copilot", AI: true, hosts: []string{"copilot.microsoft.com"}},
	{Key: "meta", Name: "Meta AI", AI: true, hosts: []string{"meta.ai"}},
	{Key: "grok", Name: "Grok", AI: true, hosts: []string{"grok.com"}},
	{Key: "deepseek", Name: "DeepSeek", AI: true, hosts: []string{"chat.deepseek.com"}},
	{Key: "duckduckgo", Name: "DuckDuckGo", hosts: []string{"duckduckgo.com"}},
	{Key: "yahoo", Name: "Yahoo", hosts: []string{"search.yahoo.com", "yahoo.com"}},
	{Key: "yandex", Name: "Yandex", hosts: []string{"yandex."}},
	{Key: "facebook", Name: "Facebook", hosts: []string{"facebook.com", "m.facebook.com", "l.facebook.com", "lm.facebook.com"}},
	{Key: "youtube", Name: "YouTube", hosts: []string{"youtube.com", "m.youtube.com"}},
	{Key: Other, Name: "Other sites"},
}

// signIn are the pages people come back from after signing in with their account there.
var signIn = []string{"accounts.google.com", "accounts.google.com.bd"}

// SourceOf is the key of the source a visitor came from, or "" when they came from this site or nowhere known. ChatGPT
// also puts its name into the links it gives, for the apps that send no address.
func SourceOf(address *url.URL, referer string, own ...string) string {
	from := ""
	if parsed, err := url.Parse(referer); err == nil {
		from = site(parsed.Hostname())
	}
	if from == "" {
		from = site(address.Query().Get("utm_source"))
		if key := keyOf(from); key != Other {
			return key
		}

		return ""
	}
	if slices.Contains(signIn, from) || slices.ContainsFunc(own, func(host string) bool { return site(host) == from }) {
		return ""
	}

	return keyOf(from)
}

func site(host string) string { return strings.TrimPrefix(strings.ToLower(host), "www.") }

func keyOf(host string) string {
	for _, s := range Sources {
		for _, h := range s.hosts {
			if host == h || strings.HasSuffix(h, ".") && strings.HasPrefix(host, h) {
				return s.Key
			}
		}
	}

	return Other
}

// Robot is a robot by the name it gives itself.
type Robot struct {
	Name  string `json:"name"`
	Agent string `json:"agent"`
}

// Robots are those of the search engines and of the AI companies. Google-Extended and Applebot-Extended are left out:
// they are only names in robots.txt, and the pages are read by Googlebot and Applebot.
var Robots = func() []Robot {
	all := []Robot{{"Google Search", "Googlebot"}, {"Bing", "bingbot"}, {"Apple", "Applebot"}, {"Yandex", "YandexBot"}}
	for _, company := range seo.Robots {
		for _, agent := range company.Agents {
			if !strings.HasSuffix(agent, "-Extended") {
				all = append(all, Robot{company.Name, agent})
			}
		}
	}

	return all
}()

// RobotOf is the robot that sent a request, or "" for a person.
func RobotOf(userAgent string) string {
	userAgent = strings.ToLower(userAgent)
	for _, robot := range Robots {
		if strings.Contains(userAgent, strings.ToLower(robot.Agent)) {
			return robot.Agent
		}
	}

	return ""
}

// Count is the middleware that counts. A page never fails because of it.
type Count struct{}

func (Count) Handle(r *web.Request, next web.Next) *web.Response {
	path, address, referer, agent := r.URL.Path, *r.URL, r.Referer(), r.UserAgent()
	res := next(r)
	// Pages that load inside the site, and those behind the sign-in, are not arrivals.
	if r.Method != http.MethodGet || r.Header.Get("X-Inertia") != "" || strings.HasPrefix(path, "/admin") || res.Status >= 400 {
		return res
	}
	if robot := RobotOf(agent); robot != "" {
		if err := sawRobot(r, robot, path); err != nil {
			r.Report(err)
		}

		return res
	}
	home, _ := url.Parse(config.From(r).App.URL)
	own := []string{hostname(r.Host)}
	if home != nil {
		own = append(own, home.Hostname())
	}
	if source := SourceOf(&address, referer, own...); source != "" {
		if err := arrived(r, source); err != nil {
			r.Report(err)
		}
	}

	return res
}

func hostname(host string) string {
	if u, err := url.Parse("//" + host); err == nil {
		return u.Hostname()
	}

	return host
}

func sawRobot(ctx context.Context, agent, path string) error {
	if runes := []rune(path); len(runes) > 200 {
		path = string(runes[:200])
	}
	path = strings.ToValidUTF8(strings.ReplaceAll(path, "\x00", ""), "")
	_, err := db.Exec(ctx, `insert into robot_visits (agent, visits, last_path, last_at) values (?, 1, ?, ?)
		on conflict (agent) do update set visits = robot_visits.visits + 1, last_path = excluded.last_path, last_at = excluded.last_at`,
		agent, path, date.Now(ctx).UTC())

	return err
}

func arrived(ctx context.Context, source string) error {
	_, err := db.Exec(ctx, `insert into search_arrivals (day, source, visits) values (?, ?, 1)
		on conflict (day, source) do update set visits = search_arrivals.visits + 1`, actions.Today(ctx), source)

	return err
}

// Arrival is how many visitors a source sent, in the last days and in the same number of days before them.
type Arrival struct {
	Source `json:",inline"`
	Visits int `json:"visits"`
	Before int `json:"before"`
}

// Days is how far back the admin panel counts.
const Days = 28

// Arrivals are the visitors of the last Days days from each source, most first.
func Arrivals(ctx context.Context) ([]Arrival, error) {
	today := actions.Today(ctx)
	since := today.AddDate(0, 0, 1-Days)
	rows, err := db.Select[struct {
		Source string `db:"source"`
		Visits int    `db:"visits"`
		Before int    `db:"before"`
	}](ctx, `select source, cast(coalesce(sum(visits) filter (where day >= ?), 0) as integer) as visits,
			cast(coalesce(sum(visits) filter (where day < ?), 0) as integer) as before
		from search_arrivals where day >= ? group by source`, since, since, since.AddDate(0, 0, -Days))
	if err != nil {
		return nil, err
	}
	list := make([]Arrival, len(Sources))
	for i, s := range Sources {
		list[i].Source = s
		for _, row := range rows {
			if row.Source == s.Key {
				list[i].Visits, list[i].Before = row.Visits, row.Before
			}
		}
	}
	slices.SortStableFunc(list, func(a, b Arrival) int { return b.Visits - a.Visits })

	return list, nil
}

// RobotVisit is when a robot was last here. LastAt is nil for one that has not come yet.
type RobotVisit struct {
	Robot    `json:",inline"`
	Visits   int64      `json:"visits"`
	LastPath string     `json:"last_path"`
	LastAt   *time.Time `json:"last_at"`
}

// RobotVisits are all Robots, the latest visitor first.
func RobotVisits(ctx context.Context) ([]RobotVisit, error) {
	rows, err := db.Select[struct {
		Agent    string    `db:"agent"`
		Visits   int64     `db:"visits"`
		LastPath string    `db:"last_path"`
		LastAt   time.Time `db:"last_at"`
	}](ctx, `select agent, visits, last_path, last_at from robot_visits`)
	if err != nil {
		return nil, err
	}
	list := make([]RobotVisit, len(Robots))
	for i, robot := range Robots {
		list[i].Robot = robot
		for _, row := range rows {
			if row.Agent == robot.Agent {
				list[i].Visits, list[i].LastPath, list[i].LastAt = row.Visits, row.LastPath, &row.LastAt
			}
		}
	}
	slices.SortStableFunc(list, func(a, b RobotVisit) int {
		switch {
		case a.LastAt == nil && b.LastAt == nil:
			return 0
		case a.LastAt == nil:
			return 1
		case b.LastAt == nil:
			return -1
		}

		return b.LastAt.Compare(*a.LastAt)
	})

	return list, nil
}

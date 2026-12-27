package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/settings"
)

// CostLine is one line of the cost dashboard, such as AI for the tutor or SMS, with a taka amount and a count (AI
// tokens or SMS parts) for each day.
type CostLine struct {
	Kind  string    `json:"kind"` // ai, sms or server
	Key   string    `json:"key"`
	Taka  []float64 `json:"taka"`
	Count []int64   `json:"count"`
	Sum   float64   `json:"sum"`
}

// Costs is the daily cost of running Prostuti over a span of Bangladesh days, oldest first.
type Costs struct {
	Days  []time.Time `json:"days"`
	Lines []CostLine  `json:"lines"`
	Total []float64   `json:"total"`
	// Week is the cost of the last seven days shown; PerStudent divides it by the students active in those days.
	Week         float64  `json:"week"`
	WeeklyActive int      `json:"weekly_active"`
	PerStudent   *float64 `json:"per_student"`
}

// DailyCosts works out the costs of the days from first to last, both Bangladesh dates: AI tokens by feature at the AI
// price, Claude and added services at their own prices, SMS parts at the SMS price, and the monthly server bill spread evenly over the days of each month.
func DailyCosts(ctx context.Context, first, last time.Time, cfg settings.Settings) (Costs, error) {
	first = time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)
	last = time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
	var c Costs
	index := map[time.Time]int{}
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		index[d] = len(c.Days)
		c.Days = append(c.Days, d)
	}
	n := len(c.Days)
	if n == 0 {
		return c, nil
	}
	from, to := startOf(first), startOf(last.AddDate(0, 0, 1))

	type row struct {
		Day   time.Time `db:"day"`
		Key   string    `db:"key"`
		Count int64     `db:"n"`
	}
	ai, err := db.Select[row](ctx, `select cast(created_at + interval '6 hours' as date) as day, purpose as key,
			cast(coalesce(sum(tokens), 0) as bigint) as n
		from ai_requests where provider in ('groq', 'gemini') and created_at >= ? and created_at < ? group by 1, 2`, from, to)
	if err != nil {
		return c, fmt.Errorf("load AI costs: %w", err)
	}
	type paidRow struct {
		row
		Micros int64 `db:"micros"`
	}
	paid, err := db.Select[paidRow](ctx, `select cast(created_at + interval '6 hours' as date) as day, provider as key,
			cast(coalesce(sum(tokens), 0) as bigint) as n, cast(coalesce(sum(micros), 0) as bigint) as micros
		from ai_requests where provider not in ('groq', 'gemini') and created_at >= ? and created_at < ? group by 1, 2 having sum(micros) > 0`, from, to)
	if err != nil {
		return c, fmt.Errorf("load costs of paid AI: %w", err)
	}
	sms, err := db.Select[row](ctx, `select cast(created_at + interval '6 hours' as date) as day, 'sms' as key,
			cast(coalesce(sum(segments), 0) as bigint) as n
		from sms_sends where ok and created_at >= ? and created_at < ? group by 1, 2`, from, to)
	if err != nil {
		return c, fmt.Errorf("load SMS costs: %w", err)
	}

	lines := map[string]*CostLine{}
	put := func(kind string, r row, taka float64) {
		if i, ok := index[r.Day]; ok {
			l := lines[kind+":"+r.Key]
			if l == nil {
				l = &CostLine{Kind: kind, Key: r.Key, Taka: make([]float64, n), Count: make([]int64, n)}
				lines[kind+":"+r.Key] = l
			}
			l.Count[i] += r.Count
			l.Taka[i] += taka
		}
	}
	for _, r := range ai {
		put("ai", r, float64(r.Count)*cfg.AITakaPerMillion/1_000_000)
	}
	for _, r := range paid {
		put("ai", r.row, float64(r.Micros)*cfg.TakaPerDollar/1_000_000)
	}
	for _, r := range sms {
		put("sms", r, float64(r.Count)*cfg.SMSTaka)
	}
	for _, l := range lines {
		c.Lines = append(c.Lines, *l)
	}
	slices.SortFunc(c.Lines, func(a, b CostLine) int {
		if a.Kind != b.Kind {
			return strings.Compare(a.Kind, b.Kind)
		}
		return strings.Compare(a.Key, b.Key)
	})
	if cfg.ServerTakaPerMonth > 0 {
		server := CostLine{Kind: "server", Key: "server", Taka: make([]float64, n), Count: make([]int64, n)}
		for i, d := range c.Days {
			server.Taka[i] = cfg.ServerTakaPerMonth / float64(time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day())
		}
		c.Lines = append(c.Lines, server)
	}

	c.Total = make([]float64, n)
	for i := range c.Lines {
		for d, t := range c.Lines[i].Taka {
			c.Lines[i].Sum += t
			c.Total[d] += t
		}
	}
	for d := max(0, n-7); d < n; d++ {
		c.Week += c.Total[d]
	}

	m, err := MeasureDay(ctx, last)
	if err != nil {
		return c, err
	}
	c.WeeklyActive = m.WeeklyActive
	c.PerStudent = ratio(c.Week, float64(m.WeeklyActive))

	return c, nil
}

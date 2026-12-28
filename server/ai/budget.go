package ai

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// ownKey ends the purpose of a logged request that ran on a student's own key.
const ownKey = "_own_key"

// within leaves out the calls whose provider has used up its monthly budget or the person's daily limit. When none are
// left, the error says why.
func (c *Client) within(ctx context.Context, calls []call, userID *int64) ([]call, error) {
	why := map[string]error{}
	var last error
	for _, one := range calls {
		if _, known := why[one.provider]; known || c.Own[one.provider] {
			continue
		}
		reason, err := c.closed(ctx, one.provider, userID)
		if err != nil {
			return nil, err
		}
		why[one.provider] = reason
		if reason != nil {
			last = reason
		}
	}
	calls = slices.DeleteFunc(calls, func(one call) bool { return why[one.provider] != nil })
	if len(calls) == 0 {
		return nil, last
	}

	return calls, nil
}

// closed says why the site's key of a provider may not be used now: ErrBudget, ErrDailyLimit, or nil when it may.
func (c *Client) closed(ctx context.Context, provider string, userID *int64) (reason, err error) {
	over := false
	added := slices.IndexFunc(c.Added, func(a Added) bool { return a.Provider == provider })
	switch {
	case provider == claude:
		over, err = overDollars(ctx, claude, c.MonthlyDollars)
	case added < 0:
		over, err = c.OverBudget(ctx)
	case c.Added[added].paid():
		over, err = overDollars(ctx, provider, c.Added[added].MonthlyDollars)
	}
	if err != nil || over {
		return ErrBudget, err
	}
	limit := c.PerDay[provider]
	if limit <= 0 || userID == nil {
		return nil, nil
	}
	used, err := model.Query[models.AIRequest]().WhereEq("user_id", *userID).WhereEq("provider", provider).WhereEq("ok", true).
		WhereRaw("purpose not like ?", "%"+ownKey).WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)
	if err == nil && used >= limit {
		reason = ErrDailyLimit
	}

	return reason, err
}

// Open reports whether at least one of the client's keys may be used this month.
func (c *Client) Open(ctx context.Context) (bool, error) {
	return c.OpenFor(ctx, "")
}

// OpenFor is Open for the keys that do one part of the site.
func (c *Client) OpenFor(ctx context.Context, part string) (bool, error) {
	calls, _ := c.route(part, false)
	calls, err := c.within(ctx, calls, nil)
	if err == ErrBudget {
		return false, nil
	}

	return len(calls) > 0, err
}

// OverBudget reports whether this month's Groq and Gemini calls have used the monthly token cap.
func (c *Client) OverBudget(ctx context.Context) (bool, error) {
	if c.MonthlyTokens <= 0 {
		return false, nil
	}
	used, err := MonthTokens(ctx)

	return used >= c.MonthlyTokens, err
}

func overDollars(ctx context.Context, provider string, most float64) (bool, error) {
	spent, err := MonthDollars(ctx, provider)

	return spent >= most, err
}

// MonthTokens returns the tokens all Groq and Gemini calls on the site's keys used since the start of this month.
func MonthTokens(ctx context.Context) (int, error) {
	used, err := thisMonth(ctx).WhereIn("provider", []string{"groq", "gemini"}).Sum[*int64](ctx, "tokens")
	if err != nil || used == nil {
		return 0, err
	}

	return int(*used), nil
}

// MonthDollars returns what the site's key of a paid service spent since the start of this month, in US dollars.
func MonthDollars(ctx context.Context, provider string) (float64, error) {
	micros, err := thisMonth(ctx).WhereEq("provider", provider).Sum[*int64](ctx, "micros")
	if err != nil || micros == nil {
		return 0, err
	}

	return float64(*micros) / 1_000_000, nil
}

func thisMonth(ctx context.Context) *model.Builder[models.AIRequest] {
	now := date.Now(ctx)

	return model.Query[models.AIRequest]().WhereGe("created_at", time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()))
}

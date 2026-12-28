package ai

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

// Ping checks that a key works, with one tiny request, and returns how long the answer took.
func (c *Client) Ping(ctx context.Context, userID *int64) (time.Duration, error) {
	started := time.Now()
	_, err := c.JSON(ctx, Request{
		Purpose: "key_test", UserID: userID,
		System: "You check that an API key works.", Prompt: `Reply with the JSON {"ok": true}.`,
		Timeout: 20 * time.Second,
	}, nil)

	return time.Since(started), err
}

// PingAll sends the request of Ping to every model of an added service at once. It returns how many there are, and those that
// did not answer with the reason.
func (c *Client) PingAll(ctx context.Context, provider string) (down []string, all int) {
	at := slices.IndexFunc(c.Added, func(a Added) bool { return a.Provider == provider })
	if at < 0 || len(c.Added[at].MoreModels) == 0 {
		return nil, 1
	}
	models := append([]string{c.Added[at].Model}, c.Added[at].MoreModels...)
	failed := make([]error, len(models))
	var pings sync.WaitGroup
	for i, model := range models {
		pings.Go(func() {
			one := c.Added[at]
			// Another model stands ready, so a slow one gets no extra time.
			one.Model, one.MoreModels = model, nil
			client := &Client{Added: []Added{one}}
			_, failed[i] = client.Ping(ctx, nil)
		})
	}
	pings.Wait()
	for i, err := range failed {
		if err != nil {
			reason := strings.TrimPrefix(err.Error(), provider+" "+models[i]+": ")
			down = append(down, models[i]+" ("+strings.TrimSuffix(short(reason), ":")+")")
		}
	}

	return down, len(models)
}

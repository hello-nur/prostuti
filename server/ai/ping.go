package ai

import (
	"context"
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

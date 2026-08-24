package geocoder

import (
	"context"
	"fmt"
	"sync"
)

type Client struct {
	mu         sync.Mutex
	requestCtx context.Context
}

func (c *Client) Bind(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.requestCtx == nil {
		c.requestCtx = ctx
	}
}

func (c *Client) Resolve(_ context.Context, label string) (string, error) {
	c.mu.Lock()
	ctx := c.requestCtx
	c.mu.Unlock()
	if ctx != nil {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
	}
	return fmt.Sprintf("resolved:%s", label), nil
}

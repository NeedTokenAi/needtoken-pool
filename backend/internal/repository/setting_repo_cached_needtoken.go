package repository

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type needtokenSettingCache struct {
	mu        sync.RWMutex
	ttl       time.Duration
	now       func() time.Time
	loaded    bool
	expiresAt time.Time
	items     map[string]service.Setting
}

func newNeedtokenSettingCacheFromEnv() *needtokenSettingCache {
	raw := strings.TrimSpace(os.Getenv("NEEDTOKEN_SETTING_CACHE_TTL_SECONDS"))
	if raw == "" {
		return nil
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs <= 0 {
		return nil
	}
	if secs > 300 {
		secs = 300
	}
	return newNeedtokenSettingCache(time.Duration(secs)*time.Second, time.Now)
}

func newNeedtokenSettingCache(ttl time.Duration, now func() time.Time) *needtokenSettingCache {
	if ttl <= 0 {
		return nil
	}
	if now == nil {
		now = time.Now
	}
	return &needtokenSettingCache{
		ttl: ttl,
		now: now,
	}
}

func (c *needtokenSettingCache) Invalidate() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.loaded = false
	c.items = nil
	c.expiresAt = time.Time{}
	c.mu.Unlock()
}

func (c *needtokenSettingCache) loadSnapshot(ctx context.Context, fetchAll func(context.Context) ([]service.Setting, error)) (map[string]service.Setting, error) {
	now := c.now()
	c.mu.RLock()
	if c.loaded && now.Before(c.expiresAt) {
		snap := c.items
		c.mu.RUnlock()
		return snap, nil
	}
	c.mu.RUnlock()

	rows, err := fetchAll(ctx)
	if err != nil {
		return nil, err
	}
	snap := make(map[string]service.Setting, len(rows))
	for _, row := range rows {
		snap[row.Key] = row
	}
	c.mu.Lock()
	c.items = snap
	c.loaded = true
	c.expiresAt = c.now().Add(c.ttl)
	c.mu.Unlock()
	return snap, nil
}

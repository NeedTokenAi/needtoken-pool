package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestNeedtokenSettingCacheHitExpiryAndInvalidation(t *testing.T) {
	now := time.Date(2026, 12, 9, 6, 0, 0, 0, time.UTC)
	cache := newNeedtokenSettingCache(30*time.Second, func() time.Time { return now })
	require.NotNil(t, cache)

	fetches := 0
	val := "v1"
	fetch := func(context.Context) ([]service.Setting, error) {
		fetches++
		return []service.Setting{{ID: 1, Key: "k1", Value: val, UpdatedAt: now}}, nil
	}

	snap1, err := cache.loadSnapshot(context.Background(), fetch)
	require.NoError(t, err)
	require.Equal(t, 1, fetches)
	require.Equal(t, "v1", snap1["k1"].Value)

	// Within TTL: must serve from memory without querying DB again.
	now = now.Add(15 * time.Second)
	snap2, err := cache.loadSnapshot(context.Background(), fetch)
	require.NoError(t, err)
	require.Equal(t, 1, fetches)
	require.Equal(t, "v1", snap2["k1"].Value)

	// Explicit invalidation on write forces immediate reload.
	val = "v2"
	cache.Invalidate()
	snap3, err := cache.loadSnapshot(context.Background(), fetch)
	require.NoError(t, err)
	require.Equal(t, 2, fetches)
	require.Equal(t, "v2", snap3["k1"].Value)

	// After TTL expiry: refreshes automatically.
	val = "v3"
	now = now.Add(31 * time.Second)
	snap4, err := cache.loadSnapshot(context.Background(), fetch)
	require.NoError(t, err)
	require.Equal(t, 3, fetches)
	require.Equal(t, "v3", snap4["k1"].Value)
}

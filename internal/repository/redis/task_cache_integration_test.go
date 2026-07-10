//go:build integration

package redis

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

func newTestCache(t *testing.T) *TaskCache {
	t.Helper()
	ctx := context.Background()

	container, err := tcredis.Run(ctx, "redis:7-alpine")
	require.NoError(t, err)
	t.Cleanup(func() { container.Terminate(ctx) })

	uri, err := container.ConnectionString(ctx)
	require.NoError(t, err)

	opts, err := goredis.ParseURL(uri)
	require.NoError(t, err)

	return NewTaskCache(goredis.NewClient(opts), 5*time.Minute)
}

func TestCacheMissSetHit(t *testing.T) {
	cache := newTestCache(t)
	ctx := context.Background()

	filter := domain.TaskFilter{TeamID: 1, Page: 1, PageSize: 20}

	_, _, ok := cache.GetList(ctx, filter)
	require.False(t, ok, "холодный кеш — miss")

	tasks := []domain.Task{{ID: 10, TeamID: 1, Title: "cached"}}
	cache.SetList(ctx, filter, tasks, 1)

	got, total, ok := cache.GetList(ctx, filter)
	require.True(t, ok)
	require.EqualValues(t, 1, total)
	require.Equal(t, "cached", got[0].Title)
}

func TestCacheKeyDependsOnFilter(t *testing.T) {
	cache := newTestCache(t)
	ctx := context.Background()

	base := domain.TaskFilter{TeamID: 1, Page: 1, PageSize: 20}
	cache.SetList(ctx, base, []domain.Task{{ID: 1}}, 1)

	done := "done"
	other := domain.TaskFilter{TeamID: 1, Status: &done, Page: 1, PageSize: 20}
	_, _, ok := cache.GetList(ctx, other)
	require.False(t, ok, "другой фильтр — другой ключ")
}

func TestInvalidateTeam(t *testing.T) {
	cache := newTestCache(t)
	ctx := context.Background()

	filter := domain.TaskFilter{TeamID: 1, Page: 1, PageSize: 20}
	cache.SetList(ctx, filter, []domain.Task{{ID: 1}}, 1)

	_, _, ok := cache.GetList(ctx, filter)
	require.True(t, ok)

	// INCR версии делает старый ключ недостижимым
	cache.InvalidateTeam(ctx, 1)

	_, _, ok = cache.GetList(ctx, filter)
	require.False(t, ok, "после изменения задач список перечитывается из базы")

	// чужая команда не задета
	filter2 := domain.TaskFilter{TeamID: 2, Page: 1, PageSize: 20}
	cache.SetList(ctx, filter2, []domain.Task{{ID: 2}}, 1)
	cache.InvalidateTeam(ctx, 1)
	_, _, ok = cache.GetList(ctx, filter2)
	require.True(t, ok)
}

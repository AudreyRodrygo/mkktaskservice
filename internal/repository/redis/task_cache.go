package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Audrey_Rodrygo/mkktaskservice/internal/domain"
)

// TaskCache — cache-aside для списков задач.
// Инвалидация через версию команды: INCR ключа версии делает все старые
// ключи списка недостижимыми, TTL их потом убирает. Никаких SCAN/KEYS.
// Любая ошибка Redis — просто идем в базу, кеш не источник правды.
type TaskCache struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewTaskCache(rdb *redis.Client, ttl time.Duration) *TaskCache {
	return &TaskCache{rdb: rdb, ttl: ttl}
}

type cachedList struct {
	Tasks []domain.Task `json:"tasks"`
	Total int64         `json:"total"`
}

func (c *TaskCache) version(ctx context.Context, teamID int64) (string, error) {
	return c.rdb.Get(ctx, fmt.Sprintf("tasks:team:%d:ver", teamID)).Result()
}

func (c *TaskCache) key(ctx context.Context, f domain.TaskFilter) (string, error) {
	ver, err := c.version(ctx, f.TeamID)
	if err != nil && err != redis.Nil {
		return "", err
	}
	if err == redis.Nil {
		ver = "0"
	}

	// хеш нормализованного фильтра, чтобы ключ не рос от параметров
	status, assignee := "", ""
	if f.Status != nil {
		status = *f.Status
	}
	if f.AssigneeID != nil {
		assignee = fmt.Sprintf("%d", *f.AssigneeID)
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "s=%s;a=%s;p=%d;ps=%d", status, assignee, f.Page, f.PageSize))

	return fmt.Sprintf("tasks:team:%d:v%s:%s", f.TeamID, ver, hex.EncodeToString(sum[:8])), nil
}

func (c *TaskCache) GetList(ctx context.Context, f domain.TaskFilter) ([]domain.Task, int64, bool) {
	key, err := c.key(ctx, f)
	if err != nil {
		log.Printf("cache: degrade to db: %v", err)
		return nil, 0, false
	}

	raw, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("cache: degrade to db: %v", err)
		}
		return nil, 0, false
	}

	var cached cachedList
	if err := json.Unmarshal(raw, &cached); err != nil {
		return nil, 0, false
	}
	return cached.Tasks, cached.Total, true
}

func (c *TaskCache) SetList(ctx context.Context, f domain.TaskFilter, tasks []domain.Task, total int64) {
	key, err := c.key(ctx, f)
	if err != nil {
		return
	}
	raw, err := json.Marshal(cachedList{Tasks: tasks, Total: total})
	if err != nil {
		return
	}
	if err := c.rdb.Set(ctx, key, raw, c.ttl).Err(); err != nil {
		log.Printf("cache: set failed: %v", err)
	}
}

func (c *TaskCache) InvalidateTeam(ctx context.Context, teamID int64) {
	if err := c.rdb.Incr(ctx, fmt.Sprintf("tasks:team:%d:ver", teamID)).Err(); err != nil {
		log.Printf("cache: invalidate failed: %v", err)
	}
}

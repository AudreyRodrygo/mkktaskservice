package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/Audrey_Rodrygo/mkktaskservice/pkg/httpx"
)

// RateLimit — token bucket на пользователя (по user id из токена,
// для публичных ручек — по IP). Для нескольких реплик нужен Redis-вариант,
// для одной инстанции хватает памяти процесса.
type RateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*limiterEntry
	rpm      int
}

type limiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func NewRateLimiter(rpm int) *RateLimiter {
	rl := &RateLimiter{
		limiters: make(map[string]*limiterEntry),
		rpm:      rpm,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) get(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	e, ok := rl.limiters[key]
	if !ok {
		e = &limiterEntry{
			limiter: rate.NewLimiter(rate.Limit(float64(rl.rpm)/60.0), rl.rpm),
		}
		rl.limiters[key] = e
	}
	e.lastSeen = time.Now()
	return e.limiter
}

// чистим забытые ключи, чтобы map не рос вечно
func (rl *RateLimiter) cleanup() {
	for range time.Tick(5 * time.Minute) {
		rl.mu.Lock()
		for k, e := range rl.limiters {
			if time.Since(e.lastSeen) > 10*time.Minute {
				delete(rl.limiters, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := "ip:" + clientIP(r)
		if id := UserID(r.Context()); id != 0 {
			key = "user:" + strconv.FormatInt(id, 10)
		}

		if !rl.get(key).Allow() {
			w.Header().Set("Retry-After", "60")
			httpx.WriteJSON(w, http.StatusTooManyRequests,
				map[string]string{"error": fmt.Sprintf("rate limit exceeded: %d requests per minute", rl.rpm)})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// IP без порта, иначе каждый новый порт клиента получал бы свой лимит
func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

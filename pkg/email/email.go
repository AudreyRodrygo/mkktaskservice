package email

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/sony/gobreaker"
)

type Sender interface {
	SendInvite(ctx context.Context, to, teamName string) error
}

// MockSender имитирует внешний email сервис
type MockSender struct{}

func (MockSender) SendInvite(ctx context.Context, to, teamName string) error {
	log.Printf("email: invite sent to %s (team %q)", to, teamName)
	return nil
}

// BreakerSender — circuit breaker вокруг внешнего сервиса.
// После 3 подряд ошибок открывается на 30 секунд и не дергает сервис зря.
type BreakerSender struct {
	cb   *gobreaker.CircuitBreaker
	next Sender
}

func NewBreakerSender(next Sender) *BreakerSender {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name: "email",
		ReadyToTrip: func(c gobreaker.Counts) bool {
			return c.ConsecutiveFailures >= 3
		},
		Timeout: 30 * time.Second,
		OnStateChange: func(name string, from, to gobreaker.State) {
			log.Printf("circuit breaker %q: %s -> %s", name, from, to)
		},
	})
	return &BreakerSender{cb: cb, next: next}
}

func (b *BreakerSender) SendInvite(ctx context.Context, to, teamName string) error {
	_, err := b.cb.Execute(func() (any, error) {
		return nil, b.next.SendInvite(ctx, to, teamName)
	})
	if err != nil {
		return fmt.Errorf("send invite: %w", err)
	}
	return nil
}

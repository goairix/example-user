package di

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/goairix/example-user/internal/di/provider"
	shared "github.com/goairix/example-user/internal/domain/shared/port"
	"github.com/goairix/example-user/internal/infrastructure/config"
	"github.com/goairix/example-user/internal/infrastructure/event"
	"github.com/goairix/example-user/internal/infrastructure/pkg/mq"
	"github.com/goairix/example-user/internal/infrastructure/pkg/telemetry"
)

// Acquiring the logger after validation also sets up telemetry for instrumented clients.
func provideLogger(ctx context.Context, cfg *config.Config, _ requirements, owner *lifetime) (*zap.Logger, error) {
	if cfg.Monitor.IsEnabled() {
		monitor, err := telemetry.InitMonitor(ctx, cfg)
		if err != nil {
			return nil, fmt.Errorf("monitor: %w", err)
		}
		owner.monitor = monitor
	}
	log, closeLog, err := provider.ProvideLogger(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("log: %w", err)
	}
	owner.own(closeLog)
	return log, nil
}

func provideNameLimit(cfg *config.Config, owner *lifetime) func() int {
	owner.limit.Store(int64(cfg.Hello.MaxNameRunes))
	return func() int { return int(owner.limit.Load()) }
}

func provideEventPublisher(queue *mq.Client) shared.EventPublisher {
	if queue == nil {
		return nil
	}
	return provider.ProvideEventPublisherPort(event.NewMQEventBus(queue))
}

func provideQueue(ctx context.Context, cfg *config.Config, req requirements, owner *lifetime, _ *zap.Logger) (*mq.Client, error) {
	if !req.queue {
		return nil, nil
	}
	queue, err := mq.Open(ctx, cfg, owner.monitor != nil)
	if err != nil {
		return nil, fmt.Errorf("message_queue: %w", err)
	}
	owner.closers = append(owner.closers, queue.Close)
	return queue, nil
}

package di

import (
	"context"

	"github.com/google/wire"

	diEvent "github.com/goairix/example-user/internal/di/event"
	"github.com/goairix/example-user/internal/di/provider"
	"github.com/goairix/example-user/internal/infrastructure/config"
	"github.com/goairix/example-user/internal/infrastructure/event"
	eventServer "github.com/goairix/example-user/internal/infrastructure/server/event"
	grpcServer "github.com/goairix/example-user/internal/infrastructure/server/grpc"
	"github.com/goairix/example-user/internal/infrastructure/server/health"
	"github.com/goairix/example-user/internal/interfaces/grpc"
)

var InfrastructureSet = wire.NewSet(
	requiredComponents,
	provideLogger,
	provideNameLimit,
	provideQueue,
	provideEventPublisher,
)

// ServerSet assembles the registries and configured listeners.
var ServerSet = wire.NewSet(
	grpc.NewServiceRegistry,
	provideGRPCServer,
	provider.ProvideEventConsumerService,
	diEvent.NewHandlerRegistry,
	provideEventServer,
	provideHealthServer,
)

func provideGRPCServer(cfg *config.Config, registry *grpc.ServiceRegistry) *grpcServer.Server {
	if !cfg.Server.GRPC.Enabled {
		return nil
	}
	return grpcServer.NewServer(cfg, registry)
}

func provideEventServer(ctx context.Context, cfg *config.Config, consumer *event.ConsumerService, registry *diEvent.HandlerRegistry) *eventServer.Server {
	if !cfg.Server.Event.Enabled {
		return nil
	}
	return eventServer.NewEventServer(ctx, cfg, consumer, registry)
}

func provideHealthServer(cfg *config.Config) *health.Server {
	if !cfg.Server.Health.Enabled {
		return nil
	}
	return health.NewServer(cfg)
}

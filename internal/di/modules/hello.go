package modules

import (
	"context"

	"github.com/google/wire"

	"github.com/goairix/example-user/internal/application/hello/decorator"
	"github.com/goairix/example-user/internal/application/hello/event/handler"
	"github.com/goairix/example-user/internal/infrastructure/event"
	repository "github.com/goairix/example-user/internal/infrastructure/persistence/repository/hello"
	"github.com/goairix/example-user/internal/infrastructure/pkg/telemetry/trace"
	grpc "github.com/goairix/example-user/internal/interfaces/grpc/service"
)

// HelloModuleSet connects the greeting repository, use case and installed protocol adapters.
var HelloModuleSet = wire.NewSet(
	repository.NewHelloMemoryRepository,
	ProvideHelloSpan,
	decorator.NewHelloDomainServiceWithTracing,
	decorator.NewHelloApplicationServiceWithTracing,
	grpc.NewHelloService,
	event.NewHelloRecorder,
	handler.NewGreetedHandler,
	event.NewHelloHandler,
)

// ProvideHelloSpan 让业务装饰器使用当前服务的追踪器。
func ProvideHelloSpan() decorator.StartSpan {
	return func(ctx context.Context, name string) (context.Context, func()) {
		ctx, span := trace.Tracer().Start(ctx, name)
		return ctx, func() { span.End() }
	}
}

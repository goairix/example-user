package modules

import (
	"github.com/google/wire"

	application "github.com/goairix/example-user/internal/application/hello/service"
	domain "github.com/goairix/example-user/internal/domain/hello/service"
	"github.com/goairix/example-user/internal/infrastructure/event"
	repository "github.com/goairix/example-user/internal/infrastructure/persistence/repository/hello"
	grpc "github.com/goairix/example-user/internal/interfaces/grpc/service"
)

// HelloModuleSet connects the greeting repository, use case and installed protocol adapters.
var HelloModuleSet = wire.NewSet(
	repository.NewHelloMemoryRepository,
	domain.NewHelloDomainService,
	application.NewHelloApplicationService,
	grpc.NewHelloService,
	event.NewHelloHandler,
)

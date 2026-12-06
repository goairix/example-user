package modules

import (
	"github.com/google/wire"

	application "github.com/goairix/example-user/internal/application/hello/service"
	domainRepo "github.com/goairix/example-user/internal/domain/hello/repository"
	domain "github.com/goairix/example-user/internal/domain/hello/service"
	"github.com/goairix/example-user/internal/infrastructure/event"
	repository "github.com/goairix/example-user/internal/infrastructure/persistence/repository/hello"
	grpc "github.com/goairix/example-user/internal/interfaces/grpc/service"
)

// HelloModuleSet connects the greeting repository, use case and installed protocol adapters.
var HelloModuleSet = wire.NewSet(
	ProvideHelloRepository,
	domain.NewHelloDomainService,
	application.NewHelloApplicationService,
	grpc.NewHelloService,
	event.NewHelloHandler,
)

// ProvideHelloRepository selects the configured greeting store and cache.
func ProvideHelloRepository() domainRepo.HelloRepository {
	var base domainRepo.HelloRepository = repository.Memory{}
	return base
}

package decorator

import (
	"context"

	"github.com/goairix/example-user/internal/application/hello/dto/command"
	"github.com/goairix/example-user/internal/application/hello/dto/response"
	application "github.com/goairix/example-user/internal/application/hello/service"
	"github.com/goairix/example-user/internal/domain/hello/model"
	"github.com/goairix/example-user/internal/domain/hello/repository"
	domain "github.com/goairix/example-user/internal/domain/hello/service"
)

// StartSpan 将追踪边界注入业务装饰器，返回子上下文和结束函数。
type StartSpan func(context.Context, string) (context.Context, func())

type tracedDomain struct {
	inner domain.HelloDomainService
	start StartSpan
}

// NewHelloDomainServiceWithTracing records the domain operation under the application span.
func NewHelloDomainServiceWithTracing(
	repo repository.HelloRepository,
	start StartSpan,
) domain.HelloDomainService {
	return &tracedDomain{
		inner: domain.NewHelloDomainService(repo),
		start: start,
	}
}

func (svc *tracedDomain) Greet(ctx context.Context, name string, limit int) (model.Greeting, error) {
	ctx, end := svc.start(ctx, "domain.hello.HelloDomainService.Greet")
	defer end()
	return svc.inner.Greet(ctx, name, limit)
}

type tracedApplication struct {
	inner application.HelloApplicationService
	start StartSpan
}

// NewHelloApplicationServiceWithTracing records the use case under the caller’s span.
func NewHelloApplicationServiceWithTracing(
	svc domain.HelloDomainService,
	limit func() int,
	start StartSpan,
) application.HelloApplicationService {
	return &tracedApplication{
		inner: application.NewHelloApplicationService(svc, limit),
		start: start,
	}
}

func (svc *tracedApplication) SayHello(
	ctx context.Context,
	cmd *command.SayHelloCommand,
) (*response.HelloResponse, error) {
	ctx, end := svc.start(ctx, "application.hello.HelloApplicationService.SayHello")
	defer end()
	return svc.inner.SayHello(ctx, cmd)
}

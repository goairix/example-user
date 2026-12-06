package service

import (
	"context"

	"github.com/goairix/example-user/internal/application/hello/dto/command"
	"github.com/goairix/example-user/internal/application/hello/dto/response"
	helloErrors "github.com/goairix/example-user/internal/domain/hello/errors"
	domain "github.com/goairix/example-user/internal/domain/hello/service"
)

// HelloApplicationService 为各协议入口提供同一个问候用例。
type HelloApplicationService interface {
	SayHello(context.Context, *command.SayHelloCommand) (*response.HelloResponse, error)
}

type helloApplicationService struct {
	domain domain.HelloDomainService
	limit  func() int
}

// NewHelloApplicationService 接收领域服务，每次问候时读取当前姓名长度限制。
func NewHelloApplicationService(domain domain.HelloDomainService, limit func() int) HelloApplicationService {
	return &helloApplicationService{
		domain: domain,
		limit:  limit,
	}
}

func (s *helloApplicationService) SayHello(
	ctx context.Context,
	cmd *command.SayHelloCommand,
) (*response.HelloResponse, error) {
	if cmd == nil {
		return nil, helloErrors.ErrInvalidName
	}
	greeting, err := s.domain.Greet(ctx, cmd.Name, s.limit())
	if err != nil {
		return nil, err
	}
	return &response.HelloResponse{
		Greeting:  greeting.Text(),
		RequestID: cmd.RequestID,
	}, nil
}

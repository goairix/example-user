package provider

import (
	shared "github.com/goairix/example-user/internal/domain/shared/port"
	adapter "github.com/goairix/example-user/internal/infrastructure/adapter/shared"
	"github.com/goairix/example-user/internal/infrastructure/event"
)

func ProvideEventPublisherPort(bus event.Bus) shared.EventPublisher {
	return adapter.NewEventPublisherAdapter(bus)
}
